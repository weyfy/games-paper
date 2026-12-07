package link_test

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"

	"gamespaper/games/hundred"
	"gamespaper/games/pig"
	"gamespaper/games/ship"
	"gamespaper/games/shutbox"
	"gamespaper/games/tenthousand"
	"gamespaper/kit"
	"gamespaper/link"
	"gamespaper/room"
)

// The five dice games on two tablets: two helpers play a whole game through a real room on the loopback
// address. Nothing is hidden, so both screens show the same game; only whose move it is differs. A move from
// the tablet not on turn comes back refused with a note and changes nothing; a tablet that ends the game ends
// it on the other screen too.

type diceLinked struct {
	Turn    int   `json:"turn"`
	Total   int   `json:"total"`
	CanBank bool  `json:"canBank"`
	Choose  bool  `json:"choose"`
	Over    bool  `json:"over"`
	Takes   []int `json:"takes"`
	Open    []int `json:"open"`
	Sum     int   `json:"sum"`
	Duo     struct {
		Side   int    `json:"side"`
		Mine   bool   `json:"mine"`
		Over   bool   `json:"over"`
		Result string `json:"result"`
	} `json:"duo"`
	Link struct {
		State   string `json:"state"`
		Code    string `json:"code"`
		Pending bool   `json:"pending"`
		Note    string `json:"note"`
		Text    string `json:"text"`
	} `json:"link"`
}

var diceDefs = []struct {
	def  kit.Def
	opts string
	bank int
}{
	{tenthousand.Def(), `{"mode":"linked","dice":"tablet","goal":5000}`, 350},
	{pig.Def(), `{"mode":"linked","dice":"tablet","goal":50}`, 15},
	{hundred.Def(), `{"mode":"linked","dice":"tablet","goal":50}`, 15},
	{ship.Def(), `{"mode":"linked","dice":"real","goal":3}`, 0},
	{shutbox.Def(), `{"mode":"linked","dice":"real"}`, 0},
}

func diceRoom(t *testing.T) string {
	t.Helper()
	link.NoPacing(t)
	var defs []kit.Def
	for _, d := range diceDefs {
		defs = append(defs, d.def)
	}
	r := room.New(room.Config{Hold: 100 * time.Millisecond, Games: defs})
	ln, err := room.Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := r.Server()
	go srv.Serve(ln)
	t.Cleanup(func() { r.Close(); srv.Close() })
	return ln.Addr().String()
}

// diceSee gives a screen's view and its game part without "duo" and "link".
func diceSee(t *testing.T, r *link.Remote) (diceLinked, []byte) {
	t.Helper()
	b, err := json.Marshal(r.View())
	if err != nil {
		t.Fatal(err)
	}
	var v diceLinked
	var m map[string]json.RawMessage
	if json.Unmarshal(b, &v) != nil || json.Unmarshal(b, &m) != nil {
		t.Fatalf("bad view %s", b)
	}
	delete(m, "duo")
	delete(m, "link")
	game, _ := json.Marshal(m)
	return v, game
}

func diceUntil(t *testing.T, r *link.Remote, ok func(diceLinked) bool) diceLinked {
	t.Helper()
	for range 20 {
		if v, _ := diceSee(t, r); ok(v) {
			return v
		}
		linkStep(r)
	}
	v, _ := diceSee(t, r)
	if !ok(v) {
		t.Fatalf("not reached: %+v", v.Link)
	}
	return v
}

// diceChoose: real dice are 3 and 4 (a throw of 7), five dice 6 5 4 3 4 (all aboard, cargo 7); Ten thousand keeps the dice that
// score most, Shut the box shuts the first open tiles that fit, a turn stops at the bank total.
func diceChoose(v diceLinked, need int, bank int) string {
	switch {
	case need > 0:
		faces := []string{"3", "4"}
		if need > 2 {
			faces = []string{"6", "5", "4", "3", "4"}
		}
		return `{"enter":[` + strings.Join(faces[:need], ",") + `]}`
	case v.Choose && len(v.Takes) > 0:
		best := 0
		for m, p := range v.Takes {
			if p > v.Takes[best] {
				best = m
			}
		}
		var xs []string
		for i := 0; i < 6; i++ {
			if best&(1<<i) != 0 {
				xs = append(xs, strconv.Itoa(i))
			}
		}
		return `{"keep":[` + strings.Join(xs, ",") + `]}`
	case v.Choose && len(v.Open) > 0:
		for s := 1; s < 1<<len(v.Open); s++ {
			sum, xs := 0, []string{}
			for i, f := range v.Open {
				if s&(1<<i) != 0 {
					sum += f
					xs = append(xs, strconv.Itoa(f))
				}
			}
			if sum == v.Sum {
				return `{"shut":[` + strings.Join(xs, ",") + `]}`
			}
		}
	case v.CanBank && v.Total >= bank:
		return `{"bank":true}`
	}
	return `{"roll":true}`
}

func dicePair(t *testing.T, addr string, def kit.Def, opts string) [2]*link.Remote {
	t.Helper()
	set := link.Settings{Address: addr}
	a, err := link.Start(def, json.RawMessage(`{"link":"host","opts":`+opts+`}`), set)
	if err != nil {
		t.Fatal(err)
	}
	va := diceUntil(t, a, func(v diceLinked) bool { return v.Link.State == "waiting" })
	b, err := link.Start(def, json.RawMessage(`{"link":"join","code":"`+va.Link.Code+`"}`), set)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []*link.Remote{b, a} {
		diceUntil(t, r, func(v diceLinked) bool { return v.Link.State == "play" && v.Duo.Mine != (v.Duo.Side != v.Turn) })
	}
	return [2]*link.Remote{a, b}
}

// settle steps a screen until its move has been answered.
func settle(t *testing.T, r *link.Remote) diceLinked {
	t.Helper()
	for range 5 {
		if v, _ := diceSee(t, r); !v.Link.Pending {
			return v
		}
		linkStep(r)
	}
	v, _ := diceSee(t, r)
	if v.Link.Pending {
		t.Fatal("a move is still on its way")
	}
	return v
}

func TestDiceLinkedThroughRoom(t *testing.T) {
	for _, d := range diceDefs {
		t.Run(d.def.ID, func(t *testing.T) {
			// A room per game: a finished match stays open at its table (Again), and the room limits the open
			// tables of one device.
			rs := dicePair(t, diceRoom(t), d.def, d.opts)
			refused := 0
			for move := 0; move < 3000; move++ {
				var v [2]diceLinked
				var game [2][]byte
				for i, r := range rs {
					if err := r.Act(json.RawMessage(`{"link":"wake"}`)); err != nil {
						t.Fatal(err)
					}
					linkStep(r)
					v[i], game[i] = diceSee(t, r)
				}
				if !bytes.Equal(game[0], game[1]) {
					t.Fatalf("move %d: the screens show different games:\n%s\n%s", move, game[0], game[1])
				}
				if v[0].Duo.Over && v[1].Duo.Over {
					res := v[0].Duo.Result + " " + v[1].Duo.Result
					if res != "win loss" && res != "loss win" && res != "draw draw" || refused < 2 {
						t.Fatalf("move %d: results %q, %d wrong-turn moves", move, res, refused)
					}
					t.Logf("over after %d moves: %s; %d wrong-turn moves refused", move, res, refused)
					return
				}
				if v[0].Duo.Mine == v[1].Duo.Mine {
					t.Fatalf("move %d: mine %v and %v", move, v[0].Duo.Mine, v[1].Duo.Mine)
				}
				on := 0
				if v[1].Duo.Mine {
					on = 1
				}
				var need struct {
					Need  int  `json:"need"`
					Enter bool `json:"enter"`
				}
				_ = json.Unmarshal(game[on], &need)
				n := 0
				if need.Enter {
					n = need.Need
				}
				a := diceChoose(v[on], n, d.bank)
				if move%4 == 0 {
					// The other tablet tries the same move: the room refuses it, the screen says why.
					if err := rs[1-on].Act(json.RawMessage(a)); err != nil {
						t.Fatal(err)
					}
					w := settle(t, rs[1-on])
					if _, g := diceSee(t, rs[1-on]); w.Link.Note == "" || !bytes.Equal(g, game[1-on]) {
						t.Fatalf("move %d: a wrong-turn move %s: note %q, game changed %v", move, a, w.Link.Note, !bytes.Equal(g, game[1-on]))
					}
					refused++
				}
				if err := rs[on].Act(json.RawMessage(a)); err != nil {
					t.Fatalf("%s: %v", a, err)
				}
				settle(t, rs[on])
			}
			t.Fatal("the game did not end")
		})
	}
}

// One tablet ends the game in the middle: the other screen says so and asks the room no more.
func TestDiceLinkedEnd(t *testing.T) {
	addr := diceRoom(t)
	for _, d := range diceDefs {
		rs := dicePair(t, addr, d.def, d.opts)
		if err := rs[1].Act(json.RawMessage(`{"link":"end"}`)); err != nil {
			t.Fatal(err)
		}
		linkStep(rs[1])
		v := diceUntil(t, rs[0], func(v diceLinked) bool { return v.Link.State == "ended" })
		if v.Link.Text != "The other player ended the game." || rs[0].Think() != nil || rs[1].Think() != nil {
			t.Fatalf("%s: %+v", d.def.ID, v.Link)
		}
	}
}

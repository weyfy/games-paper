package room

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"gamespaper/games/dicecore"
	"gamespaper/games/hundred"
	"gamespaper/games/pig"
	"gamespaper/games/ship"
	"gamespaper/games/shutbox"
	"gamespaper/games/tenthousand"
	"gamespaper/kit"
	"gamespaper/link"
)

// The five dice games in the room: two seats play a whole game with plain requests. The dice games hide
// nothing, so both seats get the same game view; only the "duo" part (whose move it is) differs. A move by the
// seat not on turn is refused and changes nothing; a seat that leaves ends the table for the other.

type diceView struct {
	Players []struct {
		Score int `json:"score"`
	} `json:"players"`
	Turn    int    `json:"turn"`
	Total   int    `json:"total"`
	CanRoll bool   `json:"canRoll"`
	CanBank bool   `json:"canBank"`
	Choose  bool   `json:"choose"`
	Over    bool   `json:"over"`
	Dice    string `json:"dice"`
	Notice  string `json:"notice"`
	Need    int    `json:"need"`
	Enter   bool   `json:"enter"`
	Takes   []int  `json:"takes"` // Ten thousand: the points of each choice of dice, by mask
	Open    []int  `json:"open"`  // Shut the box: the open tiles
	Sum     int    `json:"sum"`   // Shut the box: the throw
	Duo     struct {
		Side   int    `json:"side"`
		Mine   bool   `json:"mine"`
		Over   bool   `json:"over"`
		Result string `json:"result"`
	} `json:"duo"`
}

type diceGame struct {
	def   kit.Def
	opts  string
	bank  int // the seat stops at this turn total
	moves int // a whole game takes at most this many actions
}

func diceGames() []diceGame {
	return []diceGame{
		{tenthousand.Def(), `{"mode":"linked","dice":"tablet","goal":5000}`, 350, 4000},
		{pig.Def(), `{"mode":"linked","dice":"tablet","goal":50}`, 15, 3000},
		{hundred.Def(), `{"mode":"linked","dice":"tablet","goal":50}`, 15, 3000},
		{ship.Def(), `{"mode":"linked","dice":"tablet","goal":3}`, 0, 1000},
		{shutbox.Def(), `{"mode":"linked","dice":"tablet"}`, 0, 1000},
	}
}

// diceMove is a plain player: Ten thousand keeps the dice that score most, Shut the box shuts the first set of
// open tiles that fits, and a turn stops at the game's bank total.
func diceMove(v diceView, bank int) string {
	switch {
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

// diceState reads a seat's state, its game view without the duo part (raw) and the whole view.
func diceState(t *testing.T, r *Room, tok string) (link.State, []byte, diceView) {
	t.Helper()
	st := look(t, r, tok)
	var m map[string]json.RawMessage
	if err := json.Unmarshal(st.View, &m); err != nil {
		t.Fatal(err)
	}
	delete(m, "duo")
	raw, _ := json.Marshal(m)
	var v diceView
	if err := json.Unmarshal(st.View, &v); err != nil {
		t.Fatal(err)
	}
	return st, raw, v
}

func diceTable(t *testing.T, r *Room, g diceGame) [2]link.Ticket {
	t.Helper()
	x := must(t, call(r, req{path: "/api/new", body: `{"game":"` + g.def.ID + `","opts":` + g.opts + `}`}), 200)
	a, err := link.ParseTicket([]byte(x.body))
	if err != nil {
		t.Fatal(err)
	}
	return [2]link.Ticket{a, join(t, r, a.Code, "[fd00::31]:1")}
}

func TestDiceGamesInTheRoom(t *testing.T) {
	for _, g := range diceGames() {
		t.Run(g.def.ID, func(t *testing.T) {
			r, _ := newRoom(t, Config{Games: []kit.Def{g.def}})
			tk := diceTable(t, r, g)
			n := [2]int{}
			act := func(s int, a string) res {
				n[s]++
				return call(r, req{path: "/api/act", body: fmt.Sprintf(`{"n":%d,"act":%s}`, n[s], a), token: tk[s].Token})
			}
			refused := 0
			for move := 0; move < g.moves; move++ {
				var raw [2][]byte
				var v [2]diceView
				var st [2]link.State
				for s := range 2 {
					st[s], raw[s], v[s] = diceState(t, r, tk[s].Token)
				}
				// Both seats see the same game; exactly one of them may move while it runs.
				if !bytes.Equal(raw[0], raw[1]) {
					t.Fatalf("move %d: the seats see different games:\n%s\n%s", move, raw[0], raw[1])
				}
				if v[0].Duo.Side == v[1].Duo.Side {
					t.Fatalf("move %d: both seats play side %d", move, v[0].Duo.Side)
				}
				if v[0].Duo.Over {
					if !v[1].Duo.Over || !v[0].Over {
						t.Fatalf("move %d: over on one side only", move)
					}
					res := v[0].Duo.Result + " " + v[1].Duo.Result
					if res != "win loss" && res != "loss win" && res != "draw draw" {
						t.Fatalf("results %q", res)
					}
					// Random tablet dice can end Shut the box after 6 moves (each seat rolls, shuts,
					// rolls without a fit); by then the wrong-turn moves of moves 0 and 4 were tried.
					if refused < 2 || move < 6 {
						t.Fatalf("over too soon: move %d, %d wrong-turn moves tried", move, refused)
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
				if v[on].Duo.Side != v[on].Turn {
					t.Fatalf("move %d: seat %d on turn plays side %d, the game's turn is %d", move, on, v[on].Duo.Side, v[on].Turn)
				}
				a := diceMove(v[on], g.bank)
				// The other seat tries the same move now and then: refused, and nothing changes.
				if move%4 == 0 {
					must(t, act(1-on, a), 422)
					refused++
					if after, raw1, _ := diceState(t, r, tk[on].Token); after.Seq != st[on].Seq || !bytes.Equal(raw1, raw[on]) {
						t.Fatalf("move %d: a wrong-turn move changed the game", move)
					}
				}
				must(t, act(on, a), 200)
			}
			t.Fatal("the game did not end")
		})
	}
}

// A seat leaves in the middle of a game: the table ends for the other, whose next move is refused.
func TestDiceSeatLeaves(t *testing.T) {
	for _, g := range diceGames() {
		t.Run(g.def.ID, func(t *testing.T) {
			r, _ := newRoom(t, Config{Games: []kit.Def{g.def}})
			tk := diceTable(t, r, g)
			_, _, v := diceState(t, r, tk[0].Token)
			on := 0
			if !v.Duo.Mine {
				on = 1
			}
			must(t, call(r, req{path: "/api/act", body: `{"n":1,"act":{"roll":true}}`, token: tk[on].Token}), 200)
			must(t, call(r, req{path: "/api/leave", body: `{}`, token: tk[1-on].Token}), 200)
			st := look(t, r, tk[on].Token)
			if st.Ended != link.EndedLeft || st.Peers[1-on] != link.PeerLeft {
				t.Fatalf("%+v", st)
			}
			must(t, call(r, req{path: "/api/act", body: `{"n":2,"act":{"bank":true}}`, token: tk[on].Token}), 410)
		})
	}
}

// The room takes only the options of two people: no tablet seats, no levels, no third seat, only the game's
// own goals and dice.
func TestDiceRoomRefusesOtherOptions(t *testing.T) {
	bad := []string{
		`{"mode":"linked","players":[{"colour":0},{"colour":1,"tablet":true,"level":3}]}`,
		`{"mode":"linked","level":1}`,
		`{"mode":"linked","dice":"loaded"}`,
		`{"mode":"linked","goal":7}`,
		`{"mode":"two","dice":"tablet"}`,
	}
	for _, g := range diceGames() {
		r, _ := newRoom(t, Config{Games: []kit.Def{g.def}})
		for _, o := range bad {
			must(t, call(r, req{path: "/api/new", body: `{"game":"` + g.def.ID + `","opts":` + o + `}`}), 400)
		}
		if tables, _ := tableCount(r); tables != 0 {
			t.Fatalf("%s: %d tables after refused options", g.def.ID, tables)
		}
	}
}

// A linked table made without a dice option rolls with the tablet: a seat cannot type its own throw (finding
// H-1 of the security review). Its view says nothing about real dice.
func TestDiceRoomRollsWithoutADiceOption(t *testing.T) {
	for _, g := range diceGames() {
		t.Run(g.def.ID, func(t *testing.T) {
			g.opts = strings.Replace(g.opts, `,"dice":"tablet"`, "", 1)
			if strings.Contains(g.opts, "dice") {
				t.Fatalf("options still name the dice: %s", g.opts)
			}
			r, _ := newRoom(t, Config{Games: []kit.Def{g.def}})
			tk := diceTable(t, r, g)
			on := -1
			for s := range 2 {
				st, _, v := diceState(t, r, tk[s].Token)
				if v.Dice != "tablet" || v.Enter || v.Notice != "" {
					t.Fatalf("seat %d: dice %q, enter %v, notice %q", s, v.Dice, v.Enter, v.Notice)
				}
				if v.Duo.Mine {
					on = s
					if v.Need < 1 || !v.CanRoll {
						t.Fatalf("the seat on turn may not roll: %s", st.View)
					}
				}
			}
			if on < 0 {
				t.Fatal("no seat on turn")
			}
			before, raw, v := diceState(t, r, tk[on].Token)
			throw := strings.TrimSuffix(strings.Repeat("6,", v.Need), ",")
			must(t, call(r, req{path: "/api/act", body: `{"n":1,"act":{"enter":[` + throw + `]}}`, token: tk[on].Token}), 422)
			if after, raw1, _ := diceState(t, r, tk[on].Token); after.Seq != before.Seq || !bytes.Equal(raw1, raw) {
				t.Fatal("a typed throw changed the game")
			}
			must(t, call(r, req{path: "/api/act", body: `{"n":2,"act":{"roll":true}}`, token: tk[on].Token}), 200)
		})
	}
}

// Real dice on two tablets stay possible when chosen, and then both seats see that fact for the whole game.
func TestDiceRoomRealDiceSaySo(t *testing.T) {
	for _, g := range diceGames() {
		t.Run(g.def.ID, func(t *testing.T) {
			g.opts = strings.Replace(g.opts, `"dice":"tablet"`, `"dice":"real"`, 1)
			r, _ := newRoom(t, Config{Games: []kit.Def{g.def}})
			tk := diceTable(t, r, g)
			both := func(when string) (on int, need int) {
				on = -1
				for s := range 2 {
					_, _, v := diceState(t, r, tk[s].Token)
					if v.Dice != "real" || v.Notice != dicecore.RealTwo {
						t.Fatalf("%s, seat %d: dice %q, notice %q", when, s, v.Dice, v.Notice)
					}
					if v.Duo.Mine {
						on, need = s, v.Need
					}
				}
				return on, need
			}
			on, need := both("at the start")
			if on < 0 || need < 1 {
				t.Fatalf("no seat may enter a throw: seat %d, need %d", on, need)
			}
			throw := strings.TrimSuffix(strings.Repeat("5,", need), ",")
			must(t, call(r, req{path: "/api/act", body: `{"n":1,"act":{"enter":[` + throw + `]}}`, token: tk[on].Token}), 200)
			both("after a typed throw")
		})
	}
}

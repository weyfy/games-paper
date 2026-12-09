package raid

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"gamespaper/kit"
)

func init() { movePause = 0 }

func mustAct(t testing.TB, g *state, seat int, a string) {
	t.Helper()
	if err := g.ActFor(seat, json.RawMessage(a)); err != nil {
		t.Fatalf("seat %d %s: %v", seat, a, err)
	}
}

func viewOf(g *state, seat int) view { return g.ViewFor(seat).(view) }

// playLinked plays a linked game through the seats' own actions and views: each seat picks one of the
// targets its view offers. f sees the game before each move.
func playLinked(t testing.TB, seed uint64, lv [2]int, f func(g *state)) *state {
	t.Helper()
	g0, err := newGame(json.RawMessage(`{"mode":"linked","level":3}`), kit.Rand(seed, 5))
	if err != nil {
		t.Fatal(err)
	}
	g := g0.(*state)
	mustAct(t, g, 0, `{"quick":true}`)
	mustAct(t, g, 1, `{"swap":[48,63]}`)
	mustAct(t, g, 1, `{"ready":true}`)
	mustAct(t, g, 0, `{"ready":true}`)
	r := kit.Rand(seed, 6)
	for g.winner < 0 {
		if f != nil {
			f(g)
		}
		s := g.turn
		v := viewOf(g, s)
		if !v.MyTurn || len(v.Targets) == 0 {
			t.Fatalf("seat %d to move, but its view offers no move", s)
		}
		if w := viewOf(g, 1-s); w.MyTurn || len(w.Targets) != 0 {
			t.Fatal("the seat not on turn is offered a move")
		}
		st, _ := choose(context.Background(), g.knowledge(s), lv[s], r.Uint64())
		a, _ := json.Marshal(map[string]any{"move": moveAct{turned(s, st.F), turned(s, st.T)}})
		if slices.IndexFunc(v.Targets, func(x target) bool { return x.F == turned(s, st.F) && x.T == turned(s, st.T) }) < 0 {
			t.Fatalf("the tablet seat chose %v, not one of the targets", st)
		}
		if err := g.ActFor(1-s, a); err == nil {
			t.Fatal("a move out of turn was taken")
		}
		mustAct(t, g, s, string(a))
	}
	return g
}

// TestTabletGame: a whole game against the tablet through Act and Think, at each level; it ends.
func TestTabletGame(t *testing.T) {
	for lv := 1; lv <= levels; lv++ {
		g0, err := newGame(json.RawMessage(fmt.Sprintf(`{"mode":"tablet","level":%d}`, lv)), kit.Rand(uint64(lv), 9))
		if err != nil {
			t.Fatal(err)
		}
		g := g0.(*state)
		if g.Think() != nil {
			t.Fatal("the tablet thinks before the start")
		}
		mustAct(t, g, 0, `{"ready":true}`)
		r := kit.Rand(uint64(lv), 10)
		for g.winner < 0 {
			if g.turn == 1 {
				th := g.Think()
				if th == nil {
					t.Fatal("the tablet's turn, and it does not think")
				}
				th(context.Background())()
				continue
			}
			if g.Think() != nil {
				t.Fatal("the tablet thinks on the player's turn")
			}
			v := viewOf(g, 0)
			tg := v.Targets[r.IntN(len(v.Targets))]
			mustAct(t, g, 0, fmt.Sprintf(`{"move":{"f":%d,"t":%d}}`, tg.F, tg.T))
		}
		v := viewOf(g, 0)
		if v.Phase != "over" || len(v.End) < 2 || len(v.Start) != Cells {
			t.Fatalf("level %d: end view %+v", lv, v)
		}
		mustAct(t, g, 0, `{"again":true}`)
		if v := viewOf(g, 0); v.Phase != "place" || v.Score[0]+v.Score[1] != 1 {
			t.Fatalf("again: %+v", v)
		}
	}
}

// TestLinkedGames: whole games on two seats; no move out of turn, a running game always offers a move,
// every game ends, and a seed repeats a run.
func TestLinkedGames(t *testing.T) {
	for seed := range uint64(6) {
		a := playLinked(t, seed, [2]int{1 + int(seed)%3, 3 - int(seed)%3}, nil)
		b := playLinked(t, seed, [2]int{1 + int(seed)%3, 3 - int(seed)%3}, nil)
		sa, _ := a.Save()
		sb, _ := b.Save()
		if string(sa) != string(sb) {
			t.Fatalf("seed %d: two runs differ", seed)
		}
		over, _ := a.Outcome()
		if !over {
			t.Fatal("not over")
		}
		first := a.First
		mustAct(t, a, 0, `{"again":true}`)
		if v := viewOf(a, 0); v.Phase != "over" || !v.Again {
			t.Fatal("one Again starts no round")
		}
		mustAct(t, a, 1, `{"again":true}`)
		if a.First != 1-first || viewOf(a, 1).Phase != "place" {
			t.Fatal("the next round does not start with the other seat")
		}
	}
}

// TestCountKept: boats are never made or lost but by the rules: a plain move and a light keep every boat,
// a meeting sinks the loser or both, reaching the lighthouse sinks it.
func TestCountKept(t *testing.T) {
	for seed := range uint64(8) {
		prev := [2]int{Boats, Boats}
		check := func(g *state) {
			now := [2]int{g.count(0), g.count(1)}
			if len(g.events) > 0 {
				e := g.events[len(g.events)-1]
				o := 1 - e.S
				want := prev
				switch {
				case e.Did == didTake:
					want[o]--
				case e.Did == didMeet && e.Res == attackerStays:
					want[o]--
				case e.Did == didMeet && e.Res == defenderStays:
					want[e.S]--
				case e.Did == didMeet:
					want[o]--
					want[e.S]--
				}
				if now != want {
					t.Fatalf("seed %d move %d: boats %v, the rules give %v", seed, len(g.Steps), now, want)
				}
			}
			n := 0
			for c := range Cells {
				if g.at[c] != 0 {
					n++
				}
			}
			if n != now[0]+now[1] {
				t.Fatalf("%d boats on the board, %d afloat", n, now[0]+now[1])
			}
			prev = now
		}
		g := playLinked(t, seed+40, [2]int{2, 2}, check)
		check(g)
	}
}

// swapHidden swaps the ranks of two boats of seat o that seat s can not tell apart: neither showed, neither
// met in the fog, and either both or neither moved (a boat that moved is not the lighthouse). The game is
// rebuilt from its moves, which stay the same. It returns false when no such pair exists.
func swapHidden(g *state, o int, pick int) bool {
	met := [Boats]bool{}
	for _, e := range g.events {
		if e.Did == didMeet || e.Did == didLight || e.Did == didTake {
			if e.S == o {
				met[e.A] = true
			} else if e.D >= 0 {
				met[e.D] = true
			}
		}
	}
	var pairs [][2]int
	for i := range Boats {
		for j := i + 1; j < Boats; j++ {
			ri, rj := g.rank(o, i), g.rank(o, j)
			if met[i] || met[j] || g.shown[o][i] || g.shown[o][j] || ri == rj {
				continue
			}
			if (ri == lighthouse || rj == lighthouse) && (g.moved[o][i] || g.moved[o][j]) {
				continue
			}
			if (ri == lantern || rj == lantern) && (g.moved[o][i] != g.moved[o][j]) {
				continue
			}
			pairs = append(pairs, [2]int{i, j})
		}
	}
	if len(pairs) == 0 {
		return false
	}
	p := pairs[pick%len(pairs)]
	b := g.Setups[o]
	b[p[0]].Rank, b[p[1]].Rank = b[p[1]].Rank, b[p[0]].Rank
	g.rebuild()
	return true
}

func clone(t testing.TB, g *state) *state {
	t.Helper()
	b, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	h, err := load(b)
	if err != nil {
		t.Fatalf("own save does not load: %v", err)
	}
	return h.(*state)
}

// TestSecrecy: over whole games, a seat's view stays the same under every swap of the other side's hidden
// ranks; before the end it holds no rank that did not show and none of the other set-up.
func TestSecrecy(t *testing.T) {
	for seed := range uint64(6) {
		checks := 0
		playLinked(t, 70+seed, [2]int{3, 2}, func(g *state) {
			for s := range 2 {
				o := 1 - s
				v, _ := json.Marshal(g.ViewFor(s))
				for pick := range 3 {
					h := clone(t, g)
					if !swapHidden(h, o, pick*7+len(g.Steps)) {
						break
					}
					w, _ := json.Marshal(h.ViewFor(s))
					if string(v) != string(w) {
						t.Fatalf("seed %d move %d: seat %d's view shows a hidden rank", seed, len(g.Steps), s)
					}
					checks++
				}
				vw := viewOf(g, s)
				shown := 0
				for i := range Boats {
					if g.pos[o][i] >= 0 && g.shown[o][i] {
						shown++
					}
				}
				open := 0
				for _, r := range vw.Theirs {
					if r >= 0 && r != back {
						open++
					}
				}
				if open != shown || len(vw.Start) != 0 || strings.Contains(string(v), "setups") {
					t.Fatalf("seat %d sees %d ranks, %d showed; start %v", s, open, shown, vw.Start)
				}
			}
		})
		if checks < 50 {
			t.Fatalf("seed %d: only %d swaps checked", seed, checks)
		}
	}
	// The place phase: the other set-up is backs only, whatever it is.
	g := newLinked(t, 5, 0, 0, 1)
	g.Ready = [2]bool{}
	g.rebuild()
	v, _ := json.Marshal(g.ViewFor(0))
	g.Setups[1] = quickSetup(1, 2, kit.Rand(9, 9))
	g.rebuild()
	if w, _ := json.Marshal(g.ViewFor(0)); string(v) != string(w) {
		t.Fatal("a set-up shows to the other seat")
	}
}

// TestBlind: the tablet seat's knowledge and choice are the same under every swap of hidden ranks.
func TestBlind(t *testing.T) {
	n := 0
	for seed := range uint64(3) {
		playLinked(t, 90+seed, [2]int{2, 3}, func(g *state) {
			if len(g.Steps)%3 != 0 {
				return
			}
			s := g.turn
			k := g.knowledge(s)
			for pick := range 2 {
				h := clone(t, g)
				if !swapHidden(h, 1-s, pick*5+len(g.Steps)) {
					return
				}
				if !reflect.DeepEqual(k, h.knowledge(s)) {
					t.Fatal("the knowledge holds a hidden rank")
				}
				for lv := 1; lv <= levels; lv++ {
					a, _ := choose(context.Background(), k, lv, 77)
					b, _ := choose(context.Background(), h.knowledge(s), lv, 77)
					if a != b {
						t.Fatalf("level %d chose %v, after a hidden swap %v", lv, a, b)
					}
				}
				n++
			}
		})
	}
	if n < 30 {
		t.Fatalf("only %d positions checked", n)
	}
}

// TestLegalAlways: in many positions of every phase, the tablet's move is one the rules take, and a phase
// without a move offers none.
func TestLegalAlways(t *testing.T) {
	positions := 0
	for seed := range uint64(6) {
		g0, _ := newGame(json.RawMessage(`{"mode":"linked","level":1}`), kit.Rand(seed, 1))
		g := g0.(*state)
		for s := range 2 {
			if len(g.legal(s)) != 0 || len(viewOf(g, s).Targets) != 0 {
				t.Fatal("a move offered while setting up")
			}
		}
		g = playLinked(t, 200+seed, [2]int{1, 1}, func(g *state) {
			for lv := 1; lv <= levels; lv++ {
				st, _ := choose(context.Background(), g.knowledge(g.turn), lv, seed*31+uint64(lv))
				if err := clone(t, g).move(g.turn, st.F, st.T); err != nil {
					t.Fatalf("level %d chose a refused move %v: %v", lv, st, err)
				}
				positions++
			}
		})
		for s := range 2 {
			if len(g.legal(s)) != 0 || len(viewOf(g, s).Targets) != 0 {
				t.Fatal("a move offered after the end")
			}
		}
	}
	if positions < 1000 {
		t.Fatalf("only %d positions", positions)
	}
}

// TestHostileActions: what a broken or hostile seat may send is refused and changes nothing.
func TestHostileActions(t *testing.T) {
	huge := `{"move":{"f":1,"t":2},"x":"` + strings.Repeat("A", 1<<20) + `"}`
	refused := func(t *testing.T, g *state, seat int, a, why string) {
		t.Helper()
		before, _ := g.Save()
		if err := g.ActFor(seat, json.RawMessage(a)); err == nil {
			t.Fatalf("%s: taken", why)
		}
		if after, _ := g.Save(); string(after) != string(before) {
			t.Fatalf("%s: the state changed", why)
		}
	}
	// In play, seat 0 to move. Own boats sit at view cells 48..63, the other side's at 0..15.
	g := newLinked(t, 11, 0, 0, 1)
	v := viewOf(g, 0)
	lh := slices.Index(v.Mine, lighthouse)
	tg := v.Targets[0]
	refused(t, g, 1, fmt.Sprintf(`{"move":{"f":%d,"t":%d}}`, 15, 23), "a move out of turn")
	refused(t, g, 0, `{"move":"x"}`, "a wrong type")
	refused(t, g, 0, `{"move":{"f":"a","t":1}}`, "a wrong type in a move")
	refused(t, g, 0, `[]`, "a list")
	refused(t, g, 0, `"ready"`, "a text")
	refused(t, g, 0, `{"ready":1}`, "a number for Ready")
	refused(t, g, 0, huge, "a huge text")
	refused(t, g, 0, `{}`, "no action")
	refused(t, g, 0, `{"x":1}`, "an unknown field")
	refused(t, g, 0, fmt.Sprintf(`{"move":{"f":%d,"t":%d},"ready":true}`, tg.F, tg.T), "two actions at once")
	refused(t, g, 0, `{"move":{"f":8,"t":16}}`, "a move of the other side's boat")
	refused(t, g, 0, fmt.Sprintf(`{"move":{"f":%d,"t":%d}}`, lh, lh-8), "a move of the lighthouse")
	refused(t, g, 0, `{"move":{"f":49,"t":40}}`, "a move across a corner")
	refused(t, g, 0, `{"move":{"f":48,"t":32}}`, "a move of two cells")
	refused(t, g, 0, `{"move":{"f":56,"t":64}}`, "a move off the board")
	refused(t, g, 0, `{"move":{"f":-1,"t":7}}`, "a move from off the board")
	refused(t, g, 0, `{"move":{"f":55,"t":56}}`, "a move from a row's end to the next row")
	refused(t, g, 0, `{"move":{"f":49,"t":48}}`, "a move onto an own boat")
	refused(t, g, 0, `{"again":true}`, "Again before the end")
	refused(t, g, 0, `{"quick":true}`, "a set-up after the start")
	refused(t, g, 0, `{"swap":[48,49]}`, "a swap after the start")
	refused(t, g, 0, `{"ready":true}`, "a second Ready after the start")
	refused(t, g, 0, fmt.Sprintf(`{"setup":%s}`, setupJSON(g, 0)), "a set-up after the start")
	refused(t, g, 2, fmt.Sprintf(`{"move":{"f":%d,"t":%d}}`, tg.F, tg.T), "a seat that does not exist")
	refused(t, g, -1, `{"ready":true}`, "a seat below 0")
	// Setting up.
	g = newLinked(t, 12, 0, 0, 1)
	g.Ready = [2]bool{}
	g.rebuild()
	refused(t, g, 0, fmt.Sprintf(`{"move":{"f":%d,"t":%d}}`, tg.F, tg.T), "a move before the start")
	refused(t, g, 0, `{"swap":[48,40]}`, "a swap outside the own rows")
	refused(t, g, 0, `{"swap":[48,48]}`, "a swap of a boat with itself")
	refused(t, g, 0, `{"swap":[48,49,50]}`, "a swap of three")
	refused(t, g, 0, `{"swap":[48,8]}`, "a swap with the other side's boat")
	refused(t, g, 1, `{"swap":[10,63]}`, "seat 1 swaps outside its rows")
	b := setupBoats(g, 0)
	refused(t, g, 0, setupAct(append(b, boat{40, 3})), "a set-up with a boat too many")
	two := slices.Clone(b)
	for k := range two {
		if two[k].Rank == 4 {
			two[k].Rank = 5
			break
		}
	}
	refused(t, g, 0, setupAct(two), "a rank twice too often")
	out := slices.Clone(b)
	out[3].At = 20
	refused(t, g, 0, setupAct(out), "a boat outside the own rows")
	mustAct(t, g, 0, `{"ready":true}`)
	other := setupBoats(g, 0)
	other[0].Rank, other[15].Rank = other[15].Rank, other[0].Rank
	refused(t, g, 0, setupAct(other), "a second set-up after Ready")
	refused(t, g, 0, `{"ready":true}`, "a second Ready")
	refused(t, g, 0, `{"quick":true}`, "Quick set-up after Ready")
}

// setupBoats is seat s's set-up as its view counts cells.
func setupBoats(g *state, s int) []boat {
	out := make([]boat, Boats)
	for k, b := range g.Setups[s] {
		out[k] = boat{turned(s, b.At), b.Rank}
	}
	return out
}

func setupJSON(g *state, s int) string {
	b, _ := json.Marshal(setupBoats(g, s))
	return string(b)
}

func setupAct(b []boat) string {
	j, _ := json.Marshal(map[string]any{"setup": b})
	return string(j)
}

// TestHostileSave: a save is decoded strictly, then every number and length is checked.
func TestHostileSave(t *testing.T) {
	g := playLinked(t, 300, [2]int{1, 2}, func(g *state) {})
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatalf("a good save: %v", err)
	}
	mid := newLinked(t, 301, 0, 1, 2)
	for range 30 {
		st, _ := choose(context.Background(), mid.knowledge(mid.turn), 1, uint64(len(mid.Steps)))
		mid.move(mid.turn, st.F, st.T)
	}
	edit := func(f func(m map[string]any)) []byte {
		var m map[string]any
		b, _ := mid.Save()
		json.Unmarshal(b, &m)
		f(m)
		out, _ := json.Marshal(m)
		return out
	}
	boats := func(m map[string]any, s int) []any { return m["setups"].([]any)[s].([]any) }
	setRank := func(m map[string]any, s, k, r int) { boats(m, s)[k].(map[string]any)["rank"] = r }
	setAt := func(m map[string]any, s, k, n int) { boats(m, s)[k].(map[string]any)["at"] = n }
	rankAt := func(m map[string]any, s, r int) int {
		for k, b := range boats(m, s) {
			if int(b.(map[string]any)["rank"].(float64)) == r {
				return k
			}
		}
		return -1
	}
	many := make([]step, 100_000)
	cases := map[string][]byte{
		"15 boats": edit(func(m map[string]any) { m["setups"].([]any)[0] = boats(m, 0)[1:] }),
		"17 boats": edit(func(m map[string]any) {
			m["setups"].([]any)[1] = append(boats(m, 1), map[string]any{"at": 20, "rank": 3})
		}),
		"two lighthouses":          edit(func(m map[string]any) { setRank(m, 0, rankAt(m, 0, 3), 0) }),
		"two galleons":             edit(func(m map[string]any) { setRank(m, 1, rankAt(m, 1, 4), 7) }),
		"a rank of 9":              edit(func(m map[string]any) { setRank(m, 0, 0, 9) }),
		"a boat off the board":     edit(func(m map[string]any) { setAt(m, 0, 0, 64) }),
		"a boat at -1":             edit(func(m map[string]any) { setAt(m, 1, 0, -1) }),
		"two boats on a cell":      edit(func(m map[string]any) { setAt(m, 0, 1, int(boats(m, 0)[0].(map[string]any)["at"].(float64))) }),
		"a boat in the other rows": edit(func(m map[string]any) { setAt(m, 1, 0, 60) }),
		"moves before Ready":       edit(func(m map[string]any) { m["ready"] = []bool{true, false} }),
		"Again in a running game":  edit(func(m map[string]any) { m["again"] = []bool{true, false} }),
		"first seat 2":             edit(func(m map[string]any) { m["first"] = 2 }),
		"level 0":                  edit(func(m map[string]any) { m["level"] = 0 }),
		"mode x":                   edit(func(m map[string]any) { m["mode"] = "x" }),
		"negative wins":            edit(func(m map[string]any) { m["wins"] = []int{-1, 0} }),
		"an unknown field":         edit(func(m map[string]any) { m["seed"] = 5 }),
		"a move of the lighthouse": edit(func(m map[string]any) {
			at := int(boats(m, 0)[rankAt(m, 0, 0)].(map[string]any)["at"].(float64))
			m["steps"] = append(m["steps"].([]any), map[string]any{"s": 0, "f": at, "t": at - 8})
		}),
		"a move out of turn": edit(func(m map[string]any) {
			st := m["steps"].([]any)
			m["steps"] = append(st, st[len(st)-1])
		}),
		"100,000 moves": edit(func(m map[string]any) { m["steps"] = many }),
		"a tablet game with the tablet not ready": edit(func(m map[string]any) { m["mode"] = "tablet"; m["ready"] = []bool{true, false} }),
	}
	if len(cases) < 20 {
		t.Fatal("cases lost")
	}
	for name, b := range cases {
		if _, err := load(b); err == nil {
			t.Errorf("%s: loaded", name)
		}
	}
}

// lanternGame plays a linked game to the end "only lanterns are left": both sides set up the same ranks
// column by column (the lighthouse and the two lanterns in the back row), and each side sends the boats of
// its first column with any other boat straight at the other side, so equal ranks meet and both sink.
func lanternGame(t *testing.T) *state {
	t.Helper()
	g0, err := newGame(json.RawMessage(`{"mode":"linked","level":1}`), kit.Rand(41, 1))
	if err != nil {
		t.Fatal(err)
	}
	g := g0.(*state)
	backRow := []int{lighthouse, lantern, lantern, 3, 4, 5, 6, 7}
	frontRow := []int{fireship, fireship, 3, 3, 4, 4, 5, 6}
	// Board rows of each side: seat 0 in rows 6 (front) and 7, seat 1 in rows 1 (front) and 0.
	rows := [2][2]int{{N - 1, N - 2}, {0, 1}}
	for s := range 2 {
		var b []boat
		for c := range N {
			b = append(b, boat{turned(s, rows[s][0]*N+c), backRow[c]}, boat{turned(s, rows[s][1]*N+c), frontRow[c]})
		}
		a, _ := json.Marshal(map[string]any{"setup": b})
		mustAct(t, g, s, string(a))
		mustAct(t, g, s, `{"ready":true}`)
	}
	for g.winner < 0 && len(g.Steps) < table.Cap {
		s := g.turn
		moved := false
		for c := 0; c < N && !moved; c++ {
			// the own boat of column c nearest the other side; it goes if it is neither a lighthouse nor a lantern
			for k := range N {
				r, ahead := k, -N
				if s == 1 {
					r, ahead = N-1-k, N
				}
				n := r*N + c
				ws, wi := g.who(n)
				if ws != s {
					continue
				}
				if rk := g.rank(s, wi); rk != lighthouse && rk != lantern {
					if err := g.move(s, n, n+ahead); err != nil {
						t.Fatalf("move %d: %v", len(g.Steps)+1, err)
					}
					moved = true
				}
				break
			}
		}
		if !moved {
			t.Fatalf("move %d: seat %d has no boat to send", len(g.Steps)+1, s)
		}
	}
	return g
}

// TestLanternEndSave: a game that ended with only lanterns left saves and loads with the same end; a save
// that claims that end while another boat is afloat, or plays on after it, is refused.
func TestLanternEndSave(t *testing.T) {
	g := lanternGame(t)
	if g.end != endLanterns || g.winner != 2 || len(g.Steps) >= table.Cap {
		t.Fatalf("end %d winner %d after %d moves; want the lanterns' end, a draw, before the cap", g.end, g.winner, len(g.Steps))
	}
	for s := range 2 {
		v := viewOf(g, s)
		if v.Phase != "over" || v.Result != "draw" || len(v.End) == 0 || !strings.HasPrefix(v.End[0], "Only lanterns are left") {
			t.Fatalf("seat %d: phase %q result %q end %q", s, v.Phase, v.Result, v.End)
		}
		b, _ := json.Marshal(v)
		if err := CheckView(b); err != nil {
			t.Fatalf("seat %d: %v", s, err)
		}
	}
	if done, w := g.Outcome(); !done || w != -1 {
		t.Fatalf("outcome %v %d", done, w)
	}
	g.Again[0] = true
	good, _ := g.Save()
	h, err := load(good)
	if err != nil {
		t.Fatalf("the save of a lanterns' end: %v", err)
	}
	if hs := h.(*state); hs.end != endLanterns || hs.winner != 2 {
		t.Fatalf("loaded: end %d winner %d", hs.end, hs.winner)
	}
	edit := func(f func(m map[string]any)) []byte {
		var m map[string]any
		json.Unmarshal(good, &m)
		f(m)
		out, _ := json.Marshal(m)
		return out
	}
	bad := map[string][]byte{
		// without its last meeting two boats that are not lanterns float: the game runs, so Again is refused
		"the lanterns' end with two other boats afloat": edit(func(m map[string]any) {
			st := m["steps"].([]any)
			m["steps"] = st[:len(st)-1]
		}),
		"a move after the lanterns' end": edit(func(m map[string]any) {
			st := m["steps"].([]any)
			last := st[len(st)-1].(map[string]any)
			m["steps"] = append(st, map[string]any{"s": 1 - int(last["s"].(float64)), "f": 10, "t": 18})
		}),
	}
	for name, b := range bad {
		if _, err := load(b); err == nil {
			t.Errorf("%s: loaded", name)
		}
	}
}

// TestCheckView: every view of whole games passes; broken views do not.
func TestCheckView(t *testing.T) {
	var last []byte
	g := playLinked(t, 400, [2]int{2, 2}, func(g *state) {
		for s := range 2 {
			b, _ := json.Marshal(g.ViewFor(s))
			if err := CheckView(b); err != nil {
				t.Fatalf("a true view: %v", err)
			}
			last = b
		}
	})
	for s := range 2 {
		b, _ := json.Marshal(g.ViewFor(s))
		if err := CheckView(b); err != nil {
			t.Fatalf("an end view: %v", err)
		}
	}
	bad := map[string]func(m map[string]any){
		"63 cells":      func(m map[string]any) { m["mine"] = m["mine"].([]any)[1:] },
		"a rank of 9":   func(m map[string]any) { m["theirs"].([]any)[0] = 9 },
		"a target off":  func(m map[string]any) { m["targets"] = []any{map[string]any{"f": 64, "t": 1, "k": 0}} },
		"three lines":   func(m map[string]any) { m["lines"] = []string{"a", "b", "c"} },
		"phase x":       func(m map[string]any) { m["phase"] = "x" },
		"a long status": func(m map[string]any) { m["status"] = strings.Repeat("a", 300) },
		"no fog list":   func(m map[string]any) { m["fog"] = nil },
		"a field more":  func(m map[string]any) { m["seed"] = 1 },
		"17 own boats": func(m map[string]any) {
			c := m["mine"].([]any)
			for k := range 17 {
				c[k] = 3
			}
		},
		"a last of 1": func(m map[string]any) { m["last"] = []int{3} },
	}
	for name, f := range bad {
		var m map[string]any
		json.Unmarshal(last, &m)
		f(m)
		b, _ := json.Marshal(m)
		if CheckView(b) == nil {
			t.Errorf("%s: passed", name)
		}
	}
}

// TestSetupsVary: the tablet's set-ups use every plan and put the lighthouse in many places.
func TestSetupsVary(t *testing.T) {
	r := kit.Rand(5, 5)
	at := map[int]int{}
	for k := range 90 {
		s := k % 2
		b := quickSetup(s, k%len(plans), r)
		if err := checkSetup(s, b); err != nil {
			t.Fatal(err)
		}
		for _, x := range b {
			if x.Rank == lighthouse {
				at[turned(s, x.At)]++
			}
		}
	}
	if len(at) < 8 {
		t.Fatalf("the lighthouse stood on only %d cells: %v", len(at), at)
	}
	// A new game against the tablet deals its set-up anew.
	seen := map[string]bool{}
	for k := range 10 {
		g0, _ := newGame(json.RawMessage(`{"mode":"tablet","level":2}`), kit.Rand(uint64(k), 1))
		seen[fmt.Sprint(g0.(*state).Setups[1])] = true
	}
	if len(seen) < 9 {
		t.Fatal("the tablet's set-ups repeat")
	}
}

// TestThinkTime: each level's work stays under its cap; the times go in the report.
func TestThinkTime(t *testing.T) {
	for lv := 1; lv <= levels; lv++ {
		var slow, sum time.Duration
		most, n := 0, 0
		for seed := range uint64(3) {
			playLinked(t, 500+seed, [2]int{lv, lv}, func(g *state) {
				t0 := time.Now()
				_, work := choose(context.Background(), g.knowledge(g.turn), lv, uint64(n))
				d := time.Since(t0)
				if work > capWork(lv) {
					t.Fatalf("level %d: work %d, cap %d", lv, work, capWork(lv))
				}
				slow, sum, most, n = max(slow, d), sum+d, max(most, work), n+1
			})
		}
		t.Logf("level %d on %s/%s: %d moves, mean %v, slowest %v, most work %d (cap %d)",
			lv, runtime.GOOS, runtime.GOARCH, n, sum/time.Duration(n), slow, most, capWork(lv))
	}
}

// TestTabletChoiceRefused: when the rules refuse the move the tablet seat chose (it chooses from the legal
// moves, so only a fault could cause it), the seat plays its first legal move and the game goes on (review M-5).
func TestTabletChoiceRefused(t *testing.T) {
	g0, err := newGame(json.RawMessage(`{"mode":"tablet","level":1}`), kit.Rand(77, 1))
	if err != nil {
		t.Fatal(err)
	}
	g := g0.(*state)
	mustAct(t, g, 0, `{"ready":true}`)
	lg := g.legal(0)
	mustAct(t, g, 0, fmt.Sprintf(`{"move":{"f":%d,"t":%d}}`, lg[0].F, lg[0].T))
	lh := g.pos[1][slices.IndexFunc(g.Setups[1], func(b boat) bool { return b.Rank == lighthouse })]
	for _, bad := range []step{
		{1, lh, lh + N},           // the lighthouse never moves
		{1, 44, 36},               // no boat of the tablet there (row 5 is four moves away)
		{1, -1, Cells},            // off the board
		{1, lg[0].T, lg[0].T - N}, // the other side's boat
	} {
		first := g.legal(1)[0]
		n := len(g.Steps)
		g.playChosen(bad)
		if len(g.Steps) != n+1 || g.Steps[n] != first || g.turn != 0 {
			t.Fatalf("choice %v: %d moves (want %d), last %v (want %v), seat %d to move", bad, len(g.Steps), n+1,
				g.Steps[len(g.Steps)-1], first, g.turn)
		}
		lg = g.legal(0)
		mustAct(t, g, 0, fmt.Sprintf(`{"move":{"f":%d,"t":%d}}`, lg[0].F, lg[0].T))
	}
}

// TestWorkCap: with a cap below one sample the seat still answers a legal move; with a small cap it stops at
// the cap, counted, whatever the clock says.
func TestWorkCap(t *testing.T) {
	g := newLinked(t, 600, 0, 0, 1)
	for range 20 {
		st, _ := choose(context.Background(), g.knowledge(g.turn), 2, 1)
		g.move(g.turn, st.F, st.T)
	}
	old := levelTable
	defer func() { levelTable = old }()
	for _, cap := range []int{1, 500, 5000} {
		for lv := range levelTable {
			levelTable[lv].Work = cap
		}
		k := g.knowledge(g.turn)
		most := len(k.Legal) * (1 + 4*Boats)
		for lv := 1; lv <= levels; lv++ {
			st, work := choose(context.Background(), k, lv, 3)
			if clone(t, g).move(g.turn, st.F, st.T) != nil {
				t.Fatal("an illegal move under a cap")
			}
			if work > max(cap, most) {
				t.Fatalf("level %d cap %d: work %d", lv, cap, work)
			}
		}
	}
	levelTable = old
	k := g.knowledge(g.turn)
	if _, full := choose(context.Background(), k, 3, 3); full > capWork(3) || full == 0 {
		t.Fatalf("level 3 used %d of its cap %d", full, capWork(3))
	}
}

// TestLevelsDiffer: the levels choose differently, and the top level beats the lowest in at least 70 of
// 100 games.
func TestLevelsDiffer(t *testing.T) {
	diff := [levels][levels]int{}
	playLinked(t, 700, [2]int{2, 2}, func(g *state) {
		k := g.knowledge(g.turn)
		var c [levels]step
		for lv := range levels {
			c[lv], _ = choose(context.Background(), k, lv+1, 9)
		}
		for a := range levels {
			for b := range levels {
				if c[a] != c[b] {
					diff[a][b]++
				}
			}
		}
	})
	for a := range levels {
		for b := a + 1; b < levels; b++ {
			if diff[a][b] < 5 {
				t.Fatalf("levels %d and %d chose alike: %d differences", a+1, b+1, diff[a][b])
			}
		}
	}
	top := 0
	for k := range 100 {
		lv := [2]int{levels, 1}
		if k%2 == 1 {
			lv = [2]int{1, levels}
		}
		g := newLinked(t, uint64(800+k), (k/2)%2, k%3, (k/3)%3)
		w, _ := selfPlay(t, g, lv, uint64(k))
		if w < 2 && lv[w] == levels {
			top++
		}
	}
	t.Logf("level %d beat level 1 in %d of 100 games", levels, top)
	if top < 70 {
		t.Fatalf("the top level won only %d of 100", top)
	}
}

// TestBalance: between equal tablet seats the first seat wins 45 to 55 in 100 games (counted over 400, in
// four parts at once, since 100 games alone swing by about 5 either way), under 5 in 100 games end by the cap,
// and the moves of a game are logged for the report.
func TestBalance(t *testing.T) {
	var mu sync.Mutex
	first, capped, moves, most, games := 0, 0, 0, 0, 0
	t.Run("parts", func(t *testing.T) {
		for part := range 4 {
			t.Run(fmt.Sprint(part), func(t *testing.T) {
				t.Parallel()
				for k := part * 100; k < (part+1)*100; k++ {
					g := newLinked(t, uint64(900+k), k%2, k%3, (k/3)%3)
					w, m := selfPlay(t, g, [2]int{levels, levels}, uint64(k))
					mu.Lock()
					if w == g.First {
						first++
					}
					if g.end == endCap {
						capped++
					}
					moves += m
					most = max(most, m)
					games++
					mu.Unlock()
				}
			})
		}
	})
	t.Logf("first seat won %d of %d; %d ended by the cap; moves: mean %d, most %d", first, games, capped, moves/games, most)
	if games != 400 || first*100 < 45*games || first*100 > 55*games || capped*100 >= 5*games {
		t.Fatalf("first seat %d of %d, capped %d", first, games, capped)
	}
}

// TestPlans: each set-up plan wins at least 25 of 100 games against each other plan.
func TestPlans(t *testing.T) {
	for a := range plans {
		for b := range plans {
			if a >= b {
				continue
			}
			t.Run(plans[a]+"-"+plans[b], func(t *testing.T) {
				t.Parallel()
				wa := 0
				for k := range 100 {
					pa, pb := a, b
					if k%2 == 1 {
						pa, pb = b, a
					}
					g := newLinked(t, uint64(1000+k), (k/2)%2, pa, pb)
					w, _ := selfPlay(t, g, [2]int{levels, levels}, uint64(k))
					if (w == 0 && pa == a) || (w == 1 && pb == a) {
						wa++
					}
				}
				t.Logf("%s against %s: %d of 100", plans[a], plans[b], wa)
				if wa < 25 || wa > 75 {
					t.Fatalf("%s won %d of 100 against %s", plans[a], wa, plans[b])
				}
			})
		}
	}
}

// TestShotSeeds writes the saves the screenshots start from, when RAID_SEEDS names a folder:
// DIR/<name>/raid.json, for the emulator's GAMESPAPER_SEED.
func TestShotSeeds(t *testing.T) {
	dir := os.Getenv("RAID_SEEDS")
	if dir == "" {
		t.Skip("set RAID_SEEDS to write the screenshot saves")
	}
	write := func(name string, g *state) {
		b, _ := g.Save()
		out, _ := json.Marshal(map[string]any{"v": 1, "game": "raid", "state": json.RawMessage(b)})
		if err := os.MkdirAll(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name, "raid.json"), out, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tablet := func(seed uint64) *state {
		g0, _ := newGame(json.RawMessage(`{"mode":"tablet","level":2}`), kit.Rand(seed, 1))
		return g0.(*state)
	}
	// Setting up against the tablet.
	write("setup", tablet(21))
	// stopAt plays tablet games (Fair against Fair) from seed on until want holds after a move, with seat 0 to
	// move and the game still running.
	stopAt := func(seed uint64, want func(h *state, meetings int) bool) *state {
		for ; ; seed++ {
			h := tablet(seed)
			mustAct(t, h, 0, `{"ready":true}`)
			r := kit.Rand(seed, 2)
			meetings := 0
			for h.winner < 0 {
				st, _ := choose(context.Background(), h.knowledge(h.turn), 2, r.Uint64())
				h.move(h.turn, st.F, st.T)
				if h.events[len(h.events)-1].Did == didMeet {
					meetings++
				}
				if h.turn == 0 && h.winner < 0 && want(h, meetings) {
					return h
				}
			}
		}
	}
	last := func(h *state) event { return h.events[len(h.events)-1] }
	// In play, after at least four meetings, the last move a meeting in the open.
	write("play", stopAt(22, func(h *state, m int) bool { return m >= 4 && last(h).Did == didMeet && !last(h).Fog }))
	// A meeting in the fog.
	write("fog", stopAt(40, func(h *state, m int) bool { return m >= 2 && last(h).Did == didMeet && last(h).Fog }))
	// A fireship that moved onto a boat.
	write("fire", stopAt(60, func(h *state, m int) bool {
		return m >= 2 && last(h).Did == didMeet && !last(h).Fog && last(h).AR == fireship
	}))
	// A lantern that lit a boat.
	write("light", stopAt(80, func(h *state, m int) bool { return m >= 1 && last(h).Did == didLight }))
	// The end after at least 80 moves: the player's boat (Strong) takes the tablet's lighthouse (Gentle).
	for seed := uint64(23); ; seed++ {
		h := tablet(seed)
		mustAct(t, h, 0, `{"ready":true}`)
		r := kit.Rand(seed, 2)
		for h.winner < 0 {
			lv := 3
			if h.turn == 1 {
				lv = 1
			}
			st, _ := choose(context.Background(), h.knowledge(h.turn), lv, r.Uint64())
			h.move(h.turn, st.F, st.T)
		}
		if h.winner == 0 && h.end == endLighthouse && len(h.Steps) >= 80 {
			write("over", h)
			break
		}
	}
}

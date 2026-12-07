package dominoes

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"gamespaper/kit"
)

func mk(t *testing.T, opts string, seed uint64) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(seed, 1))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

func act(t *testing.T, g *state, seat int, a string) {
	t.Helper()
	if err := g.ActFor(seat, json.RawMessage(a)); err != nil {
		t.Fatalf("seat %d %s: %v", seat, a, err)
	}
}

func refused(t *testing.T, g *state, seat int, a, want string) {
	t.Helper()
	before, _ := g.Save()
	err := g.ActFor(seat, json.RawMessage(a))
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("seat %d %s: got %v, want an error with %q", seat, a, err, want)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("%s changed the game although it was refused", a)
	}
}

func tileOf(a, b int) int {
	for t := range Tiles {
		if (tileA[t] == a && tileB[t] == b) || (tileA[t] == b && tileB[t] == a) {
			return t
		}
	}
	panic("no tile")
}

// set makes a round with known hands: the rest of the set is the pile.
func set(g *state, h0, h1 [][2]int, turn int) {
	g.Hands = [2][]int{{}, {}}
	used := map[int]bool{}
	for s, h := range [][][2]int{h0, h1} {
		for _, x := range h {
			t := tileOf(x[0], x[1])
			g.Hands[s] = append(g.Hands[s], t)
			used[t] = true
		}
	}
	g.Pile = []int{}
	for t := range Tiles {
		if !used[t] {
			g.Pile = append(g.Pile, t)
		}
	}
	g.Line, g.Res, g.Turn, g.LastBy, g.LastAt = []placed{}, nil, turn, -1, -1
	g.Opener = g.Hands[turn][0]
}

func playAct(a, b, end int) string {
	return fmt.Sprintf(`{"play":{"t":%d,"end":%d}}`, tileOf(a, b), end)
}

func TestSetAndOpener(t *testing.T) {
	seen := map[[2]int]bool{}
	for k := range Tiles {
		seen[[2]int{tileA[k], tileB[k]}] = true
	}
	if len(seen) != Tiles || tileA[Tiles-1] != 6 || tileB[Tiles-1] != 6 {
		t.Fatal("the set is not double-six")
	}
	for seed := uint64(1); seed < 200; seed++ {
		g := mk(t, `{"mode":"linked"}`, seed)
		if len(g.Hands[0]) != 7 || len(g.Hands[1]) != 7 || len(g.Pile) != 14 {
			t.Fatal("bad deal")
		}
		// The opener is the highest double in both hands, else the heaviest tile.
		all := append(slices.Clone(g.Hands[0]), g.Hands[1]...)
		best := -1
		for _, x := range all {
			if double(x) && (best < 0 || tileA[x] > tileA[best]) {
				best = x
			}
		}
		if best < 0 {
			for _, x := range all {
				if best < 0 || pips(x) > pips(best) || (pips(x) == pips(best) && x > best) {
					best = x
				}
			}
		}
		if g.Opener != best || !slices.Contains(g.Hands[g.Turn], best) {
			t.Fatalf("seed %d: opener %d, want %d in the hand of seat %d", seed, g.Opener, best, g.Turn)
		}
	}
}

func TestLayingRules(t *testing.T) {
	g := mk(t, `{"mode":"linked"}`, 1)
	set(g, [][2]int{{6, 6}, {6, 2}, {2, 3}, {0, 0}, {1, 1}, {5, 5}, {4, 1}}, [][2]int{{6, 4}, {4, 4}, {0, 1}, {3, 3}, {2, 2}, {0, 2}, {1, 5}}, 0)
	refused(t, g, 1, playAct(6, 4, 0), "wait for your turn")
	refused(t, g, 0, playAct(6, 2, 0), "opens with 6|6")
	refused(t, g, 0, `{"draw":true}`, "fits")
	refused(t, g, 0, `{"play":{"t":99,"end":0}}`, "no such tile")
	refused(t, g, 0, `{"play":{"t":1,"end":2}}`, "no such tile")
	refused(t, g, 0, playAct(6, 4, 0), "not in your hand")
	refused(t, g, 0, `{"next":true}`, "not over")
	refused(t, g, 0, `{"draw":true,"pass":true}`, "unknown action")
	refused(t, g, 0, `{"fly":true}`, "unknown action")
	act(t, g, 0, playAct(6, 6, 0))
	refused(t, g, 1, playAct(0, 1, 1), "does not fit")
	act(t, g, 1, playAct(6, 4, 1)) // 6|6 6|4
	act(t, g, 0, playAct(6, 2, 0)) // 2|6 6|6 6|4
	if l, r := g.ends(); l != 2 || r != 4 {
		t.Fatalf("ends %d %d", l, r)
	}
	v := g.ViewFor(1).(view)
	if strings.Join(v.Line, " ") != "2|6 6|6 6|4" || v.Last != 0 || v.LastMine || v.Anchor != 1 {
		t.Fatalf("line %v last %d", v.Line, v.Last)
	}
	act(t, g, 1, playAct(4, 4, 1))
	act(t, g, 0, playAct(2, 3, 0)) // 3|2 …
	if v := g.ViewFor(0).(view); strings.Join(v.Line, " ") != "3|2 2|6 6|6 6|4 4|4" {
		t.Fatalf("line %v", v.Line)
	}
	// Seat 1 holds 0|1 3|3 2|2 0|2 1|5: 3|3 fits the left end.
	act(t, g, 1, playAct(3, 3, 0))
	// Seat 0 holds 0|0 1|1 5|5 4|1: 4|1 fits right.
	refused(t, g, 0, `{"pass":true}`, "fits")
	act(t, g, 0, playAct(4, 1, 1))
	// Seat 1: ends 3 and 1: 0|1 or 1|5 fit right.
	v1 := g.ViewFor(1).(view)
	fits := []string{}
	for _, h := range v1.Hand {
		if h.L || h.R {
			fits = append(fits, h.T)
		}
	}
	if strings.Join(fits, " ") != "0|1 1|5" {
		t.Fatalf("fitting tiles %v", fits)
	}
}

func TestDrawPassAndBlock(t *testing.T) {
	g := mk(t, `{"mode":"linked"}`, 2)
	// Seat 1 has nothing for 6: it must draw.
	set(g, [][2]int{{6, 6}, {0, 0}}, [][2]int{{1, 1}, {2, 2}}, 0)
	act(t, g, 0, playAct(6, 6, 0))
	refused(t, g, 1, `{"pass":true}`, "draw from the pile first")
	for len(g.moves(1)) == 0 {
		act(t, g, 1, `{"draw":true}`)
	}
	if g.Drew[1] == 0 || g.Lacks[1]&(1<<6) == 0 {
		t.Fatal("drawing is not noted")
	}
	// An empty pile and nothing fits: pass; a round where nobody can lay is blocked.
	g = mk(t, `{"mode":"linked","target":50}`, 3)
	set(g, [][2]int{{6, 6}, {0, 0}, {0, 1}}, [][2]int{{5, 5}, {1, 2}}, 0)
	g.Pile = nil // the other tiles are out of play for this test
	act(t, g, 0, playAct(6, 6, 0))
	// Both are stuck at once: the round ended with seat 0's lay.
	refused(t, g, 1, `{"draw":true}`, "round is over")
	if g.Res == nil || !g.Res.Blocked {
		t.Fatalf("not blocked: %+v", g.Res)
	}
	// Seat 0 holds 0|0 0|1 = 1 pip, seat 1 holds 5|5 1|2 = 13: seat 0 scores 13.
	if g.Res.Winner != 0 || g.Res.Points != 13 || g.Score[0] != 13 {
		t.Fatalf("block result %+v score %v", g.Res, g.Score)
	}
	v := g.ViewFor(1).(view)
	if v.Phase != "round" || v.Result != "loss" || strings.Join(v.TheirHand, " ") != "0|0 0|1" {
		t.Fatalf("view after a block: %+v", v)
	}
	// Pass: one seat stuck, the other can still lay.
	g = mk(t, `{"mode":"linked"}`, 4)
	set(g, [][2]int{{6, 6}, {6, 1}, {3, 3}}, [][2]int{{5, 5}, {2, 2}}, 0)
	g.Pile = nil
	act(t, g, 0, playAct(6, 6, 0))
	act(t, g, 1, `{"pass":true}`)
	if g.Turn != 0 || !g.Passed[1] || g.Res != nil {
		t.Fatal("pass did not give the turn back")
	}
}

func TestRoundAndMatch(t *testing.T) {
	g := mk(t, `{"mode":"linked","target":50}`, 5)
	set(g, [][2]int{{6, 6}, {6, 5}}, [][2]int{{6, 4}, {4, 4}, {6, 0}}, 0)
	g.Score = [2]int{40, 0}
	act(t, g, 0, playAct(6, 6, 0))
	act(t, g, 1, playAct(6, 4, 1))
	act(t, g, 0, playAct(6, 5, 0)) // seat 0 is out: 4|4 + 0|6 = 14 points
	if g.Res == nil || g.Res.Winner != 0 || g.Res.Points != 14 || g.Score[0] != 54 || g.Wins[0] != 1 {
		t.Fatalf("result %+v score %v wins %v", g.Res, g.Score, g.Wins)
	}
	v0, v1 := g.ViewFor(0).(view), g.ViewFor(1).(view)
	if v0.Phase != "over" || v0.Match != "win" || v1.Match != "loss" {
		t.Fatalf("match end: %+v / %+v", v0, v1)
	}
	refused(t, g, 0, playAct(4, 4, 0), "round is over")
	act(t, g, 0, `{"next":true}`)
	if g.Round != 1 || g.Res == nil {
		t.Fatal("one seat alone started the next match")
	}
	act(t, g, 1, `{"next":true}`)
	if g.Res != nil || g.Score != [2]int{} || g.Round != 1 || len(g.Hands[0]) != 7 {
		t.Fatalf("new match: %+v", g)
	}
}

// Against the tablet: the tablet plays its turns until the round ends; seat 0 plays the first fitting tile.
func TestAgainstTablet(t *testing.T) {
	stepPause = 0
	defer func() { stepPause = 1200 * 1e6 }()
	for lv := 1; lv <= 3; lv++ {
		g := mk(t, fmt.Sprintf(`{"level":%d,"target":50}`, lv), uint64(lv))
		for steps := 0; ; steps++ {
			if steps > 2000 {
				t.Fatal("the match did not end")
			}
			if g.Phase() == "over" {
				break
			}
			if g.Res != nil {
				act(t, g, 0, `{"next":true}`)
				continue
			}
			if job := g.Think(); job != nil {
				job(context.Background())()
				continue
			}
			ms := g.moves(0)
			switch {
			case len(ms) > 0:
				act(t, g, 0, fmt.Sprintf(`{"play":{"t":%d,"end":%d}}`, ms[0].T, ms[0].End))
			case len(g.Pile) > 0:
				act(t, g, 0, `{"draw":true}`)
			default:
				act(t, g, 0, `{"pass":true}`)
			}
		}
	}
}

func (g *state) Phase() string { return g.ViewFor(0).(view).Phase }

// TestSecrecy: a seat's view never holds the other hand or the pile while the round runs. Two proofs at every
// step of whole games: (1) no tile of the other hand or the pile appears in the encoded view, in either
// order; (2) the view stays byte for byte the same when the hidden tiles change places between the other
// hand and the pile.
func TestSecrecy(t *testing.T) {
	steps := 0
	for seed := uint64(1); seed <= 40; seed++ {
		g := mk(t, `{"mode":"linked","target":50}`, seed)
		rnd := kit.Rand(seed, 9)
		for g.Phase() != "over" && steps < 1e6 {
			steps++
			for s := range 2 {
				checkSecret(t, g, s, rnd)
			}
			if g.Res != nil {
				act(t, g, 0, `{"next":true}`)
				act(t, g, 1, `{"next":true}`)
				continue
			}
			s := g.Turn
			m, ok := choose(g, s, 1+int(seed%3), rnd)
			switch {
			case ok:
				act(t, g, s, fmt.Sprintf(`{"play":{"t":%d,"end":%d}}`, m.T, m.End))
			case len(g.Pile) > 0:
				act(t, g, s, `{"draw":true}`)
			default:
				act(t, g, s, `{"pass":true}`)
			}
		}
	}
	t.Logf("checked both seats' views at %d steps", steps)
}

func checkSecret(t *testing.T, g *state, s int, rnd interface{ IntN(int) int }) {
	t.Helper()
	o := 1 - s
	b, _ := json.Marshal(g.ViewFor(s))
	hidden := slices.Clone(g.Pile)
	if g.Res == nil { // the other hand shows only at the end of a round
		hidden = append(hidden, g.Hands[o]...)
	}
	for _, x := range hidden {
		for _, w := range []string{label(tileA[x], tileB[x]), label(tileB[x], tileA[x])} {
			if strings.Contains(string(b), w) {
				t.Fatalf("seat %d's view holds hidden tile %s: %s", s, w, b)
			}
		}
	}
	if g.Res != nil || len(g.Line) == 0 || len(g.Pile) == 0 {
		return
	}
	// Swap one tile of the other hand with one of the pile: the view must not change.
	save := slices.Clone(g.Hands[o])
	pile := slices.Clone(g.Pile)
	i, j := rnd.IntN(len(g.Hands[o])), rnd.IntN(len(g.Pile))
	g.Hands[o][i], g.Pile[j] = g.Pile[j], g.Hands[o][i]
	after, _ := json.Marshal(g.ViewFor(s))
	g.Hands[o], g.Pile = save, pile
	if string(after) != string(b) {
		t.Fatalf("seat %d's view depends on the other hand:\n%s\n%s", s, b, after)
	}
}

// Level order: over many rounds, level 3 beats level 1, and level 2 beats level 1.
func TestLevels(t *testing.T) {
	duel := func(a, b int, rounds int) (wa, wb int) {
		for k := range rounds {
			g := mk(t, `{"mode":"linked","target":100}`, uint64(1000+k))
			lv := [2]int{a, b}
			if k%2 == 1 {
				lv = [2]int{b, a}
			}
			rnd := kit.Rand(uint64(k), 77)
			for g.Res == nil {
				s := g.Turn
				m, ok := choose(g, s, lv[s], rnd)
				switch {
				case ok:
					g.play(s, m)
				case len(g.Pile) > 0:
					g.draw(s)
				default:
					g.doPass(s)
				}
			}
			if w := g.Res.Winner; w >= 0 {
				if lv[w] == a {
					wa++
				} else {
					wb++
				}
			}
		}
		return
	}
	w3, w1 := duel(3, 1, 600)
	w2, w1b := duel(2, 1, 600)
	w3b, w2b := duel(3, 2, 600)
	t.Logf("rounds won: 3 vs 1: %d-%d; 2 vs 1: %d-%d; 3 vs 2: %d-%d", w3, w1, w2, w1b, w3b, w2b)
	if w3 <= w1 || w2 <= w1b || w3b < w2b {
		t.Fatal("the levels are not in order")
	}
}

func TestHostileSave(t *testing.T) {
	g := mk(t, `{"level":3}`, 7)
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatalf("own save: %v", err)
	}
	bads := []string{
		`{}`, `[]`, `{"mode":"tablet","level":9,"target":100}`,
		strings.Replace(string(good), `"target":100`, `"target":7`, 1),
		strings.Replace(string(good), `"turn":`, `"turn":5,"x":`, 1),
	}
	// A tile twice, a tile out of range, a broken line, a missing tile.
	mut := func(f func(m map[string]any)) string {
		var m map[string]any
		json.Unmarshal(good, &m)
		f(m)
		b, _ := json.Marshal(m)
		return string(b)
	}
	bads = append(bads,
		mut(func(m map[string]any) { m["pile"] = append(m["pile"].([]any), 0.0) }),
		mut(func(m map[string]any) { m["pile"] = append(m["pile"].([]any)[1:], 99.0) }),
		mut(func(m map[string]any) { m["pile"] = m["pile"].([]any)[1:] }),
		mut(func(m map[string]any) {
			// Two tiles of the pile that do not join: a broken line.
			p := m["pile"].([]any)
			for i := 1; i < len(p); i++ {
				a, b := int(p[0].(float64)), int(p[i].(float64))
				if tileB[a] != tileA[b] {
					m["line"] = []any{map[string]any{"t": a, "f": false}, map[string]any{"t": b, "f": false}}
					m["pile"] = append(slices.Clone(p[1:i]), p[i+1:]...)
					m["lastAt"] = 0.0
					return
				}
			}
		}),
		mut(func(m map[string]any) { m["score"] = []any{-1.0, 0.0} }),
		mut(func(m map[string]any) { m["leftN"] = 3.0 }),
		mut(func(m map[string]any) { m["res"] = map[string]any{"winner": 4.0, "points": 0.0, "blocked": false} }),
	)
	for _, b := range bads {
		if _, err := load([]byte(b)); err == nil {
			t.Fatalf("a hostile save loaded: %.200s", b)
		}
	}
}

func TestCheckView(t *testing.T) {
	g := mk(t, `{"mode":"linked"}`, 8)
	for s := range 2 {
		b, _ := json.Marshal(g.ViewFor(s))
		if err := CheckView(b); err != nil {
			t.Fatalf("own view refused: %v", err)
		}
	}
	b, _ := json.Marshal(g.ViewFor(0))
	good := string(b)
	bads := []string{
		`{}`, `[]`, `{"phase":"play"}`,
		strings.Replace(good, `"status"`, `"extra":1,"status"`, 1),
		strings.Replace(good, `"pile":14`, `"pile":1000000`, 1),
		strings.Replace(good, `"line":[]`, `"line":["`+strings.Repeat("6|6\",\"", 40)+`6|6"]`, 1),
		strings.Replace(good, `"line":[]`, `"line":["7|7"]`, 1),
		strings.Replace(good, `"last":-1`, `"last":5`, 1),
		strings.Replace(good, `"anchor":-1`, `"anchor":0`, 1),
		strings.Replace(good, `"left":-1`, `"left":1e9`, 1),
		good + `{}`,
	}
	for _, x := range bads {
		if x == good {
			t.Fatalf("a mutation did not apply")
		}
		if CheckView([]byte(x)) == nil {
			t.Fatalf("a hostile view passed: %.200s", x)
		}
	}
}

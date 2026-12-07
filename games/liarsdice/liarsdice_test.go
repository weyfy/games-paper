package liarsdice

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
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

func bidAct(q, f int) string { return fmt.Sprintf(`{"bid":{"q":%d,"f":%d}}`, q, f) }

func (g *state) phase() string { return g.ViewFor(0).(view).Phase }

func TestDeal(t *testing.T) {
	first := [2]int{}
	for seed := uint64(1); seed < 200; seed++ {
		g := mk(t, `{"mode":"linked"}`, seed)
		if len(g.Dice[0]) != Dice || len(g.Dice[1]) != Dice || g.Round != 1 || g.Res != nil || len(g.Bids) != 0 {
			t.Fatalf("bad start: %+v", g)
		}
		for s := range 2 {
			for _, d := range g.Dice[s] {
				if d < 1 || d > 6 {
					t.Fatalf("a die shows %d", d)
				}
			}
		}
		first[g.Turn]++
	}
	if first[0] < 60 || first[1] < 60 {
		t.Fatalf("the first bidder is not fair: %v", first)
	}
}

func TestBiddingAndCall(t *testing.T) {
	g := mk(t, `{"mode":"linked"}`, 1)
	g.Dice = [2][]int{{2, 2, 5, 6, 1}, {2, 3, 3, 5, 5}}
	g.Turn = 0
	refused(t, g, 1, bidAct(1, 2), "wait for your turn")
	refused(t, g, 0, `{"call":true}`, "no bid to call")
	refused(t, g, 0, bidAct(0, 2), "no such bid")
	refused(t, g, 0, bidAct(2, 7), "no such bid")
	refused(t, g, 0, bidAct(11, 2), "only 10 dice")
	refused(t, g, 0, `{"next":true}`, "not over")
	refused(t, g, 0, `{"call":true,"next":true}`, "unknown action")
	refused(t, g, 0, `{"fly":true}`, "unknown action")
	refused(t, g, 0, `{"bid":{"q":2,"f":3,"x":1}}`, "unknown action")
	act(t, g, 0, bidAct(2, 5))
	refused(t, g, 1, bidAct(2, 5), "bid higher")
	refused(t, g, 1, bidAct(2, 4), "bid higher")
	refused(t, g, 1, bidAct(1, 6), "bid higher")
	act(t, g, 1, bidAct(2, 6)) // same number, higher face
	v := g.ViewFor(0).(view)
	if !v.MyTurn || !v.CanCall || len(v.Bids) != 2 || v.Bids[0] != (bidView{2, 5, true}) || v.Bids[1] != (bidView{2, 6, false}) {
		t.Fatalf("view %+v", v)
	}
	// After "2 dice show 6": face 6 needs 3, every other face 3 too.
	if !slices.Equal(v.MinQ, []int{3, 3, 3, 3, 3, 3}) {
		t.Fatalf("minQ %v", v.MinQ)
	}
	act(t, g, 0, bidAct(3, 2))
	if v := g.ViewFor(1).(view); !slices.Equal(v.MinQ, []int{4, 4, 3, 3, 3, 3}) {
		t.Fatalf("minQ %v", v.MinQ)
	}
	// Three 2s: seat 0 holds two, seat 1 one: the bid holds, the caller loses a die.
	act(t, g, 1, `{"call":true}`)
	if g.Res == nil || g.Res.Actual != 3 || g.Res.Loser != 1 || g.Count != [2]int{5, 4} {
		t.Fatalf("result %+v count %v", g.Res, g.Count)
	}
	v0, v1 := g.ViewFor(0).(view), g.ViewFor(1).(view)
	if v0.Result != "win" || v1.Result != "loss" || !v1.ICalled || v0.ICalled || v0.Phase != "round" ||
		!slices.Equal(v0.TheirDice, []int{2, 3, 3, 5, 5}) || !slices.Equal(v1.TheirDice, []int{1, 2, 2, 5, 6}) {
		t.Fatalf("round end %+v / %+v", v0, v1)
	}
	refused(t, g, 0, bidAct(4, 2), "round is over")
	act(t, g, 0, `{"next":true}`)
	if g.Round != 1 {
		t.Fatal("one seat alone started the next round")
	}
	act(t, g, 1, `{"next":true}`)
	// The loser starts; seat 1 rolls four dice.
	if g.Round != 2 || g.Turn != 1 || len(g.Dice[1]) != 4 || len(g.Dice[0]) != 5 || g.Res != nil || len(g.Bids) != 0 {
		t.Fatalf("next round %+v", g)
	}
	// A failed bid: the bidder loses.
	g.Dice = [2][]int{{1, 1, 1, 1, 1}, {6, 6, 6, 6}}
	act(t, g, 1, bidAct(5, 6))
	act(t, g, 0, `{"call":true}`)
	if g.Res.Loser != 1 || g.Res.Actual != 4 || g.Count != [2]int{5, 3} {
		t.Fatalf("result %+v count %v", g.Res, g.Count)
	}
	// The top bid leaves only the call.
	act(t, g, 0, `{"next":true}`)
	act(t, g, 1, `{"next":true}`)
	act(t, g, 1, bidAct(8, 6))
	if v := g.ViewFor(0).(view); !slices.Equal(v.MinQ, []int{0, 0, 0, 0, 0, 0}) || !v.CanCall {
		t.Fatalf("after the top bid: %+v", v)
	}
	refused(t, g, 0, bidAct(8, 6), "bid higher")
}

func TestMatchEnd(t *testing.T) {
	g := mk(t, `{"mode":"linked"}`, 2)
	g.Count = [2]int{1, 3}
	g.Dice = [2][]int{{4}, {1, 2, 3}}
	g.Turn = 0
	act(t, g, 0, bidAct(2, 4))
	act(t, g, 1, `{"call":true}`)
	if g.Count != [2]int{0, 3} || g.Wins != [2]int{0, 1} {
		t.Fatalf("count %v wins %v", g.Count, g.Wins)
	}
	v0, v1 := g.ViewFor(0).(view), g.ViewFor(1).(view)
	if v0.Phase != "over" || v0.Match != "loss" || v1.Match != "win" || !slices.Equal(v0.MyDice, []int{4}) {
		t.Fatalf("match end %+v / %+v", v0, v1)
	}
	act(t, g, 0, `{"next":true}`)
	act(t, g, 1, `{"next":true}`)
	if g.Count != [2]int{Dice, Dice} || g.Round != 1 || g.Res != nil || g.Wins != [2]int{0, 1} {
		t.Fatalf("new match %+v", g)
	}
}

// Against the tablet: the tablet bids or calls on its turns; seat 0 raises the count by one, then calls.
func TestAgainstTablet(t *testing.T) {
	stepPause = 0
	defer func() { stepPause = 1500 * 1e6 }()
	for lv := 1; lv <= 3; lv++ {
		g := mk(t, fmt.Sprintf(`{"level":%d}`, lv), uint64(lv))
		if g.Seats() != 1 {
			t.Fatal("a game against the tablet has one seat")
		}
		for steps := 0; ; steps++ {
			if steps > 2000 {
				t.Fatal("the match did not end")
			}
			if g.phase() == "over" {
				break
			}
			if g.Res != nil {
				if !g.Next[1] {
					t.Fatal("the tablet is not ready for the next round")
				}
				act(t, g, 0, `{"next":true}`)
				continue
			}
			if job := g.Think(); job != nil {
				job(context.Background())()
				continue
			}
			if g.Turn != 0 {
				t.Fatal("the tablet's turn, and no step")
			}
			l := g.last()
			if l.Q >= 3 || l.Q+1 > g.total() {
				act(t, g, 0, `{"call":true}`)
			} else {
				act(t, g, 0, bidAct(l.Q+1, 3))
			}
		}
	}
}

// TestSecrecy: a seat's view never holds the other seat's dice before the call. Two proofs, for both seats, at
// every step of whole matches played by the tablet's own choices:
//
//  1. The search: the other seat's dice, in the order rolled and sorted, written as the view writes dice, are
//     not in the encoded view; nor is any key that would carry them with a value.
//  2. Non-interference: the encoded view stays byte for byte the same when the other seat's dice are rolled
//     again, 30 times at each step. A view that held any trace of them would change.
//
// After the call the cups lift: both views then hold both rolls, as at the table.
func TestSecrecy(t *testing.T) {
	steps := 0
	for seed := uint64(1); seed <= 60; seed++ {
		g := mk(t, `{"mode":"linked"}`, seed)
		rnd := kit.Rand(seed, 9)
		for matches := 0; matches < 2 && steps < 1e6; {
			steps++
			for s := range 2 {
				checkSecret(t, g, s, rnd)
			}
			if g.Res != nil {
				if g.over() {
					matches++
				}
				act(t, g, 0, `{"next":true}`)
				act(t, g, 1, `{"next":true}`)
				continue
			}
			s := g.Turn
			if b, callIt := choose(g, s, 1+int(seed%3), rnd); callIt {
				act(t, g, s, `{"call":true}`)
			} else {
				act(t, g, s, bidAct(b.Q, b.F))
			}
		}
	}
	t.Logf("checked both seats' views at %d steps", steps)
}

func diceJSON(d []int) string { b, _ := json.Marshal(d); return string(b) }

func checkSecret(t *testing.T, g *state, s int, rnd *rand.Rand) {
	t.Helper()
	o := 1 - s
	b, _ := json.Marshal(g.ViewFor(s))
	if g.Res != nil {
		var v view
		json.Unmarshal(b, &v)
		sorted := slices.Sorted(slices.Values(g.Dice[o]))
		if !slices.Equal(v.TheirDice, sorted) {
			t.Fatalf("after the call seat %d sees %v, the other cup holds %v", s, v.TheirDice, sorted)
		}
		return
	}
	sorted := slices.Sorted(slices.Values(g.Dice[o]))
	for _, w := range []string{diceJSON(g.Dice[o]), diceJSON(sorted)} {
		// Equal rolls of both seats look alike: only a different roll can be searched for.
		if w != diceJSON(slices.Sorted(slices.Values(g.Dice[s]))) && strings.Contains(string(b), w) {
			t.Fatalf("seat %d's view holds the other dice %s: %s", s, w, b)
		}
	}
	if !strings.Contains(string(b), `"theirDice":[]`) {
		t.Fatalf("seat %d's view shows dice of the other cup before the call: %s", s, b)
	}
	keep := slices.Clone(g.Dice[o])
	for range 30 {
		for i := range g.Dice[o] {
			g.Dice[o][i] = 1 + rnd.IntN(6)
		}
		after, _ := json.Marshal(g.ViewFor(s))
		if string(after) != string(b) {
			g.Dice[o] = keep
			t.Fatalf("seat %d's view depends on the other dice:\n%s\n%s", s, b, after)
		}
	}
	g.Dice[o] = keep
}

// The tablet's choice uses only what its seat may know: other dice give the same choice.
func TestChoiceIgnoresOtherDice(t *testing.T) {
	for seed := uint64(1); seed <= 300; seed++ {
		g := mk(t, `{"mode":"linked"}`, seed)
		if seed%2 == 0 {
			act(t, g, g.Turn, bidAct(1+int(seed%4), 1+int(seed%6)))
		}
		s := g.Turn
		for lv := 1; lv <= levels; lv++ {
			b1, c1 := choose(g, s, lv, kit.Rand(seed, 3))
			keep := slices.Clone(g.Dice[1-s])
			for i := range g.Dice[1-s] {
				g.Dice[1-s][i] = 1 + (g.Dice[1-s][i]+int(seed))%6
			}
			b2, c2 := choose(g, s, lv, kit.Rand(seed, 3))
			g.Dice[1-s] = keep
			if b1 != b2 || c1 != c2 {
				t.Fatalf("seed %d level %d: the choice changed with the other dice", seed, lv)
			}
		}
	}
}

// Level order: over many matches, level 3 and level 2 beat level 1, and against a plain honest player
// level 3 wins more often than level 2, and level 2 more than level 1.
// Each level also bluffs: some of its bids name a face it holds none of.
func TestLevels(t *testing.T) {
	bluffs := [levels + 1]int{} // index 0: the honest player
	duel := func(a, b int, matches int) (wa, wb int) {
		for k := range matches {
			g := mk(t, `{"mode":"linked"}`, uint64(5000+k))
			lv := [2]int{a, b}
			if k%2 == 1 {
				lv = [2]int{b, a}
			}
			rnd := kit.Rand(uint64(k), 77)
			for !g.over() {
				if g.Res != nil {
					g.Next = [2]bool{true, true}
					g.roll(g.Res.Loser)
					continue
				}
				s := g.Turn
				x, callIt := choose(g, s, lv[s], rnd)
				if lv[s] == 0 {
					x, callIt = honest(g, s)
				}
				if callIt {
					g.call(s)
					continue
				}
				if !slices.Contains(g.Dice[s], x.F) && x.Q > 1 {
					bluffs[lv[s]]++
				}
				if err := g.doBid(s, x); err != nil {
					t.Fatalf("level %d made a bad bid %+v: %v", lv[s], x, err)
				}
			}
			if g.Count[0] > 0 && lv[0] == a || g.Count[1] > 0 && lv[1] == a {
				wa++
			} else {
				wb++
			}
		}
		return
	}
	// Level 0 here is a plain honest player: one more die on the face it holds most; a call at 3 dice or more.
	w3, w1 := duel(3, 1, 1000)
	w2, w1b := duel(2, 1, 1000)
	w3b, w2b := duel(3, 2, 1000)
	h1, o1 := duel(1, 0, 1000)
	h2, o2 := duel(2, 0, 1000)
	h3, o3 := duel(3, 0, 1000)
	t.Logf("matches won: 3 vs 1: %d-%d; 2 vs 1: %d-%d; 3 vs 2: %d-%d; bluffs by level: %v", w3, w1, w2, w1b, w3b, w2b, bluffs[1:])
	t.Logf("against an honest player: level 1 %d-%d, level 2 %d-%d, level 3 %d-%d", h1, o1, h2, o2, h3, o3)
	// Level 3 and level 2 play about even against each other (a known item); against a plain honest player,
	// as most people play at first, the order is clear.
	if w3 <= w1 || w2 <= w1b || w3b < 400 || h1 >= h2 || h2 >= h3 || h2 <= o2 {
		t.Fatal("the levels are not in order")
	}
	for lv := 1; lv <= levels; lv++ {
		if bluffs[lv] == 0 {
			t.Fatalf("level %d never bluffs", lv)
		}
	}
}

// honest: one more die than the bid on the table, on the face it holds most; a call once a bid holds 3 dice.
func honest(g *state, s int) (bid, bool) {
	l := g.last()
	if l.Q >= 3 || l.Q+1 > g.total() {
		return bid{}, true
	}
	held := [7]int{}
	f := 1
	for _, d := range g.Dice[s] {
		held[d]++
	}
	for x := 2; x <= 6; x++ {
		if held[x] >= held[f] {
			f = x
		}
	}
	return bid{Q: l.Q + 1, F: f}, false
}

func TestHostileSave(t *testing.T) {
	g := mk(t, `{"level":3}`, 7)
	g.Turn = 0
	act(t, g, 0, bidAct(2, 3))
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatalf("own save: %v", err)
	}
	mut := func(f func(m map[string]any)) string {
		var m map[string]any
		json.Unmarshal(good, &m)
		f(m)
		b, _ := json.Marshal(m)
		return string(b)
	}
	bads := []string{
		`{}`, `[]`, `{"mode":"tablet","level":9}`, string(good) + `{}`,
		strings.Replace(string(good), `"turn":`, `"turn":5,"x":`, 1),
		mut(func(m map[string]any) { m["dice"] = []any{[]any{1.0, 2.0, 3.0, 4.0, 7.0}, m["dice"].([]any)[1]} }),
		mut(func(m map[string]any) { m["dice"] = []any{[]any{1.0, 2.0}, m["dice"].([]any)[1]} }),
		mut(func(m map[string]any) { m["count"] = []any{6.0, 5.0} }),
		mut(func(m map[string]any) { m["count"] = []any{0.0, 5.0} }),
		mut(func(m map[string]any) {
			b := make([]any, 0, 1000)
			for range 1000 {
				b = append(b, map[string]any{"q": 1.0, "f": 1.0, "by": 0.0})
			}
			m["bids"] = b
		}),
		mut(func(m map[string]any) {
			m["bids"] = []any{map[string]any{"q": 2.0, "f": 3.0, "by": 0.0}, map[string]any{"q": 2.0, "f": 2.0, "by": 1.0}}
		}),
		mut(func(m map[string]any) { m["bids"] = []any{map[string]any{"q": 11.0, "f": 3.0, "by": 0.0}} }),
		mut(func(m map[string]any) { m["turn"] = 0.0 }), // the bidder again
		mut(func(m map[string]any) { m["next"] = []any{true, false} }),
		mut(func(m map[string]any) { m["res"] = map[string]any{"caller": 1.0, "actual": 0.0, "loser": 0.0} }),
		mut(func(m map[string]any) { m["round"] = 0.0 }),
		mut(func(m map[string]any) { m["bids"] = nil }),
	}
	for _, b := range bads {
		if _, err := load([]byte(b)); err == nil {
			t.Fatalf("a hostile save loaded: %.200s", b)
		}
	}
	// A save at the end of a round loads: the loser's roll still holds the lost die.
	if err := g.call(1); err != nil {
		t.Fatal(err)
	}
	end, _ := g.Save()
	if _, err := load(end); err != nil {
		t.Fatalf("own save after a call: %v", err)
	}
}

func TestCheckView(t *testing.T) {
	g := mk(t, `{"mode":"linked"}`, 8)
	act(t, g, g.Turn, bidAct(2, 4))
	for s := range 2 {
		b, _ := json.Marshal(g.ViewFor(s))
		if err := CheckView(b); err != nil {
			t.Fatalf("own view refused: %v", err)
		}
	}
	act(t, g, g.Turn, `{"call":true}`)
	for s := range 2 {
		b, _ := json.Marshal(g.ViewFor(s))
		if err := CheckView(b); err != nil {
			t.Fatalf("own view after the call refused: %v", err)
		}
	}
	b, _ := json.Marshal(g.ViewFor(0))
	good := string(b)
	many := strings.Repeat(`{"q":1,"f":1,"mine":true},`, 100)
	bads := []string{
		`{}`, `[]`, `{"phase":"play"}`, good + `{}`,
		strings.Replace(good, `"status"`, `"extra":1,"status"`, 1),
		strings.Replace(good, `"theirCount":`, `"theirCount":1000000,"x":`, 1),
		strings.Replace(good, `"myDice":[`, `"myDice":[7,`, 1),
		strings.Replace(good, `"myDice":[`, `"myDice":[1,1,1,1,1,1,`, 1),
		strings.Replace(good, `"theirDice":[`, `"theirDice":[0,`, 1),
		strings.Replace(good, `"bids":[`, `"bids":[`+many, 1),
		strings.Replace(good, `"bids":[`, `"bids":[{"q":99,"f":1,"mine":true},`, 1),
		strings.Replace(good, `"minQ":[`, `"minQ":[1,`, 1),
		strings.Replace(good, `"phase":"round"`, `"phase":"lost"`, 1),
		strings.Replace(good, `"status":"`, `"status":"`+strings.Repeat("x", 400), 1),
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

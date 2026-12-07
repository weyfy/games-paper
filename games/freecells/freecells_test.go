package freecells

import (
	"encoding/json"
	"fmt"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/solo"
	"gamespaper/kit/solo/solotest"
)

// Cards: spades 0-12, hearts 13-25, diamonds 26-38, clubs 39-51 (ace first).
const (
	S = 0
	H = 13
	D = 26
	C = 39
)

// table builds a position with 4 cells: the given cells, columns and foundations; the rest of the cards go to
// column 7, the highest card on top.
func table(t *testing.T, cells []int, cols map[int][]int, home [4]int) solo.Table {
	t.Helper()
	k, _ := make_(4)
	kk := k.(kind)
	tb := solo.NewTable(len(kk.defs))
	used := map[int]bool{}
	for s := 0; s < 4; s++ {
		for r := 0; r < home[s]; r++ {
			tb.P[kk.f0+s].C = append(tb.P[kk.f0+s].C, s*13+r)
			used[s*13+r] = true
		}
	}
	for i, c := range cells {
		tb.P[i].C = append(tb.P[i].C, c)
		used[c] = true
	}
	for i, cs := range cols {
		tb.P[kk.t0+i].C = append(tb.P[kk.t0+i].C, cs...)
		for _, c := range cs {
			if used[c] {
				t.Fatalf("card %d twice", c)
			}
			used[c] = true
		}
	}
	for c := 0; c < 52; c++ {
		if !used[c] {
			tb.P[kk.t0+7].C = append(tb.P[kk.t0+7].C, c)
		}
	}
	return tb
}

func TestDeal(t *testing.T) {
	for _, lv := range []int{4, 3, 2} {
		k, _ := make_(lv)
		tb := Spec.DealOf(k, 11982)
		if err := solo.CheckTable(k, &tb); err != nil {
			t.Fatal(err)
		}
		if len(k.Piles()) != lv+12 {
			t.Fatalf("level %d: %d piles", lv, len(k.Piles()))
		}
	}
	// A numbered deal is the same deal again.
	g1, _ := Spec.Def().New(json.RawMessage(`{"deal":4711}`), kit.Rand(1, 1))
	g2, _ := Spec.Def().New(json.RawMessage(`{"deal":4711}`), kit.Rand(2, 2))
	b1, _ := g1.Save()
	b2, _ := g2.Save()
	if string(b1) != string(b2) {
		t.Fatal("deal 4711 twice gave two games")
	}
	if _, err := Spec.Def().New(json.RawMessage(`{"deal":1000000}`), kit.Rand(1, 1)); err == nil {
		t.Fatal("deal 1000000 started")
	}
	// A random deal is one the search can win (most often at once).
	proven := 0
	for i := uint64(0); i < 10; i++ {
		g, _ := Spec.Def().New(json.RawMessage(`{}`), kit.Rand(i, 9))
		if solotest.View(t, g).Proven {
			proven++
		}
	}
	if proven < 9 {
		t.Fatalf("only %d of 10 random deals proven", proven)
	}
}

func TestRules(t *testing.T) {
	tb := table(t, nil, map[int][]int{
		0: {C + 9, H + 8, S + 7}, // 10 of clubs, 9 of hearts, 8 of spades: a run of three
		1: {D + 9},               // 10 of diamonds
		2: {H + 10},              // jack of hearts
		3: {S + 6},               // 7 of spades
		4: {H + 6},               // 7 of hearts
		5: {S + 2},               // 3 of spades (spades home up to the two)
		6: {D + 3, D + 0},        // 4 of diamonds, ace of diamonds
	}, [4]int{2, 0, 0, 0})
	g, err := Spec.FromTable(4, tb)
	if err != nil {
		t.Fatal(err)
	}
	// The other colour, one rank lower.
	solotest.Refused(t, g, `{"from":"t3","to":"t0"}`) // 7 of spades on 8 of spades
	solotest.Must(t, g, `{"from":"t4","to":"t0"}`)    // 7 of hearts on 8 of spades
	// After a move, an ace goes home by itself.
	if v := solotest.View(t, g); v.Piles[4+2].N != 1 || v.Piles[8+6].N != 1 {
		t.Fatalf("the ace of diamonds did not go home: %+v", v.Piles)
	}
	// Home by suit: the 3 of spades. The 4 of diamonds needs the 2 first.
	solotest.Must(t, g, `{"from":"t5","to":"f0"}`)
	solotest.Refused(t, g, `{"from":"t6","to":"f2"}`)
	solotest.Refused(t, g, `{"from":"t6","to":"f0"}`)
	// Nothing comes back from home.
	solotest.Refused(t, g, `{"from":"f0","to":"t4"}`)
	// A run of four onto the jack of hearts: four free cells and two empty columns allow (4+1)*2*2 = 20.
	solotest.Must(t, g, `{"from":"t0","n":4,"to":"t2"}`)
	// Into a cell, and from a cell onto a column; a cell holds one card.
	solotest.Must(t, g, `{"from":"t3","to":"c0"}`)
	solotest.Refused(t, g, `{"from":"t1","to":"c0"}`)
	solotest.Must(t, g, `{"from":"c0","to":"t4"}`) // an empty column takes any card

	// Full cells, no empty column: only one card moves at a time.
	tb = table(t, []int{D + 11, H + 12, C + 10, S + 10}, map[int][]int{
		0: {H + 8, S + 7}, // 9 of hearts, 8 of spades
		1: {S + 9},        // 10 of spades
		2: {H + 11},       // queen of hearts
		3: {C + 4}, 4: {D + 5}, 5: {H + 3}, 6: {S + 4},
	}, [4]int{})
	g, err = Spec.FromTable(4, tb)
	if err != nil {
		t.Fatal(err)
	}
	solotest.Refused(t, g, `{"from":"t0","n":2,"to":"t1"}`)
	solotest.Must(t, g, `{"from":"c3","to":"t2"}`) // jack of spades on the queen of hearts frees a cell
	solotest.Must(t, g, `{"from":"t0","n":2,"to":"t1"}`)
	// Fewer cells, fewer pile names: level 2 has c0 and c1 only.
	g2, _ := Spec.Def().New(json.RawMessage(`{"level":2,"deal":5}`), kit.Rand(1, 1))
	solotest.Refused(t, g2, `{"from":"t0","to":"c2"}`)
}

// The search key ignores the order of cells and columns.
func TestKey(t *testing.T) {
	k, _ := make_(4)
	a := Spec.DealOf(k, 77)
	b := a.Clone()
	kk := k.(kind)
	b.P[kk.t0], b.P[kk.t0+5] = b.P[kk.t0+5], b.P[kk.t0]
	if kk.Key(&a) != kk.Key(&b) || solo.Key(&a) == solo.Key(&b) {
		t.Fatal("key")
	}
}

func TestPlay(t *testing.T) {
	for _, o := range []string{`{"level":4}`, `{"level":3}`, `{"level":2}`} {
		won, moves := solotest.Play(t, Spec, o, 2, 300)
		t.Logf("%s: %d won, %d moves", o, won, moves)
	}
}

// Following the hint wins a proven deal.
func TestHintWins(t *testing.T) {
	g, err := Spec.Def().New(json.RawMessage(`{"deal":1}`), kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	if !solotest.View(t, g).Proven {
		t.Skip("deal 1 is not proven")
	}
	for i := 0; i < 300 && !solotest.View(t, g).Won; i++ {
		solotest.Must(t, g, `{"hint":true}`)
		h := solotest.View(t, g).Hint
		solotest.Must(t, g, fmt.Sprintf(`{"from":%q,"n":%d,"to":%q}`, h.From, h.N, h.To))
	}
	if !solotest.View(t, g).Won {
		t.Fatal("the hints did not win")
	}
}

func TestSave(t *testing.T) {
	g, err := Spec.Def().New(json.RawMessage(`{"level":3,"deal":321}`), kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	v := solotest.View(t, g)
	for k, tos := range v.Targets {
		solotest.Must(t, g, `{"from":"`+k[:2]+`","to":"`+tos[0]+`"}`)
		break
	}
	b, _ := g.Save()
	solotest.Hostile(t, Spec, string(b))
	g2, err := Spec.Def().Load(b)
	if err != nil {
		t.Fatal(err)
	}
	if v := solotest.View(t, g2); v.Deal != 321 || v.Level != 3 || v.Moves != 1 {
		t.Fatalf("loaded %+v", v)
	}
}

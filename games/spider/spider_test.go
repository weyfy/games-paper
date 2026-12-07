package spider

import (
	"encoding/json"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/solo"
	"gamespaper/kit/solo/solotest"
)

func TestDeal(t *testing.T) {
	for _, lv := range []int{1, 2, 4} {
		k, _ := make_(lv)
		tb := Spec.DealOf(k, 7)
		if err := solo.CheckTable(k, &tb); err != nil {
			t.Fatal(err)
		}
		if len(tb.P[stock].C) != 50 || len(tb.P[t0].C) != 6 || len(tb.P[t0+3].C) != 6 || len(tb.P[t0+4].C) != 5 ||
			tb.P[t0].D != 5 || tb.P[t0+9].D != 4 {
			t.Fatalf("bad deal %v", tb)
		}
		// The level's suits only, each face eight times in all.
		count := map[int]int{}
		for c := 0; c < 104; c++ {
			count[k.Face(c)]++
		}
		if len(count) != 13*lv {
			t.Fatalf("level %d: %d faces", lv, len(count))
		}
	}
	if _, err := make_(3); err == nil {
		t.Fatal("three suits made")
	}
	a, b := Spec.DealOf(kind{4}, 5), Spec.DealOf(kind{4}, 5)
	if solo.Key(&a) != solo.Key(&b) {
		t.Fatal("one number, two deals")
	}
}

// table builds a position of level 4 (card c and c+52 have the same face): the given columns face up on top of
// face-down cards; the stock takes the rest in tens, the leftover goes face down under column 9.
func table(t *testing.T, cols map[int][]int, stockN int) solo.Table {
	t.Helper()
	tb := solo.NewTable(piles)
	used := map[int]bool{}
	for i, cs := range cols {
		tb.P[t0+i].C = append(tb.P[t0+i].C, cs...)
		for _, c := range cs {
			if used[c] {
				t.Fatalf("card %d twice", c)
			}
			used[c] = true
		}
	}
	var rest []int
	for c := 0; c < 104; c++ {
		if !used[c] {
			rest = append(rest, c)
		}
	}
	tb.P[stock].C = append(tb.P[stock].C, rest[:stockN]...)
	tb.P[stock].D = stockN
	rest = rest[stockN:]
	p := &tb.P[t0+9]
	p.C = append(append([]int{}, rest...), p.C...)
	p.D = len(rest)
	return tb
}

func start(t *testing.T, tb solo.Table) *solo.Game {
	t.Helper()
	g, err := Spec.FromTable(4, tb)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// Cards of level 4: spades 0-12, hearts 13-25, diamonds 26-38, clubs 39-51 (ace first); 52 more for the second pack.
func TestRules(t *testing.T) {
	tb := table(t, map[int][]int{
		0: {13 + 4},                                          // 5 of hearts
		1: {5},                                               // 6 of spades
		2: {16, 2},                                           // 4 of hearts, 3 of spades
		3: {12, 11, 10, 9, 8, 7, 6, 52 + 5, 4, 3, 52 + 2, 1}, // king to two of spades
		4: {0},                                               // ace of spades
		5: {39 + 12},                                         // king of clubs
		6: {39 + 11, 39 + 10},                                // queen, jack of clubs
		7: {26 + 7},                                          // 8 of diamonds
		8: {26 + 9},                                          // 10 of diamonds
		9: {26 + 8},                                          // 9 of diamonds
	}, 40)
	g := start(t, tb)
	// Any suit builds down.
	solotest.Must(t, g, `{"from":"t0","to":"t1"}`)
	// Not one rank lower: refused.
	solotest.Refused(t, g, `{"from":"t7","to":"t1"}`)
	// Two cards of different suits do not move together.
	solotest.Refused(t, g, `{"from":"t2","n":2,"to":"t9"}`)
	// A run of one suit moves together: queen and jack of clubs onto the king of clubs.
	solotest.Must(t, g, `{"from":"t6","n":2,"to":"t5"}`)
	// Column 6 is empty now: no deal.
	solotest.Refused(t, g, `{"deal":true}`)
	// An empty column takes any card.
	solotest.Must(t, g, `{"from":"t7","to":"t6"}`)
	// Ace of spades on the two: the full run goes home by itself, and the card under it turns up.
	solotest.Must(t, g, `{"from":"t4","to":"t3"}`)
	v := solotest.View(t, g)
	if v.Home != 13 || v.Piles[t0+3].N != 0 || v.Piles[f0].N != 13 {
		t.Fatalf("the run did not go home: %+v", v.Piles)
	}
	// Nothing comes back from a foundation.
	solotest.Refused(t, g, `{"from":"f0","to":"t3"}`)
	// With no column empty, a deal puts one card on each column; undo takes it back.
	g = start(t, table(t, map[int][]int{0: {1}, 1: {2}, 2: {3}, 3: {4}, 4: {5}, 5: {6}, 6: {7}, 7: {8}, 8: {9}, 9: {10}}, 50))
	solotest.Must(t, g, `{"deal":true}`)
	if v := solotest.View(t, g); v.Piles[stock].N != 40 || v.Piles[t0].N != 2 || v.Piles[t0].Cards[1] < 0 {
		t.Fatalf("the deal did not put a card face up on each column: %+v", v.Piles)
	}
	solotest.Must(t, g, `{"undo":true}`)
	if v := solotest.View(t, g); v.Piles[stock].N != 50 {
		t.Fatal("undo did not take the deal back")
	}
}

func TestPlay(t *testing.T) {
	for _, o := range []string{`{"level":1}`, `{"level":2}`, `{"level":4}`} {
		won, moves := solotest.Play(t, Spec, o, 2, 300)
		t.Logf("%s: %d won, %d moves", o, won, moves)
	}
}

func TestSave(t *testing.T) {
	g, err := Spec.Def().New(json.RawMessage(`{"level":2,"deal":123}`), kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	solotest.Must(t, g, `{"deal":true}`)
	b, _ := g.Save()
	solotest.Hostile(t, Spec, string(b))
	g2, err := Spec.Def().Load(b)
	if err != nil {
		t.Fatal(err)
	}
	if v := solotest.View(t, g2); v.Deal != 123 || v.Level != 2 || v.Piles[stock].N != 40 {
		t.Fatalf("loaded %+v", v)
	}
	solotest.Refused(t, g, `{"level":3}`)
	if _, err := Spec.Def().New(json.RawMessage(`{"level":3}`), kit.Rand(1, 1)); err == nil {
		t.Fatal("level 3 started")
	}
}

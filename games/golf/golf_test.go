package golf

import (
	"encoding/json"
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

// table: the given columns (one card each unless given more), the waste's top card; the rest in the stock.
func table(t *testing.T, cols map[int][]int, waste_ int, stockN int) solo.Table {
	t.Helper()
	tb := solo.NewTable(piles)
	used := map[int]bool{waste_: true}
	for i, cs := range cols {
		tb.P[t0+i].C = append(tb.P[t0+i].C, cs...)
		for _, c := range cs {
			used[c] = true
		}
	}
	var rest []int
	for c := 0; c < 52; c++ {
		if !used[c] {
			rest = append(rest, c)
		}
	}
	tb.P[stock].C = append(tb.P[stock].C, rest[:stockN]...)
	tb.P[stock].D = stockN
	tb.P[waste].C = append(append(tb.P[waste].C, rest[stockN:]...), waste_)
	return tb
}

func TestDeal(t *testing.T) {
	k, _ := make_(1)
	tb := Spec.DealOf(k, 3)
	if err := solo.CheckTable(k, &tb); err != nil {
		t.Fatal(err)
	}
	if len(tb.P[stock].C) != 16 || len(tb.P[waste].C) != 1 || len(tb.P[t0+6].C) != 5 || tb.P[t0].D != 0 {
		t.Fatalf("bad deal %v", tb)
	}
}

func TestRules(t *testing.T) {
	cols := map[int][]int{0: {S + 4}, 1: {H + 6}, 2: {D + 11}, 3: {C + 0}, 4: {S + 1}, 5: {H + 12}, 6: {D + 12}}
	g, err := Spec.FromTable(1, table(t, cols, C+5, 5)) // waste: 6 of clubs
	if err != nil {
		t.Fatal(err)
	}
	solotest.Refused(t, g, `{"from":"t2","to":"w"}`) // a queen on a 6
	solotest.Must(t, g, `{"from":"t0","to":"w"}`)    // 5 of spades: one lower, any suit
	solotest.Refused(t, g, `{"from":"t0","to":"w"}`) // column 0 is empty now
	solotest.Must(t, g, `{"deal":true}`)             // a stock card onto the waste
	if v := solotest.View(t, g); v.Piles[stock].N != 4 {
		t.Fatal("the stock did not turn one card")
	}
	// Level 1: nothing on a king, and an ace does not follow a king. Level 2: the ranks go round.
	g1, _ := Spec.FromTable(1, table(t, cols, C+12, 5)) // waste: king of clubs
	solotest.Refused(t, g1, `{"from":"t2","to":"w"}`)   // queen on a king
	solotest.Refused(t, g1, `{"from":"t3","to":"w"}`)   // ace on a king
	g2, _ := Spec.FromTable(2, table(t, cols, C+12, 5))
	solotest.Must(t, g2, `{"from":"t3","to":"w"}`) // ace on a king
	solotest.Must(t, g2, `{"from":"t4","to":"w"}`) // 2 on the ace
	// No moves and an empty stock: the game is over and not won.
	g3, _ := Spec.FromTable(1, table(t, cols, C+9, 0)) // waste: 10 of clubs; nothing fits
	if v := solotest.View(t, g3); !v.Over || v.Won || v.CanDeal {
		t.Fatalf("not over: %+v", v)
	}
}

func TestSure(t *testing.T) {
	// Level 2 searches for a deal it can win; level 1 does not offer it.
	g, _ := Spec.Def().New(json.RawMessage(`{"level":2}`), kit.Rand(4, 4))
	if v := solotest.View(t, g); !v.Sure || !v.Proven {
		t.Fatalf("level 2 deal not proven: %+v", v)
	}
	g, _ = Spec.Def().New(json.RawMessage(`{"level":1}`), kit.Rand(4, 4))
	if v := solotest.View(t, g); v.Sure {
		t.Fatal("level 1 offers sure deals")
	}
	g, _ = Spec.Def().New(json.RawMessage(`{"level":2,"sure":false}`), kit.Rand(4, 4))
	if v := solotest.View(t, g); v.Sure || v.Proven {
		t.Fatal("sure off still searched")
	}
}

func TestPlay(t *testing.T) {
	for _, o := range []string{`{"level":1}`, `{"level":2}`, `{"level":2,"sure":false}`} {
		won, moves := solotest.Play(t, Spec, o, 3, 200)
		t.Logf("%s: %d won, %d moves", o, won, moves)
	}
}

func TestSave(t *testing.T) {
	g, _ := Spec.Def().New(json.RawMessage(`{"level":1,"deal":99}`), kit.Rand(1, 1))
	solotest.Must(t, g, `{"deal":true}`)
	b, _ := g.Save()
	solotest.Hostile(t, Spec, string(b))
	g2, err := Spec.Def().Load(b)
	if err != nil {
		t.Fatal(err)
	}
	if v := solotest.View(t, g2); v.Deal != 99 || v.Piles[stock].N != 15 {
		t.Fatalf("loaded %+v", v)
	}
}

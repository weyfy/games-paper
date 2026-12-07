package pyramid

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

// table: pyramid places 21..27 (the bottom row) get the given cards, the rows above the rest in order; the
// stock the given cards (the last on top); hand and waste as given.
func table(t *testing.T, bottom [7]int, stk, hnd, wst []int) solo.Table {
	t.Helper()
	tb := solo.NewTable(piles)
	used := map[int]bool{}
	use := func(cs ...int) {
		for _, c := range cs {
			if used[c] {
				t.Fatalf("card %d twice", c)
			}
			used[c] = true
		}
	}
	use(bottom[:]...)
	use(stk...)
	use(hnd...)
	use(wst...)
	for i, c := range bottom {
		tb.P[p0+21+i].C = append(tb.P[p0+21+i].C, c)
	}
	tb.P[stock].C = append(tb.P[stock].C, stk...)
	tb.P[stock].D = len(stk)
	tb.P[hand].C = append(tb.P[hand].C, hnd...)
	tb.P[waste].C = append(tb.P[waste].C, wst...)
	next := 0
	for i := 0; i < 21; i++ {
		for used[next] {
			next++
		}
		tb.P[p0+i].C = append(tb.P[p0+i].C, next)
		used[next] = true
	}
	for c := 0; c < 52; c++ {
		if !used[c] {
			tb.P[out].C = append(tb.P[out].C, c)
		}
	}
	return tb
}

func TestDeal(t *testing.T) {
	k, _ := make_(1)
	tb := Spec.DealOf(k, 8)
	if err := solo.CheckTable(k, &tb); err != nil {
		t.Fatal(err)
	}
	if len(tb.P[stock].C) != 24 || solo.Count(&tb, p0, piles) != 28 {
		t.Fatalf("bad deal %v", tb)
	}
	for i := 0; i < 28; i++ {
		if free(&tb, i) != (i >= 21) {
			t.Fatalf("place %d free %v", i, free(&tb, i))
		}
	}
}

func TestRules(t *testing.T) {
	// Bottom row: 5 of spades, 8 of hearts, king of clubs, 6 of diamonds, 7 of clubs, 3 of hearts, queen of spades.
	bottom := [7]int{S + 4, H + 7, C + 12, D + 5, C + 6, H + 2, S + 11}
	g, err := Spec.FromTable(1, table(t, bottom, []int{D + 0, H + 9}, []int{D + 9}, []int{C + 3}))
	if err != nil {
		t.Fatal(err)
	}
	solotest.Refused(t, g, `{"from":"p21","to":"p23"}`) // 5 + 6 = 11
	solotest.Must(t, g, `{"from":"p21","to":"p22"}`)    // 5 + 8 = 13: both go out
	// A king goes out alone.
	solotest.Must(t, g, `{"from":"p23","to":"o"}`)
	// Places 15 and 16 (row 5) are free now; place 17 is still covered by place 24.
	v := solotest.View(t, g)
	if _, ok := v.Targets["p17:1"]; ok {
		t.Fatal("a covered card has a move")
	}
	// A pyramid card pairs with the drawn card and with the waste's top card: 6 of diamonds + 7 of clubs is a
	// pair on the table; queen of spades + the ace (drawn next) is a pair across.
	solotest.Must(t, g, `{"from":"p24","to":"p25"}`)
	solotest.Must(t, g, `{"deal":true}`) // 10 of hearts drawn; the 10 of diamonds goes to the waste
	if v := solotest.View(t, g); v.Piles[hand].Cards[0] != H+9 || v.Piles[waste].N != 2 {
		t.Fatalf("draw: %+v", v.Piles[:4])
	}
	solotest.Must(t, g, `{"from":"w","to":"p26"}`) // 10 of diamonds and 3 of hearts
	solotest.Must(t, g, `{"deal":true}`)           // the ace of diamonds
	solotest.Must(t, g, `{"from":"h","to":"p27"}`) // ace and queen
	// Level 1 has one pass: the stock is empty, and no new pass.
	solotest.Refused(t, g, `{"deal":true}`)
	// Level 2 turns the waste over into the stock, twice.
	g2, _ := Spec.FromTable(2, table(t, bottom, nil, []int{D + 9}, []int{C + 3}))
	solotest.Must(t, g2, `{"deal":true}`)
	if v := solotest.View(t, g2); v.Piles[stock].N != 2 || v.Piles[hand].N != 0 {
		t.Fatalf("new pass: %+v", v.Piles[:4])
	}
}

func TestWin(t *testing.T) {
	// Level 2 wins when the pyramid is clear, level 1 only when all cards are out.
	tb := solo.NewTable(piles)
	for c := 0; c < 52; c++ {
		tb.P[out].C = append(tb.P[out].C, c)
	}
	tb.P[out].C = tb.P[out].C[:50]
	tb.P[stock].C = []int{50, 51}
	tb.P[stock].D = 2
	k1, _ := make_(1)
	k2, _ := make_(2)
	if k1.Won(&tb) || !k2.Won(&tb) {
		t.Fatal("win rule")
	}
}

func TestSure(t *testing.T) {
	g, _ := Spec.Def().New(json.RawMessage(`{"level":2}`), kit.Rand(6, 6))
	if v := solotest.View(t, g); !v.Sure || !v.Proven {
		t.Fatalf("level 2 deal not proven: %+v", v)
	}
}

func TestPlay(t *testing.T) {
	for _, o := range []string{`{"level":1}`, `{"level":2}`} {
		won, moves := solotest.Play(t, Spec, o, 3, 200)
		t.Logf("%s: %d won, %d moves", o, won, moves)
	}
}

func TestSave(t *testing.T) {
	g, _ := Spec.Def().New(json.RawMessage(`{"level":2,"deal":5}`), kit.Rand(1, 1))
	solotest.Must(t, g, `{"deal":true}`)
	solotest.Must(t, g, `{"deal":true}`)
	b, _ := g.Save()
	solotest.Hostile(t, Spec, string(b))
	g2, err := Spec.Def().Load(b)
	if err != nil {
		t.Fatal(err)
	}
	if v := solotest.View(t, g2); v.Deal != 5 || v.Piles[stock].N != 22 || v.Piles[waste].N != 1 {
		t.Fatalf("loaded %+v", v)
	}
}

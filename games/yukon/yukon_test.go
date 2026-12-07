package yukon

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

// table: the given columns face up; the rest face down under column 6 (its top card face up when column 6 is
// not given).
func table(t *testing.T, cols map[int][]int, home [4]int) solo.Table {
	t.Helper()
	tb := solo.NewTable(piles)
	used := map[int]bool{}
	for s := 0; s < 4; s++ {
		for r := 0; r < home[s]; r++ {
			tb.P[f0+s].C = append(tb.P[f0+s].C, s*13+r)
			used[s*13+r] = true
		}
	}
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
	for c := 0; c < 52; c++ {
		if !used[c] {
			rest = append(rest, c)
		}
	}
	p := &tb.P[t0+6]
	if len(p.C) == 0 {
		p.D = len(rest) - 1
	} else {
		p.D = len(rest)
	}
	p.C = append(rest, p.C...)
	return tb
}

func TestDeal(t *testing.T) {
	k, _ := make_(1)
	tb := Spec.DealOf(k, 2)
	if err := solo.CheckTable(k, &tb); err != nil {
		t.Fatal(err)
	}
	for i, n := range []int{1, 6, 7, 8, 9, 10, 11} {
		if len(tb.P[t0+i].C) != n || tb.P[t0+i].D != i {
			t.Fatalf("column %d: %d cards, %d down", i, len(tb.P[t0+i].C), tb.P[t0+i].D)
		}
	}
}

func TestRules(t *testing.T) {
	tb := table(t, map[int][]int{
		0: {S + 8, H + 2, C + 10}, // 9 of spades, 3 of hearts, jack of clubs
		1: {H + 9},                // 10 of hearts
		2: {S + 12, D + 11},       // king of spades, queen of diamonds
		4: {H + 1},                // 2 of hearts
		5: {S + 0},                // ace of spades
	}, [4]int{0, 1, 0, 0}) // ace of hearts home
	g, err := Spec.FromTable(1, tb)
	if err != nil {
		t.Fatal(err)
	}
	// Any face-up card moves with the cards on it: the 9 of spades, carrying 3 of hearts and jack of clubs, onto
	// the 10 of hearts. The cards on it need not be in order.
	solotest.Must(t, g, `{"from":"t0","n":3,"to":"t1"}`)
	// Only a king (with its cards) goes into an empty column.
	solotest.Refused(t, g, `{"from":"t4","to":"t0"}`)
	solotest.Must(t, g, `{"from":"t2","n":2,"to":"t0"}`)
	// Home by suit, in order.
	solotest.Must(t, g, `{"from":"t4","to":"f1"}`)
	solotest.Refused(t, g, `{"from":"t5","to":"f1"}`)
	solotest.Must(t, g, `{"from":"t5","to":"f0"}`)
	// A card may come back from a foundation: the 2 of hearts? No: it needs a black 3. The ace of spades
	// has no place either. The jack of clubs takes the 10 of hearts? It is not on top.
	solotest.Refused(t, g, `{"from":"f1","to":"t1"}`)
	// Same colour refused at level 1; in suit at level 2.
	tb = table(t, map[int][]int{0: {S + 8}, 1: {C + 7}, 2: {S + 7}, 3: {H + 7}}, [4]int{})
	g1, err := Spec.FromTable(1, tb)
	if err != nil {
		t.Fatal(err)
	}
	solotest.Refused(t, g1, `{"from":"t1","to":"t0"}`) // 8 of clubs on 9 of spades
	solotest.Refused(t, g1, `{"from":"t2","to":"t0"}`) // 8 of spades on 9 of spades
	solotest.Must(t, g1, `{"from":"t3","to":"t0"}`)    // 8 of hearts on 9 of spades
	g2, _ := Spec.FromTable(2, tb)
	solotest.Refused(t, g2, `{"from":"t3","to":"t0"}`)
	solotest.Refused(t, g2, `{"from":"t1","to":"t0"}`)
	solotest.Must(t, g2, `{"from":"t2","to":"t0"}`)
	// The card under a moved card turns up.
	if v := solotest.View(t, g2); v.Piles[t0+2].N != 0 {
		t.Fatal("column 2 not empty")
	}
}

func TestFoundationBack(t *testing.T) {
	tb := table(t, map[int][]int{0: {C + 2}}, [4]int{0, 2, 0, 0}) // 3 of clubs; hearts home to the 2
	g, err := Spec.FromTable(1, tb)
	if err != nil {
		t.Fatal(err)
	}
	solotest.Must(t, g, `{"from":"f1","to":"t0"}`) // 2 of hearts back on the 3 of clubs
	if v := solotest.View(t, g); v.Piles[f0+1].N != 1 || v.Piles[t0].N != 2 {
		t.Fatal("the card did not come back")
	}
}

// Russian deal 2 is lost from the start: a full search says so after its few moves, and the game ends.
func TestDead(t *testing.T) {
	g0, _ := Spec.Def().New(json.RawMessage(`{"level":2,"deal":2}`), kit.Rand(1, 1))
	g := g0.(*solo.Game)
	for i := 0; i < 10 && !solotest.View(t, g).Over; i++ {
		solotest.Must(t, g, `{"hint":true}`)
		h := solotest.View(t, g).Hint
		solotest.Must(t, g, fmt.Sprintf(`{"from":%q,"n":%d,"to":%q}`, h.From, h.N, h.To))
	}
	v := solotest.View(t, g)
	if !v.Over || !v.Dead || len(v.Targets) == 0 {
		t.Fatalf("not dead with moves left: %+v", v)
	}
	solotest.Refused(t, g, `{"hint":true}`)
	// Undo still works: back to a table that is not proven dead.
	solotest.Must(t, g, `{"undo":true}`)
}

func TestPlay(t *testing.T) {
	for _, o := range []string{`{"level":1}`, `{"level":1,"sure":false}`, `{"level":2}`} {
		won, moves := solotest.Play(t, Spec, o, 2, 300)
		t.Logf("%s: %d won, %d moves", o, won, moves)
	}
}

func TestSave(t *testing.T) {
	g, _ := Spec.Def().New(json.RawMessage(`{"level":1,"deal":17}`), kit.Rand(1, 1))
	v := solotest.View(t, g)
	for k, tos := range v.Targets {
		solotest.Must(t, g, `{"from":"`+k[:2]+`","n":`+k[3:]+`,"to":"`+tos[0]+`"}`)
		break
	}
	b, _ := g.Save()
	solotest.Hostile(t, Spec, string(b))
	g2, err := Spec.Def().Load(b)
	if err != nil {
		t.Fatal(err)
	}
	if v := solotest.View(t, g2); v.Deal != 17 || v.Moves != 1 {
		t.Fatalf("loaded %+v", v)
	}
}

package delta

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"testing"

	"gamespaper/kit/cards"
)

// What a seat may not know: the faces of face-down tiles, the order of the stack, and on two tablets or against
// the tablet the other player's goods (only their count shows).

// swapHidden: a copy of g where what seat me may not know is changed: the faces of the face-down tiles change
// places, the stack is shuffled, and with goods the other's goods are dealt anew to the same count. The deal
// stays a mirror image: a face-down pair whose tiles are both face down swaps its face with another such pair,
// a face-down middle tile with another one; a face-down tile whose mirror is turned up is known and stays.
func (g *state) swapHidden(me int, r *rand.Rand, goods bool) *state {
	c := g.clone()
	var pairsDown, middleDown []int
	for _, t := range left {
		if !c.Tiles[t].Open && !c.Tiles[mirror(t)].Open {
			pairsDown = append(pairsDown, t)
		}
	}
	for _, t := range middle {
		if !c.Tiles[t].Open {
			middleDown = append(middleDown, t)
		}
	}
	for _, down := range [][]int{pairsDown, middleDown} {
		r.Shuffle(len(down), func(i, j int) {
			a, b := down[i], down[j]
			c.Tiles[a].land, c.Tiles[b].land = c.Tiles[b].land, c.Tiles[a].land
			c.Tiles[mirror(a)].land, c.Tiles[mirror(b)].land = c.Tiles[a].land, c.Tiles[b].land
		})
	}
	r.Shuffle(len(c.Stack), func(i, j int) { c.Stack[i], c.Stack[j] = c.Stack[j], c.Stack[i] })
	if goods {
		o := 1 - me
		n := 0
		for _, k := range c.Goods[o] {
			n += k
		}
		c.Goods[o] = [4]int{}
		for range n {
			c.Goods[o][r.IntN(4)]++
		}
	}
	return c
}

func viewJSON(t testing.TB, g *state, seat int) []byte {
	t.Helper()
	b, err := json.Marshal(g.ViewFor(seat))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// sameView: seat's view of g and of copies with the hidden things changed are the same bytes.
func sameView(t testing.TB, g *state, seat int, r *rand.Rand) {
	t.Helper()
	want := viewJSON(t, g, seat)
	for range 3 {
		if got := viewJSON(t, g.swapHidden(seat, r, true), seat); string(got) != string(want) {
			t.Fatalf("round %d: seat %d's view shows something hidden:\n%s\n%s", g.Round, seat, want, got)
		}
	}
}

// Two tablets and against the tablet, through whole games: no view shows a face-down face, the stack's order or
// the other's goods; every view of two tablets passes CheckView.
func TestSecrecy(t *testing.T) {
	r := rand.New(rand.NewPCG(21, 22))
	views := 0
	for seed := range uint64(12) {
		mode := cards.Linked
		if seed%3 == 2 {
			mode = cards.Tablet
		}
		g := mkMode(t, mode, 2, seed+40, seed%2 == 1)
		for !g.Over {
			for seat := range g.Seats() {
				sameView(t, g, seat, r)
				b := viewJSON(t, g, seat)
				if mode == cards.Linked {
					if err := CheckView(b); err != nil {
						t.Fatalf("CheckView: %v\n%s", err, b)
					}
				}
				var v view
				_ = json.Unmarshal(b, &v)
				for i, x := range v.Tiles {
					if !g.Tiles[i].Open && (x.Good != -1 || x.Seasons != 0) {
						t.Fatalf("tile %d face down shows its face", i)
					}
				}
				if v.Players[1-seat].Goods != nil || v.Players[seat].Goods == nil {
					t.Fatal("the goods show to the wrong seat")
				}
				views++
			}
			if seed%2 == 0 {
				tabletStep(t, g, [2]int{2, 3})
			} else {
				randomStep(t, g, r)
			}
		}
		for seat := range g.Seats() {
			sameView(t, g, seat, r)
		}
	}
	t.Logf("%d views checked", views)
}

// The tablet seat is blind: its step and its answer stay the same when what it may not know changes. Strong
// remembers the other's goods (all that changes them is open), so for Strong only faces and stack change.
func TestBlindness(t *testing.T) {
	r := rand.New(rand.NewPCG(23, 24))
	checked := 0
	for seed := range uint64(30) {
		g := mkMode(t, cards.Tablet, 1+int(seed%3), seed+60, true)
		for n := 0; !g.Over; n++ {
			s := g.actorNow()
			if n%3 == 0 {
				for lv := 1; lv <= levels; lv++ {
					p := levelPlayer(lv)
					c := g.swapHidden(s, r, !p.Memory)
					if g.Offer != nil {
						if g.answerOffer(s, p) != c.answerOffer(s, p) {
							t.Fatalf("seed %d level %d: the answer rests on something hidden", seed, lv)
						}
					} else if a, b := asJSON(g.choose(s, p)), asJSON(c.choose(s, p)); a != b {
						t.Fatalf("seed %d level %d: the step rests on something hidden: %s and %s", seed, lv, a, b)
					}
					checked++
				}
			}
			if n%2 == 0 {
				randomStep(t, g, r)
			} else {
				tabletStep(t, g, [2]int{2, 2})
			}
		}
	}
	t.Logf("%d choices checked", checked)
}

// The blind copy itself holds no hidden face and no hidden order.
func TestBlindCopy(t *testing.T) {
	g := mkMode(t, cards.Tablet, 3, 70, false)
	b := g.blind(1, false)
	for i, x := range b.Tiles {
		if !x.Open && x.Good != -1 {
			t.Fatalf("tile %d keeps its face", i)
		}
	}
	// Turned up, a tile tells its mirror tile, and only that one: a face-down tile whose mirror is face down too
	// stays unknown.
	for _, e := range edgeOf[at(2, 1)] {
		if a, c := edges[e][0], edges[e][1]; a == at(2, 1) || c == at(2, 1) {
			g.Tiles[a].Open, g.Tiles[c].Open = true, true
			break
		}
	}
	b = g.blind(1, false)
	known := 0
	for i, x := range b.Tiles {
		switch {
		case x.Open:
		case g.Tiles[mirror(i)].Open && mirror(i) != i:
			if x.land != g.Tiles[i].land {
				t.Fatalf("tile %d: its mirror is turned up, but the copy has %v, not %v", i, x.land, g.Tiles[i].land)
			}
			known++
		case x.Good != -1 || x.Seasons != 0:
			t.Fatalf("tile %d and its mirror are face down, but the copy knows %v", i, x.land)
		}
	}
	if known == 0 {
		t.Fatal("no face-down tile with its mirror turned up")
	}
	if !slices.IsSorted(b.Stack) {
		t.Fatal("the stack keeps its order")
	}
	n := 0
	for k := range 4 {
		n += g.Goods[0][k]
	}
	m := 0
	for k := range 4 {
		m += b.Goods[0][k]
	}
	if n != m {
		t.Fatal("the count of the other's goods changed")
	}
}

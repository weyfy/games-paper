package delta

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"strings"
	"testing"

	"gamespaper/kit/cards"
)

// A seat holds at most 99 of one good (maxGoods). A payout or a find stops there; an offer that would pass it is
// refused; a game at the cap saves, loads and, on two tablets, gives views that pass the room's check.

// setGoods gives seat s n of good k and keeps the counts of goods in and out true, as play would.
func setGoods(g *state, s, k, n int) {
	if d := n - g.Goods[s][k]; d > 0 {
		g.In[k] += d
	} else {
		g.Out[k] -= d
	}
	g.Goods[s][k] = n
}

// reloads: g saves, the save loads, and on two tablets both seats' views pass CheckView.
func reloads(t testing.TB, g *state, what string) {
	t.Helper()
	b, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := load(b); err != nil {
		t.Fatalf("%s: the save does not load: %v (goods %v)", what, err, g.Goods)
	}
	if g.Mode != cards.Linked {
		return
	}
	for seat := range 2 {
		raw, _ := json.Marshal(g.ViewFor(seat))
		if err := CheckView(raw); err != nil {
			t.Fatalf("%s: seat %d's view: %v (goods %v)", what, seat, err, g.Goods)
		}
	}
}

// A payout at 99: the hut of a start tile pays while its owner holds 99 of the good; through a whole year (each
// season comes once) the hand stays at 99, the payout event says what came, and every round saves and loads.
func TestCapPayout(t *testing.T) {
	g := mkMode(t, cards.Linked, 2, 0, false)
	k := g.Tiles[starts[0][0]].Good
	setGoods(g, 0, k, maxGoods)
	reloads(t, g, "the start")
	capped := false
	for g.Round < 1+4 {
		act(t, g, g.Turn, `{"end":true}`)
		for _, e := range g.Last {
			if e.Kind == evPay && e.Seat == 0 {
				got, _ := g.payout(0, season(g.Round))
				capped = capped || got[k] > 0 && e.Goods[k] == 0
			}
		}
		if g.Goods[0][k] != maxGoods {
			t.Fatalf("round %d: seat 0 holds %d %s", g.Round, g.Goods[0][k], goodNames[k])
		}
		reloads(t, g, "a payout at the cap")
	}
	if !capped {
		t.Fatal("no payout met the cap")
	}
}

// A find at 99: a boat turns up a face-down tile whose good the finder holds 99 of.
func TestCapFind(t *testing.T) {
	for seed := range uint64(40) {
		g := mkMode(t, cards.Linked, 2, seed, false)
		s := g.Turn
		setGoods(g, s, 0, R.BoatCost[0])
		for e := range edges {
			a, b := edges[e][0], edges[e][1]
			if g.whyBoat(s, e) != "" || g.Tiles[a].Open == g.Tiles[b].Open {
				continue
			}
			down := a
			if !g.Tiles[b].Open {
				down = b
			}
			k := g.Tiles[down].Good
			if R.BoatCost[k] > 0 {
				continue // the boat's cost would leave room
			}
			setGoods(g, s, k, maxGoods)
			act(t, g, s, `{"boat":`+itoa(e)+`}`)
			if g.Goods[s][k] != maxGoods {
				t.Fatalf("seed %d: the finder holds %d %s", seed, g.Goods[s][k], goodNames[k])
			}
			reloads(t, g, "a find at the cap")
			return
		}
	}
	t.Fatal("no boat beside a face-down tile in 40 deals")
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

// An offer of 4 to a seat that holds 98: on two tablets the maker does not see the other's goods, so the offer
// is made and the other can not take it (its sheet says why); on one tablet for two it can not be made; the
// tablet seat does not take it. A seat can not ask for a good it holds 99 of either.
func TestCapOffer(t *testing.T) {
	g := mkMode(t, cards.Linked, 2, 1, false)
	m, o := g.Turn, 1-g.Turn
	setGoods(g, m, 0, 4)
	setGoods(g, o, 0, 98)
	setGoods(g, o, 1, 1)
	reloads(t, g, "the start")
	act(t, g, m, `{"give":[4,0,0,0],"want":[0,1,0,0]}`)
	if why := g.ViewFor(o).(view).Offer.Why; !strings.Contains(why, "can not hold more than 99 reed") {
		t.Fatalf("the other's sheet says %q", why)
	}
	refused(t, g, o, `{"accept":true}`, "can not hold more than 99 reed")
	reloads(t, g, "an offer that would pass the cap")
	act(t, g, o, `{"refuse":true}`)
	reloads(t, g, "the offer refused")
	setGoods(g, m, 1, maxGoods)
	refused(t, g, m, `{"give":[1,0,0,0],"want":[0,1,0,0]}`, "You can not hold more than 99 clay")

	s := mkMode(t, cards.Same, 1, 1, false)
	m, o = s.Turn, 1-s.Turn
	setGoods(s, m, 0, 4)
	setGoods(s, o, 0, 98)
	refused(t, s, 0, `{"give":[4,0,0,0],"want":[0,1,0,0]}`, "The other player can not hold more than 99 reed")
	act(t, s, 0, `{"give":[1,0,0,0],"want":[0,1,0,0]}`) // 99: just room
	act(t, s, 0, `{"accept":true}`)
	if s.Goods[o][0] != maxGoods {
		t.Fatalf("the other holds %d reed", s.Goods[o][0])
	}
	reloads(t, s, "an offer up to the cap")

	// Against the tablet: the person offers 4 reed to the tablet that holds 98; every level says no.
	for lv := 1; lv <= levels; lv++ {
		g := mkMode(t, cards.Tablet, lv, 2, false)
		for g.Turn != 0 || g.Offer != nil { // the tablet's turn first
			if g.Offer != nil && g.Offer.From == 1 {
				act(t, g, 0, `{"refuse":true}`)
				continue
			}
			g.Think()(context.Background())()
		}
		setGoods(g, 0, 0, 4)
		setGoods(g, 1, 0, 98)
		setGoods(g, 1, 1, 3)
		act(t, g, 0, `{"give":[4,0,0,0],"want":[0,1,0,0]}`)
		if g.answerOffer(1, levelPlayer(lv)) {
			t.Fatalf("level %d takes reed past the cap", lv)
		}
	}
}

// 300 random games that start with 95 of each good on both seats, in every way to play: each step keeps every hand
// within 99, and after each step the game saves and loads (and on two tablets both views pass the room's check).
// The tablet seat never takes a refused step on the way (tabletStep).
func TestCapGames(t *testing.T) {
	r := rand.New(rand.NewPCG(95, 99))
	steps, full := 0, 0
	for i := range 300 {
		mode := []string{cards.Linked, cards.Tablet, cards.Same}[i%3]
		g := mkMode(t, mode, 1+i%3, uint64(5000+i), i%2 == 1)
		for s := range 2 {
			for k := range 4 {
				setGoods(g, s, k, 95)
			}
		}
		reloads(t, g, "the start")
		for !g.Over {
			if r.IntN(3) == 0 {
				tabletStep(t, g, [2]int{1 + r.IntN(2), 1 + r.IntN(2)})
			} else {
				randomStep(t, g, r)
			}
			steps++
			for s := range 2 {
				for k := range 4 {
					if g.Goods[s][k] > maxGoods {
						t.Fatalf("game %d: seat %d holds %d %s", i, s, g.Goods[s][k], goodNames[k])
					}
					if g.Goods[s][k] == maxGoods {
						full++
					}
				}
			}
			reloads(t, g, "game "+itoa(i))
		}
	}
	t.Logf("300 games, %d steps; a hand at 99 after %d of them", steps, full)
	if full == 0 {
		t.Fatal("no hand reached the cap")
	}
}

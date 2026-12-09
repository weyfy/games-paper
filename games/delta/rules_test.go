package delta

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"gamespaper/kit"
)

func init() { Pause = 0 }

// The rule table as built: each case starts from one known position (fixture), changes it, takes one step and
// checks the result against the numbers of R, so a change of R changes what the cases expect.

// fixture: one tablet for two, spring of the first year, seat 0 on turn and first. Tile t pays good t%4 in
// the seasons pairs[t%6]; the two rows at the sea are open, the rest face down. Seat 0 has huts on tiles 1 and
// 9, seat 1 on 6 and 13. Each seat holds 5 of each good and 10 shells; orders 0, 1 and 2 are open, 3 lies on
// top of the stack, then 4 and 5.
func fixture(t testing.TB) *state {
	g := newSame(t, 1, false)
	for i := range g.Tiles {
		g.Tiles[i] = tile{land: land{i % 4, pairs[i%6]}, Open: spots[i].Row < R.OpenRows, Owner: -1}
	}
	for s := range 2 {
		for _, x := range starts[s] {
			g.Tiles[x].Owner = s
		}
	}
	for e := range g.Boats {
		g.Boats[e] = -1
	}
	g.Goods = [2][4]int{{5, 5, 5, 5}, {5, 5, 5, 5}}
	g.Shells = [2]int{10, 10}
	g.Prices = [4]int{R.PriceStart, R.PriceStart, R.PriceStart, R.PriceStart}
	g.Moved = [4]int{}
	g.Round, g.First, g.Starter, g.Turn, g.Second = 1, 0, 0, 0, false
	g.Steps, g.Made, g.Feasts = 0, 0, 0
	g.Offer = nil
	g.Open, g.Stack = []int{0, 1, 2}, []int{5, 4, 3}
	g.Done, g.Feasted = [2][]int{{}, {}}, [2]int{}
	g.Events, g.Last = []event{}, []event{}
	g.Over, g.Winner = false, -1
	return g
}

// run: seat s takes step js, as ActFor would after the seat is known.
func run(g *state, s int, js string) error {
	var a action
	if err := kit.Decode(json.RawMessage(js), &a); err != nil {
		return errAction
	}
	if g.Over {
		return errOver
	}
	if err := g.step(s, a); err != nil {
		return err
	}
	g.Moves++
	return nil
}

func edge(a, b int) int {
	e := edgeIndex(a, b)
	if e < 0 {
		panic(fmt.Sprintf("no channel between %d and %d", a, b))
	}
	return e
}

func less(a, cost [4]int) [4]int {
	for k := range a {
		a[k] -= cost[k]
	}
	return a
}

func plus(a, b [4]int) [4]int {
	for k := range a {
		a[k] += b[k]
	}
	return a
}

func one(k, n int) [4]int {
	var a [4]int
	a[k] = n
	return a
}

type ruleCase struct {
	name  string
	set   func(g *state) // changes to the fixture
	seat  int
	act   string
	want  string                     // "": the step is taken; else a part of the refusal
	check func(g, was *state) string // after a taken step: "" when right
}

func ruleCases() []ruleCase {
	same := func(a, b [4]int, what string) string {
		if a != b {
			return fmt.Sprintf("%s %v, want %v", what, a, b)
		}
		return ""
	}
	endOfRound := func(g *state) { g.Second, g.Turn = true, 1 }
	return []ruleCase{
		// Huts.
		{name: "hut beside own hut", act: `{"hut":10}`, check: func(g, w *state) string {
			if g.Tiles[10].Owner != 0 {
				return "no hut"
			}
			return same(g.Goods[0], less(w.Goods[0], R.HutCost), "goods")
		}},
		{name: "hut beside the other start hut", act: `{"hut":0}`},
		{name: "hut on a face-down tile", act: `{"hut":16}`, want: "face down"},
		{name: "hut on covered land", set: func(g *state) { g.Tiles[10].Wet = true }, act: `{"hut":10}`, want: "water covers"},
		{name: "hut on a hut of the other", set: func(g *state) { g.Tiles[10].Owner = 1 }, act: `{"hut":10}`, want: "hut already"},
		{name: "hut on an own hut", act: `{"hut":9}`, want: "hut already"},
		{name: "hut out of reach", act: `{"hut":4}`, want: "next to your hut"},
		{name: "hut where an own boat touches", set: func(g *state) { g.Boats[edge(3, 4)] = 0 }, act: `{"hut":4}`},
		{name: "hut where the other's boat touches", set: func(g *state) { g.Boats[edge(3, 4)] = 1 }, act: `{"hut":4}`, want: "next to your hut"},
		{name: "hut without reed", set: func(g *state) { g.Goods[0][0] = R.HutCost[0] - 1 }, act: `{"hut":10}`, want: "You need 1 reed more"},
		{name: "hut with the goods just enough", set: func(g *state) { g.Goods[0] = R.HutCost }, act: `{"hut":10}`,
			check: func(g, w *state) string { return same(g.Goods[0], [4]int{}, "goods") }},
		{name: "hut beyond the last", set: func(g *state) {
			for _, t := range []int{0, 2, 3, 4, 5, 8, 10, 11, 12, 14} {
				if g.huts(0) < R.MaxHuts {
					g.Tiles[t].Owner = 0
				}
			}
		}, act: `{"hut":11}`, want: "all your huts"},
		{name: "hut on no tile", act: fmt.Sprintf(`{"hut":%d}`, N), want: "No such tile"},
		{name: "hut on a negative tile", act: `{"hut":-1}`, want: "No such tile"},
		{name: "hut out of turn", seat: 1, act: `{"hut":12}`, want: "Wait for your turn"},
		// Halls.
		{name: "hall on an own hut", act: `{"hall":9}`, check: func(g, w *state) string {
			if !g.Tiles[9].Hall || g.score(0).Halls != R.HallPoints || g.score(0).Huts != R.HutPoints {
				return "no hall"
			}
			return same(g.Goods[0], less(w.Goods[0], R.HallCost), "goods")
		}},
		{name: "hall on the other's hut", act: `{"hall":13}`, want: "your own hut"},
		{name: "hall on bare land", act: `{"hall":10}`, want: "your own hut"},
		{name: "hall twice", set: func(g *state) { g.Tiles[9].Hall = true }, act: `{"hall":9}`, want: "hall already"},
		{name: "hall without salt", set: func(g *state) { g.Goods[0][3] = R.HallCost[3] - 1 }, act: `{"hall":9}`, want: "You need 1 salt more"},
		// Boats.
		{name: "boat at an own hut", act: fmt.Sprintf(`{"boat":%d}`, edge(9, 10)), check: func(g, w *state) string {
			if g.Boats[edge(9, 10)] != 0 {
				return "no boat"
			}
			return same(g.Goods[0], less(w.Goods[0], R.BoatCost), "goods")
		}},
		{name: "boat opens a face-down tile and gives its good", act: fmt.Sprintf(`{"boat":%d}`, edge(9, 16)), check: func(g, w *state) string {
			if !g.Tiles[16].Open {
				return "tile 16 still face down"
			}
			return same(g.Goods[0], plus(less(w.Goods[0], R.BoatCost), one(16%4, R.FindPay)), "goods")
		}},
		{name: "boat between two face-down tiles is out of reach", act: fmt.Sprintf(`{"boat":%d}`, edge(15, 16)), want: "starts at your hut"},
		{name: "boat on open water", set: func(g *state) { g.Tiles[0].Wet, g.Tiles[8].Wet = true, true }, act: fmt.Sprintf(`{"boat":%d}`, edge(0, 8)), want: "Open water"},
		{name: "boat beside covered water", set: func(g *state) { g.Tiles[0].Wet = true }, act: fmt.Sprintf(`{"boat":%d}`, edge(0, 1))},
		{name: "boat on a taken channel", set: func(g *state) { g.Boats[edge(9, 10)] = 1 }, act: fmt.Sprintf(`{"boat":%d}`, edge(9, 10)), want: "already"},
		{name: "boat away from own huts and boats", act: fmt.Sprintf(`{"boat":%d}`, edge(3, 4)), want: "starts at your hut"},
		{name: "boat on from an own boat", set: func(g *state) { g.Boats[edge(9, 10)] = 0 }, act: fmt.Sprintf(`{"boat":%d}`, edge(10, 11))},
		{name: "boat on from the other's boat", set: func(g *state) { g.Boats[edge(9, 10)] = 1 }, act: fmt.Sprintf(`{"boat":%d}`, edge(10, 11)), want: "starts at your hut"},
		{name: "boat beyond the last", set: func(g *state) {
			for _, e := range edgeOf[9] {
				if g.boats(0) < R.MaxBoats {
					g.Boats[e] = 0
				}
			}
			for _, e := range edgeOf[1] {
				if g.boats(0) < R.MaxBoats && g.Boats[e] < 0 {
					g.Boats[e] = 0
				}
			}
		}, act: fmt.Sprintf(`{"boat":%d}`, edge(0, 8)), want: "all your boats"},
		{name: "boat without reed", set: func(g *state) { g.Goods[0][0] = R.BoatCost[0] - 1 }, act: fmt.Sprintf(`{"boat":%d}`, edge(9, 10)), want: "reed more"},
		{name: "boat on no channel", act: fmt.Sprintf(`{"boat":%d}`, len(edges)), want: "No such channel"},
		// Feasts.
		{name: "feast", act: `{"feast":true}`, check: func(g, w *state) string {
			if g.score(0).Feasts != R.FeastPoints {
				return "no feast points"
			}
			return same(g.Goods[0], less(w.Goods[0], R.FeastCost), "goods")
		}},
		{name: "a second feast in a turn", set: func(g *state) { g.Feasts = R.MaxFeasts }, act: `{"feast":true}`, want: "feast a turn"},
		{name: "feast without salt", set: func(g *state) { g.Goods[0][3] = R.FeastCost[3] - 1 }, act: `{"feast":true}`, want: "salt more"},
		// The market.
		{name: "sale", act: `{"sell":0}`, check: func(g, w *state) string {
			switch {
			case g.Shells[0] != w.Shells[0]+R.PriceStart:
				return "shells"
			case g.Prices[0] != R.PriceStart-1 || g.Moved[0] != -1:
				return "price"
			case g.Steps != 1:
				return "steps"
			}
			return same(g.Goods[0], less(w.Goods[0], one(0, 1)), "goods")
		}},
		{name: "sale at the lowest price", set: func(g *state) { g.Prices[0] = R.PriceMin }, act: `{"sell":0}`, check: func(g, w *state) string {
			if g.Prices[0] != R.PriceMin || g.Moved[0] != 0 || g.Shells[0] != w.Shells[0]+R.PriceMin {
				return "price"
			}
			return ""
		}},
		{name: "sale at price 3", set: func(g *state) { g.Prices[0] = 3 }, act: `{"sell":0}`, check: func(g, w *state) string {
			if g.Shells[0] != w.Shells[0]+3 || g.Prices[0] != 2 || g.Moved[0] != -1 {
				return fmt.Sprintf("shells %d, price %d, moved %d", g.Shells[0]-w.Shells[0], g.Prices[0], g.Moved[0])
			}
			return ""
		}},
		{name: "sale of a good not held", set: func(g *state) { g.Goods[0][2] = 0 }, act: `{"sell":2}`, want: "no fish"},
		{name: "sale of no good", act: `{"sell":4}`, want: "No such good"},
		{name: "buy", act: `{"buy":1}`, check: func(g, w *state) string {
			switch {
			case g.Shells[0] != w.Shells[0]-R.PriceStart-R.Spread:
				return "shells"
			case g.Prices[1] != R.PriceStart+1 || g.Moved[1] != 1:
				return "price"
			}
			return same(g.Goods[0], plus(w.Goods[0], one(1, 1)), "goods")
		}},
		{name: "buy at the highest price", set: func(g *state) { g.Prices[1] = R.PriceMax }, act: `{"buy":1}`, check: func(g, w *state) string {
			if g.Prices[1] != R.PriceMax || g.Shells[0] != w.Shells[0]-R.PriceMax-R.Spread {
				return "price"
			}
			return ""
		}},
		{name: "buy without shells", set: func(g *state) { g.Shells[0] = R.PriceStart + R.Spread - 1 }, act: `{"buy":1}`, want: "shells"},
		{name: "market steps of a turn used", set: func(g *state) { g.Steps = R.Steps }, act: `{"sell":0}`, want: "steps a turn"},
		{name: "buy when the steps are used", set: func(g *state) { g.Steps = R.Steps }, act: `{"buy":0}`, want: "steps a turn"},
		{name: "buy beyond a full hand", set: func(g *state) { g.Goods[0][1] = maxGoods }, act: `{"buy":1}`, want: "all the clay"},
		// Offers between the players.
		{name: "offer", act: `{"give":[1,0,0,0],"want":[0,1,0,0]}`, check: func(g, w *state) string {
			if g.Offer == nil || g.Offer.From != 0 || g.Made != 1 {
				return "no offer"
			}
			return same(g.Goods[0], w.Goods[0], "goods")
		}},
		{name: "offer of a good for the same good", act: `{"give":[1,0,0,0],"want":[1,0,0,0]}`, want: "same good"},
		{name: "offer of too many goods", act: fmt.Sprintf(`{"give":[%d,0,0,0],"want":[0,1,0,0]}`, R.OfferMax+1), want: "Offer 1 to"},
		{name: "offer asking too many goods", act: fmt.Sprintf(`{"give":[1,0,0,0],"want":[0,%d,%d,0]}`, R.OfferMax, 1), want: "Offer 1 to"},
		{name: "offer of nothing", act: `{"give":[0,0,0,0],"want":[0,1,0,0]}`, want: "Offer 1 to"},
		{name: "offer of a negative amount", act: `{"give":[2,0,0,-1],"want":[0,1,0,0]}`, want: "Offer 1 to"},
		{name: "offer of goods not held", set: func(g *state) { g.Goods[0][0] = 0 }, act: `{"give":[1,0,0,0],"want":[0,1,0,0]}`, want: "do not have"},
		{name: "offers of a turn used", set: func(g *state) { g.Made = R.Offers }, act: `{"give":[1,0,0,0],"want":[0,1,0,0]}`, want: "offers a turn"},
		{name: "offer without a wish", act: `{"give":[1,0,0,0]}`, want: "unknown action"},
		{name: "build while an offer waits", set: func(g *state) { g.Offer = &offer{0, one(0, 1), one(1, 1)} }, act: `{"hut":10}`, want: "Wait for the answer"},
		{name: "offer taken back", set: func(g *state) { g.Offer = &offer{0, one(0, 1), one(1, 1)} }, act: `{"back":true}`,
			check: func(g, w *state) string {
				if g.Offer != nil {
					return "offer still open"
				}
				return ""
			}},
		{name: "take back without an offer", act: `{"back":true}`, want: "no open offer"},
		{name: "offer taken", set: func(g *state) { g.Offer = &offer{0, one(0, 2), one(2, 1)} }, seat: 1, act: `{"accept":true}`,
			check: func(g, w *state) string {
				if g.Offer != nil {
					return "offer still open"
				}
				return same(g.Goods[0], plus(less(w.Goods[0], one(0, 2)), one(2, 1)), "goods 0") +
					same(g.Goods[1], plus(less(w.Goods[1], one(2, 1)), one(0, 2)), "goods 1")
			}},
		{name: "offer taken without the goods", set: func(g *state) { g.Offer = &offer{0, one(0, 2), one(2, 1)}; g.Goods[1][2] = 0 },
			seat: 1, act: `{"accept":true}`, want: "do not have"},
		{name: "offer refused", set: func(g *state) { g.Offer = &offer{0, one(0, 2), one(2, 1)} }, seat: 1, act: `{"refuse":true}`,
			check: func(g, w *state) string {
				if g.Offer != nil {
					return "offer still open"
				}
				return same(g.Goods[0], w.Goods[0], "goods 0") + same(g.Goods[1], w.Goods[1], "goods 1")
			}},
		{name: "own offer taken", set: func(g *state) { g.Offer = &offer{0, one(0, 2), one(2, 1)} }, act: `{"accept":true}`, want: "No offer waits"},
		{name: "answer with no offer", seat: 1, act: `{"refuse":true}`, want: "No offer waits"},
		{name: "a step of the other while the offer waits", set: func(g *state) { g.Offer = &offer{0, one(0, 2), one(2, 1)} },
			seat: 1, act: `{"hut":12}`, want: "Answer the offer"},
		{name: "offer lapses at the end of the turn", set: func(g *state) { g.Offer = &offer{0, one(0, 2), one(2, 1)} }, act: `{"end":true}`,
			check: func(g, w *state) string {
				if g.Offer != nil || !slices.ContainsFunc(g.Events, func(e event) bool { return e.Kind == evLapse }) {
					return "offer did not lapse"
				}
				return same(g.Goods[0], w.Goods[0], "goods")
			}},
		// Guild orders.
		{name: "order delivered", act: `{"deliver":0}`, check: func(g, w *state) string {
			if !slices.Equal(g.Done[0], []int{0}) || g.score(0).Orders != orders[0].Points {
				return "not delivered"
			}
			if !slices.Equal(g.Open, []int{3, 1, 2}) || !slices.Equal(g.Stack, []int{5, 4}) {
				return fmt.Sprintf("open %v stack %v", g.Open, g.Stack)
			}
			return same(g.Goods[0], less(w.Goods[0], orders[0].Need), "goods")
		}},
		{name: "order not open", act: `{"deliver":5}`, want: "not open"},
		{name: "order delivered twice", set: func(g *state) { _ = g.deliver(0, 0) }, act: `{"deliver":0}`, want: "not open"},
		{name: "order without its goods", set: func(g *state) { g.Goods[0] = [4]int{} }, act: `{"deliver":1}`, want: "You need"},
		{name: "order when the stack is empty", set: func(g *state) { g.Stack = []int{} }, act: `{"deliver":1}`,
			check: func(g, w *state) string {
				if !slices.Equal(g.Open, []int{0, 2}) {
					return fmt.Sprintf("open %v", g.Open)
				}
				return ""
			}},
		// Turns and seasons.
		{name: "end of the first turn", act: `{"end":true}`, check: func(g, w *state) string {
			if g.Turn != 1 || !g.Second || g.Round != 1 {
				return "turn did not pass"
			}
			return ""
		}},
		{name: "end of turn resets the market steps", set: func(g *state) { g.Steps, g.Made, g.Feasts = R.Steps, R.Offers, R.MaxFeasts }, act: `{"end":true}`,
			check: func(g, w *state) string {
				if g.Steps != 0 || g.Made != 0 || g.Feasts != 0 {
					return "counts not reset"
				}
				return ""
			}},
		{name: "hut pays in its season", set: func(g *state) {
			endOfRound(g)
			g.Tiles[1].land, g.Tiles[9].land = land{0, 0b0011}, land{1, 0b1100}
		}, seat: 1, act: `{"end":true}`, check: func(g, w *state) string {
			if g.Round != 2 {
				return "no new round"
			}
			return same(g.Goods[0], plus(w.Goods[0], one(0, R.HutPay)), "goods")
		}},
		{name: "hall pays more", set: func(g *state) {
			endOfRound(g)
			g.Tiles[1].land, g.Tiles[9].land = land{0, 0b0011}, land{1, 0b1100}
			g.Tiles[1].Hall = true
		}, seat: 1, act: `{"end":true}`, check: func(g, w *state) string {
			return same(g.Goods[0], plus(w.Goods[0], one(0, R.HallPay)), "goods")
		}},
		{name: "a boat beside covered water catches fish", set: func(g *state) {
			endOfRound(g)
			g.Tiles[1].land, g.Tiles[9].land = land{0, 0b1100}, land{1, 0b1100}
			g.Tiles[0].Wet = true
			g.Boats[edge(0, 1)] = 0
		}, seat: 1, act: `{"end":true}`, check: func(g, w *state) string {
			return same(g.Goods[0], plus(w.Goods[0], one(2, R.BoatFish)), "goods")
		}},
		{name: "winter flood covers the lowest bare tiles", set: func(g *state) {
			endOfRound(g)
			g.Round = R.Every - 1
		}, seat: 1, act: `{"end":true}`, check: func(g, w *state) string {
			want := []int{0, 7, 2, 5, 3, 4}[:R.FloodSize]
			var wet []int
			for t := range g.Tiles {
				if g.Tiles[t].Wet {
					wet = append(wet, t)
				}
			}
			slices.Sort(want)
			if !slices.Equal(wet, want) {
				return fmt.Sprintf("wet %v, want %v", wet, want)
			}
			return ""
		}},
		{name: "the second winter starts at the right bank", set: func(g *state) {
			endOfRound(g)
			g.Round = 2*R.Every - 1
		}, seat: 1, act: `{"end":true}`, check: func(g, w *state) string { return wetAre(g, 0, 5, 7) }},
		{name: "the third winter starts at the left bank again", set: func(g *state) {
			endOfRound(g)
			g.Round = 3*R.Every - 1
		}, seat: 1, act: `{"end":true}`, check: func(g, w *state) string { return wetAre(g, 0, 2, 7) }},
		{name: "the short game's second winter starts at the right bank", set: func(g *state) {
			endOfRound(g)
			g.Short, g.Round = true, 2*R.Every-1
		}, seat: 1, act: `{"end":true}`, check: func(g, w *state) string { return wetAre(g, 0, 5, 7) }},
		{name: "the warning before the second winter follows the right bank", set: func(g *state) { g.Round = 2*R.Every - R.Warn },
			act: `{"end":true}`, check: func(g, w *state) string {
				var warned []int
				for t, x := range g.ViewFor(0).(view).Tiles {
					if x.Warn {
						warned = append(warned, t)
					}
				}
				if !slices.Equal(warned, []int{0, 5, 7}) {
					return fmt.Sprintf("warned %v, want [0 5 7]", warned)
				}
				return ""
			}},
		{name: "flood spares a tile with a hut", set: func(g *state) {
			endOfRound(g)
			g.Round = R.Every - 1
			g.Tiles[0].Owner = 0
		}, seat: 1, act: `{"end":true}`, check: func(g, w *state) string {
			if g.Tiles[0].Wet {
				return "the hut's tile is covered"
			}
			return ""
		}},
		{name: "no flood outside winter", set: endOfRound, seat: 1, act: `{"end":true}`, check: func(g, w *state) string {
			for t := range g.Tiles {
				if g.Tiles[t].Wet {
					return "a tile is covered"
				}
			}
			return ""
		}},
		{name: "flood warning one season before", set: func(g *state) { g.Round = R.Every - R.Warn }, act: `{"end":true}`,
			check: func(g, w *state) string {
				v := g.ViewFor(0).(view)
				n := 0
				for _, x := range v.Tiles {
					if x.Warn {
						n++
					}
				}
				if v.FloodIn != R.Warn || n != R.FloodSize {
					return fmt.Sprintf("flood in %d, %d tiles warned", v.FloodIn, n)
				}
				return ""
			}},
		{name: "no warning two seasons before", set: func(g *state) { g.Round = R.Every - R.Warn - 1 }, act: `{"end":true}`,
			check: func(g, w *state) string {
				for _, x := range g.ViewFor(0).(view).Tiles {
					if x.Warn {
						return "a tile is warned"
					}
				}
				return ""
			}},
		{name: "prices settle towards the start", set: func(g *state) {
			endOfRound(g)
			g.Prices = [4]int{R.PriceMax, R.PriceMin, R.PriceStart, R.PriceStart + 1}
		}, seat: 1, act: `{"end":true}`, check: func(g, w *state) string {
			want := [4]int{R.PriceMax - 1, R.PriceMin + 1, R.PriceStart, R.PriceStart}
			if g.Prices != want {
				return fmt.Sprintf("prices %v, want %v", g.Prices, want)
			}
			return ""
		}},
		{name: "the player behind starts the season", set: func(g *state) {
			endOfRound(g)
			g.Starter, g.Feasted[0] = 1, 1
		}, seat: 1, act: `{"end":true}`, check: func(g, w *state) string {
			if g.Turn != 1 || g.Starter != 1 {
				return "seat 1 does not start"
			}
			return ""
		}},
		{name: "the player behind takes shells", set: func(g *state) {
			endOfRound(g)
			g.Feasted[0] = 1
		}, seat: 1, act: `{"end":true}`, check: func(g, w *state) string {
			if g.Shells[1] != w.Shells[1]+R.Help || g.Shells[0] != w.Shells[0] {
				return fmt.Sprintf("shells %v", g.Shells)
			}
			return ""
		}},
		{name: "on equal points nobody takes shells", set: endOfRound, seat: 1, act: `{"end":true}`, check: func(g, w *state) string {
			if g.Shells != w.Shells {
				return fmt.Sprintf("shells %v", g.Shells)
			}
			return ""
		}},
		{name: "on equal points the start passes", set: func(g *state) {
			endOfRound(g)
			g.Starter = 1
		}, seat: 1, act: `{"end":true}`, check: func(g, w *state) string {
			if g.Turn != 0 {
				return "seat 0 does not start"
			}
			return ""
		}},
		{name: "game ends after the last season", set: func(g *state) {
			endOfRound(g)
			g.Round = R.Rounds
		}, seat: 1, act: `{"end":true}`, check: func(g, w *state) string {
			if !g.Over {
				return "not over"
			}
			return ""
		}},
		{name: "short game ends after its last season", set: func(g *state) {
			endOfRound(g)
			g.Short, g.Round = true, R.Short
		}, seat: 1, act: `{"end":true}`, check: func(g, w *state) string {
			if !g.Over {
				return "not over"
			}
			return ""
		}},
		{name: "long game goes on past the short length", set: func(g *state) {
			endOfRound(g)
			g.Round = R.Short
		}, seat: 1, act: `{"end":true}`, check: func(g, w *state) string {
			if g.Over || g.Round != R.Short+1 {
				return "over too soon"
			}
			return ""
		}},
		{name: "no step after the end", set: func(g *state) { g.Over = true }, act: `{"hut":10}`, want: "game is over"},
		// The end count.
		{name: "end count by source", set: func(g *state) {
			endOfRound(g)
			g.Round = R.Rounds
			g.Tiles[10].Owner, g.Tiles[10].Hall = 0, true
			g.Done[0], g.Feasted[0], g.Shells[0] = []int{0, 1}, 1, 2*R.ShellPoint+1
			g.Open = []int{2, 3, 4}
		}, seat: 1, act: `{"end":true}`, check: func(g, w *state) string {
			p := g.score(0)
			want := score{Huts: 2 * R.HutPoints, Halls: R.HallPoints, Orders: orders[0].Points + orders[1].Points,
				Feasts: R.FeastPoints, Shells: 2}
			want.Total = want.Huts + want.Halls + want.Orders + want.Feasts + want.Shells
			if p != want {
				return fmt.Sprintf("score %+v, want %+v", p, want)
			}
			if g.Winner != 0 {
				return "seat 0 did not win"
			}
			return ""
		}},
		{name: "equal points: more goods and shells left win", set: func(g *state) {
			endOfRound(g)
			g.Round = R.Rounds
			g.Goods[1][0]++
		}, seat: 1, act: `{"end":true}`, check: func(g, w *state) string {
			if g.Winner != 1 {
				return fmt.Sprintf("winner %d", g.Winner)
			}
			return ""
		}},
		{name: "equal points and goods: a draw", set: func(g *state) {
			endOfRound(g)
			g.Round = R.Rounds
		}, seat: 1, act: `{"end":true}`, check: func(g, w *state) string {
			if g.Winner != -1 || !g.Over {
				return fmt.Sprintf("winner %d", g.Winner)
			}
			return ""
		}},
	}
}

// wetAre: the covered tiles of g are want (sorted), or what they are.
func wetAre(g *state, want ...int) string {
	var wet []int
	for t := range g.Tiles {
		if g.Tiles[t].Wet {
			wet = append(wet, t)
		}
	}
	if !slices.Equal(wet, want) {
		return fmt.Sprintf("wet %v, want %v", wet, want)
	}
	return ""
}

// TestRuleTable plays every case of the rule table.
func TestRuleTable(t *testing.T) {
	cases := ruleCases()
	names := map[string]bool{}
	for _, c := range cases {
		if names[c.name] {
			t.Fatalf("two cases named %q", c.name)
		}
		names[c.name] = true
		t.Run(strings.ReplaceAll(c.name, " ", "_"), func(t *testing.T) {
			g := fixture(t)
			if c.set != nil {
				c.set(g)
			}
			was := g.clone()
			before, _ := g.Save()
			err := run(g, c.seat, c.act)
			if c.want != "" {
				if err == nil || !strings.Contains(err.Error(), c.want) {
					t.Fatalf("%s: got %v, want a refusal with %q", c.act, err, c.want)
				}
				if after, _ := g.Save(); string(after) != string(before) {
					t.Fatalf("%s changed the game although it was refused", c.act)
				}
				return
			}
			if err != nil {
				t.Fatalf("%s: %v", c.act, err)
			}
			if c.check != nil {
				if p := c.check(g, was); p != "" {
					t.Fatal(p)
				}
			}
		})
	}
	t.Logf("%d rule cases", len(cases))
	if len(cases) < 50 {
		t.Errorf("%d rule cases; the table needs at least 50", len(cases))
	}
}

// The rules page tells the rules as the table has them: the help from the second season, its shells, the
// flood's size and bank order, and the mirrored deal.
func TestRulesPage(t *testing.T) {
	b, err := os.ReadFile("rules.md")
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	for _, want := range []string{
		"From the second season on, the player behind on points takes " + strconv.Itoa(R.Help) + " shells",
		"the sea covers " + strconv.Itoa(R.FloodSize) + " dry tiles",
		"takes tiles from both banks in turn",
		"The first winter starts left, the next right",
		"mirror image",
		"the second gets " + strconv.Itoa(R.SecondShells) + " more",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the rules page does not say %q", want)
		}
	}
}

// The flood alternates the banks: the floods of the first two winters, each read from the same untouched board,
// together take as many tiles of the left half as of the right half, in a long and in a short game. (Played one
// after the other on a board where nobody builds, the old order also came out even; the rule table's cases show
// the order where it counts.)
func TestFloodBanks(t *testing.T) {
	for _, short := range []bool{false, true} {
		g := newSame(t, 1, short)
		var half [2]int
		for w := 1; w <= 2; w++ {
			g.Round = w * R.Every
			if g.winter() != w || g.Round > g.rounds() {
				t.Fatalf("short %v: round %d is winter %d", short, g.Round, g.winter())
			}
			for _, x := range g.floodTiles() {
				switch c := spots[x].X2; {
				case c < R.Rows[0]:
					half[0]++
				case c > R.Rows[0]:
					half[1]++
				}
			}
		}
		if half[0] != half[1] || half[0] == 0 {
			t.Errorf("short %v: the first two floods take %d left and %d right", short, half[0], half[1])
		}
	}
}

// The deal: every tile face once; the tiles near the sea open, the rest face down; a fair deal always, and fast.
func TestDealIsFair(t *testing.T) {
	most, sum := 0, 0
	var middleGood [4]int
	for seed := range uint64(2000) {
		b, tries := deal(kit.Rand(seed, 5))
		if !fair(b) {
			t.Fatalf("seed %d: no fair deal in %d tries", seed, tries)
		}
		if !sameFaces(b) {
			t.Fatalf("seed %d: the deal is not a mirror image of different faces, six tiles a good: %v", seed, b)
		}
		for r := range R.Rows {
			for i := 0; i < R.Rows[r]; i++ {
				if u := at(r, i); b[u] != b[at(r, R.Rows[r]-1-i)] {
					t.Fatalf("seed %d: row %d place %d is not the mirror of place %d", seed, r, i, R.Rows[r]-1-i)
				}
			}
		}
		// Each good pays in every season: the middle good on 3 tiles a season, each other good on 2, 2, 4 and 4.
		var pay [4][4]int
		for _, x := range b {
			for q := range 4 {
				pay[x.Good][q] += x.Seasons >> q & 1
			}
		}
		for g, n := range pay {
			want := []int{2, 2, 4, 4}
			if g == b[middle[0]].Good {
				want = []int{3, 3, 3, 3}
			}
			if got := slices.Sorted(slices.Values(n[:])); !slices.Equal(got, want) {
				t.Fatalf("seed %d: good %d pays on %v tiles in the four seasons, not %v (sorted)", seed, g, n, want)
			}
		}
		middleGood[b[middle[0]].Good]++
		most, sum = max(most, tries), sum+tries
	}
	t.Logf("2000 deals: %.1f tries on average, at most %d (cap %d); the middle good %v", float64(sum)/2000, most,
		maxDeals, middleGood)
	if most > maxDeals/4 {
		t.Errorf("a deal took %d tries; the cap of %d is too near", most, maxDeals)
	}
	for g, n := range middleGood {
		if n < 400 {
			t.Errorf("good %d is the middle good in %d of 2000 deals", g, n)
		}
	}
	// fair() is not empty: a mirrored board whose start tiles pay one good is not fair.
	var plain [N]land
	for _, t := range starts[0] {
		plain[t], plain[mirror(t)] = land{0, pairs[0]}, land{0, pairs[0]}
	}
	if fair(plain) {
		t.Error("a board of one good counts as fair")
	}
	// sameFaces is not empty: the old deal, each of the 24 faces once, is not a mirror image.
	copy(plain[:], faces())
	if sameFaces(plain) {
		t.Error("each face once counts as a mirrored deal")
	}
}

// The start: both seats alike but for the second's extra shells, the first seat drawn.
func TestStart(t *testing.T) {
	firsts := [2]int{}
	for seed := range uint64(200) {
		g := newSame(t, seed, false)
		firsts[g.First]++
		f := g.First
		if g.Shells[f] != R.StartShells || g.Shells[1-f] != R.StartShells+R.SecondShells || g.Turn != f || g.Round != 1 {
			t.Fatalf("seed %d: first %d shells %v turn %d", seed, f, g.Shells, g.Turn)
		}
		if g.huts(0) != 2 || g.huts(1) != 2 || len(g.Open) != R.OpenOrders || len(g.Stack) != len(orders)-R.OpenOrders {
			t.Fatalf("seed %d: the start is wrong", seed)
		}
		for i, x := range g.Tiles {
			if x.Open != (spots[i].Row < R.OpenRows) || x.Wet {
				t.Fatalf("seed %d: tile %d open %v", seed, i, x.Open)
			}
		}
	}
	if firsts[0] < 70 || firsts[1] < 70 {
		t.Errorf("first seats %v of 200", firsts)
	}
}

// The rule table itself: the numbers fit together.
func TestNumbers(t *testing.T) {
	n := 0
	for _, r := range R.Rows {
		n += r
	}
	if n != N || len(faces()) != N || len(pairs) != 6 {
		t.Fatal("rows")
	}
	if R.Rounds%R.Every != 0 || R.Short%R.Every != 0 || R.Short >= R.Rounds {
		t.Fatal("seasons")
	}
	if R.PriceMin < 1 || R.PriceStart < R.PriceMin || R.PriceStart > R.PriceMax {
		t.Fatal("prices")
	}
	if len(orders) != 16 || R.OpenOrders > len(orders) {
		t.Fatal("orders")
	}
	names := map[string]bool{}
	for _, o := range orders {
		sum := 0
		for _, x := range o.Need {
			sum += x
		}
		if names[o.Name] || sum < 3 || o.Points < 2 || o.Points > 4 {
			t.Fatalf("order %+v", o)
		}
		names[o.Name] = true
	}
}

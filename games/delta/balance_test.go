package delta

import (
	"math/rand/v2"
	"os"
	"testing"
)

// Two longer balance measures, run with DELTA_BALANCE=1 (each takes a minute or more).

// The seat does not decide the game: a level against itself, 400 games a level (every fourth a short game),
// and seat 0 wins 45 to 55 of 100 decided games. It also counts the first player's wins and how often the one
// behind at the start of the last year still wins.
func TestSeatShare(t *testing.T) {
	if os.Getenv("DELTA_BALANCE") != "1" {
		t.Skip("DELTA_BALANCE=1")
	}
	const games = 400
	for lv := 1; lv <= levels; lv++ {
		var won [2]int
		first, draws := 0, 0
		var pts [2]int
		for i := range games {
			res := selfPlay(t, uint64(40000+i), [2]player{levelPlayer(lv), levelPlayer(lv)}, i%4 == 3)
			g := res.g
			pts[0] += g.score(0).Total
			pts[1] += g.score(1).Total
			switch {
			case g.Winner < 0:
				draws++
			default:
				won[g.Winner]++
				if g.Winner == g.First {
					first++
				}
			}
		}
		decided := games - draws
		share := float64(won[0]) * 100 / float64(decided)
		t.Logf("level %d against itself, %d games: seat 0 won %d, seat 1 %d, %d draws (seat 0 %.1f of 100); "+
			"the first player won %d of %d; points %.1f to %.1f", lv, games, won[0], won[1], draws, share, first, decided,
			float64(pts[0])/games, float64(pts[1])/games)
		if share < 45 || share > 55 {
			t.Errorf("level %d: seat 0 won %.1f of 100 decided games", lv, share)
		}
	}
}

// The deal does not decide the game: 60 deals, 16 games of Fair against Fair on each, the tablet's values
// shaken by up to 35 per cent each game. A deal where one seat wins 12 or more of the 16 is lopsided; fewer
// than 15 of the 60 are. (By chance alone, with even seats, about 4 or 5 of 60 would be.) The shake was 15 per
// cent at first: so little that the 16 games of one deal are nearly one game (about 8 different scores), and
// the count then tells how alike the two seats play, not what the deal gives (30 of 60 on the mirrored board).
func TestDealLuck(t *testing.T) {
	if os.Getenv("DELTA_BALANCE") != "1" {
		t.Skip("DELTA_BALANCE=1")
	}
	const deals, each = 60, 16
	r := rand.New(rand.NewPCG(61, 16))
	shaken := func() player {
		p := levelPlayer(2)
		f := func(x float64) float64 { return x * (0.65 + 0.7*r.Float64()) }
		p.Plan = plan{Name: "shaken", Build: f(planEven.Build), Ord: f(planEven.Ord), Shell: f(planEven.Shell),
			Inc: f(planEven.Inc), Good: f(planEven.Good)}
		return p
	}
	lopsided := 0
	var spread [each + 1]int
	for d := range deals {
		var won [2]int
		for range each {
			res := selfPlay(t, uint64(50000+d), [2]player{shaken(), shaken()}, false)
			if w := res.g.Winner; w >= 0 {
				won[w]++
			}
		}
		spread[won[0]]++
		if max(won[0], won[1]) >= 12 {
			lopsided++
		}
	}
	t.Logf("%d deals of %d games: %d lopsided (one seat won 12 or more); deals by seat 0's wins: %v", deals, each,
		lopsided, spread)
	if lopsided >= 15 {
		t.Errorf("%d of %d deals are lopsided", lopsided, deals)
	}
}

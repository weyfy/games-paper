package delta

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"gamespaper/kit"
)

// Self-play: two tablet seats play a whole game on one board. The balance tests and the tuning of the rule
// table use it.

type result struct {
	g     *state
	steps [2]int // steps of each seat, the end of a turn and answers included
	turns [2]int
	gapAt []int // the gap of the totals (seat 0 less seat 1) at the start of each round
	dead  int   // turns that began with no step but the end of the turn (an offer aside)
}

func newSame(t testing.TB, seed uint64, short bool) *state {
	opts := `{"mode":"same","level":1}`
	if short {
		opts = `{"mode":"same","level":1,"short":true}`
	}
	gg, err := newGame([]byte(opts), kit.Rand(seed, 77))
	if err != nil {
		t.Fatal(err)
	}
	return gg.(*state)
}

// selfPlay plays one game from seed between ps[0] (seat 0) and ps[1].
func selfPlay(t testing.TB, seed uint64, ps [2]player, short bool) result {
	g := newSame(t, seed, short)
	var r result
	r.g = g
	round := 0
	for n := 0; !g.Over; n++ {
		if n > 20000 {
			t.Fatalf("seed %d: no end after %d steps", seed, n)
		}
		if g.Round != round {
			round = g.Round
			r.gapAt = append(r.gapAt, g.score(0).Total-g.score(1).Total)
		}
		var s int
		var a action
		if g.Offer != nil {
			s = 1 - g.Offer.From
			if g.answerOffer(s, ps[s]) {
				a = action{Accept: true}
			} else {
				a = action{Refuse: true}
			}
		} else {
			s = g.Turn
			if g.actsThisTurn(s) == 0 && g.Made == 0 && len(g.moves(s)) == 0 {
				r.dead++
			}
			a = g.choose(s, ps[s])
		}
		if err := g.step(s, a); err != nil {
			t.Fatalf("seed %d: the tablet's step %+v is refused: %v", seed, a, err)
		}
		g.Moves++
		r.steps[s]++
		if a.End {
			r.turns[s]++
		}
	}
	return r
}

// stats: the figures of a series of games between players a and b.
type stats struct {
	games, draws, firstWins int
	wins                    [2]int     // of a and b
	points                  [2]float64 // mean end points of a and b
	steps                   float64    // steps of both seats a game, ends of turns and answers included
	open                    int        // games with a gap of at most openGap points at the start of the last year
	gaps                    []int      // that gap of each game, sorted
	behind, comeback        int        // games with a leader then; of those, won by the one behind
	src                     [2]score   // points by source, summed
	boats                   [2]int     // boats at the end, summed
	opened                  int        // face-down tiles a boat turned up, summed
	dead                    int        // turns that began with no step but the end of the turn
	turns                   int
}

// openGap: "the score is open" at the start of the last year: the gap is at most this many points (about two
// guild orders, or a hall and a feast).
const openGap = 6

// series plays games between a and b from both seats: even games give seat 0 to a, odd ones to b.
func series(t testing.TB, a, b player, games int, seed0 uint64, short bool) stats {
	var st stats
	st.games = games
	for i := 0; i < games; i++ {
		ps := [2]player{a, b}
		if i%2 == 1 {
			ps = [2]player{b, a}
		}
		r := selfPlay(t, seed0+uint64(i), ps, short)
		w := r.g.Winner
		if w < 0 {
			st.draws++
		} else {
			if w == r.g.First {
				st.firstWins++
			}
			if (w == 0) == (i%2 == 0) {
				st.wins[0]++
			} else {
				st.wins[1]++
			}
		}
		for s := 0; s < 2; s++ {
			sc := r.g.score(s)
			x := s
			if i%2 == 1 {
				x = 1 - s
			}
			st.points[x] += float64(sc.Total) / float64(games)
			st.src[x].Huts += sc.Huts
			st.src[x].Halls += sc.Halls
			st.src[x].Orders += sc.Orders
			st.src[x].Feasts += sc.Feasts
			st.src[x].Shells += sc.Shells
			st.boats[x] += r.g.boats(s)
		}
		for t := range r.g.Tiles {
			if r.g.Tiles[t].Open && spots[t].Row >= R.OpenRows {
				st.opened++
			}
		}
		st.steps += float64(r.steps[0]+r.steps[1]) / float64(games)
		st.dead += r.dead
		st.turns += r.turns[0] + r.turns[1]
		gap := r.gapAt[r.g.rounds()-3] // the start of the last year
		if gap >= -openGap && gap <= openGap {
			st.open++
		}
		st.gaps = append(st.gaps, max(gap, -gap))
		if gap != 0 && w >= 0 {
			st.behind++
			if gap > 0 && w == 1 || gap < 0 && w == 0 {
				st.comeback++
			}
		}
	}
	slices.Sort(st.gaps)
	return st
}

func (st stats) String() string {
	n := st.games
	return fmt.Sprintf("a %d b %d draw %d first %d | pts a %.1f b %.1f | steps/game %.0f | open %d%% (gap <= %d), "+
		"median gap %d, 3rd quartile %d, the one behind won %d of %d | dead turns %d of %d\n"+
		"    a: huts %d halls %d orders %d feasts %d shells %d boats %.1f | b: huts %d halls %d orders %d feasts %d shells %d boats %.1f | opened %.1f",
		st.wins[0], st.wins[1], st.draws, st.firstWins, st.points[0], st.points[1], st.steps, st.open*100/n, openGap,
		st.gaps[n/2], st.gaps[n*3/4], st.comeback, st.behind, st.dead, st.turns,
		st.src[0].Huts/n, st.src[0].Halls/n, st.src[0].Orders/n, st.src[0].Feasts/n, st.src[0].Shells/n, float64(st.boats[0])/float64(n),
		st.src[1].Huts/n, st.src[1].Halls/n, st.src[1].Orders/n, st.src[1].Feasts/n, st.src[1].Shells/n, float64(st.boats[1])/float64(n), float64(st.opened)/float64(n))
}

func withPlan(p player, pl plan) player { p.Plan = pl; return p }

// Tuning aid: DELTA_BALANCE=tune prints the figures of many games.
func TestTune(t *testing.T) {
	if os.Getenv("DELTA_BALANCE") != "tune" {
		t.Skip("DELTA_BALANCE=tune")
	}
	ev := levelPlayer(3)
	for _, p := range []struct {
		name string
		a, b player
	}{
		{"strong-strong", ev, ev},
		{"strong-gentle", levelPlayer(3), levelPlayer(1)},
		{"strong-fair", levelPlayer(3), levelPlayer(2)},
		{"fair-gentle", levelPlayer(2), levelPlayer(1)},
		{"huts-orders", withPlan(ev, planHuts), withPlan(ev, planOrders)},
		{"huts-market", withPlan(ev, planHuts), withPlan(ev, planMarket)},
		{"orders-market", withPlan(ev, planOrders), withPlan(ev, planMarket)},
		{"huts-even", withPlan(ev, planHuts), ev},
		{"orders-even", withPlan(ev, planOrders), ev},
		{"market-even", withPlan(ev, planMarket), ev},
	} {
		fmt.Printf("%-14s %v\n", p.name, series(t, p.a, p.b, 200, 1, false))
	}
}

// Tuning aid: DELTA_BALANCE=sweep plays weight variants against the market plan.
func TestSweep(t *testing.T) {
	if os.Getenv("DELTA_BALANCE") != "sweep" {
		t.Skip("DELTA_BALANCE=sweep")
	}
	ref := levelPlayer(2)
	ref.Plan = planMarket
	for _, good := range []float64{0.25, 0.35, 0.45} {
		for _, shell := range []float64{1.0, 1.45, 2.0} {
			p := levelPlayer(2)
			p.Plan = plan{Build: 1, Ord: 1, Shell: shell, Inc: 1, Good: good}
			w, pts := 0, 0
			for i := 0; i < 100; i++ {
				ps := [2]player{p, ref}
				me := 0
				if i%2 == 1 {
					ps, me = [2]player{ref, p}, 1
				}
				r := selfPlay(t, uint64(i+1), ps, false)
				if r.g.Winner == me {
					w++
				}
				pts += r.g.score(me).Total
			}
			fmt.Printf("good %.2f shell %.2f: wins %d of 100, %.1f points\n", good, shell, w, float64(pts)/100)
		}
	}
}

// Tuning aid: DELTA_BALANCE=help tries the shells for the player behind and the second seat's shells.
func TestHelpSweep(t *testing.T) {
	if os.Getenv("DELTA_BALANCE") != "help" {
		t.Skip("DELTA_BALANCE=help")
	}
	keep := R
	defer func() { R = keep }()
	ev := levelPlayer(3)
	for _, second := range []int{2, 3} {
		for _, help := range []int{0, 1, 2, 3} {
			R.SecondShells, R.Help = second, help
			fmt.Printf("second %d help %d\n  even  %v\n", second, help, series(t, ev, ev, 200, 900, false))
			fmt.Printf("  gentle %v\n", series(t, ev, levelPlayer(1), 100, 700, false))
		}
	}
}

package market

import (
	"os"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/table"
)

// The balance simulation: whole games between tablet seats. It prints the numbers the design asks for and
// fails when the first seat or one set wins too often.

type result struct {
	turns, rounds int
	early         bool // ended before the last season: one seat left
	leaderWon     bool // the richest seat when the last season began won
	won           int
	sets          []int // the whole sets of the winner at the end
}

func seats(levels ...int) []table.Player {
	ps := make([]table.Player, len(levels))
	for i, l := range levels {
		ps[i] = table.Player{Colour: i, Tablet: l > 0, Level: l}
	}
	return ps
}

// simulate plays one game of tablet seats to its end.
func simulate(t testing.TB, seed uint64, ps []table.Player, length string) result {
	t.Helper()
	g, err := start(options{Mode: modeHere, Players: ps, Dice: table.DiceTablet, Length: length}, kit.Rand(seed, 7))
	if err != nil {
		t.Fatal(err)
	}
	r := result{won: -1}
	leader := -1
	last := (g.seasons() - 1) * roundsPer
	for n := 0; g.Phase != phOver; n++ {
		if n > 20000 {
			t.Fatalf("seed %d: the game does not end", seed)
		}
		if g.Phase == phRoll && g.Offer == nil {
			r.turns++
		}
		if leader < 0 && g.Round >= last {
			leader = g.rank()[0]
		}
		g.play()
		if err := g.checkState(); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
	}
	r.rounds = g.Round
	r.early = g.Round < g.seasons()*roundsPer
	r.won = g.Won
	r.leaderWon = leader == g.Won
	for k := range Goods {
		if g.whole(k) == g.Won {
			r.sets = append(r.sets, k)
		}
	}
	return r
}

func TestBalance(t *testing.T) {
	old := table.Pause
	table.Pause = 0
	defer func() { table.Pause = old }()
	// Two seats always play 400 games a setting: the first-seat check needs them. Three and four seats play
	// 100 in a plain run and 400 with MARKET_BALANCE=full (about four minutes in all).
	many, few := 400, 100
	if os.Getenv("MARKET_BALANCE") == "full" {
		few = 400
	} else if testing.Short() {
		many, few = 60, 60
	}
	setWins := make([]int, Goods)
	total := 0
	for _, length := range []string{"short", "normal", "long"} {
		for n := 2; n <= 4; n++ {
			games := few
			if n == 2 {
				games = many
			}
			lv := make([]int, n)
			for i := range lv {
				lv[i] = 2
			}
			turns, rounds, early, leader, first := 0, 0, 0, 0, 0
			maxTurns := 0
			for seed := range games {
				r := simulate(t, uint64(seed+1000*n), seats(lv...), length)
				turns += r.turns
				maxTurns = max(maxTurns, r.turns)
				rounds += r.rounds
				if r.early {
					early++
				}
				if r.leaderWon {
					leader++
				}
				if r.won == 0 {
					first++
				}
				if len(r.sets) == 1 {
					setWins[r.sets[0]]++
				}
				total++
			}
			t.Logf("%-6s %d seats: %5.1f turns (most %d), %5.1f rounds, %3.0f %% ended early, leader of the last season won %3.0f %%, first seat won %3.0f %%",
				length, n, float64(turns)/float64(games), maxTurns, float64(rounds)/float64(games),
				100*float64(early)/float64(games), 100*float64(leader)/float64(games), 100*float64(first)/float64(games))
			if n == 2 && float64(first)/float64(games) >= 0.55 {
				t.Errorf("%s, two seats: the first seat wins %d of %d games", length, first, games)
			}
		}
	}
	for k := range Goods {
		share := float64(setWins[k]) / float64(total)
		t.Logf("%-6s as the winner's only whole set: %4.1f %% of games", goods[k].Name, 100*share)
		if share > 0.40 {
			t.Errorf("the %s set alone wins %.0f %% of games", goods[k].Name, 100*share)
		}
	}
}

// Level 3 beats level 1 in more than 65 % of two-seat games over 500 seeds. Each level takes the first seat
// in half of the games.
func TestLevels(t *testing.T) {
	old := table.Pause
	table.Pause = 0
	defer func() { table.Pause = old }()
	for _, pair := range [][2]int{{3, 1}, {3, 2}, {2, 1}} {
		wins := 0
		for seed := range 500 {
			a, b := pair[0], pair[1]
			me := 0
			if seed%2 == 1 {
				a, b, me = b, a, 1
			}
			if r := simulate(t, uint64(seed), seats(a, b), "normal"); r.won == me {
				wins++
			}
		}
		t.Logf("level %d against level %d: %d of 500 (%.1f %%)", pair[0], pair[1], wins, float64(wins)/5)
		if pair == [2]int{3, 1} && wins*100 <= 65*500 {
			t.Errorf("level 3 beats level 1 in only %d of 500 games", wins)
		}
	}
}

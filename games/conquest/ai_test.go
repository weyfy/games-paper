package conquest

import (
	"encoding/json"
	"math/rand/v2"
	"testing"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/table"
)

// randomPosition: 2 to 4 seats, some of them tablet seats at random levels, regions and armies at random, a
// random round, the turn of a tablet seat in its place or attack phase.
func randomPosition(t *testing.T, rnd *rand.Rand) *state {
	t.Helper()
	n := 2 + rnd.IntN(3)
	ps := table.Defaults(n)
	for i := range ps {
		if i == 0 || rnd.IntN(2) == 0 {
			ps[i].Tablet, ps[i].Level = true, 1+rnd.IntN(3)
		}
	}
	dice := []string{"real", "tablet"}[rnd.IntN(2)]
	length := []string{"short", "normal"}[rnd.IntN(2)]
	g := mustNew(t, options{Mode: modeHere, Players: ps, Dice: dice, Length: length})
	g.rnd = rnd
	for i := range N {
		g.Owner[i] = rnd.IntN(n)
		g.Armies[i] = 1 + rnd.IntN([]int{3, 10, 40}[rnd.IntN(3)])
	}
	out := make([]bool, n)
	for s := 1; s < n; s++ { // now and then a seat is out (never seats 0 and 1)
		out[s] = s > 1 && rnd.IntN(6) == 0
	}
	for i := range N {
		for out[g.Owner[i]] {
			g.Owner[i] = rnd.IntN(n)
		}
	}
	for s, r := range rnd.Perm(N)[:n] { // every seat in play holds a region
		if !out[s] {
			g.Owner[r] = s
		}
	}
	for s := range n {
		g.Ps[s].Out = g.regionsOf(s) == 0
	}
	g.Round = 1 + rnd.IntN(lengths[length].Rounds)
	g.beginTurn(0)
	if rnd.IntN(2) == 0 {
		g.Phase, g.Left = phAttack, 0
	}
	if err := g.checkState(); err != nil {
		t.Fatalf("a random position fails its check: %v", err)
	}
	return g
}

// The tablet never makes a step the rules refuse, in many random positions, at every level.
func TestTabletNeverIllegal(t *testing.T) {
	rnd := kit.Rand(5, 6)
	for k := range 3000 {
		g := randomPosition(t, rnd)
		s, turn, throws := 0, g.Turn, 0
		for step := 0; g.due() == s && g.Turn == turn && g.Phase != phOver; step++ {
			if step > maxSteps {
				t.Fatalf("position %d: the turn of the tablet takes more than %d steps", k, maxSteps)
			}
			a := g.decide(s, throws)
			if a.Attack != nil {
				throws++
			}
			if err := g.act(s, a); err != nil {
				raw, _ := json.Marshal(a)
				t.Fatalf("position %d, level %d: the tablet's step %s is refused: %v", k, g.Ps[s].Level, raw, err)
			}
			g.Moves++
		}
		if throws > maxThrows {
			t.Fatalf("position %d: %d throws", k, throws)
		}
		if err := g.checkState(); err != nil {
			t.Fatalf("position %d: after the tablet's turn the game fails its check: %v", k, err)
		}
		if err := CheckView(mustJSON(g.View())); err != nil {
			t.Fatalf("position %d: after the tablet's turn the view fails: %v", k, err)
		}
	}
}

// play: the whole turn, its log lines, and the hand-over to a person who must type a throw.
func TestTabletPlays(t *testing.T) {
	rnd := kit.Rand(7, 8)
	for k := range 1000 {
		g := randomPosition(t, rnd)
		before, turn := g.Moves, g.Turn
		g.play()
		if g.Moves == before {
			t.Fatalf("position %d: the tablet did nothing", k)
		}
		if g.Phase != phOver && g.Turn == turn && g.Fight == nil {
			t.Fatalf("position %d: the tablet stopped in its own turn", k)
		}
		if g.Fight != nil && g.Ps[g.due()].Tablet {
			t.Fatalf("position %d: a battle waits for a tablet seat", k)
		}
		if err := g.checkState(); err != nil {
			t.Fatalf("position %d: %v", k, err)
		}
		if err := CheckView(mustJSON(g.View())); err != nil {
			t.Fatalf("position %d: %v", k, err)
		}
	}
}

// tabletGame plays a whole game of tablet seats at levels lv; it gives the game and its count of turns.
func tabletGame(t *testing.T, lv []int, length string, seed uint64) (*state, int) {
	t.Helper()
	ps := table.Defaults(len(lv))
	for i := range ps {
		ps[i].Tablet, ps[i].Level = true, lv[i]
	}
	g := mustNew(t, options{Mode: modeHere, Players: ps, Dice: "tablet", Length: length})
	g.rnd = kit.Rand(seed, 11)
	turns := 0
	for g.Phase != phOver {
		if turns > len(lv)*maxRounds+1 {
			t.Fatalf("seed %d: no end after %d turns", seed, turns)
		}
		g.play()
		turns++
	}
	return g, turns
}

// Level 3 beats level 1 in at least 80 of 100 games of two, each level half the games first.
func TestStrength(t *testing.T) {
	wins := 0
	for seed := range 100 {
		lv, strong := []int{3, 1}, 0
		if seed%2 == 1 {
			lv, strong = []int{1, 3}, 1
		}
		g, _ := tabletGame(t, lv, "normal", uint64(seed))
		if !g.Tie && g.Won == strong {
			wins++
		}
	}
	t.Logf("level 3 beat level 1 in %d of 100 games", wins)
	if wins < 80 {
		t.Errorf("level 3 beat level 1 in %d of 100 games; want 80 or more", wins)
	}
}

// One whole game of two tablet players, to its end; the length in turns goes to the report.
func TestWholeGame(t *testing.T) {
	for _, length := range []string{"normal", "short"} {
		g, turns := tabletGame(t, []int{2, 3}, length, 42)
		if over, _ := g.Outcome(); !over {
			t.Fatal("not over")
		}
		t.Logf("%s game, level 2 against level 3: %d turns, %d rounds, ended by %q, seat %d won, tie %v",
			length, turns, g.Round, g.Why, g.Won, g.Tie)
	}
}

// The tablet's turn is capped by counts: at most maxSteps steps and maxThrows battles. The slowest turn here is
// logged for the report; the count cap, not the clock, is what the code keeps.
func TestTabletWork(t *testing.T) {
	rnd := kit.Rand(13, 14)
	var slowest time.Duration
	most := 0
	for range 2000 {
		g := randomPosition(t, rnd)
		before := g.Moves
		t0 := time.Now()
		g.play()
		if d := time.Since(t0); d > slowest {
			slowest = d
		}
		if steps := g.Moves - before; steps > most {
			most = steps
		}
	}
	t.Logf("slowest tablet turn %v, most steps in a turn %d (cap %d)", slowest, most, maxSteps)
	if most > maxSteps {
		t.Errorf("a turn of %d steps; the cap is %d", most, maxSteps)
	}
}

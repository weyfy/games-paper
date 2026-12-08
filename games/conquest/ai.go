package conquest

import (
	"context"
	"fmt"
	"strings"

	"gamespaper/kit/table"
)

// The tablet plays a whole turn at once, after one pause so people can follow: place, battles, one move. Its
// work is capped by counts, never by the clock: at most maxSteps steps in a turn, at most maxThrows battles, and
// each step looks at every region and its neighbours once.
//
// Level 1 (Gentle) puts its armies on one border region at random and attacks a few times where it has more.
// Level 2 (Fair) builds where its chance is best and attacks while the chance of taking the region is good;
// it moves its idle armies to the border. Level 3 (Strong) also weighs the isles: it goes for regions that
// complete an isle or break one, guards the harbours of its own isles and finishes a seat that is nearly out.

const (
	maxSteps  = 400
	maxThrows = 80
)

type style struct {
	throws int     // the most throws in a turn
	need   float64 // the chance of taking a region below which it stops (level 1: the share of armies)
	isles  bool    // weighs the isles
	move   bool    // moves its idle armies to the border
}

var styles = [table.Levels + 1]style{
	{},
	{throws: 4, need: 0},
	{throws: maxThrows, need: 0.6, move: true},
	{throws: maxThrows, need: 0.5, isles: true, move: true},
}

// Think plays the seat the game waits for when the tablet holds it.
func (g *state) Think() func(ctx context.Context) func() {
	s := g.due()
	if s < 0 || !g.Ps[s].Tablet {
		return nil
	}
	n := g.Moves
	return func(ctx context.Context) func() {
		if !table.Wait(ctx) {
			return nil
		}
		return func() {
			if g.Moves == n {
				g.play()
			}
		}
	}
}

// play does tablet steps until a person must act, the game ends, or another seat's turn begins.
func (g *state) play() {
	s := g.due()
	if s < 0 || !g.Ps[s].Tablet {
		return
	}
	turn := g.Turn
	g.quiet, g.tally = true, tally{}
	placed := map[int]int{}
	throws := 0
	for range maxSteps {
		t := g.due()
		if t != s || g.Turn != turn || g.Phase == phOver {
			break
		}
		a := g.decide(s, throws)
		if a.Place != nil {
			placed[a.Place.At] += a.Place.N
		}
		if a.Attack != nil {
			throws++
		}
		if a.Move != nil || a.End {
			g.quiet = false
			g.report(s, placed)
			placed = nil
		}
		if err := g.act(s, a); err != nil {
			// Never seen in the tests (ai_test.go); a step that the rules refuse ends the turn.
			a = action{End: true}
			if err := g.act(s, a); err != nil {
				break
			}
		}
		g.Moves = min(g.Moves+1, maxMoves)
	}
	if g.quiet {
		g.quiet = false
		if placed != nil {
			g.report(s, placed)
		}
	}
}

// report writes the tablet's turn in one or two lines: what it placed, and its battles.
func (g *state) report(s int, placed map[int]int) {
	if len(placed) > 0 {
		parts := []string{}
		total := 0
		for i := range N {
			if placed[i] > 0 {
				parts = append(parts, fmt.Sprintf("%d on %s", placed[i], Regions[i].Name))
				total += placed[i]
			}
		}
		if len(parts) > 2 { // more regions: their count, so that the line stays short
			g.say(fmt.Sprintf("%s placed %s on %d regions.", table.Name(s), plural(total, "army", "armies"), len(parts)))
		} else {
			g.say(fmt.Sprintf("%s placed %s: %s.", table.Name(s), plural(total, "army", "armies"), strings.Join(parts, ", ")))
		}
	}
	t := g.tally
	if t.throws == 0 {
		return
	}
	line := fmt.Sprintf("%s threw %s, lost %d and took %d armies", table.Name(s), plural(t.throws, "time", "times"), t.lost, t.killed)
	switch len(t.took) {
	case 0:
	case 1:
		line += ", and took " + Regions[t.took[0]].Name
	case 2:
		line += ", and took " + Regions[t.took[0]].Name + " and " + Regions[t.took[1]].Name
	default: // more regions: their count, so that the line stays short
		line += fmt.Sprintf(", and took %d regions", len(t.took))
	}
	g.say(line + ".")
	g.tally = tally{}
}

// decide gives the next step of tablet seat s; throws counts its battles in this turn.
func (g *state) decide(s, throws int) action {
	st := styles[g.Ps[s].Level]
	switch {
	case g.Phase == phPlace:
		at := g.placeAt(s, st)
		if g.room(at) == 0 { // a full region: the first own region with room (never seen in play)
			for r := range N {
				if g.Owner[r] == s && g.room(r) > 0 {
					at = r
					break
				}
			}
		}
		return action{Place: &placeAct{At: at, N: max(1, min(g.Left, g.room(at)))}}
	case throws < st.throws:
		if from, to, ok := g.pickAttack(s, st); ok {
			return action{Attack: &attackAct{From: from, To: to, Dice: min(MaxAttack, g.Armies[from]-1)}}
		}
	}
	if st.move {
		if from, to, n, ok := g.pickMove(s, st); ok {
			return action{Move: &moveAct{From: from, To: to, N: n}}
		}
	}
	return action{End: true}
}

// border tells whether region r of seat s has a neighbour of another seat.
func (g *state) border(r int) bool {
	for _, x := range Regions[r].Nb {
		if g.Owner[x] != g.Owner[r] {
			return true
		}
	}
	return false
}

// threat is the armies of other seats round region r.
func (g *state) threat(r int) int {
	t := 0
	for _, x := range Regions[r].Nb {
		if g.Owner[x] != g.Owner[r] {
			t += g.Armies[x]
		}
	}
	return t
}

// worth is what taking region t is worth to seat s at level style st (1 for any region).
func (g *state) worth(s, t int, st style) float64 {
	if !st.isles {
		return 1
	}
	k := Regions[t].Isle
	is := Isles[k]
	mine := 0
	for _, r := range is.Regions {
		if g.Owner[r] == s {
			mine++
		}
	}
	v := 1.0
	if mine == len(is.Regions)-1 {
		v += 1.5 * float64(is.Harbours) // completes the isle
	} else {
		v += float64(mine) / float64(len(is.Regions))
	}
	o := g.Owner[t]
	if g.isleOwner(k) == o {
		v += float64(is.Harbours) // breaks an isle of the other seat
	}
	if g.regionsOf(o) <= 2 {
		v += 3 // the seat is nearly out
	}
	return v
}

// placeAt chooses the region for all new armies.
func (g *state) placeAt(s int, st style) int {
	best, bestV := -1, -1.0
	var mine []int
	for r := range N {
		if g.Owner[r] != s || !g.border(r) {
			continue
		}
		mine = append(mine, r)
		if g.Ps[s].Level == 1 {
			continue
		}
		a := g.Armies[r] + g.Left
		for _, t := range Regions[r].Nb {
			if g.Owner[t] == s {
				continue
			}
			v := winChance(a, g.Armies[t]) * g.worth(s, t, st)
			if v > bestV {
				best, bestV = r, v
			}
		}
		if st.isles {
			// A harbour of an own whole isle under threat: hold it.
			k := Regions[r].Isle
			if g.isleOwner(k) == s {
				if v := float64(g.threat(r)-g.Armies[r]) / 4; v > bestV {
					best, bestV = r, v
				}
			}
		}
	}
	if best >= 0 {
		return best
	}
	if len(mine) > 0 {
		return mine[g.rnd.IntN(len(mine))]
	}
	for r := range N { // no border: never happens with two seats in play
		if g.Owner[r] == s {
			return r
		}
	}
	return 0
}

// pickAttack chooses a battle, or none.
func (g *state) pickAttack(s int, st style) (from, to int, ok bool) {
	if g.Ps[s].Level == 1 {
		var opts [][2]int
		for r := range N {
			if g.Owner[r] != s || g.Armies[r] < 3 {
				continue
			}
			for _, t := range Regions[r].Nb {
				if g.Owner[t] != s && g.Armies[t] < g.Armies[r] {
					opts = append(opts, [2]int{r, t})
				}
			}
		}
		if len(opts) == 0 {
			return 0, 0, false
		}
		o := opts[g.rnd.IntN(len(opts))]
		return o[0], o[1], true
	}
	bestV := -1.0
	for r := range N {
		if g.Owner[r] != s || g.Armies[r] < 2 {
			continue
		}
		for _, t := range Regions[r].Nb {
			if g.Owner[t] == s {
				continue
			}
			p := winChance(g.Armies[r], g.Armies[t])
			if p < st.need {
				continue
			}
			if v := p * g.worth(s, t, st); v > bestV {
				from, to, bestV, ok = r, t, v, true
			}
		}
	}
	return from, to, ok
}

// pickMove brings the most armies that stand idle inland to the border region under the most threat that they
// can reach.
func (g *state) pickMove(s int, st style) (from, to, n int, ok bool) {
	from = -1
	for r := range N {
		if g.Owner[r] == s && g.Armies[r] > 1 && !g.border(r) && (from < 0 || g.Armies[r] > g.Armies[from]) {
			from = r
		}
	}
	if from < 0 {
		return 0, 0, 0, false
	}
	to, bestT := -1, -1
	for r := range N {
		if g.Owner[r] != s || !g.border(r) || !g.joined(s, from, r) {
			continue
		}
		t := g.threat(r) - g.Armies[r]
		if st.isles && g.isleOwner(Regions[r].Isle) == s {
			t += 3
		}
		if t > bestT {
			to, bestT = r, t
		}
	}
	if to < 0 {
		return 0, 0, 0, false
	}
	return from, to, g.Armies[from] - 1, true
}

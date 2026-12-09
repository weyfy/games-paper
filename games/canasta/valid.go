package canasta

import (
	"errors"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.Check(levels, false); err != nil {
		return nil, err
	}
	if err := g.valid(); err != nil {
		return nil, err
	}
	g.rnd = cards.Reseed()
	return g, nil
}

var errSave = errors.New("bad save")

const maxHands = 10_000

// valid tests a loaded game: every number and length in range; the list row by row (each total the sum of its
// lines, the bonuses as the rules give them); the 108 cards each exactly once across hands, stock, pile, melds
// and red threes; each meld by the meld rules, one of each rank a side; the red threes laid out, none in a
// hand, one in the pile only as turned up at the start; the step's fields as the steps leave them.
func (g *state) valid() error {
	if !goalOK(g.Goal) || len(g.List) > maxHands || g.Dealer < 0 || g.Dealer > 1 || g.Turn < 0 || g.Turn > 1 {
		return errSave
	}
	count := g.Step == stepCount
	if !count && g.Step != stepDraw && g.Step != stepMeld || count && len(g.List) == 0 {
		return errSave
	}
	before := g.List
	if count {
		before = g.List[:len(g.List)-1]
	}
	if g.Dealer != 1-len(before)%2 {
		return errSave
	}
	// The game score after every row stays within the bound of the view (maxPoints), both ways: a save of
	// thousands of hands lost would else give a view the page's check refuses.
	var run [2]int
	for _, r := range g.List {
		if err := rowOK(r); err != nil {
			return err
		}
		for p := range 2 {
			run[p] += r.T[p].Total
			if run[p] < -maxPoints || run[p] > maxPoints {
				return errSave
			}
		}
	}
	sc := g.score()
	reached := sc[0] >= g.Goal || sc[1] >= g.Goal
	if g.Over != (count && reached) || !count && reached {
		return errSave
	}
	if count {
		prev := [2]int{sc[0] - g.List[len(g.List)-1].T[0].Total, sc[1] - g.List[len(g.List)-1].T[1].Total}
		if prev[0] >= g.Goal || prev[1] >= g.Goal {
			return errSave // the game ended before this hand
		}
	}
	if !count && g.Ready != [2]bool{} || g.Mode != cards.Linked && g.Ready[1] || !g.Over && g.Again != [2]bool{} {
		return errSave
	}
	if g.Hands[0] == nil || g.Hands[1] == nil || g.Stock == nil || g.Pile == nil || g.Got == nil ||
		g.Melds[0] == nil || g.Melds[1] == nil || g.Red[0] == nil || g.Red[1] == nil {
		return errSave
	}
	if err := checkPack(g.Hands[0], g.Hands[1], g.Stock, g.Pile, meldCards(g.Melds[0]), meldCards(g.Melds[1]),
		g.Red[0], g.Red[1]); err != nil {
		return errSave
	}
	for _, n := range g.Note {
		if cards.CheckText(n) != nil {
			return errSave
		}
	}
	for p := range 2 {
		if err := g.sideOK(p, count); err != nil {
			return err
		}
	}
	if err := g.pileOK(); err != nil {
		return err
	}
	return g.stepOK(count)
}

// rowOK: one row of the list.
func rowOK(r row) error {
	if r.Out < -1 || r.Out > 1 || (r.End == endStock) != (r.Out < 0) || r.End != endStock && r.End != endOut && r.End != endConcealed {
		return errSave
	}
	if r.T[0].Red+r.T[1].Red > 4 {
		return errSave
	}
	for p := range 2 {
		c := r.T[p]
		want := 0
		if r.Out == p {
			want = 100
			if r.End == endConcealed {
				want = 200
			}
		}
		if !countOK(c) || c.Out != want {
			return errSave
		}
		// The side that went out had two canastas; a side with a canasta has melded, and red threes count
		// as a minus only without a meld.
		if r.Out == p && c.Natural+c.Mixed < 2 || c.RedPts < 0 && (c.Natural+c.Mixed > 0 || c.Melded > 0) {
			return errSave
		}
	}
	return nil
}

// sideOK: one side's hand, melds and red threes.
func (g *state) sideOK(p int, count bool) error {
	for _, c := range g.Hands[p] {
		if c.red3() {
			return errSave
		}
	}
	for _, c := range g.Red[p] {
		if !c.red3() {
			return errSave
		}
	}
	seen := map[int]bool{}
	for _, m := range g.Melds[p] {
		if seen[m.K] || checkMeld(m) != nil {
			return errSave
		}
		seen[m.K] = true
		// Black threes are laid only by a player who goes out: the hand is over and this side went out, or the
		// player on turn holds one card left to discard and has the two canastas to go out with it.
		goingOut := g.Step == stepMeld && p == g.Turn && len(g.Hands[p]) == 1 && canastas(g.Melds[p]) >= 2
		if m.K == kThree && !(count && g.List[len(g.List)-1].Out == p) && !goingOut {
			return errSave
		}
	}
	if g.Down[p] && len(g.Melds[p]) == 0 {
		return errSave
	}
	if !count && (p != g.Turn || g.Step == stepDraw) && g.Down[p] != (len(g.Melds[p]) > 0) {
		return errSave
	}
	return nil
}

// pileOK: a red three lies in the pile only in the stack turned up at the start, under the first card that
// is neither wild nor a red three; the stock is not empty while that stack still waits for its card.
func (g *state) pileOK() error {
	for i, c := range g.Pile {
		if !c.red3() {
			continue
		}
		for _, d := range g.Pile[:i+1] {
			if !d.wild() && !d.red3() {
				return errSave
			}
		}
	}
	if n := len(g.Pile); n > 0 && g.Pile[n-1].red3() {
		return errSave
	}
	return nil
}

// stepOK: the fields of the step now.
func (g *state) stepOK(count bool) error {
	p, o := g.Turn, 1-g.Turn
	switch {
	case count:
		r := g.List[len(g.List)-1]
		if g.Took || len(g.Got) > 0 {
			return errSave
		}
		if r.Out >= 0 && len(g.Hands[r.Out]) != 0 || r.Out < 0 && (len(g.Hands[0]) == 0 || len(g.Hands[1]) == 0) {
			return errSave
		}
		// The count holds the cards as they lie.
		for q := range 2 {
			c := g.countSide(q, r)
			if c != r.T[q] {
				return errSave
			}
		}
		return nil
	case g.Step == stepDraw:
		if g.Took || len(g.Got) > 0 || len(g.Pile) == 0 || len(g.Hands[p]) == 0 {
			return errSave
		}
	case g.Step == stepMeld:
		if g.Took != (len(g.Pile) == 0) || len(g.Hands[p]) == 0 || !hasAll(g.Hands[p], g.Got) {
			return errSave
		}
		if len(g.Hands[p]) == 1 && canastas(g.Melds[p]) < 2 {
			return errSave
		}
	}
	if len(g.Hands[o]) == 0 {
		return errSave
	}
	return nil
}

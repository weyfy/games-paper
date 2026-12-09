package mystery

import (
	"errors"
	"slices"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

var errSave = errors.New("bad save")

// load reads a save. It trusts nothing: the deal must hold every card once, and the log is played again from
// the deal with every rule checked, so the state of play is rebuilt and never read from the file.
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

func (g *state) valid() error {
	if (g.Places != 3 && g.Places != 4) || g.Start < 0 || g.Start >= g.Places || len(g.Hands) != g.Places {
		return errSave
	}
	if g.Mode == cards.Linked && g.Again[0] && g.Again[1] {
		return errSave
	}
	seen := [nCards]bool{}
	take := func(c int) bool {
		if !validCard(c) || seen[c] {
			return false
		}
		seen[c] = true
		return true
	}
	h := handSize(g.Places)
	for _, hand := range g.Hands {
		if len(hand) != h || !slices.IsSorted(hand) {
			return errSave
		}
		for _, c := range hand {
			if !take(c) {
				return errSave
			}
		}
	}
	if len(g.Open) != openCount(g.Places) || !slices.IsSorted(g.Open) {
		return errSave
	}
	for _, c := range g.Open {
		if !take(c) {
			return errSave
		}
	}
	for k, c := range g.Key {
		if !take(c) || kindOf(c) != k {
			return errSave
		}
	}
	for s := range g.Sheets {
		if len(g.Sheets[s]) != nCards*g.Places {
			return errSave
		}
		for _, m := range g.Sheets[s] {
			if m < 0 || m > 3 {
				return errSave
			}
		}
	}
	if g.Log == nil || len(g.Log) > tide*g.Places {
		return errSave
	}
	g.reset()
	for i, e := range g.Log {
		if g.over() {
			return errSave
		}
		var err error
		if e.question() {
			err = g.checkAsk(e, i == len(g.Log)-1)
		} else {
			err = g.checkGuess(e)
		}
		if err != nil {
			return errSave
		}
		g.play(e)
	}
	if (g.Again[0] || g.Again[1]) && !g.over() {
		return errSave
	}
	return nil
}

package crosstiles

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// action is one step of a player. Exactly one field names the step.
type action struct {
	Put     *putAct `json:"put"`     // put a rack tile on a square (not laid yet)
	Back    *int    `json:"back"`    // take the tile put on this square back to the rack
	Clear   bool    `json:"clear"`   // take all tiles put this turn back
	Lay     bool    `json:"lay"`     // lay the tiles put this turn: the move counts
	Swap    []int   `json:"swap"`    // swap the rack tiles at these places
	Pass    bool    `json:"pass"`    // pass the turn
	Shuffle bool    `json:"shuffle"` // shuffle the own rack
	Show    bool    `json:"show"`    // one tablet for two: show the rack after the hand over
	Again   bool    `json:"again"`   // a new game, once this one is over
}

// putAct: the rack place of a tile, the square, and for a blank its letter (as text, one letter).
type putAct struct {
	Tile   int    `json:"tile"`
	Sq     int    `json:"sq"`
	Letter string `json:"letter"`
}

var (
	errWait   = errors.New("Wait for your turn.")
	errOver   = errors.New("The game is over.")
	errAction = errors.New("unknown action")
	errCover  = errors.New("Tap to show your tiles first.")
)

func (g *state) Act(raw json.RawMessage) error { return g.ActFor(0, raw) }

// actor: the seat a step of device seat acts for: on one tablet for two, the seat on turn.
func (g *state) actor(seat int) int {
	if g.Mode == cards.Same {
		return g.Turn
	}
	return seat
}

func (g *state) ActFor(seat int, raw json.RawMessage) error {
	if err := g.Seat(seat); err != nil {
		return err
	}
	var a action
	if err := kit.Decode(raw, &a); err != nil {
		return errAction
	}
	if !cards.One(a.Put != nil, a.Back != nil, a.Clear, a.Lay, a.Swap != nil, a.Pass, a.Shuffle, a.Show, a.Again) {
		return errAction
	}
	if a.Again {
		if !g.Over {
			return kit.Errorf("The game is not over.")
		}
		if g.WantAgain(seat) {
			g.start(true)
		}
		return nil
	}
	if g.Over {
		return errOver
	}
	s := g.actor(seat)
	if a.Shuffle { // a seat may sort its own rack while it waits
		if g.Mode == cards.Same && g.Cover {
			return errCover
		}
		g.shuffle(s)
		return nil
	}
	if s != g.Turn {
		return errWait
	}
	if a.Show {
		if g.Mode != cards.Same {
			return errAction
		}
		g.Cover = false
		return nil
	}
	if g.Mode == cards.Same && g.Cover {
		return errCover
	}
	if err := g.step(s, a); err != nil {
		return err
	}
	g.Moves++
	return nil
}

// step applies a step of the seat on turn, or says why it can not be done.
func (g *state) step(s int, a action) error {
	switch {
	case a.Put != nil:
		return g.putTile(s, *a.Put)
	case a.Back != nil:
		i := slices.IndexFunc(g.Pend[s], func(p pend) bool { return p.Sq == *a.Back })
		if i < 0 {
			return kit.Errorf("No tile of yours waits on that square.")
		}
		g.Pend[s] = slices.Delete(g.Pend[s], i, i+1)
		return nil
	case a.Clear:
		g.clearPend(s)
		return nil
	case a.Lay:
		r, why := g.judge(g.puts(s))
		if why != "" {
			return errors.New(why) // the helper's notice shows it on the tablet that tried; the game stays as it was
		}
		g.lay(s, r)
		return nil
	case a.Swap != nil:
		if why := g.whySwap(s, a.Swap); why != "" {
			return errors.New(why)
		}
		g.swap(s, a.Swap)
		return nil
	case a.Pass:
		g.pass(s)
		return nil
	}
	return errAction
}

// putTile puts rack tile p.Tile on square p.Sq, with the letter for a blank.
func (g *state) putTile(s int, p putAct) error {
	if p.Tile < 0 || p.Tile >= len(g.Racks[s]) {
		return kit.Errorf("That tile is not on your rack.")
	}
	if slices.ContainsFunc(g.Pend[s], func(x pend) bool { return x.Tile == p.Tile }) {
		return kit.Errorf("That tile is on the board already.")
	}
	if p.Sq < 0 || p.Sq >= N {
		return kit.Errorf("There is no such square.")
	}
	if g.Board.filled(p.Sq) || slices.ContainsFunc(g.Pend[s], func(x pend) bool { return x.Sq == p.Sq }) {
		return kit.Errorf("That square is taken.")
	}
	l := g.Racks[s][p.Tile]
	if l == blankTile {
		rs := []rune(p.Letter)
		if len(p.Letter) > 8 || len(rs) != 1 || letterIndex(g.Lang, rs[0]) < 0 {
			return kit.Errorf("Choose a letter of the alphabet for the blank.")
		}
		l = letterIndex(g.Lang, rs[0])
	} else if p.Letter != "" {
		return kit.Errorf("Only a blank takes a letter.")
	}
	g.Pend[s] = append(g.Pend[s], pend{Tile: p.Tile, Sq: p.Sq, L: l})
	return nil
}

// whySwap: why seat s can not swap the tiles at these places now; "" when it can.
func (g *state) whySwap(s int, places []int) string {
	if len(g.Bag) < R.SwapMin {
		return fmt.Sprintf("A swap needs at least %d tiles in the bag.", R.SwapMin)
	}
	if len(places) == 0 || len(places) > R.Rack {
		return "Choose the tiles to swap."
	}
	seen := map[int]bool{}
	for _, i := range places {
		if i < 0 || i >= len(g.Racks[s]) || seen[i] {
			return "Choose tiles of your rack, each once."
		}
		seen[i] = true
	}
	return ""
}

// shuffle mixes seat s's rack; the tiles put on the board keep their places.
func (g *state) shuffle(s int) {
	perm := g.rnd.Perm(len(g.Racks[s]))
	rack := make([]int, len(perm))
	where := make([]int, len(perm)) // old place -> new place
	for to, from := range perm {
		rack[to] = g.Racks[s][from]
		where[from] = to
	}
	g.Racks[s] = rack
	for i := range g.Pend[s] {
		g.Pend[s][i].Tile = where[g.Pend[s][i].Tile]
	}
}

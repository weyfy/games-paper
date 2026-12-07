// Package shutbox is Shut the box, the old pub game with nine tiles and two dice. A player throws the dice and
// shuts open tiles that add up to the throw, then throws again, until no open tiles fit the throw. The tiles
// left open are the score: lower is better, and shutting every tile wins at once. Once 7, 8 and 9 are shut the
// player may throw one die. Alone a player tries for a low score; two to four players take one turn each and
// the lowest score wins. think.go holds the tablet player.
package shutbox

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"

	"gamespaper/games/dicecore"
	"gamespaper/kit"
	"gamespaper/kit/duo"
	"gamespaper/kit/table"
)

// Def lists the game.
func Def() kit.Def {
	return duo.Def(kit.Def{ID: "shutbox", Title: "Shut the box",
		Blurb: "Nine tiles, two dice: shut tiles that add up to the throw. Lowest score wins.",
		New:   newGame, Load: load,
		Ways: []string{kit.WayTablet, kit.WayTwo}}, link)
}

var spec = dicecore.Spec{Min: 1, Max: 4, Dice: 2}

// core is one position: what undo restores. Pos.Total is the sum of the open tiles; Pos.Last of a seat is its
// score once it has played (-1 before).
type core struct {
	dicecore.Pos
	Open int `json:"open"` // the open tiles of the seat on turn: bit f-1 for tile f
	Want int `json:"want"` // the dice a tablet seat asked a person to throw for it (with Ask), else 0
}

type state struct {
	dicecore.Setup
	Now core `json:"now"`
	dicecore.Undo[core]
	rnd *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	s, err := dicecore.NewSetup(raw, spec)
	if err != nil {
		return nil, err
	}
	g := &state{Setup: s, rnd: rnd}
	g.Now = core{Pos: dicecore.NewPos(len(s.Players)), Open: all}
	g.Now.Total = sumOf(all)
	g.Clear()
	return g, nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.Setup.Check(spec); err != nil {
		return nil, err
	}
	if g.Steps == nil || len(g.Steps) > dicecore.MaxUndo {
		return nil, kit.Errorf("bad undo steps")
	}
	for _, c := range append([]core{g.Now}, g.Steps...) {
		if err := g.check(c); err != nil {
			return nil, err
		}
	}
	g.rnd = table.Reseed(g.Now.Moves)
	return g, nil
}

func (g *state) check(c core) error {
	n := len(g.Players)
	if err := c.Pos.Check(n, 2); err != nil {
		return err
	}
	if c.Open < 0 || c.Open > all || c.Total != sumOf(c.Open) {
		return kit.Errorf("bad tiles")
	}
	if c.Ask != (c.Want != 0) || c.Want != 0 && (c.Want < 1 || c.Want > 2 || c.Want == 1 && !oneAllowed(c.Open)) {
		return kit.Errorf("bad position")
	}
	if c.Ask && !g.Tablet(c.Turn) {
		return kit.Errorf("bad position")
	}
	for i := range c.Score {
		if c.Last[i] != c.Score[i] && !(c.Last[i] == -1 && c.Score[i] == 0) || c.Last[i] > 45 || c.Turns[i] > 1 ||
			c.Turns[i] != 0 && c.Last[i] < 0 || c.Turns[i] == 0 && c.Last[i] >= 0 {
			return kit.Errorf("bad scores")
		}
		if !c.Over() && (i < c.Turn) != (c.Turns[i] == 1) {
			return kit.Errorf("bad scores")
		}
	}
	switch c.Phase {
	case dicecore.PhChoose:
		t := sum(c.Throw)
		if len(c.Throw) == 0 || c.Ask || len(fits(c.Open, t)) == 0 || len(c.Throw) == 1 && !oneAllowed(c.Open) {
			return kit.Errorf("bad throw")
		}
	case dicecore.PhThrow:
		if c.Open == 0 {
			return kit.Errorf("bad tiles")
		}
	}
	return nil
}

func sum(d []int) int {
	s := 0
	for _, x := range d {
		s += x
	}
	return s
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// target is the score to beat for the seat on turn: the lowest score so far, 0 when no seat has played.
func target(c core) int {
	t := 0
	for i, l := range c.Last {
		if i != c.Turn && l >= 0 && (t == 0 || l < t) {
			t = l
		}
	}
	return t
}

func (g *state) Act(raw json.RawMessage) error {
	key, v, err := dicecore.Read(raw, "enter", "roll", "one", "shut", "undo")
	if err != nil {
		return err
	}
	if err := g.May(g.Now.Pos, key); err != nil {
		return err
	}
	c := &g.Now
	switch key {
	case "undo":
		if err := dicecore.True(v); err != nil {
			return err
		}
		p, ok := g.Pop()
		if !ok {
			return kit.Errorf("nothing to undo")
		}
		g.Now = p
	case "enter", "roll", "one":
		if c.Phase != dicecore.PhThrow {
			return kit.Errorf("shut tiles first")
		}
		n, one := 2, oneAllowed(c.Open)
		if c.Ask {
			n, one = c.Want, false
		}
		d, err := g.Throw(key, v, n, one, g.rnd)
		if err != nil {
			return err
		}
		if key == "enter" {
			g.Push(*c)
		} else {
			g.Clear()
		}
		g.thrown(d)
	case "shut":
		xs, err := dicecore.Ints(v, 9)
		if err != nil || c.Phase != dicecore.PhChoose {
			return kit.Errorf("throw first")
		}
		s := 0
		for _, f := range xs {
			if f < 1 || f > 9 || s&(1<<(f-1)) != 0 || c.Open&(1<<(f-1)) == 0 {
				return kit.Errorf("choose open tiles")
			}
			s |= 1 << (f - 1)
		}
		if sumOf(s) != sum(c.Throw) {
			return kit.Errorf("the tiles must add up to %d", sum(c.Throw))
		}
		g.Push(*c)
		g.shut(s)
	}
	return nil
}

// thrown reads a throw.
func (g *state) thrown(d []int) {
	c := &g.Now
	c.Moves++
	c.Rolls++
	c.Ask, c.Want = false, 0
	c.Throw = d
	who := table.Name(c.Turn)
	t := sum(d)
	if len(fits(c.Open, t)) == 0 {
		c.Text = fmt.Sprintf("%s threw %s: nothing adds up to %d. Score %d.", who, dicecore.DiceText(d), t, c.Total)
		g.done()
		return
	}
	c.Phase = dicecore.PhChoose
	c.Text = fmt.Sprintf("%s threw %s: shut tiles that add up to %d.", who, dicecore.DiceText(d), t)
}

// shut shuts the tiles of s.
func (g *state) shut(s int) {
	c := &g.Now
	c.Open &^= s
	c.Total = sumOf(c.Open)
	c.Moves++
	c.Phase = dicecore.PhThrow
	who := table.Name(c.Turn)
	c.Text = fmt.Sprintf("%s shuts %s.", who, tileText(s))
	if c.Open == 0 {
		c.Text = fmt.Sprintf("%s shuts %s and the box!", who, tileText(s))
		g.done()
	}
}

func tileText(s int) string {
	var xs []int
	for f := 1; f <= 9; f++ {
		if s&(1<<(f-1)) != 0 {
			xs = append(xs, f)
		}
	}
	return dicecore.DiceText(xs)
}

// done ends the turn of the seat on turn with the open tiles as its score.
func (g *state) done() {
	c := &g.Now
	score := c.Total
	c.Write(score, score)
	n := len(c.Score)
	switch {
	case n == 1:
		c.End(0)
	case score == 0:
		c.End(c.Turn) // the box is shut: that wins at once
	case c.Turn == n-1:
		r := g.rank(*c)
		w := r[0]
		if c.Last[r[1]] == c.Last[w] {
			w = -1
		}
		c.End(w)
	default:
		t := c.Throw
		c.Next()
		c.Throw = t
		c.Open = all
		c.Total = sumOf(all)
		c.Want = 0
	}
}

// rank: seats that played by their score (lowest first), then the others.
func (g *state) rank(c core) []int {
	return dicecore.Rank(len(c.Score), func(a, b int) bool {
		la, lb := c.Last[a], c.Last[b]
		return la >= 0 && (lb < 0 || la < lb)
	})
}

// Think: the tablet's step for a tablet seat.
func (g *state) Think() func(ctx context.Context) func() {
	c := g.Now
	if !g.Thinks(c.Pos) {
		return nil
	}
	n := c.Moves
	level := g.Players[c.Turn].Level
	tg := target(c)
	return dicecore.Job(func(ctx context.Context) func() {
		var do func()
		switch {
		case c.Phase == dicecore.PhChoose:
			s := shutSet(level, c.Open, sum(c.Throw), tg)
			do = func() { g.shut(s) }
		default:
			k := 2
			if throwOne(level, c.Open, tg) {
				k = 1
			}
			if g.Real() {
				do = func() {
					g.Now.Ask, g.Now.Want = true, k
					g.Now.Moves++
					g.Now.Text = fmt.Sprintf("%s throws %s.", table.Name(g.Now.Turn), dicecore.Count(k))
				}
			} else {
				do = func() { g.thrown(dicecore.RollN(g.rnd, k)) }
			}
		}
		return func() {
			if g.Now.Moves != n || !g.Thinks(g.Now.Pos) {
				return
			}
			g.Clear()
			do()
		}
	})
}

type view struct {
	dicecore.View
	Open   []int `json:"open"`   // the open tiles of the seat on turn
	Sum    int   `json:"sum"`    // the throw to match, in the choose phase
	Target int   `json:"target"` // the score to beat, 0 when nobody has played
}

func (g *state) View() any {
	c := g.Now
	rank := g.rank(c)
	places := dicecore.Places(rank, func(a, b int) bool { return c.Last[a] == c.Last[b] })
	need := 2
	if c.Ask {
		need = c.Want
	}
	one := oneAllowed(c.Open)
	prompt := dicecore.Prompt(g.Setup, c.Pos, need, false)
	who := table.Name(c.Turn)
	if !c.Over() && !g.Tablet(c.Turn) {
		switch {
		case c.Phase == dicecore.PhChoose:
			prompt = fmt.Sprintf("%s: tap tiles that add up to %d.", who, sum(c.Throw))
		case one && g.Real():
			prompt = who + ": roll one die or two and tap the numbers."
		case one:
			prompt = who + ": roll one die or two."
		}
	}
	v := view{View: dicecore.Base(g.Setup, c.Pos, need, one, false, len(g.Steps) > 0, rank, places, prompt),
		Open: []int{}, Target: target(c)}
	for f := 1; f <= 9; f++ {
		if c.Open&(1<<(f-1)) != 0 {
			v.Open = append(v.Open, f)
		}
	}
	if c.Phase == dicecore.PhChoose {
		v.Sum = sum(c.Throw)
	}
	return v
}

// link: the game on two devices (kit/duo). Seat 0 throws first.
var link = duo.Entry{
	Two: duo.Pass("dice"),
	Turn: func(g kit.Game) int {
		s := g.(*state)
		if s.Now.Over() {
			return -1
		}
		return s.Now.Turn
	},
	Winner: func(g kit.Game) int { return g.(*state).Now.Won },
	Acts:   []string{"enter", "roll", "one", "shut"},
}

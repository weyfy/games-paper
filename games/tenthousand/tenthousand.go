// Package tenthousand is Ten thousand, the old dice game of pushing your luck with six dice. A player throws
// the dice, sets aside dice that score, and throws the rest again or stops and writes the turn's points. A
// throw that scores nothing loses the turn's points. When all six dice have scored, the player may throw all
// six again. The first to reach the goal gives everyone else one last turn; then the highest score wins.
// score.go holds the scoring table, think.go the tablet player.
package tenthousand

import (
	"context"
	"encoding/json"
	"fmt"
	"math/bits"
	"math/rand/v2"
	"slices"

	"gamespaper/games/dicecore"
	"gamespaper/kit"
	"gamespaper/kit/duo"
	"gamespaper/kit/table"
)

// Def lists the game.
func Def() kit.Def {
	return duo.Def(kit.Def{ID: "tenthousand", Title: "Ten thousand",
		Blurb: "Six dice: keep the ones and fives and throw on, or stop before you lose it all.",
		New:   newGame, Load: load,
		Ways: []string{kit.WayTablet, kit.WayTwo}}, link)
}

var spec = dicecore.Spec{Min: 2, Max: 4, Goals: []int{10000, 5000}, Dice: 6}

// core is one position: what undo restores.
type core struct {
	dicecore.Pos
	Left  int   `json:"left"`  // dice to throw next, 1..6
	Kept  []int `json:"kept"`  // the dice set aside in this turn since the last six were thrown
	Final int   `json:"final"` // the seat that reached the goal first, -1 before: then everyone else has one turn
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
	g.Now = core{Pos: dicecore.NewPos(len(s.Players)), Left: 6, Kept: []int{}, Final: -1}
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
	if err := c.Pos.Check(n, 6); err != nil {
		return err
	}
	if c.Left < 1 || c.Left > 6 || c.Kept == nil || len(c.Kept)+c.Left > 6 || c.Final < -1 || c.Final >= n {
		return kit.Errorf("bad dice")
	}
	if c.Total%step != 0 || c.Ask && !g.Tablet(c.Turn) {
		return kit.Errorf("bad position")
	}
	for _, d := range c.Kept {
		if d < 1 || d > 6 {
			return kit.Errorf("bad die")
		}
	}
	switch c.Phase {
	case dicecore.PhChoose:
		if len(c.Throw) != c.Left || !Scoring(countsOf(c.Throw)) || c.Ask {
			return kit.Errorf("bad throw")
		}
	case dicecore.PhThrow:
		if len(c.Throw) != 0 {
			return kit.Errorf("bad throw")
		}
	}
	for i := range c.Score {
		if c.Score[i] < 0 || c.Score[i]%step != 0 {
			return kit.Errorf("bad scores")
		}
	}
	return nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// mayStop: the seat on turn has set dice aside since its last throw and may write the points.
func mayStop(c core) bool { return c.Phase == dicecore.PhThrow && c.Total > 0 }

func (g *state) Act(raw json.RawMessage) error {
	key, v, err := dicecore.Read(raw, "enter", "roll", "keep", "bank", "undo")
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
		return nil
	case "enter", "roll":
		if c.Phase != dicecore.PhThrow || g.Tablet(c.Turn) && !c.Ask {
			return kit.Errorf("not the time to throw")
		}
		d, err := g.Throw(key, v, c.Left, false, g.rnd)
		if err != nil {
			return err
		}
		if key == "roll" {
			g.Clear()
		} else {
			g.Push(*c)
		}
		g.thrown(d)
	case "keep":
		xs, err := dicecore.Ints(v, 6)
		if err != nil {
			return err
		}
		m, err := maskOf(xs, len(c.Throw))
		if err != nil || c.Phase != dicecore.PhChoose {
			return kit.Errorf("choose dice of the throw")
		}
		if takes(c.Throw)[m] <= 0 {
			return kit.Errorf("every die you keep must score")
		}
		g.Push(*c)
		g.keep(m)
	case "bank":
		if err := dicecore.True(v); err != nil {
			return err
		}
		if !mayStop(*c) {
			return kit.Errorf("nothing to write yet")
		}
		g.Push(*c)
		g.bank()
	}
	return nil
}

func maskOf(xs []int, n int) (int, error) {
	m := 0
	for _, i := range xs {
		if i < 0 || i >= n || m&(1<<i) != 0 {
			return 0, kit.Errorf("bad die")
		}
		m |= 1 << i
	}
	if m == 0 {
		return 0, kit.Errorf("no dice")
	}
	return m, nil
}

// thrown reads a throw of c.Left dice.
func (g *state) thrown(d []int) {
	c := &g.Now
	c.Moves++
	c.Rolls++
	c.Ask = false
	who := table.Name(c.Turn)
	if !Scoring(countsOf(d)) {
		lost := c.Total
		c.Text = fmt.Sprintf("%s threw %s: nothing scores.", who, dicecore.DiceText(d))
		if lost > 0 {
			c.Text = fmt.Sprintf("%s threw %s: nothing scores, %d points lost.", who, dicecore.DiceText(d), lost)
		}
		c.Write(0, c.Score[c.Turn])
		g.next()
		return
	}
	c.Throw = d
	c.Phase = dicecore.PhChoose
	c.Text = fmt.Sprintf("%s threw %s.", who, dicecore.DiceText(d))
}

// keep sets the dice of mask aside.
func (g *state) keep(m int) {
	c := &g.Now
	pts := takes(c.Throw)[m]
	var kept []int
	for i, d := range c.Throw {
		if m&(1<<i) != 0 {
			kept = append(kept, d)
		}
	}
	slices.Sort(kept)
	c.Total += pts
	c.Kept = append(c.Kept, kept...)
	c.Left -= len(kept)
	c.Throw = []int{}
	c.Phase = dicecore.PhThrow
	c.Moves++
	who := table.Name(c.Turn)
	c.Text = fmt.Sprintf("%s keeps %s for %d. Turn: %d.", who, dicecore.DiceText(kept), pts, c.Total)
	if c.Left == 0 {
		c.Left = 6
		c.Kept = []int{}
		c.Text = fmt.Sprintf("%s keeps %s for %d. All six scored: turn %d, six dice again.", who, dicecore.DiceText(kept), pts, c.Total)
	}
}

// bank writes the turn's points.
func (g *state) bank() {
	c := &g.Now
	got := c.Total
	c.Write(got, c.Score[c.Turn]+got)
	c.Moves++
	who := table.Name(c.Turn)
	c.Text = fmt.Sprintf("%s writes %d: %d in all.", who, got, c.Score[c.Turn])
	if c.Final < 0 && c.Score[c.Turn] >= g.Goal {
		c.Final = c.Turn
		c.Text = fmt.Sprintf("%s reaches %d. Everyone else has one last turn.", who, c.Score[c.Turn])
	}
	g.next()
}

func (g *state) next() {
	c := &g.Now
	c.Next()
	c.Left, c.Kept = 6, []int{}
	if c.Final >= 0 && c.Turn == c.Final {
		r := g.rank(*c)
		w := r[0]
		if c.Score[r[1]] == c.Score[w] {
			w = -1
		}
		c.End(w)
	}
}

func (g *state) rank(c core) []int {
	return dicecore.Rank(len(c.Score), func(a, b int) bool { return c.Score[a] > c.Score[b] })
}

// need is what the seat on turn must reach in this turn to pass the leader in the last round, else 0.
func need(c core) int {
	if c.Final < 0 {
		return 0
	}
	top := 0
	for i, s := range c.Score {
		if i != c.Turn {
			top = max(top, s)
		}
	}
	return max(step, top-c.Score[c.Turn]+step)
}

// Think: the tablet's step for a tablet seat.
func (g *state) Think() func(ctx context.Context) func() {
	c := g.Now
	if !g.Thinks(c.Pos) {
		return nil
	}
	n := c.Moves
	s := situation{level: g.Players[c.Turn].Level, total: c.Total, n: c.Left, throw: slices.Clone(c.Throw), need: need(c)}
	return dicecore.Job(func(ctx context.Context) func() {
		var do func()
		switch {
		case c.Phase == dicecore.PhChoose:
			m := keepMask(s)
			do = func() { g.keep(m) }
		case mayStop(c) && stopNow(s):
			do = g.bank
		case g.Real():
			do = func() {
				on := map[bool]string{true: "throws.", false: "throws on."}[g.Now.Rolls == 0]
				g.Now.AskDice(fmt.Sprintf("%s %s", table.Name(g.Now.Turn), on))
			}
		default:
			do = func() { g.thrown(dicecore.RollN(g.rnd, g.Now.Left)) }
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

// view is the game's view: the common part (dicecore.View) and its own keys.
type view struct {
	dicecore.View
	Left  int   `json:"left"`
	Kept  []int `json:"kept"`
	Takes []int `json:"takes"` // the points of each subset of the throw by bit mask, -1: it does not score
	Final int   `json:"final"`
	Pass  int   `json:"pass"` // in the last round: the turn points that pass the leader
}

func (g *state) View() any {
	c := g.Now
	rank := g.rank(c)
	places := dicecore.Places(rank, func(a, b int) bool { return c.Score[a] == c.Score[b] })
	stop := mayStop(c)
	prompt := dicecore.Prompt(g.Setup, c.Pos, c.Left, stop)
	if c.Phase == dicecore.PhChoose && !g.Tablet(c.Turn) {
		prompt = table.Name(c.Turn) + ": tap the dice to keep, then Keep."
	}
	v := view{View: dicecore.Base(g.Setup, c.Pos, c.Left, false, stop, len(g.Steps) > 0, rank, places, prompt),
		Left: c.Left, Kept: c.Kept, Takes: []int{}, Final: c.Final, Pass: need(c)}
	if c.Phase == dicecore.PhChoose {
		v.Takes = takes(c.Throw)
	}
	return v
}

// link: the game on two devices (kit/duo). Seat 0 throws first.
var link = duo.Entry{
	Two: duo.Pass("dice", "goal"),
	Turn: func(g kit.Game) int {
		s := g.(*state)
		if s.Now.Over() {
			return -1
		}
		return s.Now.Turn
	},
	Winner: func(g kit.Game) int { return g.(*state).Now.Won },
	Acts:   []string{"enter", "roll", "keep", "bank"},
}

// onesIn counts the set bits (for tests).
func onesIn(m int) int { return bits.OnesCount(uint(m)) }

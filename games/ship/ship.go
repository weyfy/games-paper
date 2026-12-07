// Package ship is Ship, captain and crew, the old tavern dice game (also told as "Ship, captain, mate and
// crew"). A turn has up to three throws of five dice. A 6 is the ship, then a 5 the captain, then a 4 the crew:
// each is set aside as soon as it comes, in that order, several in one throw. With all three aboard, the two
// dice left are the cargo, their sum. With a throw left the player may keep the cargo or throw both cargo dice
// again. Without ship, captain and crew after three throws the cargo is 0. Each round every seat has one turn;
// the highest cargo wins the round, a tie at the top wins nothing. After the agreed rounds the most round wins
// win. think.go holds the tablet player.
package ship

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
	return duo.Def(kit.Def{ID: "ship", Title: "Ship, captain and crew",
		Blurb: "Five dice, three throws: find a 6, a 5 and a 4, then load the best cargo.",
		New:   newGame, Load: load,
		Ways: []string{kit.WayTablet, kit.WayTwo}}, link)
}

// Goal is the number of rounds.
var spec = dicecore.Spec{Min: 2, Max: 4, Goals: []int{5, 3, 9}, Dice: 5}

// core is one position: what undo restores. Pos.Score is the rounds won, Pos.Last the cargo of each seat's last
// turn, Pos.Total the cargo now (0 until all three are aboard).
type core struct {
	dicecore.Pos
	Kept  int   `json:"kept"`  // ship, captain and crew aboard: 0 to 3
	Round int   `json:"round"` // the round now, from 1
	Cargo []int `json:"cargo"` // per seat: its cargo in this round, -1 before its turn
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
	g.Now = core{Pos: dicecore.NewPos(len(s.Players)), Round: 1, Cargo: make([]int, len(s.Players))}
	for i := range g.Now.Cargo {
		g.Now.Cargo[i] = -1
	}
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
	if err := c.Pos.Check(n, 5); err != nil {
		return err
	}
	if c.Kept < 0 || c.Kept > 3 || c.Rolls > 3 || c.Round < 1 || c.Round > g.Goal || len(c.Cargo) != n {
		return kit.Errorf("bad turn")
	}
	if c.Phase == dicecore.PhChoose || c.Ask && !g.Tablet(c.Turn) {
		return kit.Errorf("bad position")
	}
	if !c.Over() && (c.Kept == 3) != (c.Total > 0) || c.Total > 12 || c.Kept < 3 && c.Total != 0 {
		return kit.Errorf("bad cargo")
	}
	if c.Rolls == 0 && (c.Kept != 0 || c.Total != 0) || c.Rolls == 3 && !c.Over() {
		return kit.Errorf("bad turn")
	}
	wins := 0
	for i := range c.Score {
		if c.Cargo[i] < -1 || c.Cargo[i] > 12 || c.Last[i] > 12 || c.Score[i] < 0 || c.Score[i] > g.Goal {
			return kit.Errorf("bad scores")
		}
		if !c.Over() && i == c.Turn && c.Cargo[i] != -1 {
			return kit.Errorf("bad scores")
		}
		wins += c.Score[i]
	}
	if wins > c.Round {
		return kit.Errorf("bad scores")
	}
	return nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// toThrow is the dice of the next throw: the five less those aboard, or the two cargo dice.
func toThrow(c core) int {
	if c.Kept == 3 {
		return 2
	}
	return 5 - c.Kept
}

// mayStop: all three are aboard and a throw is left: keep the cargo now.
func mayStop(c core) bool { return c.Kept == 3 && c.Rolls < 3 && !c.Over() }

// best is the best cargo of the round so far, -1 when nobody has had a turn in it.
func best(c core) int {
	b := -1
	for i, x := range c.Cargo {
		if i != c.Turn {
			b = max(b, x)
		}
	}
	return b
}

func (g *state) Act(raw json.RawMessage) error {
	key, v, err := dicecore.Read(raw, "enter", "roll", "bank", "undo")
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
	case "enter", "roll":
		d, err := g.Throw(key, v, toThrow(*c), false, g.rnd)
		if err != nil {
			return err
		}
		if key == "enter" {
			g.Push(*c)
		} else {
			g.Clear()
		}
		g.thrown(d)
	case "bank":
		if err := dicecore.True(v); err != nil {
			return err
		}
		if !mayStop(*c) {
			return kit.Errorf("nothing to keep yet")
		}
		g.Push(*c)
		g.Now.Moves++
		g.Now.Text = fmt.Sprintf("%s keeps a cargo of %d.", table.Name(c.Turn), c.Total)
		g.done()
	}
	return nil
}

var crewNames = []string{"", "the ship", "the ship and the captain", "ship, captain and crew"}

// thrown reads a throw.
func (g *state) thrown(d []int) {
	c := &g.Now
	c.Moves++
	c.Rolls++
	c.Ask = false
	c.Throw = d
	who := table.Name(c.Turn)
	if c.Kept == 3 {
		c.Total = d[0] + d[1]
		c.Text = fmt.Sprintf("%s throws the cargo again: %d.", who, c.Total)
	} else {
		before := c.Kept
		c.Kept, c.Total = aboard(c.Kept, d)
		switch {
		case c.Kept == 3:
			c.Text = fmt.Sprintf("%s threw %s: all aboard, cargo %d.", who, dicecore.DiceText(d), c.Total)
		case c.Kept > before:
			c.Text = fmt.Sprintf("%s threw %s: %s aboard.", who, dicecore.DiceText(d), crewNames[c.Kept])
		default:
			c.Text = fmt.Sprintf("%s threw %s: nothing new aboard.", who, dicecore.DiceText(d))
		}
	}
	if c.Rolls == 3 {
		if c.Kept < 3 {
			c.Text += " No crew: cargo 0."
		}
		g.done()
	}
}

// done ends the turn of the seat on turn with its cargo, and the round when every seat has had its turn.
func (g *state) done() {
	c := &g.Now
	cargo := c.Total
	c.Cargo[c.Turn] = cargo
	c.Write(cargo, c.Score[c.Turn])
	t := c.Throw
	c.Next()
	c.Throw = t
	c.Kept = 0
	for _, x := range c.Cargo {
		if x < 0 {
			return
		}
	}
	// The round is over.
	r := dicecore.Rank(len(c.Cargo), func(a, b int) bool { return c.Cargo[a] > c.Cargo[b] })
	n := len(c.Score)
	if c.Cargo[r[0]] > c.Cargo[r[1]] {
		c.Score[r[0]]++
		c.Text += fmt.Sprintf(" %s wins round %d.", table.Name(r[0]), c.Round)
	} else {
		c.Text += fmt.Sprintf(" Round %d: a tie, nobody wins it.", c.Round)
	}
	rank := g.rank(*c)
	lead, second := c.Score[rank[0]], c.Score[rank[1]]
	left := g.Goal - c.Round
	if left == 0 || lead > second+left {
		w := rank[0]
		if lead == second {
			w = -1
		}
		c.End(w)
		return
	}
	c.Round++
	c.Turn = (c.Round - 1) % n // the first seat moves on each round
	for i := range c.Cargo {
		c.Cargo[i] = -1
	}
}

func (g *state) rank(c core) []int {
	return dicecore.Rank(len(c.Score), func(a, b int) bool { return c.Score[a] > c.Score[b] })
}

// Think: the tablet's step for a tablet seat.
func (g *state) Think() func(ctx context.Context) func() {
	c := g.Now
	if !g.Thinks(c.Pos) {
		return nil
	}
	n := c.Moves
	level := g.Players[c.Turn].Level
	b := best(c)
	return dicecore.Job(func(ctx context.Context) func() {
		var do func()
		switch {
		case mayStop(c) && !again(level, c.Total, 3-c.Rolls, b):
			do = func() {
				g.Now.Moves++
				g.Now.Text = fmt.Sprintf("%s keeps a cargo of %d.", table.Name(g.Now.Turn), g.Now.Total)
				g.done()
			}
		case g.Real():
			do = func() {
				g.Now.AskDice(fmt.Sprintf("%s throws %s.", table.Name(g.Now.Turn), dicecore.Count(toThrow(g.Now))))
			}
		default:
			do = func() { g.thrown(dicecore.RollN(g.rnd, toThrow(g.Now))) }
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
	Kept  int   `json:"kept"`
	Round int   `json:"round"`
	Cargo []int `json:"cargo"`
	Best  int   `json:"best"` // the cargo to beat in this round, -1 when nobody has had a turn in it
}

func (g *state) View() any {
	c := g.Now
	rank := g.rank(c)
	places := dicecore.Places(rank, func(a, b int) bool { return c.Score[a] == c.Score[b] })
	stop := mayStop(c)
	prompt := dicecore.Prompt(g.Setup, c.Pos, toThrow(c), stop)
	if !c.Over() && !g.Tablet(c.Turn) && stop {
		who := table.Name(c.Turn)
		if g.Real() {
			prompt = fmt.Sprintf("%s: keep the cargo of %d, or roll the two cargo dice.", who, c.Total)
		} else {
			prompt = fmt.Sprintf("%s: keep the cargo of %d, or roll it again.", who, c.Total)
		}
	}
	return view{View: dicecore.Base(g.Setup, c.Pos, toThrow(c), false, stop, len(g.Steps) > 0, rank, places, prompt),
		Kept: c.Kept, Round: c.Round, Cargo: c.Cargo, Best: best(c)}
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
	Acts:   []string{"enter", "roll", "bank"},
}

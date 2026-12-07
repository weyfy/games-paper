package dicecore

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"

	"gamespaper/kit"
	"gamespaper/kit/duo"
	"gamespaper/kit/table"
)

// Hold is the engine of Pig (one die) and Hundred (two dice): throw as often as you like and add the throw to
// the turn, or hold and write the turn. A throw with a 1 loses the turn; in Hundred two 1s also lose the whole
// score. The first to reach the goal at the end of a throw wins at once.
type Hold struct {
	ID, Title, Blurb string
	Dice             int   // 1 or 2
	Goals            []int // the first is the default
	// Hold levels 1 and 2: the tablet holds when the turn reaches this many points.
	Level1, Level2 int
}

// HoldDef lists a game of this engine.
func HoldDef(h Hold) kit.Def {
	sp := Spec{Min: 2, Max: 4, Goals: h.Goals, Dice: h.Dice}
	newGame := func(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
		s, err := NewSetup(raw, sp)
		if err != nil {
			return nil, err
		}
		g := &holdGame{h: h, sp: sp, Setup: s, rnd: rnd}
		g.Now = NewPos(len(s.Players))
		g.Clear()
		return g, nil
	}
	load := func(data []byte) (kit.Game, error) {
		g := &holdGame{h: h, sp: sp}
		if err := kit.Decode(data, g); err != nil {
			return nil, err
		}
		if err := g.Setup.Check(sp); err != nil {
			return nil, err
		}
		if g.Steps == nil || len(g.Steps) > MaxUndo {
			return nil, kit.Errorf("bad undo steps")
		}
		for _, p := range append([]Pos{g.Now}, g.Steps...) {
			if err := g.check(p); err != nil {
				return nil, err
			}
		}
		g.rnd = table.Reseed(g.Now.Moves)
		return g, nil
	}
	link := duo.Entry{
		Two: duo.Pass("dice", "goal"),
		Turn: func(g kit.Game) int {
			s := g.(*holdGame)
			if s.Now.Over() {
				return -1
			}
			return s.Now.Turn
		},
		Winner: func(g kit.Game) int { return g.(*holdGame).Now.Won },
		Acts:   []string{"enter", "roll", "bank"},
	}
	return duo.Def(kit.Def{ID: h.ID, Title: h.Title, Blurb: h.Blurb, New: newGame, Load: load,
		Ways: []string{kit.WayTablet, kit.WayTwo}}, link)
}

type holdGame struct {
	h  Hold
	sp Spec
	Setup
	Now Pos `json:"now"`
	Undo[Pos]
	rnd *rand.Rand
}

func (g *holdGame) check(p Pos) error {
	n := len(g.Players)
	if err := p.Check(n, g.h.Dice); err != nil {
		return err
	}
	if p.Phase == PhChoose || len(p.Throw) != 0 && len(p.Throw) != g.h.Dice || p.Ask && !g.Tablet(p.Turn) {
		return kit.Errorf("bad position")
	}
	// The goal ends the game at once, so a running game has every score below it.
	for _, s := range p.Score {
		if s < 0 || s >= g.Goal && !p.Over() || s > g.Goal+1000 {
			return kit.Errorf("bad scores")
		}
	}
	if p.Total+p.Score[p.Turn] >= g.Goal && !p.Over() {
		return kit.Errorf("bad turn total")
	}
	return nil
}

func (g *holdGame) Save() ([]byte, error) { return json.Marshal(g) }

func (g *holdGame) Act(raw json.RawMessage) error {
	key, v, err := Read(raw, "enter", "roll", "bank", "undo")
	if err != nil {
		return err
	}
	if err := g.May(g.Now, key); err != nil {
		return err
	}
	p := &g.Now
	switch key {
	case "undo":
		if err := True(v); err != nil {
			return err
		}
		q, ok := g.Pop()
		if !ok {
			return kit.Errorf("nothing to undo")
		}
		g.Now = q
	case "enter", "roll":
		d, err := g.Throw(key, v, g.h.Dice, false, g.rnd)
		if err != nil {
			return err
		}
		if key == "roll" {
			g.Clear()
		} else {
			g.Push(*p)
		}
		g.thrown(d)
	case "bank":
		if err := True(v); err != nil {
			return err
		}
		if p.Total == 0 {
			return kit.Errorf("nothing to write yet")
		}
		g.Push(*p)
		g.bank()
	}
	return nil
}

// thrown reads a throw.
func (g *holdGame) thrown(d []int) {
	p := &g.Now
	p.Moves++
	p.Rolls++
	p.Ask = false
	p.Throw = d
	who := table.Name(p.Turn)
	ones, sum := 0, 0
	for _, x := range d {
		sum += x
		if x == 1 {
			ones++
		}
	}
	switch {
	case ones == 2:
		p.Text = fmt.Sprintf("%s threw two 1s: the whole score is lost.", who)
		p.Write(0, 0)
		g.next()
	case ones == 1:
		p.Text = fmt.Sprintf("%s threw %s: a 1, the turn is lost.", who, DiceText(d))
		if p.Total == 0 {
			p.Text = fmt.Sprintf("%s threw %s: a 1, the turn ends.", who, DiceText(d))
		}
		p.Write(0, p.Score[p.Turn])
		g.next()
	default:
		p.Total += sum
		p.Text = fmt.Sprintf("%s threw %s. Turn: %d.", who, DiceText(d), p.Total)
		if p.Score[p.Turn]+p.Total >= g.Goal {
			p.Write(p.Total, p.Score[p.Turn]+p.Total)
			p.Text = fmt.Sprintf("%s threw %s and reaches %d.", who, DiceText(d), p.Score[p.Turn])
			p.Total = 0
			p.End(p.Turn)
		}
	}
}

func (g *holdGame) bank() {
	p := &g.Now
	got := p.Total
	p.Write(got, p.Score[p.Turn]+got)
	p.Moves++
	p.Text = fmt.Sprintf("%s holds %d: %d in all.", table.Name(p.Turn), got, p.Score[p.Turn])
	g.next()
}

// next gives the turn on; the last throw stays in view.
func (g *holdGame) next() {
	t := g.Now.Throw
	g.Now.Next()
	g.Now.Throw = t
}

// Think: the tablet's step for a tablet seat.
func (g *holdGame) Think() func(ctx context.Context) func() {
	p := g.Now
	if !g.Thinks(p) {
		return nil
	}
	n := p.Moves
	pl := g.Players[p.Turn]
	return Job(func(ctx context.Context) func() {
		var do func()
		switch {
		case p.Total > 0 && HoldNow(g.h, pl.Level, p.Score[p.Turn], p.Total, g.Goal):
			do = g.bank
		case g.Real():
			do = func() {
				g.Now.AskDice(fmt.Sprintf("%s throws.", table.Name(g.Now.Turn)))
			}
		default:
			do = func() { g.thrown(RollN(g.rnd, g.h.Dice)) }
		}
		return func() {
			if g.Now.Moves != n || !g.Thinks(g.Now) {
				return
			}
			g.Clear()
			do()
		}
	})
}

// HoldNow is the tablet's choice with turn points k (k > 0) and score s: hold (true) or throw.
//
// Level 3 plays the exact rule for the most points per turn on average: it holds when the value of throwing on,
// R(k), is not above k. With one die R(k) = 1/6 * 0 + 1/6 * sum over 2..6 of W(k + f); with two dice a single 1
// gives 0 and two 1s give -s (the score is lost), and the other 25 throws add their sum. W(k) = max(k, R(k)),
// and W(k) = k once s + k reaches the goal (the game is won: the tablet takes it). Points only grow inside a
// turn, so W fills from the goal down (backward induction) and is exact. With one die this is the known rule
// "hold at 20". Levels 1 and 2 hold at fixed points (Hold.Level1, Hold.Level2) or at the goal.
func HoldNow(h Hold, level, s, k, goal int) bool {
	if s+k >= goal {
		return true
	}
	switch level {
	case 1:
		return k >= h.Level1
	case 2:
		return k >= h.Level2
	}
	w := HoldPlan(h.Dice, s, goal)
	return float64(k) >= HoldRoll(h.Dice, s, goal, w, k)
}

// HoldPlan is W(k) for k = 0 .. goal - s (see HoldNow).
func HoldPlan(dice, s, goal int) []float64 {
	top := goal - s
	w := make([]float64, top+1)
	for k := top; k >= 0; k-- {
		if k == top {
			w[k] = float64(k)
			continue
		}
		w[k] = max(float64(k), HoldRoll(dice, s, goal, w, k))
	}
	return w
}

// HoldRoll is R(k): the value of throwing once more with k turn points and then playing as W.
func HoldRoll(dice, s, goal int, w []float64, k int) float64 {
	top := goal - s
	at := func(kk int) float64 {
		if kk >= top {
			return float64(kk)
		}
		return w[kk]
	}
	r := 0.0
	if dice == 1 {
		for f := 2; f <= 6; f++ {
			r += at(k+f) / 6
		}
		return r
	}
	r = -float64(s) / 36
	for a := 2; a <= 6; a++ {
		for b := 2; b <= 6; b++ {
			r += at(k+a+b) / 36
		}
	}
	return r
}

type holdView struct {
	View
	Dice1 int `json:"perThrow"` // dice in a throw
}

func (g *holdGame) View() any {
	p := g.Now
	rank := Rank(len(p.Score), func(a, b int) bool { return p.Score[a] > p.Score[b] })
	places := Places(rank, func(a, b int) bool { return p.Score[a] == p.Score[b] })
	bank := p.Total > 0
	prompt := Prompt(g.Setup, p, g.h.Dice, bank)
	if !g.Tablet(p.Turn) && !p.Over() {
		who := table.Name(p.Turn)
		switch {
		case g.Real() && bank:
			prompt = fmt.Sprintf("%s: roll %s, or hold %d.", who, Count(g.h.Dice), p.Total)
		case bank:
			prompt = fmt.Sprintf("%s: roll on, or hold %d.", who, p.Total)
		}
	}
	return holdView{View: Base(g.Setup, p, g.h.Dice, false, bank, len(g.Steps) > 0, rank, places, prompt),
		Dice1: g.h.Dice}
}

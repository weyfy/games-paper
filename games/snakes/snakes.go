// Package snakes is the race on a board of 100 squares with ladders up and snakes down, for 2 to 6 players
// and one die.
//
// Rules (the traditional game; docs/table-games.md names the sources):
//   - All pieces start off the board, before square 1. A player rolls one die and moves that many squares.
//   - A piece that ends at the foot of a ladder climbs to its top. A piece that ends on a snake's head slides
//     to its tail. Pieces may share a square.
//   - The first piece on square 100 wins.
//   - Option, how to finish: an exact roll (else the piece stays; the default), bounce back from 100 by the
//     rest, or any roll that reaches 100.
//
// Each new game draws a new board from the random source: eight ladders and eight snakes, no square with
// two ends, every ladder up and every snake down by at least one row. "Again" may keep the board.
//
// The tablet may play any seat; it only rolls. Real dice: a person rolls for it and taps the number.
package snakes

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"sort"

	"gamespaper/kit"
	"gamespaper/kit/table"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "snakes", Title: "Snakes and ladders", Blurb: "Up the ladders, down the snakes: 2 to 6 players, one die.",
		New: newGame, Load: load}
}

const (
	Last     = 100
	Ladders  = 8
	Snakes   = 8
	maxUndo  = 80
	maxLinks = 24
)

// Finish rules.
const (
	Exact  = "exact"
	Bounce = "bounce"
	Any    = "any"
)

var rules = table.Rules{Min: 2, Max: 6, PerSide: 2}

// Link is a ladder (To > From) or a snake (To < From).
type Link struct {
	From int `json:"from"`
	To   int `json:"to"`
}

// core is one position: what undo restores.
type core struct {
	Pos   []int  `json:"pos"`  // per player: 0 before the board, 1..100
	Turn  int    `json:"turn"` // whose turn
	Die   int    `json:"die"`  // the last die, 0 before the first
	Last  []int  `json:"last"` // the last move: player, from, the square reached by the die, the end square
	Text  string `json:"text"`
	Won   int    `json:"won"` // the winner, or -1
	Moves int    `json:"moves"`
}

type state struct {
	Players []table.Player `json:"players"`
	Dice    string         `json:"dice"`
	Finish  string         `json:"finish"`
	Board   []Link         `json:"board"`
	Now     core           `json:"now"`
	Undo    []core         `json:"undo"`
	rnd     *rand.Rand
	at      map[int]int // square -> the end of its ladder or snake
}

type options struct {
	Players []table.Player `json:"players"`
	Dice    string         `json:"dice"`
	Finish  string         `json:"finish"`
	Board   []Link         `json:"board"` // keep this board; empty: draw a new one
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{Dice: table.DiceReal, Finish: Exact}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	o.Players = table.Seats(o.Players, table.Defaults(2))
	if o.Finish == "" {
		o.Finish = Exact
	}
	g := &state{Players: table.Ordered(o.Players), Dice: o.Dice, Finish: o.Finish, Board: o.Board, rnd: rnd}
	if len(g.Board) == 0 {
		g.Board = NewBoard(rnd)
	}
	if err := g.checkSetup(); err != nil {
		return nil, err
	}
	g.Now = core{Pos: make([]int, len(g.Players)), Won: -1, Last: []int{}}
	g.Undo = []core{}
	g.Now.Text = table.Name(0) + " begins."
	return g, nil
}

// Row is the row of square n, 0 at the bottom.
func Row(n int) int { return (n - 1) / 10 }

// NewBoard draws eight ladders and eight snakes. No two of them cross or come near each other on the drawn
// board, so each one reads at a glance; a ladder or snake spans 8 to 35 squares.
func NewBoard(rnd *rand.Rand) []Link {
	for {
		if out := tryBoard(rnd); out != nil {
			sort.Slice(out, func(i, j int) bool { return out[i].From < out[j].From })
			return out
		}
	}
}

// tryBoard places the links one by one; it gives up (nil) when one finds no free place.
func tryBoard(rnd *rand.Rand) []Link {
	used := map[int]bool{1: true, Last: true}
	var out []Link
	add := func(up bool) bool {
		for try := 0; try < 400; try++ {
			a := 2 + rnd.IntN(Last-2) // 2..99
			span := 8 + rnd.IntN(28)
			b := a + span
			if !up {
				b = a - span
			}
			if b < 2 || b > Last-1 || used[a] || used[b] || Row(a) == Row(b) || crowded(out, Link{a, b}) {
				continue
			}
			used[a], used[b] = true, true
			out = append(out, Link{a, b})
			return true
		}
		return false
	}
	for i := 0; i < Ladders+Snakes; i++ {
		if !add(i < Ladders) {
			return nil
		}
	}
	return out
}

// spot is the centre of square n on the drawn board, in cells: x to the right, y up.
func spot(n int) (float64, float64) {
	r, c := Row(n), (n-1)%10
	if r%2 == 1 {
		c = 9 - c
	}
	return float64(c), float64(r)
}

// crowded tells whether link l comes nearer than 0.8 of a cell to a link already placed.
func crowded(have []Link, l Link) bool {
	ax, ay := spot(l.From)
	bx, by := spot(l.To)
	for _, h := range have {
		cx, cy := spot(h.From)
		dx, dy := spot(h.To)
		if segDist(ax, ay, bx, by, cx, cy, dx, dy) < 0.8 {
			return true
		}
	}
	return false
}

func segDist(ax, ay, bx, by, cx, cy, dx, dy float64) float64 {
	cross := func(ox, oy, px, py, qx, qy float64) float64 { return (px-ox)*(qy-oy) - (py-oy)*(qx-ox) }
	d1, d2 := cross(ax, ay, bx, by, cx, cy), cross(ax, ay, bx, by, dx, dy)
	d3, d4 := cross(cx, cy, dx, dy, ax, ay), cross(cx, cy, dx, dy, bx, by)
	if ((d1 > 0) != (d2 > 0)) && ((d3 > 0) != (d4 > 0)) {
		return 0
	}
	return min(ptDist(ax, ay, cx, cy, dx, dy), ptDist(bx, by, cx, cy, dx, dy), ptDist(cx, cy, ax, ay, bx, by), ptDist(dx, dy, ax, ay, bx, by))
}

func ptDist(px, py, ax, ay, bx, by float64) float64 {
	vx, vy := bx-ax, by-ay
	t := ((px-ax)*vx + (py-ay)*vy) / (vx*vx + vy*vy)
	t = max(0, min(1, t))
	x, y := ax+t*vx-px, ay+t*vy-py
	return math.Sqrt(x*x + y*y)
}

func (g *state) checkSetup() error {
	if err := rules.Check(g.Players); err != nil {
		return err
	}
	if err := table.CheckDice(g.Dice); err != nil {
		return err
	}
	if g.Finish != Exact && g.Finish != Bounce && g.Finish != Any {
		return kit.Errorf("bad finish rule")
	}
	if len(g.Board) > maxLinks {
		return kit.Errorf("too many ladders and snakes")
	}
	g.at = map[int]int{}
	used := map[int]bool{}
	for _, l := range g.Board {
		if l.From < 2 || l.From > Last-1 || l.To < 2 || l.To > Last-1 || Row(l.From) == Row(l.To) || used[l.From] || used[l.To] {
			return kit.Errorf("bad board")
		}
		used[l.From], used[l.To] = true, true
		g.at[l.From] = l.To
	}
	return nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.checkSetup(); err != nil {
		return nil, err
	}
	if len(g.Undo) > maxUndo {
		return nil, kit.Errorf("too many undo steps")
	}
	for _, c := range append([]core{g.Now}, g.Undo...) {
		if err := g.checkCore(c); err != nil {
			return nil, err
		}
	}
	if g.Undo == nil {
		g.Undo = []core{}
	}
	g.rnd = table.Reseed(g.Now.Moves)
	return g, nil
}

// checkCore tests a position from a file.
func (g *state) checkCore(c core) error {
	n := len(g.Players)
	if len(c.Pos) != n || c.Turn < 0 || c.Turn >= n || c.Die < 0 || c.Die > 6 || c.Won < -1 || c.Won >= n ||
		c.Moves < 0 || len(c.Text) > 200 {
		return kit.Errorf("bad position")
	}
	if len(c.Last) != 0 && (len(c.Last) != 4 || c.Last[0] < 0 || c.Last[0] >= n) {
		return kit.Errorf("bad last move")
	}
	for i := 1; i < len(c.Last); i++ {
		if c.Last[i] < 0 || c.Last[i] > Last {
			return kit.Errorf("bad last move")
		}
	}
	for p, x := range c.Pos {
		if x < 0 || x > Last {
			return kit.Errorf("bad square")
		}
		if _, ok := g.at[x]; ok {
			return kit.Errorf("a piece rests on a ladder or a snake")
		}
		if (x == Last) != (c.Won == p) {
			return kit.Errorf("bad winner")
		}
	}
	return nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) push() {
	g.Undo = append(g.Undo, copyCore(g.Now))
	if len(g.Undo) > maxUndo {
		g.Undo = g.Undo[1:]
	}
}

func copyCore(c core) core {
	d := c
	d.Pos = append([]int(nil), c.Pos...)
	d.Last = append([]int{}, c.Last...)
	return d
}

func (g *state) pop() {
	g.Now = g.Undo[len(g.Undo)-1]
	g.Undo = g.Undo[:len(g.Undo)-1]
}

// Target is where a piece on square x goes with die d: the square the die reaches and the end square.
func (g *state) Target(x, d int) (reach, end int) {
	t := x + d
	if t > Last {
		switch g.Finish {
		case Exact:
			return x, x
		case Bounce:
			t = 2*Last - t
		default:
			t = Last
		}
	}
	if e, ok := g.at[t]; ok {
		return t, e
	}
	return t, t
}

// roll plays die d for the player to move.
func (g *state) roll(d int) {
	c := &g.Now
	p := c.Turn
	from := c.Pos[p]
	reach, end := g.Target(from, d)
	c.Pos[p] = end
	c.Die = d
	c.Moves++
	c.Last = []int{p, from, reach, end}
	me := table.Name(p)
	var text string
	switch {
	case reach == from:
		text = fmt.Sprintf("%s rolled %d: too many to finish, the piece stays.", me, d)
	case end > reach:
		text = fmt.Sprintf("%s rolled %d: %d, up a ladder to %d.", me, d, reach, end)
	case end < reach:
		text = fmt.Sprintf("%s rolled %d: %d, down a snake to %d.", me, d, reach, end)
	default:
		text = fmt.Sprintf("%s rolled %d: to %d.", me, d, end)
	}
	if end == Last {
		c.Won = p
		c.Text = text + " " + me + " wins."
		return
	}
	c.Turn = (p + 1) % len(g.Players)
	c.Text = text + " Now " + table.Name(c.Turn) + "."
}

func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Roll *int `json:"roll"` // the die a person rolled; 0: the tablet rolls
		Undo bool `json:"undo"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	c := &g.Now
	switch {
	case a.Undo:
		if !g.canUndo() {
			return kit.Errorf("nothing to undo")
		}
		g.pop()
		for len(g.Undo) > 0 && !g.personActs(g.Now) {
			g.pop()
		}
		return nil
	case c.Won >= 0:
		return kit.Errorf("the game is over")
	case a.Roll != nil:
		if g.Players[c.Turn].Tablet && g.Dice != table.DiceReal {
			return kit.Errorf("wait for the tablet")
		}
		d := *a.Roll
		if d == 0 && g.Dice == table.DiceTablet {
			d = table.Roll(g.rnd)
		} else if g.Dice == table.DiceTablet {
			return kit.Errorf("the tablet rolls in this game")
		}
		if d < 1 || d > 6 {
			return kit.Errorf("a die shows 1 to 6")
		}
		g.push()
		g.roll(d)
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

// personActs: in position c a person acts (a person's turn, or any turn with real dice).
func (g *state) personActs(c core) bool {
	return c.Won < 0 && (!g.Players[c.Turn].Tablet || g.Dice == table.DiceReal)
}

func (g *state) canUndo() bool {
	for _, c := range g.Undo {
		if g.personActs(c) {
			return true
		}
	}
	return false
}

// Think: a tablet seat rolls for itself when the tablet rolls, after a pause the people can follow.
func (g *state) Think() func(ctx context.Context) func() {
	c := g.Now
	if c.Won >= 0 || !g.Players[c.Turn].Tablet || g.Dice == table.DiceReal {
		return nil
	}
	n := c.Moves
	return func(ctx context.Context) func() {
		if !table.Wait(ctx) {
			return nil
		}
		return func() {
			if g.Now.Moves != n || g.Now.Won >= 0 {
				return
			}
			g.push()
			g.roll(table.Roll(g.rnd))
		}
	}
}

// rank orders the players: the winner, then by square, higher first; equal squares keep seat order.
func (g *state) rank(c core) []int {
	out := make([]int, len(g.Players))
	for p := range out {
		out[p] = p
	}
	sort.SliceStable(out, func(i, j int) bool { return c.Pos[out[i]] > c.Pos[out[j]] })
	return out
}

type playerView struct {
	table.Player
	At int `json:"at"`
}

type view struct {
	Players []playerView `json:"players"`
	Board   []Link       `json:"board"`
	Turn    int          `json:"turn"`
	Die     int          `json:"die"`
	Roll    bool         `json:"roll"` // a person enters or taps the roll now
	Dice    string       `json:"dice"`
	Finish  string       `json:"finish"`
	Last    []int        `json:"last"`
	Text    string       `json:"text"`
	Prompt  string       `json:"prompt"`
	Won     int          `json:"won"`
	Over    bool         `json:"over"`
	Rank    []int        `json:"rank"`
	CanUndo bool         `json:"canUndo"`
}

func (g *state) View() any {
	c := g.Now
	v := view{Board: g.Board, Turn: c.Turn, Die: c.Die, Dice: g.Dice, Finish: g.Finish,
		Last: c.Last, Text: c.Text, Won: c.Won, Over: c.Won >= 0, Rank: g.rank(c), CanUndo: g.canUndo()}
	for p, pl := range g.Players {
		v.Players = append(v.Players, playerView{Player: pl, At: c.Pos[p]})
	}
	me := table.Name(c.Turn)
	tab := g.Players[c.Turn].Tablet
	v.Roll = !v.Over && (!tab || g.Dice == table.DiceReal)
	switch {
	case v.Over:
		v.Prompt = table.Name(c.Won) + " wins."
	case tab && g.Dice == table.DiceReal:
		v.Prompt = "Roll for " + me + ", tap the number."
	case tab:
		v.Prompt = me + " (tablet) rolls."
	case g.Dice == table.DiceTablet:
		v.Prompt = me + ": tap \"Roll the die\"."
	default:
		v.Prompt = me + ": roll, tap the number."
	}
	return v
}

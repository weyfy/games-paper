// Package ludo is the cross-and-circle race for 2 to 4 players with one die, on a board of 11 x 11 cells:
// a ring of 40 fields, a yard and a home row of four fields for each side. Each player has four pieces.
//
// Rules (the traditional race game; docs/table-games.md names the sources):
//   - A six brings a piece from the yard to the player's start field and gives another roll. Every six gives
//     another roll.
//   - A player with no piece that could move (all in the yard, or packed at the end of the home row) has three
//     tries to roll a six.
//   - On a six, a piece must leave the yard if one can. A piece on the own start field must move on while
//     pieces wait in the yard, if it can.
//   - A piece that ends on another player's piece sends that piece back to its yard. A field with an own piece
//     is closed.
//   - Into the home row only with the exact count. Option: pieces may not jump over own pieces in the home row.
//   - Option: a capture is compulsory.
//   - The first player with all four pieces in the home row wins.
//
// The tablet may play any seat. Real dice: a person taps the number; "the tablet rolls": the tablet rolls.
package ludo

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"

	"gamespaper/kit"
	"gamespaper/kit/table"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "ludo", Title: "Ludo", Blurb: "A race round the board for 2 to 4 players, with one real die.",
		New: newGame, Load: load}
}

const (
	N       = 11 // the board is N x N cells
	Ring    = 40
	HomeLen = 4
	Goal    = Ring + HomeLen - 1 // the last field of the home row
	Pieces  = 4
	Yard    = -1
	maxUndo = 60
)

var rules = table.Rules{Min: 2, Max: 4, OneSide: true}

// The path of the near player: the ring from its start field, then its home row. Cells are r*N+c.
var nearRing, nearHome, nearYard []int

func init() {
	pts := [][2]int{} // (c, r)
	walk := func(c, r, dc, dr, n int) {
		for k := 0; k < n; k++ {
			pts = append(pts, [2]int{c + k*dc, r + k*dr})
		}
	}
	walk(4, 10, 0, -1, 5) // up the left column of the bottom arm
	walk(3, 6, -1, 0, 4)  // left along the lower row of the left arm
	walk(0, 5, 0, -1, 2)  // up the end of the left arm
	walk(1, 4, 1, 0, 4)   // right along its upper row
	walk(4, 3, 0, -1, 4)  // up the top arm
	walk(5, 0, 1, 0, 2)   // across its end
	walk(6, 1, 0, 1, 4)   // down
	walk(7, 4, 1, 0, 4)   // right along the right arm
	walk(10, 5, 0, 1, 2)  // down its end
	walk(9, 6, -1, 0, 4)  // left
	walk(6, 7, 0, 1, 4)   // down the bottom arm
	walk(5, 10, 1, 0, 1)  // the field before the start
	if len(pts) != Ring {
		panic(fmt.Sprintf("ludo: ring of %d", len(pts)))
	}
	for _, p := range pts {
		nearRing = append(nearRing, p[1]*N+p[0])
	}
	for r := 9; r >= 6; r-- {
		nearHome = append(nearHome, r*N+5)
	}
	nearYard = []int{9*N + 0, 9*N + 1, 10*N + 0, 10*N + 1}
}

// turnCell turns a cell of the near player's side to side s (0 near, 1 left, 2 far, 3 right): a quarter turn
// clockwise per side, as the players sit round the table.
func turnCell(cell, s int) int {
	c, r := cell%N, cell/N
	for k := 0; k < s; k++ {
		dc, dr := c-5, r-5
		c, r = 5-dr, 5+dc
	}
	return r*N + c
}

// core is one position of the game: what undo restores.
type core struct {
	Pos   [][Pieces]int `json:"pos"`   // per player: -1 yard, 0..39 on the ring from the own start, 40..43 home
	Turn  int           `json:"turn"`  // whose turn
	Die   int           `json:"die"`   // the die waiting to be played; 0: the player rolls
	Tries int           `json:"tries"` // failed tries for a six this turn
	Last  []int         `json:"last"`  // the last move: player, from cell, to cell; empty if none
	Text  string        `json:"text"`  // what happened last, with player tokens {0}..{3}
	Won   int           `json:"won"`   // the winner, or -1
	Moves int           `json:"moves"`
}

type state struct {
	Players []table.Player `json:"players"`
	Dice    string         `json:"dice"`
	Capture bool           `json:"capture"` // a capture is compulsory
	NoJump  bool           `json:"noJump"`  // no jumping over own pieces in the home row
	Now     core           `json:"now"`
	Undo    []core         `json:"undo"`
	rnd     *rand.Rand
}

type options struct {
	Players []table.Player `json:"players"`
	Dice    string         `json:"dice"`
	Capture bool           `json:"capture"`
	NoJump  bool           `json:"noJump"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{Dice: table.DiceReal}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	o.Players = table.Seats(o.Players, table.Defaults(4))
	g := &state{Players: table.Ordered(o.Players), Dice: o.Dice, Capture: o.Capture, NoJump: o.NoJump, rnd: rnd}
	if err := g.checkSetup(); err != nil {
		return nil, err
	}
	g.Now = core{Pos: make([][Pieces]int, len(g.Players)), Won: -1, Last: []int{}}
	for i := range g.Now.Pos {
		g.Now.Pos[i] = [Pieces]int{Yard, Yard, Yard, Yard}
	}
	g.Undo = []core{}
	g.Now.Text = table.Name(0) + " begins."
	return g, nil
}

func (g *state) checkSetup() error {
	if err := rules.Check(g.Players); err != nil {
		return err
	}
	return table.CheckDice(g.Dice)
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

// checkCore tests a position from a file: sizes, ranges, no two pieces on one field.
func (g *state) checkCore(c core) error {
	n := len(g.Players)
	if len(c.Pos) != n || c.Turn < 0 || c.Turn >= n || c.Die < 0 || c.Die > 6 || c.Tries < 0 || c.Tries > 2 ||
		c.Won < -1 || c.Won >= n || c.Moves < 0 || len(c.Text) > 200 {
		return kit.Errorf("bad position")
	}
	if len(c.Last) != 0 && len(c.Last) != 3 {
		return kit.Errorf("bad last move")
	}
	for _, x := range c.Last {
		if x < 0 || x >= N*N {
			return kit.Errorf("bad last move")
		}
	}
	seen := map[int]bool{}
	for p := range c.Pos {
		home := map[int]bool{}
		for _, x := range c.Pos[p] {
			if x < Yard || x > Goal {
				return kit.Errorf("bad piece")
			}
			if x >= Ring {
				if home[x] {
					return kit.Errorf("two pieces on one field")
				}
				home[x] = true
			} else if x >= 0 {
				f := g.field(p, x)
				if seen[f] {
					return kit.Errorf("two pieces on one field")
				}
				seen[f] = true
			}
		}
	}
	if c.Won >= 0 && !g.allHome(c, c.Won) {
		return kit.Errorf("bad winner")
	}
	if c.Die > 0 && len(g.legal(c)) == 0 {
		return kit.Errorf("a die without a move")
	}
	return nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// field is the ring field (0..39, counted from the near start) of player p's piece at progress x.
func (g *state) field(p, x int) int { return (x + 10*table.SideIndex(g.Players[p].Side)) % Ring }

// cell is the board cell of player p's piece k.
func (g *state) cell(c core, p, k int) int {
	s := table.SideIndex(g.Players[p].Side)
	switch x := c.Pos[p][k]; {
	case x == Yard:
		return turnCell(nearYard[k], s)
	case x >= Ring:
		return turnCell(nearHome[x-Ring], s)
	default:
		return turnCell(nearRing[x], s)
	}
}

func (g *state) allHome(c core, p int) bool {
	for _, x := range c.Pos[p] {
		if x < Ring {
			return false
		}
	}
	return true
}

// target is where piece k of player p goes with die d, or -2 if it cannot go there.
func (g *state) target(c core, p, k, d int) int {
	x := c.Pos[p][k]
	t := x + d
	if x == Yard {
		if d != 6 {
			return -2
		}
		t = 0
	}
	if t > Goal {
		return -2
	}
	for j, y := range c.Pos[p] {
		if j == k || y == Yard {
			continue
		}
		if y == t || (t < Ring && y < Ring && g.field(p, y) == g.field(p, t)) {
			return -2 // an own piece closes the field
		}
		if g.NoJump && t >= Ring && y >= Ring && y > x && y < t {
			return -2 // no jump over an own piece in the home row
		}
	}
	return t
}

// victim is the player and piece that a piece of p landing at progress t would capture, or -1, -1.
func (g *state) victim(c core, p, t int) (int, int) {
	if t < 0 || t >= Ring {
		return -1, -1
	}
	f := g.field(p, t)
	for q := range c.Pos {
		if q == p {
			continue
		}
		for k, y := range c.Pos[q] {
			if y >= 0 && y < Ring && g.field(q, y) == f {
				return q, k
			}
		}
	}
	return -1, -1
}

// legal lists the pieces of the player to move that may move with the die in c.Die.
func (g *state) legal(c core) []int {
	p, d := c.Turn, c.Die
	if d == 0 || c.Won >= 0 {
		return nil
	}
	var all, out, clear, capt []int
	yard := false
	for k := 0; k < Pieces; k++ {
		if c.Pos[p][k] == Yard {
			yard = true
		}
		t := g.target(c, p, k, d)
		if t < -1 {
			continue
		}
		all = append(all, k)
		if c.Pos[p][k] == Yard {
			out = append(out, k)
		}
		if c.Pos[p][k] == 0 {
			clear = append(clear, k)
		}
		if q, _ := g.victim(c, p, t); q >= 0 {
			capt = append(capt, k)
		}
	}
	switch {
	case len(out) > 0:
		return out // a six: a piece must leave the yard
	case yard && len(clear) > 0:
		return clear // the start field must be cleared
	case g.Capture && len(capt) > 0:
		return capt
	}
	return all
}

// stuck: no piece of p could move with any die but a six from the yard. Such a player has three tries.
func (g *state) stuck(c core, p int) bool {
	for k, x := range c.Pos[p] {
		if x == Yard {
			continue
		}
		for d := 1; d <= 5; d++ {
			if g.target(c, p, k, d) >= 0 {
				return false
			}
		}
	}
	return true
}

func (g *state) push() {
	g.Undo = append(g.Undo, g.copyCore(g.Now))
	if len(g.Undo) > maxUndo {
		g.Undo = g.Undo[1:]
	}
}

func (g *state) copyCore(c core) core {
	d := c
	d.Pos = append([][Pieces]int(nil), c.Pos...)
	d.Last = append([]int{}, c.Last...)
	return d
}

func (g *state) next() {
	c := &g.Now
	c.Turn = (c.Turn + 1) % len(g.Players)
	c.Die, c.Tries = 0, 0
}

// roll enters die d for the player to move. With no legal move it passes the turn or allows another try.
func (g *state) roll(d int) {
	c := &g.Now
	p := c.Turn
	c.Die = d
	c.Moves++
	if len(g.legal(*c)) > 0 {
		c.Text = fmt.Sprintf("%s rolled %d.", table.Name(p), d)
		return
	}
	c.Die = 0
	if g.stuck(*c, p) {
		c.Tries++
		if c.Tries < 3 {
			c.Text = fmt.Sprintf("%s rolled %d: no six. Try %d of 3.", table.Name(p), d, c.Tries+1)
			return
		}
		g.next()
		c.Text = fmt.Sprintf("%s rolled %d: no six in three tries. Now %s.", table.Name(p), d, table.Name(c.Turn))
		return
	}
	if d == 6 {
		c.Text = fmt.Sprintf("%s rolled 6 but cannot move. Roll again.", table.Name(p))
		return
	}
	g.next()
	c.Text = fmt.Sprintf("%s rolled %d and cannot move. Now %s.", table.Name(p), d, table.Name(c.Turn))
}

// move moves piece k of the player to move with the entered die.
func (g *state) move(k int) {
	c := &g.Now
	p, d := c.Turn, c.Die
	from := g.cell(*c, p, k)
	t := g.target(*c, p, k, d)
	q, j := g.victim(*c, p, t)
	c.Pos[p][k] = t
	text := fmt.Sprintf("%s moved %d.", table.Name(p), d)
	if q >= 0 {
		c.Pos[q][j] = Yard
		text = fmt.Sprintf("%s moved %d and sent a piece of %s home.", table.Name(p), d, table.Name(q))
	} else if t == 0 && d == 6 {
		text = fmt.Sprintf("%s brought a piece out.", table.Name(p))
	} else if t >= Ring {
		text = fmt.Sprintf("%s moved %d into the home row.", table.Name(p), d)
	}
	c.Last = []int{p, from, g.cell(*c, p, k)}
	c.Moves++
	if g.allHome(*c, p) {
		c.Won = p
		c.Die = 0
		c.Text = fmt.Sprintf("%s has all four pieces home and wins.", table.Name(p))
		return
	}
	if d == 6 {
		c.Die, c.Tries = 0, 0
		c.Text = text + " A six: roll again."
		return
	}
	g.next()
	c.Text = text + " Now " + table.Name(c.Turn) + "."
}

func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Roll *int `json:"roll"` // the die a person rolled; 0: the tablet rolls
		Move *int `json:"move"` // the piece to move
		Undo bool `json:"undo"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	c := &g.Now
	switch {
	case a.Undo:
		if len(g.Undo) == 0 {
			return kit.Errorf("nothing to undo")
		}
		g.pop()
		// Back to the last step of a person: the tablet's own steps go with it.
		for len(g.Undo) > 0 && !g.personActs(g.Now) {
			g.pop()
		}
		return nil
	case c.Won >= 0:
		return kit.Errorf("the game is over")
	case g.Players[c.Turn].Tablet && !(a.Roll != nil && g.Dice == table.DiceReal && c.Die == 0):
		return kit.Errorf("wait for the tablet")
	case a.Roll != nil:
		if c.Die != 0 {
			return kit.Errorf("move a piece first")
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
	case a.Move != nil:
		k := *a.Move
		if c.Die == 0 {
			return kit.Errorf("roll first")
		}
		if k < 0 || k >= Pieces || !contains(g.legal(*c), k) {
			return kit.Errorf("this piece cannot move")
		}
		g.push()
		g.move(k)
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

func (g *state) pop() {
	g.Now = g.Undo[len(g.Undo)-1]
	g.Undo = g.Undo[:len(g.Undo)-1]
}

func contains(xs []int, x int) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

// Think: a tablet seat rolls (when the tablet rolls) and moves, after a pause the people can follow.
func (g *state) Think() func(ctx context.Context) func() {
	c := g.Now
	if c.Won >= 0 || !g.Players[c.Turn].Tablet {
		return nil
	}
	if c.Die == 0 && g.Dice == table.DiceReal {
		return nil // a person rolls for the tablet and taps the number
	}
	n := c.Moves
	seed := g.rnd.Uint64()
	return func(ctx context.Context) func() {
		if !table.Wait(ctx) {
			return nil
		}
		return func() {
			if g.Now.Moves != n || g.Now.Won >= 0 {
				return
			}
			g.push()
			if g.Now.Die == 0 {
				g.roll(table.Roll(g.rnd))
				if g.Now.Die == 0 {
					return
				}
			}
			if k := g.choose(g.Now, kit.Rand(seed, 3)); k >= 0 {
				g.move(k)
			}
		}
	}
}

// choose picks the tablet's piece. Level 3 weighs captures, the yard, home and danger; level 2 the same
// without danger; level 1 often takes any legal piece.
func (g *state) choose(c core, rnd *rand.Rand) int {
	ks := g.legal(c)
	lv := g.Players[c.Turn].Level
	if len(ks) == 0 {
		return -1
	}
	if len(ks) == 1 || (lv == 1 && rnd.IntN(100) < 60) {
		return ks[rnd.IntN(len(ks))]
	}
	best, bestScore := ks[0], -1<<30
	for _, k := range ks {
		sc := g.score(c, k, lv) * 16
		sc += rnd.IntN(8) // breaks ties
		if sc > bestScore {
			best, bestScore = k, sc
		}
	}
	return best
}

// score rates moving piece k of the player to move.
func (g *state) score(c core, k, lv int) int {
	p, d := c.Turn, c.Die
	x := c.Pos[p][k]
	t := g.target(c, p, k, d)
	sc := t // progress
	if q, _ := g.victim(c, p, t); q >= 0 {
		sc += 100
	}
	if x == Yard {
		sc += 60
	}
	if t >= Ring && x < Ring {
		sc += 50
	}
	if lv >= 3 {
		if x >= 0 && x < Ring {
			sc += 30 * g.threats(c, p, x)
		}
		if t < Ring {
			sc -= 35 * g.threats(c, p, t)
		}
	}
	return sc
}

// threats counts other pieces 1 to 6 fields behind progress t of player p on the ring.
func (g *state) threats(c core, p, t int) int {
	f := g.field(p, t)
	n := 0
	for q := range c.Pos {
		if q == p {
			continue
		}
		for _, y := range c.Pos[q] {
			if y < 0 || y >= Ring {
				continue
			}
			gap := (f - g.field(q, y) + Ring) % Ring
			// q's piece must still be on its own ring path up to the field.
			if gap >= 1 && gap <= 6 && y+gap < Ring {
				n++
			}
		}
	}
	return n
}

type pieceView struct {
	Cell int  `json:"cell"`
	Pos  int  `json:"pos"`
	Can  bool `json:"can"` // may move now
	To   int  `json:"to"`  // the cell it would go to, or -1
}

type playerView struct {
	table.Player
	Home   int         `json:"home"` // pieces in the home row
	Pieces []pieceView `json:"pieces"`
}

type view struct {
	Players []playerView `json:"players"`
	Ring    []int        `json:"ring"`  // the 40 ring cells, from the near start
	Homes   [][]int      `json:"homes"` // per side: the four home cells
	Yards   [][]int      `json:"yards"` // per side: the four yard cells
	Turn    int          `json:"turn"`
	Die     int          `json:"die"`
	Roll    bool         `json:"roll"` // the player to move rolls now
	Tries   int          `json:"tries"`
	Dice    string       `json:"dice"`
	Last    []int        `json:"last"`
	Text    string       `json:"text"`
	Prompt  string       `json:"prompt"` // what the player to move does now
	Won     int          `json:"won"`
	Over    bool         `json:"over"`
	Rank    []int        `json:"rank"` // players by place, at the end
	CanUndo bool         `json:"canUndo"`
	Capture bool         `json:"capture"`
	NoJump  bool         `json:"noJump"`
}

func (g *state) View() any {
	c := g.Now
	v := view{Ring: nearRing, Turn: c.Turn, Die: c.Die, Roll: c.Die == 0 && c.Won < 0, Tries: c.Tries, Dice: g.Dice,
		Last: c.Last, Text: c.Text, Won: c.Won, Over: c.Won >= 0, CanUndo: g.canUndo(), Capture: g.Capture,
		NoJump: g.NoJump, Rank: []int{}}
	for s := range table.Sides {
		var h, y []int
		for k := 0; k < HomeLen; k++ {
			h = append(h, turnCell(nearHome[k], s))
			y = append(y, turnCell(nearYard[k], s))
		}
		v.Homes = append(v.Homes, h)
		v.Yards = append(v.Yards, y)
	}
	legal := g.legal(c)
	for p, pl := range g.Players {
		pv := playerView{Player: pl, Pieces: []pieceView{}}
		for k := 0; k < Pieces; k++ {
			x := c.Pos[p][k]
			if x >= Ring {
				pv.Home++
			}
			pi := pieceView{Cell: g.cell(c, p, k), Pos: x, To: -1}
			if p == c.Turn && contains(legal, k) {
				pi.Can = true
				t := g.target(c, p, k, c.Die)
				tmp := g.copyCore(c)
				tmp.Pos[p][k] = t
				pi.To = g.cell(tmp, p, k)
			}
			pv.Pieces = append(pv.Pieces, pi)
		}
		v.Players = append(v.Players, pv)
	}
	if v.Over {
		v.Rank = g.rank(c)
	}
	me := table.Name(c.Turn)
	tab := g.Players[c.Turn].Tablet
	switch {
	case v.Over:
		v.Prompt = table.Name(c.Won) + " wins."
	case c.Die > 0 && tab:
		v.Prompt = me + " (tablet) moves."
	case c.Die > 0:
		v.Prompt = me + ": tap a marked piece."
	case tab && g.Dice == table.DiceReal:
		v.Prompt = "Roll for " + me + " (tablet), tap the number."
	case tab:
		v.Prompt = me + " (tablet) rolls."
	case g.Dice == table.DiceTablet:
		v.Prompt = me + ": tap \"Roll the die\"."
	default:
		v.Prompt = me + ": roll the die, tap the number."
	}
	return v
}

func (g *state) canUndo() bool {
	for _, c := range g.Undo {
		if g.personActs(c) {
			return true
		}
	}
	return false
}

// personActs: in position c a person acts (a person's turn, or the die of a tablet seat with real dice).
func (g *state) personActs(c core) bool {
	return !g.Players[c.Turn].Tablet || (c.Die == 0 && c.Won < 0 && g.Dice == table.DiceReal)
}

// rank orders players by pieces home, then by the sum of their progress.
func (g *state) rank(c core) []int {
	n := len(g.Players)
	sc := make([]int, n)
	out := make([]int, n)
	for p := 0; p < n; p++ {
		out[p] = p
		for _, x := range c.Pos[p] {
			sc[p] += x + 1
			if x >= Ring {
				sc[p] += 1000
			}
		}
	}
	if c.Won >= 0 {
		sc[c.Won] += 100000
	}
	for i := 1; i < n; i++ {
		for j := i; j > 0 && sc[out[j]] > sc[out[j-1]]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

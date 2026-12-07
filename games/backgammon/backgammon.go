// Package backgammon is the race of fifteen checkers each round a board of 24 points, for two players and two
// dice.
//
// Rules (the traditional game; docs/table-games.md names the sources):
//   - Each player moves from their 24 point down to their 1 point and then off the board. The two dice are two
//     moves; a double is four moves of that number.
//   - A checker may land on an empty point, an own point or a point with one checker of the other player (a
//     blot). That checker is hit: it goes to the bar and must enter in the other player's home board before
//     any other checker of its owner moves.
//   - Both dice must be played when possible. When only one can be played, the higher one when possible.
//   - With all fifteen checkers in the home board a player bears them off; a die higher than the highest point
//     bears off from that point.
//   - The first to bear off all fifteen wins: a single game; a gammon when the other has borne off none; a
//     backgammon when the other also has a checker on the bar or in the winner's home board. No doubling cube.
//   - Variant: the player chosen in the set-up (or the tablet by chance) begins and rolls both dice.
//
// The tablet may play either seat at three levels (ai.go).
package backgammon

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/table"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "backgammon", Title: "Backgammon", Blurb: "Race your fifteen checkers home and off: two players, two dice.",
		New: newGame, Load: load}
}

const (
	maxUndo = 120
	// Think is the time limit of a tablet player's search.
	thinkLimit = 3 * time.Second
)

var rules = table.Rules{Min: 2, Max: 2, OneSide: true}

// Results of a finished game.
const (
	Single   = 1
	Gammon   = 2
	Backgame = 3 // a backgammon
)

// core is one position: what undo restores. Each player's checkers are counted in that player's own numbering:
// 0 borne off, 1 to 24 the points, 25 the bar. Player 0's point i is player 1's point 25-i.
type core struct {
	Board  [2][26]int `json:"board"`
	Turn   int        `json:"turn"`
	Dice   []int      `json:"dice"`   // the roll of this turn; empty before the roll
	Left   []int      `json:"left"`   // the dice still to play
	Done   [][3]int   `json:"done"`   // this turn's steps so far: from, to, die (own numbering)
	Last   [][3]int   `json:"last"`   // the steps of the last finished turn
	LastBy int        `json:"lastBy"` // who played it, or -1
	Hits   int        `json:"hits"`   // checkers hit this turn
	Text   string     `json:"text"`
	Won    int        `json:"won"`    // the winner, or -1
	Result int        `json:"result"` // Single, Gammon or Backgame once won
	Moves  int        `json:"moves"`
}

type state struct {
	Players []table.Player `json:"players"`
	Dice    string         `json:"dice"`
	Begins  int            `json:"begins"` // the colour of the player who begins; -1: chance
	Now     core           `json:"now"`
	Undo    []core         `json:"undo"`
	rnd     *rand.Rand
}

type options struct {
	Players []table.Player `json:"players"`
	Dice    string         `json:"dice"`
	Begins  *int           `json:"begins"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{Dice: table.DiceReal}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	o.Players = table.Seats(o.Players, table.Defaults(2))
	g := &state{Players: table.Ordered(o.Players), Dice: o.Dice, Begins: -1, rnd: rnd}
	if o.Begins != nil {
		g.Begins = *o.Begins
	}
	if err := g.checkSetup(); err != nil {
		return nil, err
	}
	first := rnd.IntN(2)
	for p, pl := range g.Players {
		if pl.Colour == g.Begins {
			first = p
		}
	}
	s := Start()
	g.Now = core{Turn: first, Won: -1, LastBy: -1, Dice: []int{}, Left: []int{}, Done: [][3]int{}, Last: [][3]int{}}
	g.setPos(&g.Now, 0, s)
	g.Undo = []core{}
	g.Now.Text = table.Name(first) + " begins."
	return g, nil
}

func (g *state) checkSetup() error {
	if err := rules.Check(g.Players); err != nil {
		return err
	}
	if err := table.CheckDice(g.Dice); err != nil {
		return err
	}
	if g.Begins < -1 || g.Begins >= table.Colours {
		return kit.Errorf("bad first player")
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
		if err := checkCore(c); err != nil {
			return nil, err
		}
	}
	if g.Undo == nil {
		g.Undo = []core{}
	}
	g.rnd = table.Reseed(g.Now.Moves)
	return g, nil
}

func checkSteps(s [][3]int) error {
	if len(s) > 4 {
		return kit.Errorf("bad steps")
	}
	for _, x := range s {
		if x[0] < 1 || x[0] > 25 || x[1] < 0 || x[1] > 24 || x[2] < 1 || x[2] > 6 || x[1] >= x[0] {
			return kit.Errorf("bad steps")
		}
	}
	return nil
}

// checkCore tests a position from a file.
func checkCore(c core) error {
	if c.Turn < 0 || c.Turn > 1 || c.Won < -1 || c.Won > 1 || c.LastBy < -1 || c.LastBy > 1 || c.Hits < 0 || c.Hits > 4 || c.Moves < 0 || len(c.Text) > 200 {
		return kit.Errorf("bad position")
	}
	for p := 0; p < 2; p++ {
		n := 0
		for _, x := range c.Board[p] {
			if x < 0 || x > Checkers {
				return kit.Errorf("bad checkers")
			}
			n += x
		}
		if n != Checkers {
			return kit.Errorf("each player has fifteen checkers")
		}
	}
	for i := 1; i <= 24; i++ {
		if c.Board[0][i] > 0 && c.Board[1][25-i] > 0 {
			return kit.Errorf("two players on one point")
		}
	}
	for p := 0; p < 2; p++ {
		if (c.Board[p][0] == Checkers) != (c.Won == p) {
			return kit.Errorf("bad winner")
		}
	}
	if (c.Won >= 0) != (c.Result >= Single && c.Result <= Backgame) || c.Won < 0 && c.Result != 0 {
		return kit.Errorf("bad result")
	}
	if err := checkSteps(c.Done); err != nil {
		return err
	}
	if err := checkSteps(c.Last); err != nil {
		return err
	}
	switch len(c.Dice) {
	case 0:
		if len(c.Left) != 0 || len(c.Done) != 0 {
			return kit.Errorf("bad dice")
		}
	case 2:
		if c.Dice[0] < 1 || c.Dice[0] > 6 || c.Dice[1] < 1 || c.Dice[1] > 6 {
			return kit.Errorf("bad dice")
		}
		rest := toDice(Turn(int8(c.Dice[0]), int8(c.Dice[1])))
		if len(c.Left)+len(c.Done) != len(rest) {
			return kit.Errorf("bad dice")
		}
		for _, d := range c.Left {
			k := index(rest, d)
			if k < 0 {
				return kit.Errorf("bad dice")
			}
			rest = append(rest[:k], rest[k+1:]...)
		}
		if c.Won < 0 && len(c.Left) > 0 {
			p := pos(c)
			if len(p.Steps(fromDice(c.Left))) == 0 {
				return kit.Errorf("a turn without a move")
			}
		}
	default:
		return kit.Errorf("bad dice")
	}
	return nil
}

func index(xs []int, x int) int {
	for i, y := range xs {
		if y == x {
			return i
		}
	}
	return -1
}

func toDice(d []int8) []int {
	out := make([]int, len(d))
	for i, x := range d {
		out[i] = int(x)
	}
	return out
}

func fromDice(d []int) []int8 {
	out := make([]int8, len(d))
	for i, x := range d {
		out[i] = int8(x)
	}
	return out
}

// pos gives the position from the side of the player to move.
func pos(c core) Pos {
	var p Pos
	me, op := c.Board[c.Turn], c.Board[1-c.Turn]
	for i := 0; i <= 25; i++ {
		p.Me[i] = int8(me[i])
	}
	for i := 1; i <= 24; i++ {
		p.Op[i] = int8(op[25-i])
	}
	p.OpBar, p.OpOff = int8(op[25]), int8(op[0])
	return p
}

// setPos writes a position seen from player who back into c.
func (g *state) setPos(c *core, who int, p Pos) {
	for i := 0; i <= 25; i++ {
		c.Board[who][i] = int(p.Me[i])
	}
	op := &c.Board[1-who]
	for i := 1; i <= 24; i++ {
		op[25-i] = int(p.Op[i])
	}
	op[25], op[0] = int(p.OpBar), int(p.OpOff)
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
	d.Dice = append([]int{}, c.Dice...)
	d.Left = append([]int{}, c.Left...)
	d.Done = append([][3]int{}, c.Done...)
	d.Last = append([][3]int{}, c.Last...)
	return d
}

func (g *state) pop() {
	g.Now = g.Undo[len(g.Undo)-1]
	g.Undo = g.Undo[:len(g.Undo)-1]
}

// setDice starts the moves of a roll; with no legal step the turn passes at once.
func (g *state) setDice(a, b int) {
	c := &g.Now
	c.Dice = []int{a, b}
	c.Left = toDice(Turn(int8(a), int8(b)))
	c.Done = [][3]int{}
	c.Moves++
	p := pos(*c)
	if len(p.Steps(fromDice(c.Left))) == 0 {
		g.endTurn()
		return
	}
	c.Text = fmt.Sprintf("%s rolled %d and %d.", table.Name(c.Turn), a, b)
}

// step plays one checker for the player to move; s must be legal.
func (g *state) step(s Step) {
	c := &g.Now
	p := pos(*c)
	if p.Apply(s) {
		c.Hits++
	}
	g.setPos(c, c.Turn, p)
	c.Left = toDice(without(fromDice(c.Left), s.Die))
	c.Done = append(c.Done, [3]int{int(s.From), int(s.To), int(s.Die)})
	c.Moves++
	if p.Won() {
		g.endTurn()
		return
	}
	if len(p.Steps(fromDice(c.Left))) == 0 {
		g.endTurn()
		return
	}
	c.Text = fmt.Sprintf("%s rolled %d and %d.", table.Name(c.Turn), c.Dice[0], c.Dice[1])
}

// endTurn closes the turn: the text names what was played, then the win or the next player.
func (g *state) endTurn() {
	c := &g.Now
	me := table.Name(c.Turn)
	hits := c.Hits
	c.Hits = 0
	var text string
	switch {
	case len(c.Done) == 0:
		text = fmt.Sprintf("%s rolled %d and %d: no move.", me, c.Dice[0], c.Dice[1])
	case hits > 0:
		text = fmt.Sprintf("%s played %d and %d and hit.", me, c.Dice[0], c.Dice[1])
	default:
		text = fmt.Sprintf("%s played %d and %d.", me, c.Dice[0], c.Dice[1])
	}
	c.Last, c.LastBy = c.Done, c.Turn
	c.Done = [][3]int{}
	c.Left = []int{}
	c.Dice = []int{}
	if c.Board[c.Turn][0] == Checkers {
		c.Won = c.Turn
		c.Result = result(*c, c.Turn)
		c.Text = text + " " + me + " " + [...]string{"", "wins.", "wins a gammon.", "wins a backgammon."}[c.Result]
		return
	}
	c.Turn = 1 - c.Turn
	c.Text = text + " Now " + table.Name(c.Turn) + "."
}

// result: a single game, a gammon or a backgammon for winner w.
func result(c core, w int) int {
	l := c.Board[1-w]
	if l[0] > 0 {
		return Single
	}
	if l[25] > 0 {
		return Backgame
	}
	for i := 19; i <= 24; i++ { // the loser's 19..24 are the winner's home board
		if l[i] > 0 {
			return Backgame
		}
	}
	return Gammon
}

// spot turns player p's own point (1..24) into the board point of the screen (player 0's numbering) and back;
// 0 (off) and 25 (the bar) stay.
func spot(p, i int) int {
	if p == 1 && i >= 1 && i <= 24 {
		return 25 - i
	}
	return i
}

func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Dice []int `json:"dice"` // the two dice a person rolled
		Roll bool  `json:"roll"` // the tablet rolls
		Move []int `json:"move"` // from, to: board points 1..24, 25 the bar, 0 off
		Undo bool  `json:"undo"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	c := &g.Now
	tab := g.Players[c.Turn].Tablet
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
	case a.Dice != nil || a.Roll:
		if len(c.Dice) != 0 {
			return kit.Errorf("move the checkers first")
		}
		if g.Dice == table.DiceTablet {
			if tab {
				return kit.Errorf("wait for the tablet")
			}
			if !a.Roll || a.Dice != nil {
				return kit.Errorf("the tablet rolls in this game")
			}
			g.push()
			g.setDice(table.Roll(g.rnd), table.Roll(g.rnd))
			return nil
		}
		if a.Roll || len(a.Dice) != 2 || a.Dice[0] < 1 || a.Dice[0] > 6 || a.Dice[1] < 1 || a.Dice[1] > 6 {
			return kit.Errorf("enter two dice, 1 to 6")
		}
		g.push()
		g.setDice(a.Dice[0], a.Dice[1])
	case a.Move != nil:
		if tab {
			return kit.Errorf("wait for the tablet")
		}
		if len(c.Left) == 0 {
			return kit.Errorf("roll first")
		}
		if len(a.Move) != 2 || a.Move[0] < 1 || a.Move[0] > 25 || a.Move[1] < 0 || a.Move[1] > 24 {
			return kit.Errorf("bad move")
		}
		from, to := int8(spot(c.Turn, a.Move[0])), int8(spot(c.Turn, a.Move[1]))
		var pick *Step
		for _, s := range pos(*c).Steps(fromDice(c.Left)) {
			if s.From == from && s.To == to && (pick == nil || s.Die < pick.Die) {
				pick = &s
			}
		}
		if pick == nil {
			return kit.Errorf("that move is not allowed")
		}
		g.push()
		g.step(*pick)
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

// personActs: in position c a person acts (a person's turn, or the dice of a tablet seat with real dice).
func (g *state) personActs(c core) bool {
	return c.Won < 0 && (!g.Players[c.Turn].Tablet || g.Dice == table.DiceReal && len(c.Dice) == 0)
}

func (g *state) canUndo() bool {
	for _, c := range g.Undo {
		if g.personActs(c) {
			return true
		}
	}
	return false
}

// Think: a tablet seat rolls (when the tablet rolls) and then plays its whole roll at once, each after a pause
// the people can follow. The search has a time limit and stops when the player leaves the game.
func (g *state) Think() func(ctx context.Context) func() {
	c := g.Now
	if c.Won >= 0 || !g.Players[c.Turn].Tablet {
		return nil
	}
	n := c.Moves
	if len(c.Dice) == 0 {
		if g.Dice == table.DiceReal {
			return nil
		}
		return func(ctx context.Context) func() {
			if !table.Wait(ctx) {
				return nil
			}
			return func() {
				if g.Now.Moves != n || g.Now.Won >= 0 || len(g.Now.Dice) != 0 {
					return
				}
				g.push()
				g.setDice(table.Roll(g.rnd), table.Roll(g.rnd))
			}
		}
	}
	p, left, level := pos(c), fromDice(c.Left), g.Players[c.Turn].Level
	rnd := rand.New(rand.NewPCG(g.rnd.Uint64(), g.rnd.Uint64()))
	return func(ctx context.Context) func() {
		if !table.Wait(ctx) {
			return nil
		}
		tctx, cancel := context.WithTimeout(ctx, thinkLimit)
		play := Choose(tctx, p, left, level, rnd)
		cancel()
		if ctx.Err() != nil {
			return nil
		}
		return func() {
			if g.Now.Moves != n || g.Now.Won >= 0 {
				return
			}
			g.push()
			if len(play.Steps) == 0 {
				g.endTurn()
				return
			}
			for _, s := range play.Steps {
				if g.Now.Won >= 0 || g.Now.Turn != c.Turn || len(g.Now.Left) == 0 {
					break
				}
				g.step(s)
			}
		}
	}
}

type playerView struct {
	table.Player
	Off  int `json:"off"`
	Bar  int `json:"bar"`
	Pips int `json:"pips"`
}

type pointView struct {
	N   int `json:"n"`   // checkers on the point
	Who int `json:"who"` // their player, or -1
}

type view struct {
	Players []playerView `json:"players"`
	Points  []pointView  `json:"points"` // board points 1..24 (player 0's numbering) at 0..23
	Turn    int          `json:"turn"`
	Dice    string       `json:"dice"`
	Begins  int          `json:"begins"`
	Faces   []int        `json:"faces"` // the dice of this turn: two, or four for a double
	Used    []bool       `json:"used"`  // which of them are played
	Roll    bool         `json:"roll"`  // a person enters or taps the roll now
	Moves   [][2]int     `json:"moves"` // the legal steps of a person now: from, to (board points, 25 bar, 0 off)
	Last    [][2]int     `json:"last"`  // this turn's steps, or else the last turn's
	LastBy  int          `json:"lastBy"`
	Text    string       `json:"text"`
	Prompt  string       `json:"prompt"`
	Won     int          `json:"won"`
	Result  int          `json:"result"`
	Over    bool         `json:"over"`
	CanUndo bool         `json:"canUndo"`
}

func (g *state) View() any {
	c := g.Now
	v := view{Turn: c.Turn, Dice: g.Dice, Begins: g.Begins, Text: c.Text, Won: c.Won, Result: c.Result,
		Over: c.Won >= 0, CanUndo: g.canUndo(), Faces: []int{}, Used: []bool{}, Moves: [][2]int{}, Last: [][2]int{}}
	for p, pl := range g.Players {
		q := pos(c)
		if p != c.Turn {
			q = q.Flip()
		}
		v.Players = append(v.Players, playerView{Player: pl, Off: c.Board[p][0], Bar: c.Board[p][25], Pips: q.Pips()})
	}
	for b := 1; b <= 24; b++ {
		pt := pointView{Who: -1}
		if n := c.Board[0][b]; n > 0 {
			pt = pointView{N: n, Who: 0}
		} else if n := c.Board[1][25-b]; n > 0 {
			pt = pointView{N: n, Who: 1}
		}
		v.Points = append(v.Points, pt)
	}
	if len(c.Dice) == 2 {
		v.Faces = toDice(Turn(int8(c.Dice[0]), int8(c.Dice[1])))
		rest := append([]int{}, c.Left...)
		for _, f := range v.Faces {
			k := index(rest, f)
			v.Used = append(v.Used, k < 0)
			if k >= 0 {
				rest = append(rest[:k], rest[k+1:]...)
			}
		}
	}
	steps, by := c.Done, c.Turn
	if len(steps) == 0 {
		steps, by = c.Last, c.LastBy
	}
	if by >= 0 {
		for _, s := range steps {
			v.Last = append(v.Last, [2]int{spot(by, s[0]), spot(by, s[1])})
		}
	}
	v.LastBy = by
	tab := g.Players[c.Turn].Tablet
	me := table.Name(c.Turn)
	v.Roll = !v.Over && len(c.Dice) == 0 && (!tab || g.Dice == table.DiceReal)
	if !v.Over && !tab && len(c.Left) > 0 {
		for _, s := range pos(c).Steps(fromDice(c.Left)) {
			m := [2]int{spot(c.Turn, int(s.From)), spot(c.Turn, int(s.To))}
			if index2(v.Moves, m) < 0 {
				v.Moves = append(v.Moves, m)
			}
		}
	}
	switch {
	case v.Over:
		v.Prompt = me + " " + [...]string{"", "wins.", "wins a gammon.", "wins a backgammon."}[c.Result]
	case len(c.Dice) == 0 && tab && g.Dice == table.DiceReal:
		v.Prompt = "Roll for " + me + ", tap both numbers."
	case len(c.Dice) == 0 && tab:
		v.Prompt = me + " (tablet) rolls."
	case len(c.Dice) == 0 && g.Dice == table.DiceTablet:
		v.Prompt = me + ": tap \"Roll the dice\"."
	case len(c.Dice) == 0:
		v.Prompt = me + ": roll, tap both numbers."
	case tab:
		v.Prompt = me + " (tablet) moves."
	default:
		v.Prompt = "Tap a ringed checker, then a ring where it goes."
	}
	return v
}

func index2(xs [][2]int, x [2]int) int {
	for i, y := range xs {
		if y == x {
			return i
		}
	}
	return -1
}

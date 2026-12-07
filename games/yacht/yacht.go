// Package yacht is the dice game with a score sheet for 1 to 6 players and five dice.
//
// Rules (the traditional twelve-row game; docs/table-games.md names the sources):
//   - A turn has up to three rolls. Between rolls the player keeps any dice and rolls the rest.
//   - After the last roll the player writes a score in one open row of the sheet. A row that does not fit
//     scores 0. Each row is written once.
//   - Rows: Ones to Sixes (the sum of that number), Full house (three of one number and two of another: the
//     sum of all dice), Four of a kind (at least four alike: the sum of those four), Little straight (1-2-3-4-5:
//     30), Big straight (2-3-4-5-6: 30), Choice (the sum of all dice), Yacht (five alike: 50).
//   - Option, on by default (a later custom, not in the traditional rules): 35 bonus points for 63 or more in
//     Ones to Sixes.
//   - After 12 turns each the highest total wins; equal totals share the place.
//
// Real dice: a person rolls on the table and enters the five final dice. For a tablet seat a person rolls,
// the tablet says which dice it keeps, and the person enters the rolled dice. "The tablet rolls": the tablet
// rolls on Roll, and a tap on a die keeps it.
package yacht

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"sort"
	"strings"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/table"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "yacht", Title: "Yacht", Blurb: "Five dice and a score sheet, for 1 to 6 players.",
		New: newGame, Load: load}
}

const (
	Rows     = 12
	Dice     = 5
	maxRolls = 3
	maxUndo  = 80
	Open     = -1
	// Row numbers.
	FullHouse = 6
	FourKind  = 7
	Little    = 8
	Big       = 9
	Choice    = 10
	YachtRow  = 11
	BonusAt   = 63
	BonusPts  = 35
)

// RowNames are the rows of the sheet, as the page shows them.
var RowNames = [Rows]string{"Ones", "Twos", "Threes", "Fours", "Fives", "Sixes", "Full house", "Four of a kind",
	"Little straight", "Big straight", "Choice", "Yacht"}

var rules = table.Rules{Min: 1, Max: 6, PerSide: 2}

// core is one position: what undo restores.
type core struct {
	Sheet [][Rows]int `json:"sheet"` // per player: Open or the points written
	Turn  int         `json:"turn"`
	Roll  [Dice]int   `json:"roll"`  // the dice; 0 before the first roll
	Held  [Dice]bool  `json:"held"`  // dice kept for the next roll
	Rolls int         `json:"rolls"` // rolls made this turn, 0..3
	Ask   bool        `json:"ask"`   // a tablet seat waits: with real dice for a person to roll, else for its own roll
	Last  []int       `json:"last"`  // the last row written: player, row; empty if none
	Text  string      `json:"text"`
	Moves int         `json:"moves"`
}

type state struct {
	Players []table.Player `json:"players"`
	Dice    string         `json:"dice"`
	Bonus   bool           `json:"bonus"`
	Now     core           `json:"now"`
	Undo    []core         `json:"undo"`
	rnd     *rand.Rand
}

type options struct {
	Players []table.Player `json:"players"`
	Dice    string         `json:"dice"`
	Bonus   *bool          `json:"bonus"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{Dice: table.DiceReal}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	o.Players = table.Seats(o.Players, table.Defaults(2))
	g := &state{Players: table.Ordered(o.Players), Dice: o.Dice, Bonus: o.Bonus == nil || *o.Bonus, rnd: rnd}
	if err := g.checkSetup(); err != nil {
		return nil, err
	}
	g.Now = core{Sheet: make([][Rows]int, len(g.Players)), Last: []int{}}
	for p := range g.Now.Sheet {
		for r := range g.Now.Sheet[p] {
			g.Now.Sheet[p][r] = Open
		}
	}
	g.Undo = []core{}
	g.startTurn(&g.Now)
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

// checkCore tests a position from a file.
func (g *state) checkCore(c core) error {
	n := len(g.Players)
	if len(c.Sheet) != n || c.Turn < 0 || c.Turn >= n || c.Rolls < 0 || c.Rolls > maxRolls || c.Moves < 0 ||
		len(c.Text) > 300 {
		return kit.Errorf("bad position")
	}
	for p := range c.Sheet {
		for r, x := range c.Sheet[p] {
			if x != Open && (x < 0 || x > maxPoints(r)) {
				return kit.Errorf("bad score")
			}
		}
	}
	for i := 0; i < Dice; i++ {
		if (c.Rolls == 0 && (c.Roll[i] != 0 || c.Held[i])) || (c.Rolls > 0 && (c.Roll[i] < 1 || c.Roll[i] > 6)) {
			return kit.Errorf("bad dice")
		}
	}
	if len(c.Last) != 0 && (len(c.Last) != 2 || c.Last[0] < 0 || c.Last[0] >= n || c.Last[1] < 0 || c.Last[1] >= Rows) {
		return kit.Errorf("bad last row")
	}
	if c.Ask && (!g.Players[c.Turn].Tablet || c.Rolls >= maxRolls) {
		return kit.Errorf("bad wait")
	}
	if g.over(c) && c.Rolls != 0 {
		return kit.Errorf("dice after the end")
	}
	return nil
}

func maxPoints(r int) int {
	switch {
	case r < 6:
		return 5 * (r + 1)
	case r == FullHouse, r == Choice:
		return 30
	case r == FourKind:
		return 24
	case r == YachtRow:
		return 50
	}
	return 30
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// Score is the points dice d give in row r.
func Score(d [Dice]int, r int) int {
	var n [7]int
	sum := 0
	for _, x := range d {
		n[x]++
		sum += x
	}
	switch {
	case r < 6:
		return n[r+1] * (r + 1)
	case r == FullHouse:
		three, two := false, false
		for v := 1; v <= 6; v++ {
			three = three || n[v] == 3
			two = two || n[v] == 2
		}
		if three && two {
			return sum
		}
	case r == FourKind:
		for v := 1; v <= 6; v++ {
			if n[v] >= 4 {
				return 4 * v
			}
		}
	case r == Little, r == Big:
		lo := 1
		if r == Big {
			lo = 2
		}
		for v := lo; v < lo+5; v++ {
			if n[v] != 1 {
				return 0
			}
		}
		return 30
	case r == Choice:
		return sum
	case r == YachtRow:
		for v := 1; v <= 6; v++ {
			if n[v] == 5 {
				return 50
			}
		}
	}
	return 0
}

// totals gives the sum of Ones to Sixes, the bonus and the whole total of player p.
func (g *state) totals(c core, p int) (upper, bonus, total int) {
	for r, x := range c.Sheet[p] {
		if x == Open {
			continue
		}
		if r < 6 {
			upper += x
		}
		total += x
	}
	if g.Bonus && upper >= BonusAt {
		bonus = BonusPts
	}
	return upper, bonus, total + bonus
}

func (g *state) over(c core) bool {
	for p := range c.Sheet {
		for _, x := range c.Sheet[p] {
			if x == Open {
				return false
			}
		}
	}
	return true
}

func (g *state) startTurn(c *core) {
	c.Roll, c.Held, c.Rolls = [Dice]int{}, [Dice]bool{}, 0
	c.Ask = g.Players[c.Turn].Tablet
}

func (g *state) push() {
	g.Undo = append(g.Undo, copyCore(g.Now))
	if len(g.Undo) > maxUndo {
		g.Undo = g.Undo[1:]
	}
}

func copyCore(c core) core {
	d := c
	d.Sheet = append([][Rows]int(nil), c.Sheet...)
	d.Last = append([]int{}, c.Last...)
	return d
}

func diceText(d []int) string {
	s := make([]string, len(d))
	for i, x := range d {
		s[i] = fmt.Sprint(x)
	}
	return strings.Join(s, " ")
}

// kept gives the values of the held dice, in order.
func kept(c core) []int {
	out := []int{}
	for i, h := range c.Held {
		if h {
			out = append(out, c.Roll[i])
		}
	}
	return out
}

// write puts the dice into row r for the player to move and passes the turn.
func (g *state) write(r int) {
	c := &g.Now
	p := c.Turn
	pts := Score(c.Roll, r)
	c.Sheet[p][r] = pts
	c.Last = []int{p, r}
	c.Moves++
	text := fmt.Sprintf("%s wrote %d in %s.", table.Name(p), pts, RowNames[r])
	if g.over(*c) {
		c.Roll, c.Held, c.Rolls, c.Ask = [Dice]int{}, [Dice]bool{}, 0, false
		rk := g.rank(*c)
		_, _, best := g.totals(*c, rk[0])
		c.Text = text + " " + table.Name(rk[0]) + " wins with " + fmt.Sprint(best) + "."
		return
	}
	c.Turn = (p + 1) % len(g.Players)
	g.startTurn(c)
	c.Text = text + " Now " + table.Name(c.Turn) + "."
}

// rollFree rolls the dice that are not held.
func (g *state) rollFree() {
	c := &g.Now
	for i := range c.Roll {
		if !c.Held[i] {
			c.Roll[i] = table.Roll(g.rnd)
		}
	}
	c.Rolls++
	c.Ask = false
	c.Moves++
	c.Text = fmt.Sprintf("%s rolled %s.", table.Name(c.Turn), diceText(c.Roll[:]))
}

func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Enter []int `json:"enter"` // real dice: the five dice, the kept dice first
		Roll  bool  `json:"roll"`  // the tablet rolls the dice that are not kept
		Hold  *int  `json:"hold"`  // keep or free a die
		Write *int  `json:"write"` // write the dice into a row
		Undo  bool  `json:"undo"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	c := &g.Now
	tablet := g.Players[c.Turn].Tablet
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
	case g.over(*c):
		return kit.Errorf("the game is over")
	case a.Enter != nil:
		if g.Dice != table.DiceReal {
			return kit.Errorf("the tablet rolls in this game")
		}
		if tablet && !c.Ask || !tablet && c.Rolls != 0 {
			return kit.Errorf("no dice to enter now")
		}
		if len(a.Enter) != Dice {
			return kit.Errorf("enter five dice")
		}
		k := kept(*c)
		for i, x := range a.Enter {
			if x < 1 || x > 6 || (i < len(k) && x != k[i]) {
				return kit.Errorf("bad dice")
			}
		}
		g.push()
		for i := range c.Roll {
			c.Roll[i] = a.Enter[i]
			c.Held[i] = false
		}
		c.Rolls++
		if !tablet {
			c.Rolls = maxRolls
		}
		c.Ask = false
		c.Moves++
		c.Text = fmt.Sprintf("%s: %s.", table.Name(c.Turn), diceText(c.Roll[:]))
	case tablet:
		return kit.Errorf("wait for the tablet")
	case a.Roll:
		if g.Dice != table.DiceTablet {
			return kit.Errorf("enter the real dice")
		}
		if c.Rolls >= maxRolls {
			return kit.Errorf("no rolls left")
		}
		g.push()
		g.rollFree()
	case a.Hold != nil:
		i := *a.Hold
		if g.Dice != table.DiceTablet || c.Rolls == 0 || c.Rolls >= maxRolls || i < 0 || i >= Dice {
			return kit.Errorf("cannot keep this die now")
		}
		// Keeping is not a step of its own for undo: it changes no score and no roll.
		c.Held[i] = !c.Held[i]
	case a.Write != nil:
		r := *a.Write
		if c.Rolls == 0 {
			return kit.Errorf("roll first")
		}
		if r < 0 || r >= Rows || c.Sheet[c.Turn][r] != Open {
			return kit.Errorf("this row is taken")
		}
		g.push()
		g.write(r)
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

func (g *state) pop() {
	g.Now = g.Undo[len(g.Undo)-1]
	g.Undo = g.Undo[:len(g.Undo)-1]
}

// personActs: in position c a person acts (a person's turn, or rolling for a tablet seat with real dice).
func (g *state) personActs(c core) bool {
	return !g.Players[c.Turn].Tablet || (g.Dice == table.DiceReal && c.Ask)
}

func (g *state) canUndo() bool {
	for _, c := range g.Undo {
		if g.personActs(c) {
			return true
		}
	}
	return false
}

// thinkLimit bounds the tablet's thought; on time out it plays the plain choice of level 1.
var thinkLimit = 3 * time.Second

// Think: a tablet seat rolls, keeps and writes, one visible step after each pause.
func (g *state) Think() func(ctx context.Context) func() {
	c := g.Now
	if g.over(c) || !g.Players[c.Turn].Tablet || (c.Ask && g.Dice == table.DiceReal) {
		return nil
	}
	n := c.Moves
	cc := copyCore(c)
	lv := g.Players[c.Turn].Level
	seed := g.rnd.Uint64()
	bonus := g.Bonus
	return func(ctx context.Context) func() {
		if !table.Wait(ctx) {
			return nil
		}
		var keep [Dice]bool
		row := -1
		if !(cc.Rolls == 0 || cc.Ask) {
			tctx, cancel := context.WithTimeout(ctx, thinkLimit)
			keep, row = decide(tctx, cc, lv, bonus, kit.Rand(seed, 5))
			cancel()
			if ctx.Err() != nil {
				return nil
			}
		}
		return func() {
			if g.Now.Moves != n || g.over(g.Now) {
				return
			}
			c := &g.Now
			g.push()
			switch {
			case c.Rolls == 0 || c.Ask:
				g.rollFree()
			case row >= 0:
				g.write(row)
			default:
				c.Held = keep
				c.Ask = true
				c.Moves++
				free := Dice - len(kept(*c))
				if g.Dice == table.DiceReal {
					c.Text = fmt.Sprintf("%s keeps %s. Roll %d %s for it.", table.Name(c.Turn), keepText(*c), free, plural(free, "die", "dice"))
				} else {
					c.Text = fmt.Sprintf("%s keeps %s and rolls again.", table.Name(c.Turn), keepText(*c))
				}
			}
		}
	}
}

func keepText(c core) string {
	k := kept(c)
	if len(k) == 0 {
		return "no dice"
	}
	return diceText(k)
}

func plural(n int, one, more string) string {
	if n == 1 {
		return one
	}
	return more
}

// rank orders the players by total, highest first; equal totals keep seat order.
func (g *state) rank(c core) []int {
	out := make([]int, len(g.Players))
	tot := make([]int, len(g.Players))
	for p := range out {
		out[p] = p
		_, _, tot[p] = g.totals(c, p)
	}
	sort.SliceStable(out, func(i, j int) bool { return tot[out[i]] > tot[out[j]] })
	return out
}

type playerView struct {
	table.Player
	Rows  [Rows]int `json:"rows"`
	Upper int       `json:"upper"`
	Bonus int       `json:"bonus"`
	Total int       `json:"total"`
	Place int       `json:"place"` // 1 for the best total; equal totals share a place
}

type view struct {
	Players []playerView `json:"players"`
	Names   []string     `json:"names"`
	Turn    int          `json:"turn"`
	Roll    [Dice]int    `json:"roll"`
	Held    [Dice]bool   `json:"held"`
	Rolls   int          `json:"rolls"`
	Dice    string       `json:"dice"`
	Bonus   bool         `json:"bonus"`
	Preview [Rows]int    `json:"preview"` // the points of each open row with these dice; -1: taken or no dice
	CanRoll bool         `json:"canRoll"` // a person may tap Roll
	CanHold bool         `json:"canHold"`
	CanPick bool         `json:"canPick"` // a person may write a row
	Enter   bool         `json:"enter"`   // a person enters real dice now
	Fixed   []int        `json:"fixed"`   // the kept dice the entry starts with
	Last    []int        `json:"last"`
	Text    string       `json:"text"`
	Prompt  string       `json:"prompt"`
	Over    bool         `json:"over"`
	Rank    []int        `json:"rank"`
	CanUndo bool         `json:"canUndo"`
}

func (g *state) View() any {
	c := g.Now
	v := view{Names: RowNames[:], Turn: c.Turn, Roll: c.Roll, Held: c.Held, Rolls: c.Rolls, Dice: g.Dice, Bonus: g.Bonus,
		Last: c.Last, Text: c.Text, Over: g.over(c), Rank: g.rank(c), CanUndo: g.canUndo(), Fixed: kept(c)}
	for p, pl := range g.Players {
		pv := playerView{Player: pl, Rows: c.Sheet[p]}
		pv.Upper, pv.Bonus, pv.Total = g.totals(c, p)
		v.Players = append(v.Players, pv)
	}
	for i, p := range v.Rank {
		v.Players[p].Place = i + 1
		if i > 0 && v.Players[p].Total == v.Players[v.Rank[i-1]].Total {
			v.Players[p].Place = v.Players[v.Rank[i-1]].Place
		}
	}
	for r := range v.Preview {
		v.Preview[r] = -1
		if c.Rolls > 0 && !v.Over && c.Sheet[c.Turn][r] == Open {
			v.Preview[r] = Score(c.Roll, r)
		}
	}
	me := table.Name(c.Turn)
	tablet := g.Players[c.Turn].Tablet
	real := g.Dice == table.DiceReal
	switch {
	case v.Over:
		w := v.Rank[0]
		v.Prompt = table.Name(w) + " wins."
	case tablet && real && c.Ask && c.Rolls == 0:
		v.Enter = true
		v.Prompt = "Roll five dice for " + me + " (tablet), then tap them."
	case tablet && real && c.Ask:
		v.Enter = true
		free := Dice - len(v.Fixed)
		v.Prompt = fmt.Sprintf("%s keeps %s. Roll %d %s for it, then tap them.", me, diceText(v.Fixed), free, plural(free, "die", "dice"))
	case tablet:
		v.Prompt = me + " (tablet) plays."
	case real && c.Rolls == 0:
		v.Enter = true
		v.Prompt = me + ": roll up to three times, then tap the five dice."
	case c.Rolls == 0:
		v.CanRoll = true
		v.Prompt = me + ": tap Roll."
	case c.Rolls < maxRolls:
		v.CanRoll, v.CanHold, v.CanPick = true, true, true
		v.Prompt = fmt.Sprintf("%s: tap dice to keep, roll again (%d left), or tap a row.", me, maxRolls-c.Rolls)
	default:
		v.CanPick = true
		v.Prompt = me + ": tap a row to write the dice."
	}
	if real && !tablet && c.Rolls > 0 && !v.Over {
		v.CanPick = true
	}
	return v
}

// Package dicecore holds what the dice games of the "Cards and dice" tab share: Ten thousand, Pig, Hundred,
// Ship, captain and crew, and Shut the box. It is not a game and has no line in games.list.
//
// Every one of these games is a row of turns. In a turn the player throws dice, the game reads the throw, and
// the player decides: throw on, keep dice, shut tiles, or stop and write the turn. The package keeps the
// parts that are the same in all five: the seats (kit/table), the options, real dice or the tablet's dice,
// who may act now, undo, the tablet's turn and the view's common keys. Each game keeps its rules.
//
// Real dice are the default: the people roll on the table and tap the numbers (shell/DicePad.qml). With real
// dice a person also rolls for a tablet seat, and the tablet decides what to keep and when to stop.
//
// Undo takes back a person's choice and real dice that were tapped in wrong. It never takes back a throw of
// the tablet's dice: that throw is final, else a person could throw again until the dice suit.
package dicecore

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"

	"gamespaper/kit"
	"gamespaper/kit/table"
)

// Phases of a position.
const (
	PhThrow  = "throw"  // the player on turn throws (or, where the game allows it, stops)
	PhChoose = "choose" // the player on turn chooses from the throw (dice to keep, tiles to shut)
	PhOver   = "over"
)

// Modes.
const (
	ModeHere = "here" // one tablet: people and tablet seats
	ModeTwo  = "two"  // the game inside a match on two devices (kit/duo): exactly two people
)

// MaxUndo bounds the undo steps a save may hold.
const MaxUndo = 80

// Spec is what a game tells the package about its setup.
type Spec struct {
	Min, Max int   // players
	Goals    []int // the goals a game may have; the first is the default. nil: the game has no goal.
	Dice     int   // dice of a full throw
}

// Setup is the fixed part of a game: who plays, the dice, the goal.
type Setup struct {
	Mode    string         `json:"mode"`
	Players []table.Player `json:"players"`
	Dice    string         `json:"dice"`
	Goal    int            `json:"goal"`
}

type options struct {
	Mode    string         `json:"mode"`
	Players []table.Player `json:"players"`
	Dice    *string        `json:"dice"`
	Goal    int            `json:"goal"`
}

// NewSetup reads new-game options: {"players":[{"colour":0},{"colour":1,"tablet":true,"level":2}],
// "dice":"real","goal":100}. Every key may be left out. Mode "two" (kit/duo) seats two people.
// Without "dice", people roll real dice round one tablet, and on two devices the tablet rolls: there a seat
// types its own throw and the other seat cannot check it, so real dice on two devices must be chosen.
func NewSetup(raw json.RawMessage, sp Spec) (Setup, error) {
	o := options{Mode: ModeHere}
	if err := kit.Decode(raw, &o); err != nil {
		return Setup{}, err
	}
	dice := table.DiceReal
	if o.Mode == ModeTwo {
		dice = table.DiceTablet
	}
	if o.Dice != nil {
		dice = *o.Dice
	}
	def := []table.Player{{Colour: 0}, {Colour: 1, Tablet: true, Level: 2}}
	if o.Mode == ModeTwo {
		def = []table.Player{{Colour: 0}, {Colour: 1}}
	}
	s := Setup{Mode: o.Mode, Players: table.Seats(o.Players, def), Dice: dice, Goal: o.Goal}
	if s.Goal == 0 && len(sp.Goals) > 0 {
		s.Goal = sp.Goals[0]
	}
	// Everyone sits round one tablet that lies upright: the sides only keep the table kit's check.
	s.Players = slices.Clone(s.Players)
	for i := range s.Players {
		if i < len(table.Sides) {
			s.Players[i].Side = table.Sides[i]
		}
	}
	return s, s.Check(sp)
}

// Check tests a setup, from new options or from a save.
func (s Setup) Check(sp Spec) error {
	if len(s.Players) > len(table.Sides) {
		return kit.Errorf("this game needs %d to %d players", sp.Min, sp.Max)
	}
	for i, p := range s.Players {
		if p.Side != table.Sides[i] {
			return kit.Errorf("bad side")
		}
	}
	if err := (table.Rules{Min: sp.Min, Max: sp.Max, OneSide: true}).Check(s.Players); err != nil {
		return err
	}
	if err := table.CheckDice(s.Dice); err != nil {
		return err
	}
	if len(sp.Goals) == 0 && s.Goal != 0 || len(sp.Goals) > 0 && !slices.Contains(sp.Goals, s.Goal) {
		return kit.Errorf("bad goal")
	}
	switch s.Mode {
	case ModeHere:
	case ModeTwo:
		if len(s.Players) != 2 || s.Players[0].Tablet || s.Players[1].Tablet {
			return kit.Errorf("on two devices, two people play")
		}
	default:
		return kit.Errorf("bad mode")
	}
	return nil
}

// Tablet tells whether the tablet plays seat i.
func (s Setup) Tablet(i int) bool { return s.Players[i].Tablet }

// Real tells whether people roll real dice.
func (s Setup) Real() bool { return s.Dice == table.DiceReal }

// RealTwo is the notice of a game on two devices with real dice: each seat types its own throw, unchecked. Both
// seats see it for the whole game.
const RealTwo = "Real dice: each player types their own throw. The tablets cannot check it."

// Notice is the line both seats see for the whole game, empty when there is nothing to say.
func (s Setup) Notice() string {
	if s.Mode == ModeTwo && s.Real() {
		return RealTwo
	}
	return ""
}

// Pos is the part of a position every dice game has.
type Pos struct {
	Turn  int    `json:"turn"`  // the seat on turn
	Phase string `json:"phase"` // PhThrow, PhChoose or PhOver
	Throw []int  `json:"throw"` // the dice of the last throw, empty before the first throw of a turn
	Total int    `json:"total"` // the turn's points, not yet written
	Rolls int    `json:"rolls"` // throws in this turn
	Ask   bool   `json:"ask"`   // a tablet seat with real dice waits for a person to throw for it
	Score []int  `json:"score"` // per seat: the points written
	Last  []int  `json:"last"`  // per seat: what its last turn wrote, -1 before its first turn
	Turns []int  `json:"turns"` // per seat: turns played
	Won   int    `json:"won"`   // at the end: the winner, -1 for a draw; -1 while the game runs
	Text  string `json:"text"`  // the last thing that happened, with seat tokens {0}..{3}
	Moves int    `json:"moves"` // changes so far: the tablet's thought applies only if this did not change
}

// NewPos starts the first turn of a game of n seats.
func NewPos(n int) Pos {
	p := Pos{Phase: PhThrow, Throw: []int{}, Score: make([]int, n), Last: make([]int, n), Turns: make([]int, n), Won: -1}
	for i := range p.Last {
		p.Last[i] = -1
	}
	p.Text = table.Name(0) + " begins."
	return p
}

// Check tests the common part of a loaded position against n seats and the dice of a full throw.
func (p Pos) Check(n, dice int) error {
	switch {
	case p.Turn < 0 || p.Turn >= n:
		return kit.Errorf("bad turn")
	case p.Phase != PhThrow && p.Phase != PhChoose && p.Phase != PhOver:
		return kit.Errorf("bad phase")
	case p.Throw == nil || len(p.Throw) > dice:
		return kit.Errorf("bad throw")
	case len(p.Score) != n || len(p.Last) != n || len(p.Turns) != n:
		return kit.Errorf("bad scores")
	case p.Rolls < 0 || p.Rolls > 1_000_000 || p.Moves < 0 || p.Moves > 100_000_000:
		return kit.Errorf("bad count")
	case p.Total < 0 || p.Total > 1_000_000:
		return kit.Errorf("bad turn total")
	case p.Won < -1 || p.Won >= n || p.Won >= 0 && p.Phase != PhOver:
		return kit.Errorf("bad winner")
	case len(p.Text) > 300:
		return kit.Errorf("bad text")
	}
	for _, d := range p.Throw {
		if d < 1 || d > 6 {
			return kit.Errorf("bad die")
		}
	}
	for i := range p.Score {
		if p.Score[i] < -1_000_000 || p.Score[i] > 1_000_000 || p.Last[i] < -1 || p.Last[i] > 1_000_000 ||
			p.Turns[i] < 0 || p.Turns[i] > 100_000 {
			return kit.Errorf("bad scores")
		}
	}
	return nil
}

// Over tells whether the game has ended.
func (p *Pos) Over() bool { return p.Phase == PhOver }

// Write ends the turn of the seat on turn: its last result is got, and its score becomes score.
func (p *Pos) Write(got, score int) {
	p.Last[p.Turn] = got
	p.Score[p.Turn] = score
	p.Turns[p.Turn]++
}

// Next gives the turn to the next seat and clears the turn's parts.
func (p *Pos) Next() {
	p.Turn = (p.Turn + 1) % len(p.Score)
	p.Phase = PhThrow
	p.Throw = []int{}
	p.Total, p.Rolls = 0, 0
	p.Ask = false
}

// AskDice makes the tablet seat on turn wait for a person to throw real dice for it, with line as the news. At a
// turn's first throw the line that ended the turn before stays in front, so the throw that ended it can still be
// read while the tablet waits.
func (p *Pos) AskDice(line string) {
	if p.Rolls == 0 && p.Moves > 0 && p.Text != "" {
		line = p.Text + " " + line
	}
	p.Ask = true
	p.Moves++
	p.Text = line
}

// End ends the game with winner w (-1: a draw).
func (p *Pos) End(w int) {
	p.Phase = PhOver
	p.Won = w
	p.Ask = false
}

// Rank orders the seats best first by better(a, b): a placed before b. Equal seats keep their order.
func Rank(n int, better func(a, b int) bool) []int {
	r := make([]int, n)
	for i := range r {
		r[i] = i
	}
	slices.SortStableFunc(r, func(a, b int) int {
		switch {
		case better(a, b):
			return -1
		case better(b, a):
			return 1
		}
		return 0
	})
	return r
}

// Places gives each seat its place (1 is first) from a ranking; equal seats share a place.
func Places(rank []int, same func(a, b int) bool) []int {
	pl := make([]int, len(rank))
	for k, s := range rank {
		if k > 0 && same(s, rank[k-1]) {
			pl[s] = pl[rank[k-1]]
		} else {
			pl[s] = k + 1
		}
	}
	return pl
}

// Read reads one action: an object with exactly one key out of keys. It gives the key and its raw value.
func Read(raw json.RawMessage, keys ...string) (string, json.RawMessage, error) {
	var m map[string]json.RawMessage
	if err := kit.Decode(raw, &m); err != nil || len(m) != 1 {
		return "", nil, kit.Errorf("unknown action")
	}
	for k, v := range m {
		if !slices.Contains(keys, k) {
			return "", nil, kit.Errorf("unknown action")
		}
		return k, v, nil
	}
	return "", nil, kit.Errorf("unknown action")
}

// True reads a value that must be true.
func True(v json.RawMessage) error {
	if string(bytes.TrimSpace(v)) != "true" {
		return kit.Errorf("unknown action")
	}
	return nil
}

// Ints reads a list of at most max small numbers.
func Ints(v json.RawMessage, max int) ([]int, error) {
	var xs []int
	if err := kit.Decode(v, &xs); err != nil || xs == nil || len(xs) > max {
		return nil, kit.Errorf("bad list")
	}
	for _, x := range xs {
		if x < -1000 || x > 1000 {
			return nil, kit.Errorf("bad list")
		}
	}
	return xs, nil
}

// Throw gives the dice of a throw from an "enter" action (real dice: the numbers tapped in) or a "roll"
// action (the tablet's dice). n is how many dice the throw has; one allows a throw of one die instead.
func (s Setup) Throw(key string, v json.RawMessage, n int, one bool, rnd *rand.Rand) ([]int, error) {
	switch key {
	case "enter":
		if !s.Real() {
			return nil, kit.Errorf("the tablet rolls in this game")
		}
		d, err := Ints(v, 6)
		if err != nil {
			return nil, kit.Errorf("bad dice")
		}
		if len(d) != n && !(one && len(d) == 1) {
			return nil, kit.Errorf("enter %d %s", n, Plural(n, "die", "dice"))
		}
		for _, x := range d {
			if x < 1 || x > 6 {
				return nil, kit.Errorf("bad dice")
			}
		}
		return d, nil
	case "roll", "one":
		if err := True(v); err != nil {
			return nil, err
		}
		if s.Real() {
			return nil, kit.Errorf("roll the real dice and tap the numbers")
		}
		if key == "one" {
			if !one {
				return nil, kit.Errorf("roll both dice")
			}
			n = 1
		}
		return RollN(rnd, n), nil
	}
	return nil, kit.Errorf("unknown action")
}

// RollN rolls n dice.
func RollN(rnd *rand.Rand, n int) []int {
	d := make([]int, n)
	for i := range d {
		d[i] = table.Roll(rnd)
	}
	return d
}

// May tells whether a person may send action key now: the seat on turn is a person, or the tablet seat waits
// for real dice. key "undo" is always the people's.
func (s Setup) May(p Pos, key string) error {
	switch {
	case key == "undo":
		return nil
	case p.Over():
		return kit.Errorf("the game is over")
	case !s.Tablet(p.Turn):
		if p.Ask {
			return kit.Errorf("bad position")
		}
		return nil
	case key == "enter" && p.Ask:
		return nil
	}
	return kit.Errorf("wait for the tablet")
}

// Undo is the undo stack of a game: the positions before the people's steps.
type Undo[P any] struct {
	Steps []P `json:"undo"`
}

// Push keeps a copy of now before a person's step.
func (u *Undo[P]) Push(now P) {
	u.Steps = append(u.Steps, Copy(now))
	if len(u.Steps) > MaxUndo {
		u.Steps = slices.Delete(u.Steps, 0, len(u.Steps)-MaxUndo)
	}
}

// Pop gives back the last position kept.
func (u *Undo[P]) Pop() (P, bool) {
	var z P
	if len(u.Steps) == 0 {
		return z, false
	}
	p := u.Steps[len(u.Steps)-1]
	u.Steps = u.Steps[:len(u.Steps)-1]
	return p, true
}

// Clear forgets every step: after a throw of the tablet's dice and after the tablet seat's choice.
func (u *Undo[P]) Clear() { u.Steps = []P{} }

// Copy copies a position through JSON (positions are small and hold slices).
func Copy[P any](p P) P {
	b, err := json.Marshal(p)
	if err != nil {
		panic(err)
	}
	var q P
	if err := json.Unmarshal(b, &q); err != nil {
		panic(err)
	}
	return q
}

// Seat is one seat in the view.
type Seat struct {
	Colour int  `json:"colour"`
	Tablet bool `json:"tablet"`
	Level  int  `json:"level"`
	Score  int  `json:"score"`
	Last   int  `json:"last"`
	Turns  int  `json:"turns"`
	Place  int  `json:"place"` // 1 is first, from the game's ranking now
}

// View is the common part of every dice game's view. The game adds its own keys.
type View struct {
	Mode    string `json:"mode"`
	Dice    string `json:"dice"`
	Goal    int    `json:"goal"`
	Players []Seat `json:"players"`
	Turn    int    `json:"turn"`
	Phase   string `json:"phase"`
	Throw   []int  `json:"throw"`
	Total   int    `json:"total"`
	Rolls   int    `json:"rolls"`
	Need    int    `json:"need"`    // dice of the next throw; 0: no throw now
	CanOne  bool   `json:"canOne"`  // the next throw may be one die
	Enter   bool   `json:"enter"`   // a person taps real dice in now
	CanRoll bool   `json:"canRoll"` // a person rolls the tablet's dice now
	CanBank bool   `json:"canBank"` // a person may stop and write the turn now
	Choose  bool   `json:"choose"`  // a person chooses from the throw now
	Ask     bool   `json:"ask"`
	CanUndo bool   `json:"canUndo"`
	Prompt  string `json:"prompt"` // what to do now, with seat tokens
	Text    string `json:"text"`
	Over    bool   `json:"over"`
	Won     int    `json:"won"`
	Rank    []int  `json:"rank"`
	Notice  string `json:"notice"` // a fact about the whole game, shown on both seats' screens (RealTwo)
}

// Base fills the common view. need is the dice of the next throw (0: none now), bank whether the seat on turn
// may stop now, rank the seats best first, places from Places.
func Base(s Setup, p Pos, need int, one, bank bool, undo bool, rank, places []int, prompt string) View {
	v := View{Mode: s.Mode, Dice: s.Dice, Goal: s.Goal, Turn: p.Turn, Phase: p.Phase, Throw: p.Throw, Total: p.Total,
		Rolls: p.Rolls, Ask: p.Ask, CanUndo: undo, Prompt: prompt, Text: p.Text, Over: p.Over(), Won: p.Won,
		Rank: rank, Players: []Seat{}, Notice: s.Notice()}
	for i, pl := range s.Players {
		v.Players = append(v.Players, Seat{Colour: pl.Colour, Tablet: pl.Tablet, Level: pl.Level, Score: p.Score[i],
			Last: p.Last[i], Turns: p.Turns[i], Place: places[i]})
	}
	if p.Over() {
		return v
	}
	person := !s.Tablet(p.Turn)
	if p.Phase == PhThrow && (person || p.Ask) {
		v.Need, v.CanOne = need, one && person
		v.Enter = s.Real() && need > 0
		v.CanRoll = !s.Real() && need > 0 && person
	}
	if p.Phase == PhThrow && person {
		v.CanBank = bank
	}
	v.Choose = p.Phase == PhChoose && person
	return v
}

// Prompt is the common line of what to do now, for the throw phase.
func Prompt(s Setup, p Pos, need int, bank bool) string {
	who := table.Name(p.Turn)
	switch {
	case p.Over():
		return ""
	case s.Tablet(p.Turn) && p.Ask:
		return fmt.Sprintf("Roll %s for %s and tap %s.", Count(need), who, numbers(need))
	case s.Tablet(p.Turn):
		return who + " thinks."
	case p.Phase != PhThrow:
		return ""
	case s.Real() && bank:
		return fmt.Sprintf("%s: roll %s, or stop.", who, Count(need))
	case s.Real():
		return fmt.Sprintf("%s: roll %s and tap %s.", who, Count(need), numbers(need))
	case bank:
		return who + ": roll on, or stop."
	}
	return who + ": roll."
}

// Count is "one die", "two dice" and so on.
func Count(n int) string {
	w := []string{"no dice", "one die", "two dice", "three dice", "four dice", "five dice", "six dice"}
	if n >= 0 && n < len(w) {
		return w[n]
	}
	return fmt.Sprintf("%d dice", n)
}

// Plural picks one or many.
func Plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// DiceText writes a throw as "3, 5, 6".
func DiceText(d []int) string {
	s := make([]string, len(d))
	for i, x := range d {
		s[i] = fmt.Sprint(x)
	}
	return strings.Join(s, ", ")
}

// numbers is what the pad takes: one die's number, or the numbers of more.
func numbers(need int) string {
	if need == 1 {
		return "its number"
	}
	return "the numbers"
}

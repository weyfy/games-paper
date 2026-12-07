// Package codebreaker is Code breaker: one player hides a code of four colours out of six, the other finds it
// in ten tries. Each try gets two counts as the answer: colours in the right place, and right colours in the
// wrong place. Then the players swap. Against the tablet, the tablet hides the code, or (as an extra) the
// player hides one and the tablet breaks it. Linked through the game room (room/), each seat sees only its
// own view: the breaker's view never holds the code before the round ends.
//
// A colour is a letter in the views and saves: "A" to "F" stand for the six peg colours (Theme seat colours
// with their signs), a code is four letters such as "ABCD".
package codebreaker

import (
	"context"
	_ "embed"
	"encoding/json"
	"math/rand/v2"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/table"
)

//go:embed rules.md
var Rules string

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "codebreaker", Title: "Code breaker",
		Blurb: "Find the hidden code of four pegs. Against the tablet or two tablets.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

const (
	pegs     = 4  // places in a code
	colours  = 6  // colours to choose from, "A" to "F"
	maxTries = 10 // tries per round; level 3 against the tablet allows eight
	hardTry  = 8
)

type round struct {
	Maker int      `json:"maker"` // the seat that hides the code; the tablet is seat 1
	Code  string   `json:"code"`  // "" while the maker chooses it
	Tries []string `json:"tries"`
}

type state struct {
	Mode   string  `json:"mode"`  // "tablet" or "linked"
	Level  int     `json:"level"` // against the tablet: 1 to 3
	Role   string  `json:"role"`  // against the tablet: "break" (the tablet hides) or "make"; linked: ""
	Rounds int     `json:"rounds"`
	First  int     `json:"first"` // the maker of the first round
	Done   []round `json:"done"`
	Now    *round  `json:"now"` // nil between two rounds and after the last
	Again  [2]bool `json:"again"`
	rnd    *rand.Rand
}

type options struct {
	Mode   string `json:"mode"`
	Level  int    `json:"level"`
	Role   string `json:"role"`
	Rounds int    `json:"rounds"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{Mode: "tablet", Level: 2, Role: "break", Rounds: 4}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Mode: o.Mode, Level: o.Level, Role: o.Role, Rounds: o.Rounds, Done: []round{}, rnd: rnd}
	switch o.Mode {
	case "tablet":
		if o.Level < 1 || o.Level > 3 {
			return nil, kit.Errorf("the level is 1, 2 or 3")
		}
		if o.Role != "break" && o.Role != "make" {
			return nil, kit.Errorf("the role is break or make")
		}
		g.Rounds = 1
		if o.Role == "break" {
			g.First = 1
		}
	case "linked":
		if o.Rounds != 2 && o.Rounds != 4 && o.Rounds != 6 {
			return nil, kit.Errorf("a match has 2, 4 or 6 rounds")
		}
		g.Level, g.Role = 2, ""
	default:
		return nil, kit.Errorf("the mode is tablet or two tablets")
	}
	g.begin()
	return g, nil
}

// maker is the seat that hides the code in round i.
func (g *state) maker(i int) int { return (g.First + i) % 2 }

// begin starts the next round: the tablet hides its code at once; a player chooses one.
func (g *state) begin() {
	g.Now = &round{Maker: g.maker(len(g.Done)), Tries: []string{}}
	if g.Mode == "tablet" && g.Role == "break" {
		g.Now.Code = g.randomCode()
	}
}

func (g *state) randomCode() string {
	b := make([]byte, 0, pegs)
	for len(b) < pegs {
		c := byte('A' + g.rnd.IntN(colours))
		if g.Level == 1 && containsByte(b, c) {
			continue // level 1: four different colours
		}
		b = append(b, c)
	}
	return string(b)
}

func containsByte(b []byte, c byte) bool {
	for _, x := range b {
		if x == c {
			return true
		}
	}
	return false
}

// tries is the number of tries a breaker has.
func (g *state) tries() int {
	if g.Mode == "tablet" && g.Role == "break" && g.Level == 3 {
		return hardTry
	}
	return maxTries
}

// validCode: four letters from "A" to "F".
func validCode(s string) bool {
	if len(s) != pegs {
		return false
	}
	for i := 0; i < pegs; i++ {
		if s[i] < 'A' || s[i] >= 'A'+colours {
			return false
		}
	}
	return true
}

// answer gives the two counts for a try: colours in the right place, right colours in the wrong place.
func answer(code, try string) (exact, near int) {
	var a, b [colours]int
	for i := 0; i < pegs; i++ {
		if code[i] == try[i] {
			exact++
		} else {
			a[code[i]-'A']++
			b[try[i]-'A']++
		}
	}
	for c := range a {
		near += min(a[c], b[c])
	}
	return
}

func cracked(r round) bool {
	return r.Code != "" && len(r.Tries) > 0 && r.Tries[len(r.Tries)-1] == r.Code
}

func (g *state) finished(r round) bool { return cracked(r) || len(r.Tries) >= g.tries() }

func (g *state) over() bool { return len(g.Done) >= g.Rounds }

// points is what a round gives its maker: one per try used, one more when the code was not found.
func (g *state) points(r round) int {
	if cracked(r) {
		return len(r.Tries)
	}
	return len(r.Tries) + 1
}

// score is the points per seat in a linked match.
func (g *state) score() [2]int {
	var s [2]int
	for _, r := range g.Done {
		s[r.Maker] += g.points(r)
	}
	return s
}

// result of the match for seat 0 or 1: against the tablet the breaker wins by finding the code.
func (g *state) result(seat int) string {
	if !g.over() {
		return ""
	}
	if g.Mode == "tablet" {
		r := g.Done[len(g.Done)-1]
		if cracked(r) == (r.Maker != seat) {
			return "win"
		}
		return "loss"
	}
	s := g.score()
	switch {
	case s[seat] > s[1-seat]:
		return "win"
	case s[seat] < s[1-seat]:
		return "loss"
	}
	return "draw"
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.valid(); err != nil {
		return nil, err
	}
	g.rnd = kit.Rand(uint64(len(g.Done)), uint64(time.Now().UnixNano()))
	return g, nil
}

func (g *state) valid() error {
	bad := kit.Errorf("bad file")
	switch g.Mode {
	case "tablet":
		if g.Level < 1 || g.Level > 3 || g.Rounds != 1 || g.Again[1] ||
			!(g.Role == "break" && g.First == 1 || g.Role == "make" && g.First == 0) {
			return bad
		}
	case "linked":
		if g.Level != 2 || g.Role != "" || (g.Rounds != 2 && g.Rounds != 4 && g.Rounds != 6) || g.First < 0 || g.First > 1 {
			return bad
		}
	default:
		return bad
	}
	if g.Done == nil || len(g.Done) > g.Rounds {
		return bad
	}
	check := func(r round, i int, done bool) error {
		if r.Maker != g.maker(i) || r.Tries == nil || len(r.Tries) > g.tries() {
			return bad
		}
		if r.Code == "" {
			if done || len(r.Tries) > 0 || g.Mode == "tablet" && g.Role == "break" {
				return bad
			}
		} else if !validCode(r.Code) {
			return bad
		}
		for j, t := range r.Tries {
			if !validCode(t) || (t == r.Code && j != len(r.Tries)-1) {
				return bad // a strange try, or a try after the code was found
			}
		}
		if g.finished(r) != done {
			return bad
		}
		return nil
	}
	for i, r := range g.Done {
		if err := check(r, i, true); err != nil {
			return err
		}
	}
	if g.Now != nil {
		if g.over() {
			return bad
		}
		if err := check(*g.Now, len(g.Done), false); err != nil {
			return err
		}
	} else if len(g.Done) == 0 {
		return bad
	}
	if !g.over() && (g.Again[0] || g.Again[1]) {
		return bad
	}
	return nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// FirstSeat is the seat that hides the first code (kit.Starter).
func (g *state) FirstSeat() int { return g.First }

// Outcome tells the room whether the match is over and who won it (kit.Ender).
func (g *state) Outcome() (bool, int) {
	switch {
	case !g.over():
		return false, -1
	case g.result(0) == "win":
		return true, 0
	case g.result(1) == "win":
		return true, 1
	}
	return true, -1
}

// Seats: two players on two devices in a linked game; one against the tablet.
func (g *state) Seats() int {
	if g.Mode == "linked" {
		return 2
	}
	return 1
}

func (g *state) Act(raw json.RawMessage) error { return g.ActFor(0, raw) }

type action struct {
	Set   *string `json:"set"`
	Try   *string `json:"try"`
	Next  bool    `json:"next"`
	Again bool    `json:"again"`
}

func (g *state) ActFor(seat int, raw json.RawMessage) error {
	if seat < 0 || seat >= g.Seats() {
		return kit.Errorf("no such seat")
	}
	var a action
	if err := kit.Decode(raw, &a); err != nil {
		return kit.Errorf("unknown action")
	}
	n := 0
	for _, b := range []bool{a.Set != nil, a.Try != nil, a.Next, a.Again} {
		if b {
			n++
		}
	}
	if n != 1 {
		return kit.Errorf("unknown action")
	}
	switch {
	case a.Again:
		if !g.over() {
			return kit.Errorf("the match is still on")
		}
		g.Again[seat] = true
		if g.Mode == "linked" && !(g.Again[0] && g.Again[1]) {
			return nil
		}
		g.Done, g.Again = []round{}, [2]bool{}
		if g.Mode == "linked" {
			g.First = 1 - g.First // the other player hides first in the next match
		}
		g.begin()
	case a.Next:
		if g.over() {
			return kit.Errorf("the match is over")
		}
		if g.Now != nil {
			return kit.Errorf("the round is still on")
		}
		g.begin()
	case a.Set != nil:
		if g.Now == nil || g.Now.Code != "" {
			return kit.Errorf("no code to hide now")
		}
		if seat != g.Now.Maker {
			return kit.Errorf("the other player hides the code")
		}
		if !validCode(*a.Set) {
			return kit.Errorf("a code has four pegs")
		}
		g.Now.Code = *a.Set
	case a.Try != nil:
		if g.Now == nil || g.Now.Code == "" {
			return kit.Errorf("no code to find now")
		}
		if seat == g.Now.Maker {
			return kit.Errorf("the other player finds the code")
		}
		if !validCode(*a.Try) {
			return kit.Errorf("a try has four pegs")
		}
		g.try(*a.Try)
	}
	return nil
}

func (g *state) try(t string) {
	g.Now.Tries = append(g.Now.Tries, t)
	if g.finished(*g.Now) {
		g.Done = append(g.Done, *g.Now)
		g.Now = nil
	}
}

// Think: against the tablet in the role "make", the tablet breaks the player's code, one try after a pause.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.Role != "make" || g.Now == nil || g.Now.Code == "" {
		return nil
	}
	n := len(g.Now.Tries)
	known := make([]row, 0, n)
	for _, t := range g.Now.Tries {
		e, x := answer(g.Now.Code, t)
		known = append(known, row{t, e, x})
	}
	level := g.Level
	rnd := rand.New(rand.NewPCG(g.rnd.Uint64(), g.rnd.Uint64()))
	return func(ctx context.Context) func() {
		if !table.Wait(ctx) {
			return nil
		}
		t := solve(ctx, level, known, rnd)
		if t == "" {
			return nil
		}
		return func() {
			if g.Now == nil || len(g.Now.Tries) != n {
				return
			}
			g.try(t)
		}
	}
}

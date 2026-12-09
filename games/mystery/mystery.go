// Package mystery is Mystery cards, an own deduction game with hidden hands for three or four seats.
//
// On a small coast ship the lighthouse key is gone: one of the crew hid it in one part of the ship, inside
// one thing. Nineteen cards name five crew roles, six ship parts and eight plain things. One card of each kind
// goes face down aside unseen: that is the answer. The rest is dealt evenly; with three seats one card lies open.
//
// A turn is a question or a final answer. A question names two or three cards and one other seat; that seat
// says aloud how many of them it holds. A seat has a few lanterns: with a lantern the asked seat also shows
// one of the counted cards, to the asker alone. A wrong final answer is told to all and puts the seat in the
// brig for two turns; a second wrong one puts it out. The tide ends the game after a fixed number of rounds.
//
// Seat 0 plays with two or three tablet seats, or two people play on two tablets through the game room
// (seats 0 and 1) with one or two tablet seats. Every seat sees only its own hand, the open card, the public
// questions and counts, and the cards shown to it.
package mystery

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"slices"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "mystery", Title: "Mystery cards",
		Blurb: "Who hid the lighthouse key, where, in what? Ask, count, deduce. 3 or 4 seats.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

const (
	levels    = 3
	maxPlaces = 4
	ansBit    = 1 << maxPlaces // the answer, in a mask of where a card may be
	tide      = 10             // the rounds before the tide ends the game
	brigTurns = 2              // the turns a seat misses after its first wrong answer
	outAfter  = 2              // the wrong answers that put a seat out
)

// lanterns: the lanterns of each seat at the start of a game, at every count of seats.
const lanterns = 2

// The steps of a game.
const (
	stepAsk  = "ask"  // the seat on turn asks a question or gives a final answer
	stepShow = "show" // the asked seat picks the card it shows with a lantern
	stepOver = "over"
)

// How a game ended.
const (
	endRight = "right" // a seat named the answer
	endTide  = "tide"  // the tide came first
	endOut   = "out"   // every seat is out
)

// event is one turn in the log: a question, or a final answer (Guess).
type event struct {
	By      int   `json:"by"`
	Ask     []int `json:"ask,omitempty"` // the named cards
	To      int   `json:"to"`            // the asked place
	Lantern bool  `json:"lantern,omitempty"`
	Count   int   `json:"count"` // how many of the named cards the asked place holds
	Shown   int   `json:"shown"` // the card shown with the lantern; -1 none or not yet picked; in a seat's view -2: shown, not to it
	Guess   []int `json:"guess,omitempty"`
	byTab   bool  // in a view's copy: the tablet showed the card for a person who was out
}

func (e event) question() bool { return e.Guess == nil }

type state struct {
	cards.Match
	Places int      `json:"places"`
	Fill   [2]bool  `json:"fill"`   // a person's sheet fills itself
	Taught [2]bool  `json:"taught"` // a person closed the first-game lines
	Start  int      `json:"start"`  // the place that asks first
	Hands  [][]int  `json:"hands"`  // by place, sorted
	Open   []int    `json:"open"`
	Key    [3]int   `json:"key"` // the answer: who, where, in what
	Log    []event  `json:"log"`
	Sheets [2][]int `json:"sheets"` // by seat: card*places+place -> 0 empty, 1 holds, 2 not, 3 maybe
	d      derived  `json:"-"`
	rnd    *rand.Rand
}

// derived is the state of play that follows from the deal and the log; load rebuilds it by replaying the log.
type derived struct {
	step     string
	turn     int // the place on turn
	turns    int // the turns passed, with the skipped ones
	lanterns [maxPlaces]int
	brig     [maxPlaces]int
	wrong    [maxPlaces]int
	winner   int // the place that named the answer, -1 none
	end      string
}

type options struct {
	cards.Options
	Places int   `json:"places"`
	Fill   *bool `json:"fill"` // missing: on at Gentle and Fair, off at Strong
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{Options: cards.Defaults(), Places: maxPlaces}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Match: cards.Match{Mode: o.Mode, Level: o.Level}, Places: o.Places}
	if err := g.Check(levels, false); err != nil {
		return nil, err
	}
	if g.Places != 3 && g.Places != 4 {
		return nil, errors.New("bad settings")
	}
	fill := g.Level < 3
	if o.Fill != nil {
		fill = *o.Fill
	}
	g.Fill = [2]bool{fill, fill}
	g.rnd = g.Rand(rnd)
	g.deal()
	return g, nil
}

// place: where a person's seat sits. The second person sits across the table, or next with three places.
func (g *state) place(seat int) int {
	if seat == 0 {
		return 0
	}
	return g.Places / 2
}

// person reports whether a place is a person's seat; seatAt gives that seat, -1 a tablet seat.
func (g *state) person(p int) bool { return g.seatAt(p) >= 0 }

func (g *state) seatAt(p int) int {
	for s := range g.Seats() {
		if g.place(s) == p {
			return s
		}
	}
	return -1
}

func (g *state) deal() {
	d := make([]int, nCards)
	for i := range d {
		d[i] = i
	}
	g.Key = [3]int{}
	for k := range kinds {
		g.Key[k] = firsts[k] + g.rnd.IntN(firsts[k+1]-firsts[k])
	}
	rest := []int{}
	for _, c := range d {
		if !slices.Contains(g.Key[:], c) {
			rest = append(rest, c)
		}
	}
	g.rnd.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
	h := handSize(g.Places)
	g.Hands = make([][]int, g.Places)
	for p := range g.Places {
		g.Hands[p] = slices.Sorted(slices.Values(rest[p*h : (p+1)*h]))
	}
	g.Open = append([]int{}, slices.Sorted(slices.Values(rest[g.Places*h:]))...)
	g.Log = []event{}
	for s := range g.Sheets {
		g.Sheets[s] = make([]int, nCards*g.Places)
	}
	g.Moves = 0
	g.reset()
}

// reset: the state of play before the first turn.
func (g *state) reset() {
	g.d = derived{step: stepAsk, turn: g.Start, winner: -1}
	for p := range g.Places {
		g.d.lanterns[p] = lanterns
	}
}

// order: a place's position in this game's order, 0 for the seat that asks first.
func (g *state) order(p int) int { return (p - g.Start + g.Places) % g.Places }

func (g *state) over() bool { return g.d.step == stepOver }

func (g *state) out(p int) bool { return g.d.wrong[p] >= outAfter }

func (g *state) holder(c int) int {
	for p, h := range g.Hands {
		if slices.Contains(h, c) {
			return p
		}
	}
	return -1
}

func (g *state) count(p int, ask []int) int {
	n := 0
	for _, c := range ask {
		if slices.Contains(g.Hands[p], c) {
			n++
		}
	}
	return n
}

// checkAsk tests a question in the log or from a seat: the asker is on turn, two or three different cards,
// another place, the true count, a lantern the asker still has, and a shown card that fits the rules.
// pending allows a lantern question whose shown card is still to pick (the last entry of the log).
func (g *state) checkAsk(e event, pending bool) error {
	if g.d.step != stepAsk || e.By != g.d.turn {
		return kit.Errorf("wait for your turn")
	}
	if len(e.Ask) < 2 || len(e.Ask) > 3 {
		return kit.Errorf("name two or three cards")
	}
	for i, c := range e.Ask {
		if !validCard(c) || slices.Contains(e.Ask[:i], c) {
			return kit.Errorf("name two or three different cards")
		}
	}
	if e.To < 0 || e.To >= g.Places || e.To == e.By {
		return kit.Errorf("ask another seat")
	}
	if e.Lantern && g.d.lanterns[e.By] == 0 {
		return kit.Errorf("no lantern left")
	}
	if e.Count != g.count(e.To, e.Ask) {
		return errors.New("bad count")
	}
	switch {
	case !e.Lantern || e.Count == 0:
		if e.Shown != -1 {
			return errors.New("bad shown card")
		}
	case e.Shown == -1:
		// Only a person in the game picks the card later; the tablet picks at once (ask).
		if !pending || e.Count < 2 || g.tabletShows(e.To) {
			return errors.New("bad shown card")
		}
	default:
		if !slices.Contains(e.Ask, e.Shown) || g.holder(e.Shown) != e.To {
			return kit.Errorf("show one of the named cards that you hold")
		}
	}
	return nil
}

func (g *state) checkGuess(e event) error {
	if g.d.step != stepAsk || e.By != g.d.turn {
		return kit.Errorf("wait for your turn")
	}
	if len(e.Guess) != kinds {
		return kit.Errorf("name one card of each kind")
	}
	for k, c := range e.Guess {
		if !validCard(c) || kindOf(c) != k {
			return kit.Errorf("name one card of each kind")
		}
	}
	if e.Ask != nil || e.To != 0 || e.Lantern || e.Count != 0 || e.Shown != -1 {
		return errors.New("bad answer")
	}
	return nil
}

func (g *state) right(guess []int) bool { return slices.Equal(guess, g.Key[:]) }

// play applies a checked entry of the log.
func (g *state) play(e event) {
	if !e.question() {
		if g.right(e.Guess) {
			g.finish(e.By, endRight)
			return
		}
		g.d.wrong[e.By]++
		if !g.out(e.By) {
			g.d.brig[e.By] = brigTurns
		}
		g.next()
		return
	}
	if e.Lantern && e.Count > 0 && e.Shown == -1 {
		g.d.step = stepShow
		return
	}
	if e.Shown >= 0 {
		g.d.lanterns[e.By]--
	}
	g.next()
}

func (g *state) finish(winner int, end string) {
	g.d.step, g.d.winner, g.d.end = stepOver, winner, end
}

// next passes the turn: it skips seats that are out and seats in the brig, and ends the game at the tide
// or when every seat is out.
func (g *state) next() {
	g.d.step = stepAsk
	for {
		in := 0
		for p := range g.Places {
			if !g.out(p) {
				in++
			}
		}
		if in == 0 {
			g.finish(-1, endOut)
			return
		}
		g.d.turns++
		if g.d.turns >= tide*g.Places {
			g.finish(-1, endTide)
			return
		}
		g.d.turn = (g.d.turn + 1) % g.Places
		p := g.d.turn
		if g.out(p) {
			continue
		}
		if g.d.brig[p] > 0 {
			g.d.brig[p]--
			continue
		}
		return
	}
}

// round: the round on, from 1.
func (g *state) round() int { return min(g.d.turns/g.Places+1, tide) }

// ask builds a question from the place on turn and applies it. A tablet seat that is asked with a lantern
// picks its card at once, and so does the tablet for a person who is out; a person in the game picks it in
// the show step.
func (g *state) ask(by int, ask []int, to int, lantern bool) error {
	e := event{By: by, Ask: slices.Clone(ask), To: to, Lantern: lantern, Shown: -1}
	if to >= 0 && to < g.Places {
		e.Count = g.count(to, ask)
		if lantern && e.Count > 0 && (e.Count == 1 || g.tabletShows(to)) {
			e.Shown = g.tabletShow(e)
		}
	}
	if err := g.checkAsk(e, true); err != nil {
		return err
	}
	g.Log = append(g.Log, e)
	g.play(e)
	return nil
}

// heldOf: the named cards the asked place holds.
func (g *state) heldOf(e event) []int {
	out := []int{}
	for _, c := range e.Ask {
		if g.holder(c) == e.To {
			out = append(out, c)
		}
	}
	return out
}

// tabletShows reports whether the tablet picks the card place p shows: a tablet seat, or a person who is out.
func (g *state) tabletShows(p int) bool { return !g.person(p) || g.out(p) }

// tabletShow: the card the tablet shows for the asked place: one it showed this asker before, else one of the
// held cards drawn from the game's own stream, never by its place in the question, so the shown card tells
// the asker nothing about the other named cards. It needs only what the asked seat knows: its own hand and
// the cards it showed. With two or more held cards it always draws once, so the stream moves alike whatever
// was shown before.
func (g *state) tabletShow(e event) int {
	held := g.heldOf(e)
	if len(held) == 1 {
		return held[0]
	}
	pick := held[g.rnd.IntN(len(held))]
	for _, x := range g.Log {
		if x.question() && x.By == e.By && x.To == e.To && x.Shown >= 0 && slices.Contains(held, x.Shown) {
			return x.Shown
		}
	}
	return pick
}

// show: the asked place picks the card it shows.
func (g *state) show(p, c int) error {
	if g.d.step != stepShow {
		return kit.Errorf("nothing to show now")
	}
	e := &g.Log[len(g.Log)-1]
	if e.To != p {
		return kit.Errorf("the asked seat shows the card")
	}
	if !slices.Contains(e.Ask, c) || g.holder(c) != p {
		return kit.Errorf("show one of the named cards that you hold")
	}
	e.Shown = c
	g.d.lanterns[e.By]--
	g.next()
	return nil
}

func (g *state) guess(by int, guess []int) error {
	e := event{By: by, Guess: slices.Clone(guess), Shown: -1}
	if err := g.checkGuess(e); err != nil {
		return err
	}
	g.Log = append(g.Log, e)
	g.play(e)
	return nil
}

// won counts a finished game for the seat that won it: a person, or the tablet in a game against the tablet.
func (g *state) won() {
	w := g.d.winner
	if w < 0 {
		return
	}
	if s := g.seatAt(w); s >= 0 {
		g.Wins[s] = min(g.Wins[s]+1, cards.MaxWins)
	} else if g.Mode == cards.Tablet {
		g.Wins[1] = min(g.Wins[1]+1, cards.MaxWins)
	}
}

type action struct {
	Ask     []int `json:"ask"`     // the named cards of a question
	To      *int  `json:"to"`      // the asked seat, counted from me (0 me, 1 the next one)
	Lantern bool  `json:"lantern"` // with a lantern
	Show    *int  `json:"show"`    // the card I show with a lantern
	Answer  []int `json:"answer"`  // my final answer: who, where, in what
	Tick    []int `json:"mark"`    // card, seat counted from me, mark 0 empty, 1 holds, 2 not, 3 maybe
	Fill    *bool `json:"fill"`    // the sheet fills itself
	Taught  bool  `json:"taught"`  // close the lines of the first game
	Again   bool  `json:"again"`
}

func (g *state) Act(raw json.RawMessage) error { return g.ActFor(0, raw) }

func (g *state) ActFor(seat int, raw json.RawMessage) error {
	if err := g.Seat(seat); err != nil {
		return err
	}
	var a action
	if err := kit.Decode(raw, &a); err != nil {
		return kit.Errorf("unknown action")
	}
	if !cards.One(a.Ask != nil, a.Show != nil, a.Answer != nil, a.Tick != nil, a.Fill != nil, a.Taught, a.Again) ||
		(a.Ask == nil && (a.To != nil || a.Lantern)) {
		return kit.Errorf("unknown action")
	}
	me := g.place(seat)
	switch {
	case a.Tick != nil:
		if len(a.Tick) != 3 || !validCard(a.Tick[0]) || a.Tick[1] < 0 || a.Tick[1] >= g.Places || a.Tick[2] < 0 || a.Tick[2] > 3 {
			return kit.Errorf("bad mark")
		}
		g.Sheets[seat][a.Tick[0]*g.Places+(me+a.Tick[1])%g.Places] = a.Tick[2]
		return nil
	case a.Fill != nil:
		g.Fill[seat] = *a.Fill
		return nil
	case a.Taught:
		g.Taught[seat] = true
		return nil
	case a.Again:
		if !g.over() {
			return kit.Errorf("the game is not over")
		}
		if g.WantAgain(seat) {
			g.Start = (g.Start + 1) % g.Places
			g.rnd = g.Rand(g.rnd)
			g.deal()
		}
		return nil
	}
	if g.over() {
		return kit.Errorf("the game is over")
	}
	var err error
	switch {
	case a.Show != nil:
		err = g.show(me, *a.Show)
	case a.Ask != nil:
		if g.d.turn != me || g.d.step != stepAsk {
			return kit.Errorf("wait for your turn")
		}
		if a.To == nil || *a.To <= 0 || *a.To >= g.Places {
			return kit.Errorf("ask another seat")
		}
		err = g.ask(me, a.Ask, (me+*a.To)%g.Places, a.Lantern)
	default:
		err = g.guess(me, a.Answer)
	}
	if err != nil {
		return err
	}
	g.Moves++
	if g.over() {
		g.won()
	}
	return nil
}

// Think plays a tablet seat: its question or answer, or the card it shows. The choice is worked out in the
// job, from a copy of what that seat knows; it applies only if nothing moved meanwhile.
func (g *state) Think() func(ctx context.Context) func() {
	if g.over() {
		return nil
	}
	n := g.Moves
	if g.d.step == stepShow {
		e := g.Log[len(g.Log)-1]
		if !g.tabletShows(e.To) {
			return nil
		}
		c := g.tabletShow(e)
		return cards.TabletMove(&g.Match, func() {
			if g.Moves == n && g.d.step == stepShow && g.show(e.To, c) == nil {
				g.Moves++
			}
		})
	}
	p := g.d.turn
	if g.person(p) {
		return nil
	}
	k := g.knowFor(p)
	level := g.Level
	r := kit.Rand(g.rnd.Uint64(), g.rnd.Uint64())
	return func(ctx context.Context) func() {
		start := time.Now()
		m := decide(k, level, r, nil)
		if !cards.Wait(ctx, cards.Pause-time.Since(start)) {
			return nil
		}
		return func() {
			if g.Moves != n || g.over() || g.d.step != stepAsk || g.d.turn != p {
				return
			}
			var err error
			if m.guess != nil {
				err = g.guess(p, m.guess)
			} else {
				err = g.ask(p, m.ask, m.to, m.lantern)
			}
			if err == nil {
				g.Moves++
				if g.over() {
					g.won()
				}
			}
		}
	}
}

// Outcome tells the room whether the game is over and who won (kit.Ender): a person's seat, else -1.
func (g *state) Outcome() (bool, int) {
	if !g.over() {
		return false, -1
	}
	w := g.d.winner
	if w < 0 {
		return true, -1
	}
	if g.Mode == cards.Linked {
		return true, g.seatAt(w)
	}
	if w == 0 {
		return true, 0
	}
	return true, 1
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// Seats: one person against the tablet, two on two tablets (kit.Seated).
func (g *state) Seats() int { return g.Match.Seats() }

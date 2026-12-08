// Package hearts is Hearts, the traditional trick game for four seats: each deal, every player passes three
// cards (to the left, the right, across, then no pass), then the holder of the two of clubs leads. Players follow
// suit if they can; the highest card of the suit led takes the trick. Each heart taken costs one point, the queen
// of spades thirteen. A player who takes all 26 points scores nothing and the three others get 26. When a player
// reaches 100 after a deal, the game ends and the lowest score wins.
//
// The places at the table are 0 to 3, clockwise: play goes to the left, from place p to place p+1. Against the
// tablet one person sits at place 0 and the tablet plays places 1, 2 and 3. Linked through the game room two
// people sit across from each other at places 0 and 2 (seats 0 and 1); the room plays places 1 and 3 (Think).
// Not on one tablet: the hands are secret.
package hearts

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "hearts", Title: "Hearts",
		Blurb: "Avoid hearts and the queen of spades. Against the tablet or two tablets.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

const (
	levels   = 3
	places   = 4
	handSize = 13
	passN    = 3
	goal     = 100
	moon     = 26  // all the points of a deal
	maxDeals = 400 // a bound for a save; a game ends long before
)

// The steps of a deal.
const (
	stepPass  = "pass"  // each player lays three cards aside for a neighbour
	stepPlay  = "play"  // the tricks
	stepScore = "score" // the deal is counted; each person taps Next
)

var (
	twoClubs    = cards.Of(2, cards.Clubs)
	queenSpades = cards.Of(cards.Queen, cards.Spades)
)

type state struct {
	cards.Match
	Points  [places]int          `json:"points"`  // the game's points per place
	DealPts [places]int          `json:"dealPts"` // the points of the last counted deal (after the moon rule)
	Moon    int                  `json:"moon"`    // the place that took all the points in the last deal, -1 none
	Deal    int                  `json:"deal"`    // deals played in this game; the pass goes by Deal % 4
	Step    string               `json:"step"`
	Hands   [places][]cards.Card `json:"hands"`
	Passed  [places][]cards.Card `json:"passed"` // the three cards a place laid aside, until all four passed
	Got     [places][]cards.Card `json:"got"`    // the cards a place received and has not played yet
	Tricks  []trick              `json:"tricks"` // the tricks of this deal, in order
	Trick   []cards.Card         `json:"trick"`  // the open trick, from its leader on
	Leader  int                  `json:"leader"`
	Turn    int                  `json:"turn"`
	Ready   [2]bool              `json:"ready"` // a person tapped Next after the count
	Over    bool                 `json:"over"`
	rnd     *rand.Rand
}

// trick: a finished trick, its cards from the leader on, and the place that took it.
type trick struct {
	Lead  int          `json:"lead"`
	Cards []cards.Card `json:"cards"`
	Win   int          `json:"win"`
}

type options struct {
	cards.Options
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{cards.Defaults()}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Match: cards.Match{Mode: o.Mode, Level: o.Level}}
	if err := g.Check(levels, false); err != nil {
		return nil, err
	}
	g.rnd = g.Rand(rnd)
	g.start()
	return g, nil
}

// Outcome tells the room whether the game is over and who won (kit.Ender): of the two people, the one with fewer
// points; against the tablet, the person or the tablet.
func (g *state) Outcome() (bool, int) {
	if !g.Over {
		return false, -1
	}
	if g.Mode == cards.Linked {
		return true, kit.Lead(g.Points[2], g.Points[0])
	}
	switch g.result(0) {
	case "win":
		return true, 0
	case "loss":
		return true, 1
	}
	return true, -1
}

// place of a seat: seat 0 sits at place 0; in a linked game seat 1 sits across, at place 2.
func place(seat int) int { return 2 * seat }

// person tells whether a person (not the tablet) sits at place p.
func (g *state) person(p int) bool {
	if g.Mode == cards.Linked {
		return p%2 == 0
	}
	return p == 0
}

// high: the rank order of Hearts, ace high.
func high(c cards.Card) int {
	if c.Rank() == cards.Ace {
		return 14
	}
	return c.Rank()
}

// worth: the points of one card.
func worth(c cards.Card) int {
	switch {
	case c == queenSpades:
		return 13
	case c.Suit() == cards.Hearts:
		return 1
	}
	return 0
}

func (g *state) start() {
	g.Points, g.DealPts, g.Moon, g.Deal, g.Over = [places]int{}, [places]int{}, -1, 0, false
	g.deal()
}

// passTo: the offset of this deal's pass: 1 to the left, 3 to the right, 2 across, 0 no pass.
func passTo(deal int) int { return [4]int{1, 3, 2, 0}[deal%4] }

// deal: thirteen cards each. The tablet's places lay their three cards aside at once.
func (g *state) deal() {
	d := cards.Deck52()
	cards.Shuffle(d, g.rnd)
	for p := range places {
		g.Hands[p] = cards.Sorted(d[p*handSize:(p+1)*handSize], high)
		g.Passed[p], g.Got[p] = []cards.Card{}, []cards.Card{}
	}
	g.Tricks, g.Trick, g.Ready, g.Moves = []trick{}, []cards.Card{}, [2]bool{}, 0
	if passTo(g.Deal) == 0 {
		g.startPlay()
		return
	}
	g.Step = stepPass
	for p := range places {
		if !g.person(p) {
			c := choosePass(g.Hands[p], g.Level, g.rnd)
			g.pass(p, c[:])
		}
	}
}

// pass lays three cards of place p aside; when all four passed, each gets the three of its neighbour.
func (g *state) pass(p int, cs []cards.Card) {
	cards.RemoveAll(&g.Hands[p], cs)
	g.Passed[p] = append([]cards.Card{}, cs...)
	for q := range places {
		if len(g.Passed[q]) == 0 {
			return
		}
	}
	off := passTo(g.Deal)
	for q := range places {
		to := (q + off) % places
		g.Got[to] = g.Passed[q]
		g.Hands[to] = cards.Sorted(append(g.Hands[to], g.Passed[q]...), high)
	}
	for q := range places {
		g.Passed[q] = []cards.Card{}
	}
	g.startPlay()
}

// startPlay: the holder of the two of clubs leads the first trick.
func (g *state) startPlay() {
	g.Step = stepPlay
	for p := range places {
		if cards.Has(g.Hands[p], twoClubs) {
			g.Leader, g.Turn = p, p
		}
	}
}

// broken: a heart was played in this deal, so hearts may be led.
func (g *state) broken() bool { return heartIn(g.Trick) || g.heartTaken() }

func (g *state) heartTaken() bool {
	for _, t := range g.Tricks {
		if heartIn(t.Cards) {
			return true
		}
	}
	return false
}

func heartIn(cs []cards.Card) bool {
	for _, c := range cs {
		if c.Suit() == cards.Hearts {
			return true
		}
	}
	return false
}

// legal: the cards of hand that may be played on trick. first: the first trick of the deal; broken: a heart
// was played before. Shared with the tablet's player.
func legal(hand, trick []cards.Card, first, broken bool) []cards.Card {
	if first && len(trick) == 0 {
		if cards.Has(hand, twoClubs) {
			return []cards.Card{twoClubs}
		}
	}
	keep := func(ok func(cards.Card) bool) []cards.Card {
		out := []cards.Card{}
		for _, c := range hand {
			if ok(c) {
				out = append(out, c)
			}
		}
		return out
	}
	if len(trick) > 0 {
		if s := keep(func(c cards.Card) bool { return c.Suit() == trick[0].Suit() }); len(s) > 0 {
			return s
		}
		if first { // no points on the first trick, unless the hand holds nothing else
			if s := keep(func(c cards.Card) bool { return worth(c) == 0 }); len(s) > 0 {
				return s
			}
		}
		return append([]cards.Card{}, hand...)
	}
	if !broken {
		if s := keep(func(c cards.Card) bool { return c.Suit() != cards.Hearts }); len(s) > 0 {
			return s
		}
	}
	return append([]cards.Card{}, hand...)
}

// taker: the place that takes a full trick led by lead: the highest card of the suit led.
func taker(lead int, cs []cards.Card) int {
	best := 0
	for i, c := range cs {
		if c.Suit() == cs[0].Suit() && high(c) > high(cs[best]) {
			best = i
		}
	}
	return (lead + best) % places
}

// play lays card c of place p on the trick. A full trick goes to its taker, who leads next; after the last trick
// the deal is counted.
func (g *state) play(p int, c cards.Card) {
	cards.Remove(&g.Hands[p], c)
	cards.Remove(&g.Got[p], c)
	g.Trick = append(g.Trick, c)
	if len(g.Trick) < places {
		g.Turn = (p + 1) % places
		return
	}
	w := taker(g.Leader, g.Trick)
	g.Tricks = append(g.Tricks, trick{Lead: g.Leader, Cards: g.Trick, Win: w})
	g.Trick = []cards.Card{}
	g.Leader, g.Turn = w, w
	if len(g.Tricks) == handSize {
		g.count()
	}
}

// taken: the points each place took in this deal, before the moon rule.
func (g *state) taken() [places]int {
	var pts [places]int
	for _, t := range g.Tricks {
		for _, c := range t.Cards {
			pts[t.Win] += worth(c)
		}
	}
	return pts
}

// count: the deal's points join the game's. All 26 to one place turn round: it gets none, the others 26.
func (g *state) count() {
	pts := g.taken()
	g.Moon = -1
	for p := range places {
		if pts[p] == moon {
			g.Moon = p
			for q := range places {
				pts[q] = moon
			}
			pts[p] = 0
			break
		}
	}
	end := false
	for p := range places {
		g.Points[p] += pts[p]
		end = end || g.Points[p] >= goal
	}
	g.DealPts, g.Step, g.Deal = pts, stepScore, g.Deal+1
	if !end {
		return
	}
	g.Over = true
	for s := range g.Seats() {
		if g.result(s) == "win" {
			g.Wins[s] = min(g.Wins[s]+1, cards.MaxWins)
		}
	}
	if g.Mode == cards.Tablet && g.result(0) == "loss" {
		g.Wins[1] = min(g.Wins[1]+1, cards.MaxWins)
	}
}

// result of a seat at the end: "win" with the lowest points alone, "draw" when it shares the lowest, else "loss".
func (g *state) result(seat int) string {
	if !g.Over {
		return ""
	}
	me, low, n := g.Points[place(seat)], g.Points[0], 0
	for _, x := range g.Points {
		low = min(low, x)
	}
	for _, x := range g.Points {
		if x == low {
			n++
		}
	}
	switch {
	case me > low:
		return "loss"
	case n > 1:
		return "draw"
	}
	return "win"
}

// rank: the place of each place in the final order, 1 for the lowest points (equal points share a place).
func (g *state) rank(p int) int {
	r := 1
	for _, x := range g.Points {
		if x < g.Points[p] {
			r++
		}
	}
	return r
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.Check(levels, false); err != nil {
		return nil, err
	}
	if err := g.valid(); err != nil {
		return nil, err
	}
	g.rnd = cards.Reseed()
	return g, nil
}

var errSave = errors.New("bad save")

// valid tests a loaded game: every card once, the sizes of each step, the tricks and their takers, the points.
func (g *state) valid() error {
	if g.Deal < 0 || g.Deal > maxDeals || g.Moon < -1 || g.Moon >= places || len(g.Tricks) > handSize ||
		len(g.Trick) >= places || g.Leader < 0 || g.Leader >= places || g.Turn < 0 || g.Turn >= places {
		return errSave
	}
	end := false
	for p := range places {
		if g.Points[p] < 0 || g.Points[p] > goal+moon || g.DealPts[p] < 0 || g.DealPts[p] > moon {
			return errSave
		}
		end = end || g.Points[p] >= goal
	}
	if end != g.Over {
		return errSave
	}
	piles := []([]cards.Card){g.Trick}
	for p := range places {
		piles = append(piles, g.Hands[p], g.Passed[p])
	}
	for _, t := range g.Tricks {
		if t.Lead < 0 || t.Lead >= places || len(t.Cards) != places || t.Win != taker(t.Lead, t.Cards) {
			return errSave
		}
		piles = append(piles, t.Cards)
	}
	if err := cards.Check(cards.Deck52(), true, piles...); err != nil {
		return err
	}
	played := [places]int{}
	for i, t := range g.Tricks {
		if i == 0 && t.Lead != g.lead0() || i > 0 && t.Lead != g.Tricks[i-1].Win {
			return errSave
		}
		for j := range t.Cards {
			played[(t.Lead+j)%places]++
		}
	}
	if len(g.Tricks) > 0 && g.Leader != g.Tricks[len(g.Tricks)-1].Win {
		return errSave
	}
	for j := range g.Trick {
		played[(g.Leader+j)%places]++
	}
	for p := range places {
		if len(g.Got[p]) > passN || !g.sub(g.Got[p], g.Hands[p]) {
			return errSave
		}
	}
	switch g.Step {
	case stepPass:
		n := 0
		for p := range places {
			if len(g.Passed[p]) != 0 && len(g.Passed[p]) != passN || len(g.Hands[p])+len(g.Passed[p]) != handSize ||
				len(g.Got[p]) != 0 {
				return errSave
			}
			if len(g.Passed[p]) > 0 {
				n++
			} else if !g.person(p) {
				return errSave // the tablet passes at the deal
			}
		}
		if n == places || passTo(g.Deal) == 0 || len(g.Tricks) > 0 || len(g.Trick) > 0 || g.Over {
			return errSave
		}
	case stepPlay:
		if g.Over || len(g.Tricks) == handSize || g.Turn != (g.Leader+len(g.Trick))%places {
			return errSave
		}
		if len(g.Tricks) == 0 && len(g.Trick) == 0 && g.Leader != g.lead0() {
			return errSave
		}
		for p := range places {
			if len(g.Passed[p]) != 0 || len(g.Hands[p])+played[p] != handSize {
				return errSave
			}
		}
	case stepScore:
		if len(g.Tricks) != handSize || len(g.Trick) != 0 || g.Deal < 1 {
			return errSave
		}
		pts := g.taken()
		for p := range places {
			want := pts[p]
			if g.Moon >= 0 {
				want = moon
				if p == g.Moon {
					want = 0
				}
			}
			if len(g.Hands[p]) != 0 || len(g.Passed[p]) != 0 || g.DealPts[p] != want || g.Moon >= 0 && pts[g.Moon] != moon ||
				g.Moon < 0 && pts[p] == moon {
				return errSave
			}
		}
	default:
		return errSave
	}
	if g.Step != stepScore && g.Ready != [2]bool{} {
		return errSave
	}
	return nil
}

// lead0: the place that leads the first trick: the one that played (or holds) the two of clubs.
func (g *state) lead0() int {
	if len(g.Tricks) > 0 {
		t := g.Tricks[0]
		for j, c := range t.Cards {
			if c == twoClubs {
				return (t.Lead + j) % places
			}
		}
		return -1
	}
	for j, c := range g.Trick {
		if c == twoClubs {
			return (g.Leader + j) % places
		}
	}
	for p := range places {
		if cards.Has(g.Hands[p], twoClubs) {
			return p
		}
	}
	return -1
}

func (g *state) sub(a, b []cards.Card) bool {
	for _, c := range a {
		if !cards.Has(b, c) {
			return false
		}
	}
	return true
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

type action struct {
	Pass  []cards.Card `json:"pass"`
	Play  *cards.Card  `json:"play"`
	Next  bool         `json:"next"`
	Again bool         `json:"again"`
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
	if !cards.One(a.Pass != nil, a.Play != nil, a.Next, a.Again) {
		return kit.Errorf("unknown action")
	}
	p := place(seat)
	if a.Again {
		if !g.Over {
			return kit.Errorf("the game is not over")
		}
		if g.WantAgain(seat) {
			g.start()
		}
		return nil
	}
	if g.Over {
		return kit.Errorf("the game is over")
	}
	switch {
	case a.Pass != nil:
		if g.Step != stepPass {
			return kit.Errorf("the cards are passed")
		}
		if len(g.Passed[p]) > 0 {
			return kit.Errorf("you passed your cards")
		}
		if len(a.Pass) != passN || cards.CheckList(a.Pass, passN) != nil {
			return kit.Errorf("pass three of your cards")
		}
		for _, c := range a.Pass {
			if !cards.Has(g.Hands[p], c) {
				return kit.Errorf("pass three of your cards")
			}
		}
		g.pass(p, a.Pass)
	case a.Play != nil:
		if g.Step != stepPlay {
			return kit.Errorf("not in the play")
		}
		if g.Turn != p {
			return kit.Errorf("wait for your turn")
		}
		if !cards.Has(g.Hands[p], *a.Play) {
			return kit.Errorf("not in your hand")
		}
		if !cards.Has(legal(g.Hands[p], g.Trick, len(g.Tricks) == 0, g.broken()), *a.Play) {
			return kit.Errorf("%s", g.why(p))
		}
		g.play(p, *a.Play)
	default:
		if g.Step != stepScore {
			return kit.Errorf("the deal is not over")
		}
		g.Ready[seat] = true
		if g.Mode != cards.Linked || g.Ready[1-seat] {
			g.deal()
			return nil
		}
	}
	g.Moves++
	return nil
}

// why: the rule a refused card breaks, in a short line.
func (g *state) why(p int) string {
	first := len(g.Tricks) == 0
	switch {
	case first && len(g.Trick) == 0:
		return "the two of clubs leads the first trick"
	case len(g.Trick) > 0 && cards.CountSuit(g.Hands[p], g.Trick[0].Suit()) > 0:
		return "follow suit: play " + cards.SuitName(g.Trick[0].Suit())
	case len(g.Trick) > 0 && first:
		return "no points on the first trick"
	}
	return "hearts are not broken yet: lead another suit"
}

// Think: the next card of a place the tablet plays. It reads only what that place may know (knowFor).
func (g *state) Think() func(ctx context.Context) func() {
	if g.Over || g.Step != stepPlay || g.person(g.Turn) {
		return nil
	}
	p := g.Turn
	c := choosePlay(g.knowFor(p), g.Level, g.rnd, nil)
	return cards.TabletMove(&g.Match, func() {
		if g.Step == stepPlay && g.Turn == p && cards.Has(g.Hands[p], c) {
			g.play(p, c)
			g.Moves++
		}
	})
}

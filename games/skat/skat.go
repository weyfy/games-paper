// Package skat is Skat, the traditional trick game for three players, as the official order describes it:
// 32 cards, ten each and two in the Skat; the players bid game values; the highest bidder plays alone against
// the other two, with or without the Skat, in a suit game, grand or null; the declarer needs 61 of the 120 card
// points (null: no trick). Each game goes on the list of the evening with its value: won plus, lost twice minus.
//
// The places at the table are 0, 1 and 2, clockwise: play goes from place p to place p+1. Against the tablet
// one person sits at place 0 and the tablet plays places 1 and 2. Linked through the game room two people sit
// at places 0 and 1 (seats 0 and 1); the room plays place 2 (Think). Not on one tablet: the hands are secret.
//
// Three switches (options) add home rules, each in one fixed form: Kontra and Re, Ramsch when all pass, and
// Bock rounds. A fourth adds the tournament points to the list.
package skat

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
	return kit.Def{ID: "skat", Title: "Skat",
		Blurb: "Bid, take the Skat, play alone against two. Against the tablet or two tablets.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

const (
	levels   = 3
	places   = 3
	handSize = 10
	skatSize = 2
	bockRun  = 3 // a Bock round: one deal for each player
)

// The steps of a deal.
const (
	stepBid     = "bid"     // the bidding
	stepSkat    = "skat"    // the declarer takes the Skat up or plays hand
	stepPut     = "put"     // the declarer, with twelve cards, puts two away
	stepDeclare = "declare" // the declarer names the game
	stepKontra  = "kontra"  // home rule: the defenders may say Kontra, the declarer Re
	stepPush    = "push"    // home rule Ramsch: each in turn takes the Skat and lays two back, or passes it on
	stepPlay    = "play"    // the tricks
	stepCount   = "count"   // the deal is on the list; each person taps Next
)

// The words of Kontra and Re in the state and the view.
const (
	sayKontra = "kontra"
	sayRe     = "re"
	sayNo     = "no"
)

// settings: the evening's options, the same on both tablets (they are part of the new game's options).
type settings struct {
	Deals  int  `json:"deals"`  // deals in the evening: 12, 24 or 36 (a tournament series)
	Kontra bool `json:"kontra"` // home rule: Kontra and Re
	Ramsch bool `json:"ramsch"` // home rule: Ramsch when all pass
	Bock   bool `json:"bock"`   // home rule: Bock rounds
	Tour   bool `json:"tour"`   // the tournament points beside the list
}

func (s settings) ok() bool { return s.Deals == 12 || s.Deals == 24 || s.Deals == 36 }

type state struct {
	cards.Match
	Set      settings             `json:"set"`
	List     []row                `json:"list"`   // the evening's list, one row per finished deal
	Dealer   int                  `json:"dealer"` // the place that dealt this deal
	Step     string               `json:"step"`
	Hands    [places][]cards.Card `json:"hands"`
	Skat     []cards.Card         `json:"skat"` // the Skat; after the put, the two cards put away
	Dealt    [places][]cards.Card `json:"dealt"`
	Bid      int                  `json:"bid"`      // the highest bid so far, 0 none
	Asker    int                  `json:"asker"`    // the place that says the bids now
	Answerer int                  `json:"answerer"` // the place that holds or passes; -1: forehand's last word
	Pending  bool                 `json:"pending"`  // a bid waits for its answer
	Passed   [places]bool         `json:"passed"`
	Said     [places]int          `json:"said"`     // the last bid a place said or held, 0 none
	Declarer int                  `json:"declarer"` // -1 before the bidding ends and in Ramsch
	Picked   bool                 `json:"picked"`   // the declarer took the Skat up
	Game     game                 `json:"game"`
	Declared bool                 `json:"declared"`
	Kontra   int                  `json:"kontra"` // 0 none, 1 Kontra, 2 Re
	Asked    int                  `json:"asked"`  // Kontra: answers given so far (defenders, then the declarer)
	Ramsch   bool                 `json:"ramsch"`
	Pushes   int                  `json:"pushes"` // Ramsch: places that had the Skat in hand or passed it on
	Tricks   []trick              `json:"tricks"`
	Trick    []cards.Card         `json:"trick"`
	Leader   int                  `json:"leader"`
	Turn     int                  `json:"turn"`
	Ready    [2]bool              `json:"ready"`
	Over     bool                 `json:"over"`
	rnd      *rand.Rand
}

type trick struct {
	Lead  int          `json:"lead"`
	Cards []cards.Card `json:"cards"`
	Win   int          `json:"win"`
}

type options struct {
	cards.Options
	settings
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{cards.Defaults(), settings{Deals: 12}}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Match: cards.Match{Mode: o.Mode, Level: o.Level}, Set: o.settings}
	if err := g.Check(levels, false); err != nil {
		return nil, err
	}
	if !g.Set.ok() {
		return nil, errors.New("bad settings")
	}
	g.rnd = g.Rand(rnd)
	g.start()
	return g, nil
}

// place of a seat: seat 0 at place 0, seat 1 (linked) at place 1.
func place(seat int) int { return seat }

// person tells whether a person (not the tablet) sits at place p.
func (g *state) person(p int) bool {
	if g.Mode == cards.Linked {
		return p < 2
	}
	return p == 0
}

// forehand, middlehand, rearhand of the deal: the places after the dealer, the dealer last.
func (g *state) fore() int   { return (g.Dealer + 1) % places }
func (g *state) middle() int { return (g.Dealer + 2) % places }
func (g *state) rear() int   { return g.Dealer }

func (g *state) start() {
	g.List, g.Over = []row{}, false
	g.Dealer = places - 1 // place 0 is forehand in the first deal
	g.deal()
}

// deal: three cards each, two to the Skat, four each, three each (the order's way); forehand hears the first bid.
func (g *state) deal() {
	d := cards.Deck32()
	cards.Shuffle(d, g.rnd)
	g.dealFrom(d)
}

// dealFrom deals a shuffled deck (tests pass a fixed one).
func (g *state) dealFrom(d []cards.Card) {
	for p := range places {
		g.Hands[p] = []cards.Card{}
	}
	at := 0
	give := func(p, n int) {
		g.Hands[p] = append(g.Hands[p], d[at:at+n]...)
		at += n
	}
	for _, n := range []int{3, 0, 4, 3} {
		if n == 0 {
			g.Skat = append([]cards.Card{}, d[at:at+skatSize]...)
			at += skatSize
			continue
		}
		for i := range places {
			give((g.Dealer+1+i)%places, n)
		}
	}
	for p := range places {
		g.Dealt[p] = append([]cards.Card{}, g.Hands[p]...)
	}
	g.Step, g.Bid, g.Pending, g.Passed, g.Said = stepBid, 0, false, [places]bool{}, [places]int{}
	g.Asker, g.Answerer = g.middle(), g.fore()
	g.Declarer, g.Picked, g.Game, g.Declared, g.Kontra, g.Asked = -1, false, game{}, false, 0, 0
	g.Ramsch, g.Pushes = false, 0
	g.Tricks, g.Trick, g.Leader, g.Turn, g.Ready, g.Moves = []trick{}, []cards.Card{}, g.fore(), g.middle(), [2]bool{}, 0
}

// bidTurn: the place to speak in the bidding.
func (g *state) bidTurn() int {
	if g.Pending {
		return g.Answerer
	}
	return g.Asker
}

// turn: the place to act now, -1 when none (the count).
func (g *state) turn() int {
	if g.Over {
		return -1
	}
	switch g.Step {
	case stepBid:
		return g.bidTurn()
	case stepSkat, stepPut, stepDeclare:
		return g.Declarer
	case stepKontra:
		return g.kontraTurn()
	case stepPush:
		return (g.fore() + g.Pushes) % places
	case stepPlay:
		return g.Turn
	}
	return -1
}

// defenders in the order of the deal, from forehand on.
func (g *state) defenders() []int {
	out := []int{}
	for i := range places {
		if p := (g.fore() + i) % places; p != g.Declarer {
			out = append(out, p)
		}
	}
	return out
}

// kontraTurn: the defenders answer in turn until one says Kontra; then the declarer answers.
func (g *state) kontraTurn() int {
	if g.Kontra == 1 {
		return g.Declarer
	}
	return g.defenders()[g.Asked]
}

// bidOn: the asker said a bid; the answerer must hold or pass. Forehand's last word (no answerer) makes it the
// declarer at once.
func (g *state) bidOn(v int) {
	g.Bid, g.Said[g.Asker] = v, v
	if g.Answerer < 0 {
		g.won(g.Asker)
		return
	}
	g.Pending = true
}

func (g *state) hold() {
	g.Said[g.Answerer] = g.Bid
	g.Pending = false
}

// pass: place p leaves the bidding. The first pair is middlehand asking forehand; the survivor then hears
// rearhand. When rearhand's pair is decided, the survivor declares at the bid; with no bid at all forehand
// has the last word, and when it passes too all have passed.
func (g *state) pass(p int) {
	g.Passed[p], g.Pending = true, false
	if g.Answerer < 0 {
		g.allPassed()
		return
	}
	other := g.Asker
	if p == g.Asker {
		other = g.Answerer
	}
	switch {
	case g.Asker == g.middle():
		g.Asker, g.Answerer = g.rear(), other
	case g.Bid > 0:
		g.won(other)
	default: // rearhand passed without a bid: forehand alone is left
		g.Asker, g.Answerer = other, -1
	}
}

// won: place p won the bidding; it takes the Skat up or plays hand.
func (g *state) won(p int) {
	g.Declarer, g.Step = p, stepSkat
}

// allPassed: the deal is thrown in, or with the Ramsch switch each in turn may take the Skat.
func (g *state) allPassed() {
	if g.Set.Ramsch {
		g.Ramsch, g.Step, g.Pushes, g.Game = true, stepPush, 0, game{Kind: kindGrand}
		return
	}
	g.count()
}

// take: the declarer takes the Skat up.
func (g *state) take() {
	p := g.Declarer
	if g.Ramsch {
		p = g.turn()
	}
	g.Hands[p] = append(g.Hands[p], g.Skat...)
	g.Skat = []cards.Card{}
	g.Picked = !g.Ramsch
	if g.Ramsch {
		return // the same place puts two back next
	}
	g.Step = stepPut
}

// put: the place in turn lays two cards down: the declarer's put-away cards, or in Ramsch the Skat passed on.
func (g *state) put(p int, cs []cards.Card) {
	cards.RemoveAll(&g.Hands[p], cs)
	g.Skat = append([]cards.Card{}, cs...)
	if g.Ramsch {
		g.pushOn()
		return
	}
	g.Step = stepDeclare
}

// pushOn: the Skat goes on to the next place; after rearhand the play starts.
func (g *state) pushOn() {
	g.Pushes++
	if g.Pushes == places {
		g.startPlay()
	}
}

// declare: the game is named. With the Kontra switch the defenders may speak; then the play starts.
func (g *state) declare(d game) {
	g.Game, g.Declared = d.normal(), true
	if g.Set.Kontra {
		g.Step, g.Asked = stepKontra, 0
		return
	}
	g.startPlay()
}

// say: an answer in the Kontra step.
func (g *state) say(w string) {
	switch {
	case g.Kontra == 1 && w == sayRe:
		g.Kontra = 2
		g.startPlay()
	case g.Kontra == 1:
		g.startPlay()
	case w == sayKontra:
		g.Kontra = 1
	default:
		g.Asked++
		if g.Asked == len(g.defenders()) {
			g.startPlay()
		}
	}
}

func (g *state) startPlay() {
	g.Step, g.Leader, g.Turn = stepPlay, g.fore(), g.fore()
}

// kind: the kind of the game being played (grand in Ramsch).
func (g *state) kind() string { return g.Game.Kind }

// play lays card c of place p on the trick. A full trick goes to its taker, who leads next. The deal ends after
// the tenth trick, or as soon as its result can not change: null when the declarer takes a trick, an open game
// or an announced schwarz when the defenders take one.
func (g *state) play(p int, c cards.Card) {
	cards.Remove(&g.Hands[p], c)
	g.Trick = append(g.Trick, c)
	if len(g.Trick) < places {
		g.Turn = (p + 1) % places
		return
	}
	w := taker(g.kind(), g.Leader, g.Trick)
	g.Tricks = append(g.Tricks, trick{Lead: g.Leader, Cards: g.Trick, Win: w})
	g.Trick = []cards.Card{}
	g.Leader, g.Turn = w, w
	if len(g.Tricks) == handSize || g.decided() {
		g.count()
	}
}

// decided: a game that ends before the tenth trick.
func (g *state) decided() bool {
	if g.Ramsch || g.Declarer < 0 {
		return false
	}
	took := g.took()
	switch {
	case g.Game.Kind == kindNull:
		return took[g.Declarer]
	case g.Game.Schwarz:
		for _, p := range g.defenders() {
			if took[p] {
				return true
			}
		}
	}
	return false
}

// took: which places took a trick.
func (g *state) took() [places]bool {
	var t [places]bool
	for _, x := range g.Tricks {
		t[x.Win] = true
	}
	return t
}

// cardPts: the card points each place took; the Skat goes to the declarer, in Ramsch to the taker of the last
// trick (once all ten are played).
func (g *state) cardPts() [places]int {
	var pts [places]int
	for _, t := range g.Tricks {
		pts[t.Win] += points(t.Cards)
	}
	switch {
	case g.Ramsch && len(g.Tricks) == handSize:
		pts[g.Tricks[handSize-1].Win] += points(g.Skat)
	case !g.Ramsch && g.Declarer >= 0:
		pts[g.Declarer] += points(g.Skat)
	}
	return pts
}

// twelve: the declarer's cards of the deal with the Skat (for the matadors).
func (g *state) twelve() []cards.Card {
	if g.Declarer < 0 {
		return nil
	}
	return append(append([]cards.Card{}, g.Dealt[g.Declarer]...), g.dealtSkat()...)
}

// dealtSkat: the two cards of the Skat at the deal: every card not dealt to a hand.
func (g *state) dealtSkat() []cards.Card {
	out := []cards.Card{}
	for _, c := range cards.Deck32() {
		in := false
		for p := range places {
			in = in || cards.Has(g.Dealt[p], c)
		}
		if !in {
			out = append(out, c)
		}
	}
	return out
}

// count: the deal goes on the list; at the evening's last deal the game is over.
func (g *state) count() {
	r := g.rowNow()
	g.List = append(g.List, r)
	g.Step = stepCount
	if len(g.List) < g.Set.Deals {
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

// next: after the count, the next deal; the dealer moves on.
func (g *state) next() {
	g.Dealer = (g.Dealer + 1) % places
	g.deal()
}

// result of a seat at the evening's end: "win" with the top total alone, "draw" when it shares it.
func (g *state) result(seat int) string {
	if !g.Over {
		return ""
	}
	tot := g.totals()
	me, top, n := tot[place(seat)], tot[0], 0
	for _, x := range tot {
		top = max(top, x)
	}
	for _, x := range tot {
		if x == top {
			n++
		}
	}
	switch {
	case me < top:
		return "loss"
	case n > 1:
		return "draw"
	}
	return "win"
}

// Outcome tells the room whether the evening is over and who won (kit.Ender).
func (g *state) Outcome() (bool, int) {
	if !g.Over {
		return false, -1
	}
	if g.Mode == cards.Linked {
		t := g.totals()
		return true, kit.Lead(t[0], t[1])
	}
	switch g.result(0) {
	case "win":
		return true, 0
	case "loss":
		return true, 1
	}
	return true, -1
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

type action struct {
	Bid     int          `json:"bid"`  // a game value
	Hold    bool         `json:"hold"` // yes: I hold the bid
	Pass    bool         `json:"pass"`
	Take    bool         `json:"take"` // take the Skat up
	Hand    bool         `json:"hand"` // play hand: leave the Skat
	Push    bool         `json:"push"` // Ramsch: pass the Skat on unseen
	Put     []cards.Card `json:"put"`  // the two cards to put away or to pass on
	Declare *game        `json:"declare"`
	Say     string       `json:"say"` // kontra, re or no
	Play    *cards.Card  `json:"play"`
	Next    bool         `json:"next"`
	Again   bool         `json:"again"`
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
	if !cards.One(a.Bid != 0, a.Hold, a.Pass, a.Take, a.Hand, a.Push, a.Put != nil, a.Declare != nil, a.Say != "",
		a.Play != nil, a.Next, a.Again) {
		return kit.Errorf("unknown action")
	}
	if a.Again {
		if !g.Over {
			return kit.Errorf("the evening is not over")
		}
		if g.WantAgain(seat) {
			g.start()
		}
		return nil
	}
	if g.Over {
		return kit.Errorf("the evening is over")
	}
	p := place(seat)
	if a.Next {
		if g.Step != stepCount {
			return kit.Errorf("the deal is not over")
		}
		g.Ready[seat] = true
		if g.Mode != cards.Linked || g.Ready[1-seat] {
			g.next()
		}
		return nil
	}
	if g.turn() != p {
		return kit.Errorf("wait for your turn")
	}
	if err := g.apply(p, a); err != nil {
		return err
	}
	g.Moves++
	return nil
}

// apply: one action of place p, whose turn it is. Shared by the people and the tablet.
func (g *state) apply(p int, a action) error {
	switch g.Step {
	case stepBid:
		switch {
		case a.Bid != 0 && !g.Pending:
			if !isBid(a.Bid) {
				return kit.Errorf("bid a game value")
			}
			if a.Bid <= g.Bid {
				return kit.Errorf("bid more than %d", g.Bid)
			}
			g.bidOn(a.Bid)
		case a.Hold && g.Pending:
			g.hold()
		case a.Pass:
			g.pass(p)
		default:
			return kit.Errorf("bid or pass")
		}
	case stepSkat:
		switch {
		case a.Take:
			g.take()
		case a.Hand:
			g.Step = stepDeclare
		default:
			return kit.Errorf("take the Skat or play hand")
		}
	case stepPut:
		if err := g.checkPut(p, a.Put); err != nil {
			return err
		}
		g.put(p, a.Put)
	case stepDeclare:
		if a.Declare == nil {
			return kit.Errorf("name your game")
		}
		d := *a.Declare
		if !g.Picked {
			d.Hand = true // the Skat stayed down: a hand game
		}
		if err := g.checkDeclare(d); err != nil {
			return err
		}
		g.declare(d)
	case stepKontra:
		w := a.Say
		ok := g.Kontra == 0 && (w == sayKontra || w == sayNo) || g.Kontra == 1 && (w == sayRe || w == sayNo)
		if !ok {
			return kit.Errorf("say yes or no")
		}
		g.say(w)
	case stepPush:
		holding := len(g.Hands[p]) > handSize
		switch {
		case a.Take && !holding:
			g.take()
		case a.Push && !holding:
			g.pushOn()
		case a.Put != nil && holding:
			if err := g.checkPut(p, a.Put); err != nil {
				return err
			}
			g.put(p, a.Put)
		default:
			return kit.Errorf("take the Skat or pass it on")
		}
	case stepPlay:
		if a.Play == nil {
			return kit.Errorf("play a card")
		}
		c := *a.Play
		if !cards.Has(g.Hands[p], c) {
			return kit.Errorf("not in your hand")
		}
		if !cards.Has(legal(g.kind(), g.Hands[p], g.Trick), c) {
			return kit.Errorf("follow suit: play %s", g.groupName(g.Trick[0]))
		}
		g.play(p, c)
	default:
		return kit.Errorf("wait for the next deal")
	}
	return nil
}

// groupName: the name of the group a card leads, for the refusal of a card.
func (g *state) groupName(c cards.Card) string {
	if group(g.kind(), c) == trumpGroup {
		return "a trump"
	}
	return cards.SuitName(c.Suit())
}

func (g *state) checkPut(p int, cs []cards.Card) error {
	if len(cs) != skatSize || cards.CheckList(cs, skatSize) != nil {
		return kit.Errorf("put two of your cards away")
	}
	for _, c := range cs {
		if !cards.Has(g.Hands[p], c) {
			return kit.Errorf("put two of your cards away")
		}
	}
	return nil
}

// checkDeclare: the game is one the declarer may name now. Null must reach the bid (the app refuses a null
// game under the bid; the order counts it as a lost suit game, 3.6.2).
func (g *state) checkDeclare(d game) error {
	if d.Kind != kindGrand && d.Kind != kindNull && suitOf(d.Kind) < 0 {
		return kit.Errorf("not a game")
	}
	if !d.allowed(g.Picked) {
		if g.Picked {
			return kit.Errorf("after taking the Skat: no hand, no announcement")
		}
		return kit.Errorf("not a game")
	}
	if d.Kind == kindNull && nullValue(d.Hand, d.Ouvert) < g.Bid {
		return kit.Errorf("this null game is worth less than the bid")
	}
	return nil
}

// Think: the next step of a place the tablet plays. It reads only what that place may know (knowFor).
func (g *state) Think() func(ctx context.Context) func() {
	p := g.turn()
	if p < 0 || g.person(p) {
		return nil
	}
	a := decide(g.knowFor(p), g.Level, g.rnd, nil)
	n := len(g.List)
	return cards.TabletMove(&g.Match, func() {
		if !g.Over && len(g.List) == n && g.turn() == p {
			if g.apply(p, a) == nil {
				g.Moves++
			}
		}
	})
}

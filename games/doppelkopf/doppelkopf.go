// Package doppelkopf is Doppelkopf, the traditional trick game for four players with a doubled pack, as the
// association's tournament rules describe it: 48 cards, twelve each; the two players who hold the queens of
// clubs play together against the other two, and no one says who they are; a player with a reservation may
// play a solo or a wedding instead. A party wins with 121 of the 240 card points; announcements raise the stake
// and the goal. Each game goes on the evening's list with its game points; the four scores sum to zero.
//
// The places are 0 to 3, clockwise: play goes from place p to place p+1. Against the tablet one person sits at
// place 0 and the tablet plays places 1, 2 and 3, each knowing only its own hand. Linked through the game room
// two people sit at places 0 and 2 (seats 0 and 1), a fixed order: they play together only when the cards say
// so. The room plays places 1 and 3 (Think).
//
// Home rules, each off by default and in one fixed form: without the nines (40 cards), poverty, the second ten
// of hearts beats the first. A fourth switch, only with the list of 24 games, adds the compulsory solos.
package doppelkopf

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
	return kit.Def{ID: "doppelkopf", Title: "Doppelkopf",
		Blurb: "Four players, two packs, hidden partners. Against the tablet or two tablets.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

const (
	levels = 3
	places = 4
	copies = 2
)

// The steps of a deal.
const (
	stepHealth = "health" // each says healthy or reservation, from the dealer's left
	stepName   = "name"   // a reservation is named, or the reservers are asked in turn
	stepPoor   = "poor"   // home rule poverty: the poor player lays three cards down
	stepOffer  = "offer"  // the others are offered the three cards in turn
	stepBack   = "back"   // the taker gives three cards back
	stepPlay   = "play"   // the tricks
	stepCount  = "count"  // the game is on the list; each person taps Next
)

// The types of game.
const (
	typeNormal  = "normal"  // healthy all round: the queens of clubs play together (or, silent, one alone)
	typeWedding = "wedding" // the holder of both queens of clubs finds a partner in the first three tricks
	typePoverty = "poverty" // home rule: a player with three trumps or fewer and the player who took the cards
	typeSolo    = "solo"    // one alone against three
)

// The questions of the naming step.
const (
	askName    = "name"    // the one reserver names a solo, a wedding or poverty
	askDuty    = "duty"    // several reservers: a compulsory solo?
	askSolo    = "solo"    // several reservers: a solo?
	askPoverty = "poverty" // several reservers: poverty?
	askForced  = "forced"  // the forced compulsory solo at the end of the list: name the solo
)

// settings: the evening's options, the same on both tablets.
type settings struct {
	Deals   int  `json:"deals"`   // games in the evening: 8, 16 or 24 (the tournament's list)
	NoNines bool `json:"noNines"` // home rule: without the nines, 40 cards
	Poverty bool `json:"poverty"` // home rule: poverty
	Second  bool `json:"second"`  // home rule: the second ten of hearts beats the first
	Duty    bool `json:"duty"`    // the compulsory solos (only with 24 games)
}

func (s settings) ok() bool {
	return (s.Deals == 8 || s.Deals == 16 || s.Deals == 24) && (!s.Duty || s.Deals == 24)
}

func (s settings) handSize() int {
	if s.NoNines {
		return 10
	}
	return 12
}

// question: one question of the naming step, to place P.
type question struct {
	P   int    `json:"p"`
	Ask string `json:"ask"`
}

// call: an announcement as the save keeps it: place P said up to level K when At cards of the game were played.
type call struct {
	P  int `json:"p"`
	K  int `json:"k"`
	At int `json:"at"`
}

type state struct {
	cards.Match
	Set     settings             `json:"set"`
	List    []row                `json:"list"`
	Dealer  int                  `json:"dealer"`
	Step    string               `json:"step"`
	Hands   [places][]cards.Card `json:"hands"`
	Dealt   [places][]cards.Card `json:"dealt"`
	Res     [places]int          `json:"res"`   // 0 not yet, 1 healthy, 2 reservation
	Said    int                  `json:"said"`  // health: answers given
	Qs      []question           `json:"qs"`    // the naming step's questions, in order
	Asked   int                  `json:"asked"` // the question now
	Type    string               `json:"type"`  // "" until the game is clear
	Kind    string               `json:"kind"`
	Solo    int                  `json:"solo"`   // the soloist, -1
	Duty    bool                 `json:"duty"`   // the solo is a compulsory one
	Forced  bool                 `json:"forced"` // the compulsory solo was forced at the end of the list
	Silent  bool                 `json:"silent"` // a normal game where one player holds both queens of clubs
	Holder  int                  `json:"holder"` // the wedding's holder, -1
	Clar    int                  `json:"clar"`   // the wedding's clarifying trick, 1 to 3; 0 not yet
	Partner int                  `json:"partner"`
	Poor    int                  `json:"poor"` // poverty: the poor player, -1
	Taker   int                  `json:"taker"`
	Offers  int                  `json:"offers"` // poverty: places asked so far
	Gave    []cards.Card         `json:"gave"`   // poverty: the three cards laid down
	Back    []cards.Card         `json:"back"`   // poverty: the three cards given back
	Ann     [2]int               `json:"ann"`    // the announcements of Re and Kontra: 0 none, 1 Re/Kontra .. 5 black
	Late    [2]bool              `json:"late"`   // the party's reply came late: no further announcement
	Says    [places]int          `json:"says"`   // the highest announcement each place made
	Calls   []call               `json:"calls"`  // the announcements in order; nil in a save of 0.7.3
	Tricks  []trick              `json:"tricks"`
	Trick   []cards.Card         `json:"trick"`
	Leader  int                  `json:"leader"`
	Turn    int                  `json:"turn"`
	Done    [places]bool         `json:"done"` // the compulsory solo played
	Redeals int                  `json:"redeals"`
	Ready   [2]bool              `json:"ready"`
	Over    bool                 `json:"over"`
	rnd     *rand.Rand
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
	o := options{cards.Defaults(), settings{Deals: 8}}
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

// place of a seat: seat 0 at place 0; linked, seat 1 at place 2, across the table.
func place(seat int) int { return 2 * seat }

// person tells whether a person (not the tablet) sits at place p.
func (g *state) person(p int) bool {
	if g.Mode == cards.Linked {
		return p == 0 || p == 2
	}
	return p == 0
}

func (g *state) left() int { return (g.Dealer + 1) % places }

func (g *state) start() {
	g.List, g.Over, g.Done, g.Redeals = []row{}, false, [places]bool{}, 0
	g.Dealer = places - 1 // place 0 sits at the dealer's left in the first game
	g.deal()
}

// deal: four rounds of three cards from the dealer's left (without the nines: three rounds of three and one
// card each). Then each says healthy or reservation; at the list's end a missing compulsory solo is forced.
func (g *state) deal() {
	d := fullPack(g.Set.NoNines)
	cards.Shuffle(d, g.rnd)
	g.dealFrom(d)
}

// dealFrom deals a shuffled pack (tests pass a fixed one).
func (g *state) dealFrom(d []cards.Card) {
	n := g.Set.handSize()
	for p := range places {
		g.Hands[p] = []cards.Card{}
	}
	at := 0
	for len(g.Hands[g.Dealer]) < n {
		for i := range places {
			p := (g.Dealer + 1 + i) % places
			k := min(3, n-len(g.Hands[p]))
			g.Hands[p] = append(g.Hands[p], d[at:at+k]...)
			at += k
		}
	}
	for p := range places {
		g.Dealt[p] = append([]cards.Card{}, g.Hands[p]...)
	}
	g.Step, g.Res, g.Said, g.Qs, g.Asked = stepHealth, [places]int{}, 0, []question{}, 0
	g.Type, g.Kind, g.Solo, g.Duty, g.Forced, g.Silent = "", kindNormal, -1, false, false, false
	g.Holder, g.Clar, g.Partner, g.Poor, g.Taker, g.Offers = -1, 0, -1, -1, -1, 0
	g.Gave, g.Back = []cards.Card{}, []cards.Card{}
	g.Ann, g.Late, g.Says, g.Calls = [2]int{}, [2]bool{}, [places]int{}, []call{}
	g.Tricks, g.Trick, g.Leader, g.Turn, g.Ready, g.Moves = []trick{}, []cards.Card{}, g.left(), g.left(), [2]bool{}, 0
	if p := g.forcedSolo(); p >= 0 {
		g.Step, g.Forced, g.Qs = stepName, true, []question{{P: p, Ask: askForced}}
	}
}

// forcedSolo: with the compulsory solos, when the games left are as many as the solos still missing, the
// player lacking one who sits nearest the dealer's left must play it now; -1 when none.
func (g *state) forcedSolo() int {
	if !g.Set.Duty {
		return -1
	}
	missing := 0
	for p := range places {
		if !g.Done[p] {
			missing++
		}
	}
	if missing == 0 || g.Set.Deals-len(g.List) > missing {
		return -1
	}
	for i := range places {
		if p := (g.Dealer + 1 + i) % places; !g.Done[p] {
			return p
		}
	}
	return -1
}

// turn: the place to act now, -1 when none (the count).
func (g *state) turn() int {
	if g.Over {
		return -1
	}
	switch g.Step {
	case stepHealth:
		return (g.Dealer + 1 + g.Said) % places
	case stepName:
		return g.Qs[g.Asked].P
	case stepPoor:
		return g.Poor
	case stepOffer:
		return (g.Poor + 1 + g.Offers) % places
	case stepBack:
		return g.Taker
	case stepPlay:
		return g.Turn
	}
	return -1
}

// clubQueens: how many queens of clubs place p was dealt.
func (g *state) clubQueens(p int) int { return cards.Count(g.Dealt[p], queenClubs) }

// canWed: p may name a wedding: it holds both queens of clubs.
func (g *state) canWed(p int) bool { return cards.Count(g.Hands[p], queenClubs) == copies }

// canPoor: by the home rule, p may name poverty: three trumps or fewer in the normal row.
func (g *state) canPoor(p int) bool { return g.Set.Poverty && trumps(kindNormal, g.Hands[p]) <= 3 }

// health: place p says healthy or reservation. After four answers the naming step asks the reservers, or the
// normal game starts.
func (g *state) health(p int, reserve bool) {
	g.Res[p] = 1
	if reserve {
		g.Res[p] = 2
	}
	g.Said++
	if g.Said < places {
		return
	}
	g.Qs = g.questions()
	if len(g.Qs) == 0 {
		g.Type = typeNormal
		for q := range places {
			g.Silent = g.Silent || g.clubQueens(q) == copies
		}
		g.startPlay()
		return
	}
	g.Step, g.Asked = stepName, 0
}

// questions: the naming step's questions after the health step. One reservation: it is named. Several: the
// solos first (with the compulsory solos, first those who still owe one), then poverty; a wedding does not come
// into play. None: no question, the normal game.
func (g *state) questions() []question {
	rs := []int{}
	for i := range places {
		if q := (g.Dealer + 1 + i) % places; g.Res[q] == 2 {
			rs = append(rs, q)
		}
	}
	qs := []question{}
	switch {
	case len(rs) == 1:
		return append(qs, question{P: rs[0], Ask: askName})
	case len(rs) == 0:
		return qs
	case g.Set.Duty:
		for _, q := range rs {
			if !g.Done[q] {
				qs = append(qs, question{P: q, Ask: askDuty})
			}
		}
		for _, q := range rs {
			if g.Done[q] {
				qs = append(qs, question{P: q, Ask: askSolo})
			}
		}
	default:
		for _, q := range rs {
			qs = append(qs, question{P: q, Ask: askSolo})
		}
	}
	for _, q := range rs {
		if g.Set.Poverty && trumps(kindNormal, g.Dealt[q]) <= 3 { // as dealt: the hand of the naming step
			qs = append(qs, question{P: q, Ask: askPoverty})
		}
	}
	return qs
}

// canPass: the question now may be answered no: a later question can still be answered yes.
func (g *state) canPass() bool {
	return g.Step == stepName && g.Asked < len(g.Qs)-1
}

// startSolo: place p plays a solo of kind. The compulsory soloist leads, also when forced.
func (g *state) startSolo(p int, kind string) {
	g.Type, g.Kind, g.Solo = typeSolo, kind, p
	q := g.Qs[g.Asked]
	g.Duty = g.Forced || q.Ask == askDuty || q.Ask == askName && g.Set.Duty && !g.Done[p]
	g.startPlay()
	if g.Duty {
		g.Leader, g.Turn = p, p
	}
}

func (g *state) startPlay() {
	g.Step, g.Leader, g.Turn = stepPlay, g.left(), g.left()
}

// give: the poor player lays three cards down; the others are asked in turn from its left.
func (g *state) give(cs []cards.Card) {
	cards.RemoveAll(&g.Hands[g.Poor], cs)
	g.Gave = append([]cards.Card{}, cs...)
	g.Step, g.Offers = stepOffer, 0
}

// offer: the place asked takes the three cards or passes. When no one takes them, the same dealer deals again
// and the game does not count.
func (g *state) offer(p int, take bool) {
	if take {
		g.Taker = p
		g.Hands[p] = append(g.Hands[p], g.Gave...)
		g.Step = stepBack
		return
	}
	g.Offers++
	if g.Offers == places-1 {
		g.Redeals++
		g.deal()
	}
}

// giveBack: the taker gives three cards back; the game starts.
func (g *state) giveBack(cs []cards.Card) {
	cards.RemoveAll(&g.Hands[g.Taker], cs)
	g.Back = append([]cards.Card{}, cs...)
	g.Hands[g.Poor] = append(g.Hands[g.Poor], cs...)
	g.startPlay()
}

// play lays card c of place p on the trick. A full trick goes to its taker, who leads next; the wedding finds
// its partner; after the last trick the game is counted.
func (g *state) play(p int, c cards.Card) {
	cards.Remove(&g.Hands[p], c)
	g.Trick = append(g.Trick, c)
	if len(g.Trick) < places {
		g.Turn = (p + 1) % places
		return
	}
	w := taker(g.Kind, g.Set.Second, g.Leader, g.Trick)
	g.Tricks = append(g.Tricks, trick{Lead: g.Leader, Cards: g.Trick, Win: w})
	g.Trick = []cards.Card{}
	g.Leader, g.Turn = w, w
	if g.Type == typeWedding && g.Clar == 0 {
		switch n := len(g.Tricks); {
		case w != g.Holder:
			g.Partner, g.Clar = w, n
		case n == 3:
			g.Clar = 3 // the holder took the first three tricks: alone, as a diamond solo
		}
	}
	if len(g.Tricks) == g.Set.handSize() {
		g.count()
	}
}

// re: whether place p is of the Re party: the queens of clubs in the normal game (the holder of both alone),
// the wedding's holder and partner, the soloist, the poor player and the taker.
func (g *state) re(p int) bool {
	switch g.Type {
	case typeWedding:
		return p == g.Holder || p == g.Partner
	case typeSolo:
		return p == g.Solo
	case typePoverty:
		return p == g.Poor || p == g.Taker
	}
	return g.clubQueens(p) > 0
}

func (g *state) party(p int) int {
	if g.re(p) {
		return 0
	}
	return 1
}

// alone: the game is scored as a solo: a solo, the silent wedding, a wedding without a partner.
func (g *state) alone() bool {
	return g.Type == typeSolo || g.Type == typeNormal && g.Silent || g.Type == typeWedding && g.Clar > 0 && g.Partner < 0
}

// clear: the game's parties are fixed as far as announcements go: not a wedding before its clarifying trick.
func (g *state) clear() bool {
	return g.Step == stepPlay && (g.Type != typeWedding || g.Clar > 0)
}

// need: the cards a player must still hold to make announcement k (1 Re/Kontra .. 5 black): 11, 10, 9, 8, 7;
// after a wedding fewer by the tricks it took to find the partner beyond the first.
func (g *state) need(k int) int {
	n := 12 - k
	if g.Type == typeWedding && g.Clar > 1 {
		n -= g.Clar - 1
	}
	return n
}

// sayCheck: whether place p may announce up to level k now; late tells that it is a reply after the party's own
// limit (the party may announce no more).
func (g *state) sayCheck(p, k int) (late bool, err error) {
	if g.Set.NoNines {
		return false, kit.Errorf("no announcements without the nines")
	}
	if g.Step != stepPlay || !g.clear() {
		return false, kit.Errorf("no announcement now")
	}
	me := g.party(p)
	cur, opp := g.Ann[me], g.Ann[1-me]
	if k <= cur || k > 5 {
		return false, kit.Errorf("announce more than before")
	}
	if g.Late[me] {
		return false, kit.Errorf("your party replied late: no further announcement")
	}
	n := len(g.Hands[p])
	for j := cur + 1; j <= k; j++ {
		lim := g.need(j)
		if j == 1 && opp > 0 {
			lim = min(lim, g.need(opp)-1) // the reply: one card fewer than the other party's announcement
			late = n < g.need(1)
		}
		if n < lim {
			return false, kit.Errorf("too late for %s", annName(me, j))
		}
	}
	if late && k > 1 {
		return false, kit.Errorf("a late reply only")
	}
	return late, nil
}

// say: place p announces up to level k for its party.
func (g *state) say(p, k int, late bool) {
	me := g.party(p)
	g.Ann[me] = k
	g.Says[p] = max(g.Says[p], k)
	g.Late[me] = g.Late[me] || late
	if g.Calls != nil { // a game from a save of 0.7.3 keeps none until its next deal
		g.Calls = append(g.Calls, call{P: p, K: k, At: len(g.Tricks)*places + len(g.Trick)})
	}
}

// count: the game goes on the list; at the evening's last game the evening is over.
func (g *state) count() {
	r := g.rowNow()
	g.List = append(g.List, r)
	g.Step = stepCount
	if r.Duty {
		g.Done[r.Solo] = true
	}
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

// next: after the count, the next game. The dealer moves on, except after a compulsory solo that was not
// forced: then the same dealer deals again.
func (g *state) next() {
	if r := g.List[len(g.List)-1]; !(r.Duty && !r.Forced) {
		g.Dealer = (g.Dealer + 1) % places
	}
	g.deal()
}

// totals: each place's sum on the list.
func (g *state) totals() [places]int {
	var t [places]int
	for _, r := range g.List {
		for p := range places {
			t[p] += r.Score[p]
		}
	}
	return t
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
		return true, kit.Lead(t[place(0)], t[place(1)])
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
	Healthy bool         `json:"healthy"`
	Reserve bool         `json:"reserve"`
	Solo    string       `json:"solo"`    // name a solo of this kind, or yes to a solo question
	Wedding bool         `json:"wedding"` // name the wedding
	Poverty bool         `json:"poverty"` // name poverty, or yes to the poverty question
	Pass    bool         `json:"pass"`    // no to a question; no to the poor player's cards
	Take    bool         `json:"take"`    // take the poor player's cards
	Give    []cards.Card `json:"give"`    // the three cards laid down or given back
	Say     int          `json:"say"`     // announce up to this level, 1 Re or Kontra .. 5 black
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
	if !cards.One(a.Healthy, a.Reserve, a.Solo != "", a.Wedding, a.Poverty, a.Pass, a.Take, a.Give != nil,
		a.Say != 0, a.Play != nil, a.Next, a.Again) {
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
			return kit.Errorf("the game is not over")
		}
		g.Ready[seat] = true
		if g.Mode != cards.Linked || g.Ready[1-seat] {
			g.next()
		}
		return nil
	}
	if a.Say != 0 {
		// An announcement may come at any time in the play, also out of turn.
		late, err := g.sayCheck(p, a.Say)
		if err != nil {
			return err
		}
		g.say(p, a.Say, late)
		g.Moves++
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
	case stepHealth:
		if !a.Healthy && !a.Reserve {
			return kit.Errorf("say healthy or reservation")
		}
		g.health(p, a.Reserve)
	case stepName:
		return g.name(p, a)
	case stepPoor:
		if err := g.checkGive(p, a.Give, true); err != nil {
			return err
		}
		g.give(a.Give)
	case stepOffer:
		if !a.Take && !a.Pass {
			return kit.Errorf("take the three cards, or pass")
		}
		g.offer(p, a.Take)
	case stepBack:
		if err := g.checkGive(p, a.Give, false); err != nil {
			return err
		}
		g.giveBack(a.Give)
	case stepPlay:
		if a.Play == nil {
			return kit.Errorf("play a card")
		}
		c := *a.Play
		if !cards.Has(g.Hands[p], c) {
			return kit.Errorf("not in your hand")
		}
		if !cards.Has(legal(g.Kind, g.Hands[p], g.Trick), c) {
			return kit.Errorf("follow suit: play %s", g.groupName(g.Trick[0]))
		}
		g.play(p, c)
	default:
		return kit.Errorf("wait for the next game")
	}
	return nil
}

// name: an answer in the naming step.
func (g *state) name(p int, a action) error {
	q := g.Qs[g.Asked]
	switch {
	case a.Solo != "":
		if !isSoloKind(a.Solo) || q.Ask == askPoverty {
			return kit.Errorf("not a solo you may name now")
		}
		g.startSolo(p, a.Solo)
	case a.Wedding:
		if q.Ask != askName || !g.canWed(p) {
			return kit.Errorf("a wedding needs both queens of clubs")
		}
		g.Type, g.Holder = typeWedding, p
		g.startPlay()
	case a.Poverty:
		if q.Ask != askName && q.Ask != askPoverty || !g.canPoor(p) {
			return kit.Errorf("poverty needs three trumps or fewer")
		}
		g.Type, g.Poor, g.Step = typePoverty, p, stepPoor
	case a.Pass:
		if !g.canPass() {
			return kit.Errorf("you must play: name your game")
		}
		g.Asked++
	default:
		return kit.Errorf("name your game")
	}
	return nil
}

// checkGive: three cards of p's hand (a copy held for each named); the poor player's three hold all its trumps.
func (g *state) checkGive(p int, cs []cards.Card, poor bool) error {
	if len(cs) != 3 || cards.CheckListCopies(cs, 3, copies) != nil || !cards.HasAll(g.Hands[p], cs) {
		return kit.Errorf("give three of your cards")
	}
	if poor && trumps(kindNormal, cs) != trumps(kindNormal, g.Hands[p]) {
		return kit.Errorf("the three cards must hold all your trumps")
	}
	return nil
}

// groupName: the name of the group a card leads, for the refusal of a card.
func (g *state) groupName(c cards.Card) string {
	if group(g.Kind, c) == trumpGroup {
		return "a trump"
	}
	return cards.SuitName(c.Suit())
}

// Think: the next step of a place the tablet plays. It reads only what that place may know (knowFor).
func (g *state) Think() func(ctx context.Context) func() {
	p := g.turn()
	if p < 0 || g.person(p) {
		return nil
	}
	a := decide(g.knowFor(p), g.Level, g.rnd, nil)
	n, r, m, st := len(g.List), g.Redeals, g.Moves, g.Step
	return cards.TabletMove(&g.Match, func() {
		if g.Over || len(g.List) != n || g.Redeals != r || g.Moves != m || g.Step != st || g.turn() != p {
			return
		}
		if a.Say != 0 {
			late, err := g.sayCheck(p, a.Say)
			if err == nil {
				g.say(p, a.Say, late)
				g.Moves++
			}
			return
		}
		if g.apply(p, a) == nil {
			g.Moves++
		}
	})
}

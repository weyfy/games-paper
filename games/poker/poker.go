// Package poker is Poker of the community-card kind for two to six players: each gets two own cards, five
// shared cards come face up in three steps, and four rounds of betting decide who stays in. The best five
// of the seven cards win the pot. Play chips only: 1000 each, blinds 10 and 20.
//
// Against the tablet: one person and one to five computer players. Linked: through the game room, up to
// six devices; the opener picks how many computer players fill up and deals. Each seat's view holds only
// its own cards, the open shared cards, and the hands the showdown rules show.
package poker

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "poker", Title: "Poker",
		Blurb: "Two own cards, five shared. For two to six, against the tablet or with a code.",
		New:   newGame, Load: load, CheckView: CheckView}
}

const (
	maxSlots   = 6 // places at the table (link.MaxSeats)
	levels     = 3
	maxBots    = 5
	startChips = 1000
	smallBlind = 10
	bigBlind   = 20
	riseEvery  = 10   // hands between doubled blinds, with the option on
	maxBig     = 1000 // the big blind doubles up to this
	awayLimit  = 45 * time.Second
	maxHands   = 100_000
	maxMoves   = 50_000_000
	maxName    = 16 // runes of a name
	logLines   = 10
)

// Modes and phases.
const (
	Tablet = cards.Tablet
	Linked = cards.Linked

	phLobby = "lobby" // linked: people take seats, the opener deals
	phPlay  = "play"
	phShow  = "show" // a hand is over: its result shows until every person taps Next hand
	phOver  = "over"

	person   = "person"
	computer = "computer"
)

// place is one place at the table.
type place struct {
	Kind   string       `json:"kind"` // "", person, computer
	Name   string       `json:"name"`
	Chips  int          `json:"chips"` // in front of the player, not bet
	Bet    int          `json:"bet"`   // put in on this betting round
	Put    int          `json:"put"`   // put in on this hand, Bet included
	Cards  []cards.Card `json:"cards"` // the two own cards; none when not dealt in
	Folded bool         `json:"folded"`
	AllIn  bool         `json:"allIn"`
	Acted  bool         `json:"acted"` // acted on this round since the last full raise
	Shown  bool         `json:"shown"` // showed the cards at the showdown
	Ready  bool         `json:"ready"` // after a hand: ready for the next
	Won    int          `json:"won"`   // chips won on the last hand
	Last   string       `json:"last"`  // the last action, in words
	Out    bool         `json:"out"`   // no chips left: watches
	Left   bool         `json:"left"`  // the person left the table: sits out with the chips
	Bust   int          `json:"bust"`  // the hand on which the player went out
	Start  int          `json:"start"` // chips at the start of the hand
	Away   int          `json:"away"`  // hands in a row played for the person while away
}

type state struct {
	Mode     string          `json:"mode"`
	Level    int             `json:"level"`
	Rise     bool            `json:"rise"`
	Phase    string          `json:"phase"`
	P        [maxSlots]place `json:"p"`
	Deck     []cards.Card    `json:"deck"` // the cards not dealt; the last is the next
	Board    []cards.Card    `json:"board"`
	Street   int             `json:"street"` // 0 before the flop, 1 flop, 2 turn, 3 river
	Button   int             `json:"button"`
	Turn     int             `json:"turn"` // -1: nobody
	Current  int             `json:"current"`
	MinRaise int             `json:"minRaise"`
	LastAggr int             `json:"lastAggr"` // who bet or raised last on this round, -1
	Runout   bool            `json:"runout"`   // no more betting was possible: the board was dealt out
	SB       int             `json:"sb"`
	BB       int             `json:"bb"`
	HandNo   int             `json:"handNo"`
	Total    int             `json:"total"`
	Pots     []Pot           `json:"pots"` // the last showdown's pots, with winners
	Log      []string        `json:"log"`
	Moves    int             `json:"moves"`
	Ended    bool            `json:"ended"` // the opener ended the game
	rnd      *rand.Rand
}

type options struct {
	Mode  string `json:"mode"`
	Level int    `json:"level"`
	Bots  int    `json:"bots"`
	Rise  bool   `json:"rise"`
	Name  string `json:"name"`
}

func newGame(raw json.RawMessage, _ *rand.Rand) (kit.Game, error) {
	// Every deal is shuffled with crypto randomness, against the tablet too: a seeded source would let a
	// player who knows the seed see all cards.
	return newWith(raw, cards.Secure())
}

// newWith starts a game with a given random source (tests give a seeded one).
func newWith(raw json.RawMessage, rnd *rand.Rand) (*state, error) {
	o := options{Mode: Tablet, Level: 2, Bots: 3}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if (o.Mode != Tablet && o.Mode != Linked) || o.Level < 1 || o.Level > levels || o.Bots < 0 || o.Bots > maxBots ||
		(o.Mode == Tablet && o.Bots < 1) || len(o.Name) > 200 {
		return nil, kit.Errorf("bad settings")
	}
	g := &state{Mode: o.Mode, Level: o.Level, Rise: o.Rise, Turn: -1, LastAggr: -1, SB: smallBlind, BB: bigBlind, rnd: rnd}
	if o.Mode == Tablet {
		g.P[0] = place{Kind: person, Name: "You"} // alone: the texts say "You call"; a name is for a shared table
		for i := 1; i <= o.Bots; i++ {
			g.P[i] = place{Kind: computer, Name: "Seat " + strconv.Itoa(i+1)}
		}
		g.startMatch()
		return g, nil
	}
	g.Phase = phLobby
	g.P[0] = place{Kind: person, Name: cleanName(o.Name, "Player 1")}
	return g, nil
}

// cleanName makes a name safe to show: letters, digits, spaces and plain marks, at most maxName runes.
func cleanName(s, def string) string {
	var b strings.Builder
	n := 0
	for _, r := range strings.TrimSpace(s) {
		if n >= maxName {
			break
		}
		if r == utf8.RuneError || !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' || strings.ContainsRune(".-_'", r)) {
			continue
		}
		b.WriteRune(r)
		n++
	}
	out := strings.Join(strings.Fields(b.String()), " ")
	if out == "" {
		return def
	}
	return out
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.check(); err != nil {
		return nil, err
	}
	g.rnd = cards.Secure()
	return g, nil
}

// check tests a loaded state: a save is hostile.
func (g *state) check() error {
	bad := kit.Errorf("bad save")
	if (g.Mode != Tablet && g.Mode != Linked) || g.Level < 1 || g.Level > levels ||
		(g.Phase != phLobby && g.Phase != phPlay && g.Phase != phShow && g.Phase != phOver) ||
		(g.Phase == phLobby && g.Mode != Linked) || g.Street < 0 || g.Street > 3 || g.Button < 0 || g.Button >= maxSlots ||
		g.Turn < -1 || g.Turn >= maxSlots || g.LastAggr < -1 || g.LastAggr >= maxSlots ||
		g.SB < 1 || g.BB != 2*g.SB || g.BB > maxBig || g.HandNo < 0 || g.HandNo > maxHands || g.Moves < 0 || g.Moves > maxMoves ||
		g.Current < 0 || g.MinRaise < 0 || g.Total < 0 || g.Total > maxSlots*startChips || len(g.Log) > logLines || len(g.Pots) > maxSlots {
		return bad
	}
	if g.P[0].Kind != person {
		return bad
	}
	piles := [][]cards.Card{g.Deck, g.Board}
	sum, players := 0, 0
	for i := range g.P {
		p := &g.P[i]
		if (p.Kind != "" && p.Kind != person && p.Kind != computer) || len(p.Name) > 4*maxName || cleanName(p.Name, "") != p.Name ||
			p.Chips < 0 || p.Bet < 0 || p.Put < p.Bet || p.Chips > g.Total || p.Put > g.Total || p.Won < 0 || p.Won > g.Total ||
			(len(p.Cards) != 0 && len(p.Cards) != 2) || len(p.Last) > cards.MaxText || !utf8.ValidString(p.Last) ||
			p.Bust < 0 || p.Bust > maxHands || p.Start < 0 || p.Start > g.Total || p.Away < 0 || p.Away > maxHands {
			return bad
		}
		if p.Kind == "" && (p.Name != "" || p.Chips != 0 || p.Put != 0 || len(p.Cards) != 0) {
			return bad
		}
		if p.Kind == computer && g.Mode == Tablet && i == 0 {
			return bad
		}
		if p.Kind != "" {
			players++
		}
		sum += p.Chips + p.Put
		piles = append(piles, p.Cards)
	}
	if g.Phase == phLobby {
		if g.Total != 0 || sum != 0 || len(g.Deck)+len(g.Board) != 0 {
			return bad
		}
		return nil
	}
	if sum != g.Total || g.Total != startChips*players || players < 2 {
		return bad
	}
	if err := cards.Check(cards.Deck52(), false, piles...); err != nil {
		return err
	}
	if len(g.Board) > 5 || (g.Phase == phPlay && len(g.Board) != []int{0, 3, 4, 5}[g.Street]) {
		return bad
	}
	if g.Phase == phPlay {
		if g.Turn < 0 || !g.canAct(g.Turn) || g.live() < 2 {
			return bad
		}
	}
	for _, t := range g.Log {
		if len(t) > cards.MaxText || !utf8.ValidString(t) {
			return bad
		}
	}
	for _, pot := range g.Pots {
		if pot.Amount < 0 || pot.Amount > g.Total || len(pot.Seats) > maxSlots || len(pot.Winners) > maxSlots {
			return bad
		}
		for _, s := range append(append([]int{}, pot.Seats...), pot.Winners...) {
			if s < 0 || s >= maxSlots {
				return bad
			}
		}
	}
	return nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// Seats: one in a game against the tablet; six places in a linked game (the room seats up to six devices).
func (g *state) Seats() int {
	if g.Mode == Linked {
		return maxSlots
	}
	return 1
}

// Open: people may still join while the opener has not dealt.
func (g *state) Open() bool { return g.Mode == Linked && g.Phase == phLobby }

// says joins a player's name and a verb: the tablet's own player is "You", and "You wins" is wrong.
func (g *state) says(i int, verb, youVerb string) string {
	if g.P[i].Name == "You" {
		return "You " + youVerb
	}
	return g.P[i].Name + " " + verb
}

func (g *state) logf(s string) {
	g.Log = append(g.Log, s)
	if len(g.Log) > logLines {
		g.Log = append([]string{}, g.Log[len(g.Log)-logLines:]...)
	}
}

// Who is where.
func (g *state) seated(i int) bool { return g.P[i].Kind != "" }
func (g *state) inHand(i int) bool { return len(g.P[i].Cards) == 2 }
func (g *state) isLive(i int) bool { return g.inHand(i) && !g.P[i].Folded }
func (g *state) canAct(i int) bool { return g.isLive(i) && !g.P[i].AllIn }

// playing: a player who is dealt in on the next hand.
func (g *state) playing(i int) bool { p := &g.P[i]; return p.Kind != "" && !p.Left && p.Chips > 0 }

func (g *state) live() int { return g.count(g.isLive) }

func (g *state) count(f func(int) bool) int {
	n := 0
	for i := range g.P {
		if f(i) {
			n++
		}
	}
	return n
}

// after returns the first place after from, going round, for which f holds; -1 if none.
func (g *state) after(from int, f func(int) bool) int {
	for d := 1; d <= maxSlots; d++ {
		if i := (from + d + maxSlots) % maxSlots; f(i) {
			return i
		}
	}
	return -1
}

// needsAct: a place that still has to act on this round.
func (g *state) needsAct(i int) bool {
	if !g.canAct(i) {
		return false
	}
	return g.P[i].Bet < g.Current || (!g.P[i].Acted && g.count(g.canAct) >= 2)
}

// startMatch gives every player 1000 chips and deals the first hand.
func (g *state) startMatch() {
	players := 0
	for i := range g.P {
		p := &g.P[i]
		if p.Kind == "" {
			continue
		}
		players++
		*p = place{Kind: p.Kind, Name: p.Name, Chips: startChips}
	}
	g.Total, g.HandNo, g.SB, g.BB, g.Ended, g.Log, g.Pots = startChips*players, 0, smallBlind, bigBlind, false, nil, nil
	g.Board, g.Deck = nil, nil
	// The first button goes to a random player; it moves on before the first hand.
	var ps []int
	for i := range g.P {
		if g.playing(i) {
			ps = append(ps, i)
		}
	}
	g.Button = ps[g.rnd.IntN(len(ps))]
	g.Button = (g.Button + maxSlots - 1) % maxSlots
	g.startHand()
}

// done tells whether the match is over: fewer than two players with chips, or no person with chips.
func (g *state) done() bool {
	return g.Ended || g.count(g.playing) < 2 || g.count(func(i int) bool { return g.playing(i) && g.P[i].Kind == person }) == 0 ||
		g.HandNo >= maxHands
}

func (g *state) startHand() {
	if g.done() {
		g.finish()
		return
	}
	g.HandNo++
	g.Log = nil // each hand starts a fresh log: no line names a card of an earlier hand
	if g.Rise && g.HandNo > 1 && (g.HandNo-1)%riseEvery == 0 && g.BB < maxBig {
		g.SB, g.BB = 2*g.SB, 2*g.BB
		g.logf("The blinds rise to " + strconv.Itoa(g.SB) + " and " + strconv.Itoa(g.BB) + ".")
	}
	for i := range g.P {
		p := &g.P[i]
		*p = place{Kind: p.Kind, Name: p.Name, Chips: p.Chips, Out: p.Out, Left: p.Left, Bust: p.Bust, Start: p.Chips, Away: p.Away}
	}
	g.Board, g.Pots, g.Street, g.LastAggr, g.Runout = nil, nil, 0, -1, false
	g.Deck = cards.Deck52()
	cards.Shuffle(g.Deck, g.rnd)
	g.Button = g.after(g.Button, g.playing)
	for k := 0; k < 2; k++ {
		for d := 1; d <= maxSlots; d++ {
			if i := (g.Button + d) % maxSlots; g.playing(i) {
				g.P[i].Cards = append(g.P[i].Cards, cards.Draw(&g.Deck, 1)...)
			}
		}
	}
	sb, bb := g.after(g.Button, g.inHand), -1
	if g.count(g.inHand) == 2 {
		sb = g.Button // two players: the button posts the small blind and acts first before the flop
	}
	bb = g.after(sb, g.inHand)
	g.pay(sb, g.SB)
	g.P[sb].Last = "small blind " + strconv.Itoa(g.P[sb].Bet)
	g.pay(bb, g.BB)
	g.P[bb].Last = "big blind " + strconv.Itoa(g.P[bb].Bet)
	g.Current, g.MinRaise = max(g.P[sb].Bet, g.P[bb].Bet), g.BB
	g.Phase = phPlay
	g.Turn = g.after(bb, g.needsAct) // two players: the button; else the first left of the big blind
	g.logf("Hand " + strconv.Itoa(g.HandNo) + ". " + g.says(g.Button, "has", "have") + " the button.")
	g.settle()
}

// pay moves up to n chips of place i into its bet.
func (g *state) pay(i, n int) {
	p := &g.P[i]
	n = min(n, p.Chips)
	p.Chips -= n
	p.Bet += n
	p.Put += n
	p.AllIn = p.Chips == 0
}

// settle goes on after a change: the hand may be won, the round over, or the next place to act.
func (g *state) settle() {
	if g.live() == 1 {
		g.returnUncalled()
		g.collect()
		g.win()
		return
	}
	if g.Turn >= 0 && g.needsAct(g.Turn) {
		return
	}
	if next := g.after(g.Turn, g.needsAct); next >= 0 {
		g.Turn = next
		return
	}
	// The round is over.
	g.returnUncalled()
	g.collect()
	for {
		if g.Street == 3 {
			g.showdown()
			return
		}
		g.Street++
		n := 1
		if g.Street == 1 {
			n = 3
		}
		g.Board = append(g.Board, cards.Draw(&g.Deck, n)...)
		g.logf([]string{"", "The flop: ", "The turn: ", "The river: "}[g.Street] + boardWords(g.Board[len(g.Board)-n:]) + ".")
		g.Current, g.MinRaise, g.LastAggr = 0, g.BB, -1
		for i := range g.P {
			g.P[i].Acted = false
		}
		if g.count(g.canAct) >= 2 {
			g.Turn = g.after(g.Button, g.canAct)
			return
		}
		g.Runout = true // nobody can bet any more: the board is dealt out
	}
}

func boardWords(cs []cards.Card) string {
	var w []string
	for _, c := range cs {
		w = append(w, cards.Name(c))
	}
	return strings.Join(w, ", ")
}

// returnUncalled gives back the part of the highest bet that no one matched.
func (g *state) returnUncalled() {
	top, second := -1, 0
	for i := range g.P {
		if top < 0 || g.P[i].Put > g.P[top].Put {
			top = i
		}
	}
	for i := range g.P {
		if i != top {
			second = max(second, g.P[i].Put)
		}
	}
	p := &g.P[top]
	if extra := min(p.Put-second, p.Bet); extra > 0 && g.isLive(top) {
		p.Put -= extra
		p.Bet -= extra
		p.Chips += extra
		p.AllIn = false
		g.logf(g.says(top, "takes", "take") + " back " + strconv.Itoa(extra) + ".")
	}
}

// collect ends a round of betting: the bets join the pot.
func (g *state) collect() {
	for i := range g.P {
		g.P[i].Bet = 0
	}
	g.Current = 0
	g.Turn = -1
}

func (g *state) puts() ([]int, []bool) {
	put, live := make([]int, maxSlots), make([]bool, maxSlots)
	for i := range g.P {
		put[i], live[i] = g.P[i].Put, g.isLive(i)
	}
	return put, live
}

// win ends a hand that all but one folded: the last player takes every pot, no card is shown.
func (g *state) win() {
	put, live := g.puts()
	pots := layer(put, live)
	won := award(pots, make([]Score, maxSlots), g.Button)
	g.endHand(pots, won)
}

// showdown: the hands that the rules show are turned, the best take the pots.
func (g *state) showdown() {
	put, live := g.puts()
	scores := make([]Score, maxSlots)
	for i := range g.P {
		if live[i] {
			scores[i] = Evaluate(append(append([]cards.Card{}, g.P[i].Cards...), g.Board...))
		}
	}
	pots := layer(put, live)
	won := award(pots, scores, g.Button)
	// Who shows: after an all-in runout every live hand. Else the last to bet on the river shows first,
	// or the first live player left of the button; then each in turn shows only a hand that can still win
	// or tie a pot it plays for. The others give up their cards unseen.
	first := g.LastAggr
	if first < 0 || !live[first] {
		first = g.after(g.Button, g.isLive)
	}
	best := make([]Score, len(pots))
	seen := make([]bool, len(pots))
	for d := 0; d < maxSlots; d++ {
		i := (first + d) % maxSlots
		if !live[i] {
			continue
		}
		show := g.Runout
		for k, pot := range pots {
			if len(pot.Seats) > 1 && inList(pot.Seats, i) && (!seen[k] || scores[i] >= best[k]) {
				show = true
			}
		}
		if !show {
			g.P[i].Last = "gives up the cards"
			continue
		}
		g.P[i].Shown = true
		g.P[i].Last = "shows " + scores[i].Name()
		for k, pot := range pots {
			if inList(pot.Seats, i) && (!seen[k] || scores[i] > best[k]) {
				best[k], seen[k] = scores[i], true
			}
		}
	}
	for k, pot := range pots {
		names := make([]string, len(pot.Winners))
		for j, w := range pot.Winners {
			names[j] = g.P[w].Name
		}
		what := "The pot"
		if len(pots) > 1 {
			what = []string{"The main pot", "Side pot 1", "Side pot 2", "Side pot 3", "Side pot 4", "Side pot 5"}[k]
		}
		if len(pot.Winners) == 0 {
			continue
		}
		with := ""
		if w := pot.Winners[0]; g.P[w].Shown { // a pot won unseen names no hand
			with = ", " + scores[w].Name()
		}
		g.logf(what + " (" + strconv.Itoa(pot.Amount) + "): " + strings.Join(names, " and ") + with + ".")
	}
	g.endHand(pots, won)
}

func inList(xs []int, x int) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

// endHand pays out and waits for the people to go on.
func (g *state) endHand(pots []Pot, won []int) {
	for i := range g.P {
		p := &g.P[i]
		p.Chips += won[i]
		p.Won = won[i]
		p.Put, p.Bet = 0, 0
		p.AllIn = false
	}
	if len(pots) == 1 && len(pots[0].Seats) == 1 {
		w := pots[0].Seats[0]
		g.logf(g.says(w, "wins", "win") + " " + strconv.Itoa(pots[0].Amount) + ".")
	}
	g.Pots, g.Phase, g.Turn = pots, phShow, -1
	for i := range g.P {
		p := &g.P[i]
		if g.inHand(i) && p.Chips == 0 && !p.Out {
			p.Out, p.Bust = true, g.HandNo
			g.logf(g.says(i, "is", "are") + " out of chips.")
		}
		p.Ready = p.Kind != person || p.Left || p.Chips == 0
	}
	if g.done() {
		g.finish()
	}
}

// finish ends the match. A hand that runs gives each player back what it put in.
func (g *state) finish() {
	if g.Phase == phPlay {
		for i := range g.P {
			p := &g.P[i]
			p.Chips += p.Put
			p.Put, p.Bet, p.AllIn = 0, 0, false
		}
		g.logf("The opener ended the game. Bets of this hand went back.")
	}
	g.Phase, g.Turn = phOver, -1
	r := g.ranking()
	if len(r) > 0 {
		g.logf(g.says(r[0], "wins", "win") + " the game.")
	}
}

// ranking: places of the players, best first: by chips, then who went out later, then by chips at the start
// of the hand on which they went out.
func (g *state) ranking() []int {
	var r []int
	for i := range g.P {
		if g.seated(i) {
			r = append(r, i)
		}
	}
	better := func(a, b int) bool {
		pa, pb := &g.P[a], &g.P[b]
		if pa.Chips != pb.Chips {
			return pa.Chips > pb.Chips
		}
		if pa.Bust != pb.Bust {
			return pa.Bust == 0 || (pb.Bust != 0 && pa.Bust > pb.Bust)
		}
		return pa.Start > pb.Start
	}
	for i := 1; i < len(r); i++ {
		for j := i; j > 0 && better(r[j], r[j-1]); j-- {
			r[j], r[j-1] = r[j-1], r[j]
		}
	}
	return r
}

// An action of one seat. Exactly one field is set.
type action struct {
	Sit   *string `json:"sit"`  // linked, before the deal: take part, with a name
	Deal  *deal   `json:"deal"` // linked, the opener: deal with these settings
	Fold  bool    `json:"fold"`
	Check bool    `json:"check"`
	Call  bool    `json:"call"`
	Raise string  `json:"raise"` // "min", "half", "pot" or "all": a bet or raise of that size
	Next  bool    `json:"next"`  // after a hand: ready for the next
	End   bool    `json:"end"`   // the opener ends the game
	Again bool    `json:"again"` // after the game: the opener starts a new one with the same players
}

type deal struct {
	Bots  int  `json:"bots"`
	Level int  `json:"level"`
	Rise  bool `json:"rise"`
}

func (g *state) Act(raw json.RawMessage) error { return g.ActFor(0, raw) }

func (g *state) ActFor(seat int, raw json.RawMessage) error {
	if seat < 0 || seat >= g.Seats() {
		return kit.Errorf("no such seat")
	}
	var a action
	if err := kit.Decode(raw, &a); err != nil {
		return kit.Errorf("unknown action")
	}
	if !cards.One(a.Sit != nil, a.Deal != nil, a.Fold, a.Check, a.Call, a.Raise != "", a.Next, a.End, a.Again) {
		return kit.Errorf("unknown action")
	}
	if g.Moves >= maxMoves {
		return kit.Errorf("this game is too long")
	}
	if err := g.do(seat, a); err != nil {
		return err
	}
	g.Moves++
	return nil
}

func (g *state) do(seat int, a action) error {
	p := &g.P[seat]
	switch {
	case a.Sit != nil:
		if g.Phase != phLobby {
			return kit.Errorf("the cards are dealt already")
		}
		if len(*a.Sit) > 200 {
			return kit.Errorf("that name is too long")
		}
		*p = place{Kind: person, Name: cleanName(*a.Sit, "Player "+strconv.Itoa(seat+1))}
		return nil
	case a.Deal != nil:
		d := *a.Deal
		if g.Phase != phLobby || seat != 0 {
			return kit.Errorf("only the opener deals, once")
		}
		if d.Bots < 0 || d.Bots > maxBots || d.Level < 1 || d.Level > levels {
			return kit.Errorf("bad settings")
		}
		bots := min(d.Bots, maxSlots-g.count(g.seated))
		if g.count(g.seated)+bots < 2 {
			return kit.Errorf("fill a seat, or wait for someone to type the code")
		}
		for i := range g.P {
			if bots > 0 && !g.seated(i) {
				g.P[i] = place{Kind: computer, Name: "Seat " + strconv.Itoa(i+1)}
				bots--
			}
		}
		g.Level, g.Rise = d.Level, d.Rise
		g.startMatch()
		return nil
	case a.Next:
		if g.Phase != phShow {
			return kit.Errorf("the hand is not over")
		}
		if p.Kind != person {
			return kit.Errorf("you do not play")
		}
		p.Ready = true
		g.goOn()
		return nil
	case a.End:
		if seat != 0 || (g.Phase != phPlay && g.Phase != phShow) {
			return kit.Errorf("only the opener ends the game")
		}
		g.Ended = true
		g.finish()
		return nil
	case a.Again:
		if seat != 0 || g.Phase != phOver {
			return kit.Errorf("the game is not over")
		}
		for i := range g.P {
			if g.P[i].Left {
				g.P[i] = place{}
			}
		}
		if g.count(g.seated) < 2 {
			return kit.Errorf("too few players are left")
		}
		g.startMatch()
		return nil
	}
	// A move in the hand.
	if g.Phase != phPlay {
		return kit.Errorf("no hand runs")
	}
	if g.Turn != seat {
		return kit.Errorf("wait for your turn")
	}
	return g.move(seat, a)
}

// goOn deals the next hand once every person is ready.
func (g *state) goOn() {
	for i := range g.P {
		if !g.P[i].Ready {
			return
		}
	}
	g.startHand()
}

// legal moves of the place to act.
type legal struct {
	ToCall int
	Check  bool
	Call   bool
	Fold   bool
	Raises []raise
	Bet    bool // no bet yet on this round: a raise is a bet
}

type raise struct {
	Kind string `json:"kind"` // min, half, pot, all
	To   int    `json:"to"`   // the bet of the round after it
	All  bool   `json:"all"`  // it puts in every chip
}

func (g *state) legal(i int) legal {
	p := &g.P[i]
	l := legal{ToCall: max(g.Current-p.Bet, 0), Bet: g.Current == 0}
	l.Check = l.ToCall == 0
	l.Call = l.ToCall > 0
	l.Fold = l.ToCall > 0
	others := g.count(func(j int) bool { return j != i && g.canAct(j) })
	if p.Acted || p.Chips <= l.ToCall || others == 0 {
		return l
	}
	allTo := p.Bet + p.Chips
	minTo := g.Current + g.MinRaise
	pot := 0
	for j := range g.P {
		pot += g.P[j].Put
	}
	for _, r := range []raise{
		{Kind: "min", To: minTo},
		{Kind: "half", To: g.Current + (pot+l.ToCall)/2},
		{Kind: "pot", To: g.Current + pot + l.ToCall},
	} {
		if r.To < minTo || r.To >= allTo || (len(l.Raises) > 0 && l.Raises[len(l.Raises)-1].To >= r.To) {
			continue
		}
		l.Raises = append(l.Raises, r)
	}
	l.Raises = append(l.Raises, raise{Kind: "all", To: allTo, All: true})
	return l
}

func (g *state) move(i int, a action) error {
	p := &g.P[i]
	l := g.legal(i)
	p.Away = 0
	switch {
	case a.Fold:
		if !l.Fold {
			return kit.Errorf("nothing to call: check")
		}
		p.Folded, p.Last = true, "folded"
	case a.Check:
		if !l.Check {
			return kit.Errorf("call %d or fold", l.ToCall)
		}
		p.Acted, p.Last = true, "checked"
	case a.Call:
		if !l.Call {
			return kit.Errorf("nothing to call: check")
		}
		g.pay(i, l.ToCall)
		p.Acted, p.Last = true, "called "+strconv.Itoa(p.Bet)
		if p.AllIn {
			p.Last = "called all in"
		}
	default:
		var r *raise
		for k := range l.Raises {
			if l.Raises[k].Kind == a.Raise {
				r = &l.Raises[k]
			}
		}
		if r == nil {
			return kit.Errorf("that raise is not open now")
		}
		size := r.To - g.Current
		g.pay(i, r.To-p.Bet)
		if size >= g.MinRaise {
			g.MinRaise = size
			for j := range g.P {
				if j != i {
					g.P[j].Acted = false
				}
			}
		}
		word := "raised to "
		if l.Bet {
			word = "bet "
		}
		p.Last = word + strconv.Itoa(r.To)
		if p.AllIn {
			p.Last += ", all in"
		}
		g.Current = max(g.Current, r.To)
		g.LastAggr = i
		p.Acted = true
	}
	g.logf(p.Name + " " + p.Last + ".")
	g.settle()
	return nil
}

// Absent plays for a person whose device has not asked for 45 s, on that person's turn: a check if it is
// free, else a fold. After a hand it counts as ready. A person who left (kit.Gone) folds at once and sits
// out with the chips. The room calls it only while it answers another seat: no timer runs for it.
func (g *state) Absent(seat int, away time.Duration) bool {
	if g.Mode != Linked || seat < 0 || seat >= maxSlots || g.P[seat].Kind != person || g.P[seat].Left {
		return false
	}
	p := &g.P[seat]
	if away == kit.Gone {
		switch g.Phase {
		case phLobby:
			if seat == 0 {
				return false
			}
			*p = place{}
		case phPlay:
			p.Left = true
			g.logf(p.Name + " left the table.")
			if g.canAct(seat) {
				p.Folded, p.Last = true, "left"
				g.settle()
			}
		case phShow:
			p.Left, p.Ready = true, true
			g.logf(p.Name + " left the table.")
			g.goOn()
		default:
			p.Left = true
		}
		g.Moves++
		return true
	}
	if away < awayLimit {
		return false
	}
	switch {
	case g.Phase == phPlay && g.Turn == seat:
		l := g.legal(seat)
		a := action{Fold: true}
		if l.Check {
			a = action{Check: true}
		}
		if g.move(seat, a) != nil {
			return false
		}
		p.Away++
		g.logf(g.says(seat, "is", "are") + " away.")
	case g.Phase == phShow && !p.Ready:
		p.Ready = true
		g.goOn()
	default:
		return false
	}
	g.Moves++
	return true
}

// Think: a computer player's move. It sees only that player's view, as a person would (decide takes a view
// and nothing else). The move applies after a short pause, if nothing changed meanwhile.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Phase != phPlay || g.Turn < 0 || g.P[g.Turn].Kind != computer {
		return nil
	}
	slot, n, level := g.Turn, g.Moves, g.Level
	v := g.viewOf(slot)
	a, b := g.rnd.Uint64(), g.rnd.Uint64()
	return func(ctx context.Context) func() {
		if !cards.Wait(ctx, cards.Pause) {
			return nil
		}
		act := decide(v, level, kit.Rand(a, b))
		return func() {
			if g.Moves != n || g.Turn != slot || g.Phase != phPlay {
				return
			}
			if g.move(slot, act) != nil { // never: decide picks from the view's legal moves
				l := g.legal(slot)
				if l.Check {
					g.move(slot, action{Check: true})
				} else {
					g.move(slot, action{Fold: true})
				}
			}
			g.Moves++
		}
	}
}

// Package market is Harbour market, an original trading game on a round harbour of 28 places. Two to four
// seats buy quays of six trade goods, build on whole sets, bid in auctions, trade plots and coins, take loans,
// and go broke. A fixed number of seasons ends the game; the richest seat wins. docs/market.md holds the
// design and the line this game keeps from the well-known commercial game.
//
// Two ways to play: at one tablet (people and tablet seats), or linked, where a game room gives each of two
// devices its own seat (kit.Seated); the room plays the tablet seats.
package market

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"

	"gamespaper/kit"
	"gamespaper/kit/table"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "market", Title: "Harbour market",
		Blurb: "Buy quays, build, trade and bid. The richest at the end wins.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablets}}
}

// Modes.
const (
	modeHere   = "here"   // one tablet: people and tablet seats
	modeLinked = "linked" // two devices through the game room; seats 0 and 1 are the devices
)

// Phases of a turn.
const (
	phRoll    = "roll"    // the seat on turn rolls; it may build, loan and trade first
	phBuy     = "buy"     // the seat on turn decides on a free plot
	phAuction = "auction" // every seat bids on a plot
	phAfter   = "after"   // the seat on turn may build, loan and trade, then ends the turn
	phOver    = "over"
)

const (
	maxLog      = 6
	maxOffers   = 4 // offers one seat may make in one turn
	maxTradeLen = 20
	maxDepth    = 4 // sea events that move on, at most this many in one turn
)

var rules = table.Rules{Min: 2, Max: 4, OneSide: true}

type seat struct {
	table.Player
	Coins int  `json:"coins"`
	Pos   int  `json:"pos"`
	Out   bool `json:"out"`
}

type auction struct {
	Place int    `json:"place"`
	Bid   int    `json:"bid"`  // the high bid; 0 before the first bid
	High  int    `json:"high"` // the seat with the high bid, or -1
	Next  int    `json:"next"` // the seat to bid now
	In    []bool `json:"in"`   // the seats that have not passed
}

type offer struct {
	From    int   `json:"from"`
	To      int   `json:"to"`
	Give    []int `json:"give"`    // plots From gives
	Get     []int `json:"get"`     // plots To gives
	Coins   int   `json:"coins"`   // From pays To this many; negative: To pays From
	Counter bool  `json:"counter"` // a counter offer: its answer is yes or no
}

type state struct {
	Mode    string   `json:"mode"`
	Dice    string   `json:"dice"`
	Length  string   `json:"length"`
	Ps      []seat   `json:"seats"`
	Owner   []int    `json:"owner"` // per place: the seat that owns it, or -1
	Loan    []bool   `json:"loan"`  // per place: a loan stands on it
	Steps   []int    `json:"steps"` // per good: the building step of its set, 0..3
	Turn    int      `json:"turn"`
	Phase   string   `json:"phase"`
	Roll    []int    `json:"roll"` // the two dice of this turn; 0 0 before the roll
	From    int      `json:"from"` // the move of this turn: from and to, or -1
	To      int      `json:"to"`
	Round   int      `json:"round"` // rounds finished
	Deck    []int    `json:"deck"`  // the sea deck in its shuffled order
	Drawn   int      `json:"drawn"` // events drawn from it
	Event   int      `json:"event"` // the sea event of this turn, or -1
	Auction *auction `json:"auction"`
	Offer   *offer   `json:"offer"`
	Offers  int      `json:"offers"` // offers made in this turn
	Asked   []int    `json:"asked"`  // tablet seat a to seat b: the round of its last offer (a*4+b), -1 never
	Log     []string `json:"log"`    // the last lines of play, with seat tokens {0}..{3}
	Moves   int      `json:"moves"`  // changes so far
	Won     int      `json:"won"`    // the winner, or -1
	Tie     bool     `json:"tie"`    // the top two have the same worth
	rnd     *rand.Rand
	depth   int
}

type options struct {
	Mode    string         `json:"mode"`
	Players []table.Player `json:"players"`
	Dice    string         `json:"dice"`
	Length  string         `json:"length"`
}

func defaultPlayers() []table.Player {
	return []table.Player{{Side: "near", Colour: 0}, {Side: "far", Colour: 1, Tablet: true, Level: 2}}
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{Mode: modeHere, Dice: table.DiceReal, Length: "normal"}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	o.Players = table.Seats(o.Players, defaultPlayers())
	if o.Mode == modeLinked {
		o.Dice = table.DiceTablet
	}
	return start(o, rnd)
}

// start makes a new game from checked options.
func start(o options, rnd *rand.Rand) (*state, error) {
	ps := append([]table.Player(nil), o.Players...)
	for i := range ps {
		if i < len(table.Sides) {
			ps[i].Side = table.Sides[i] // the harbour is upright: sides only keep the table kit's check
		}
	}
	g := &state{Mode: o.Mode, Dice: o.Dice, Length: o.Length, rnd: rnd}
	for _, p := range ps {
		g.Ps = append(g.Ps, seat{Player: p, Coins: startCoins + laterBonus*len(g.Ps)})
	}
	if err := g.checkSetup(); err != nil {
		return nil, err
	}
	g.Owner = make([]int, Places)
	g.Loan = make([]bool, Places)
	for i := range g.Owner {
		g.Owner[i] = -1
	}
	g.Steps = make([]int, Goods)
	g.Roll = []int{0, 0}
	g.From, g.To, g.Event, g.Won = -1, -1, -1, -1
	g.Phase = phRoll
	g.Deck = rnd.Perm(len(events))
	g.Asked = make([]int, 16)
	for i := range g.Asked {
		g.Asked[i] = -1
	}
	g.Log = []string{}
	g.say(table.Name(0) + " begins. Season 1, spring.")
	return g, nil
}

func (g *state) checkSetup() error {
	ps := make([]table.Player, len(g.Ps))
	for i, s := range g.Ps {
		ps[i] = s.Player
	}
	if err := rules.Check(ps); err != nil {
		return err
	}
	if _, ok := lengths[g.Length]; !ok {
		return kit.Errorf("bad game length")
	}
	if err := table.CheckDice(g.Dice); err != nil {
		return err
	}
	switch g.Mode {
	case modeHere:
	case modeLinked:
		if ps[0].Tablet || ps[1].Tablet {
			return kit.Errorf("with two tablets, the first two seats are the two tablets")
		}
		for _, p := range ps[2:] {
			if !p.Tablet {
				return kit.Errorf("with two tablets, two people play; other seats are the tablet")
			}
		}
		if g.Dice != table.DiceTablet {
			return kit.Errorf("with two tablets, the tablet rolls")
		}
	default:
		return kit.Errorf("bad mode")
	}
	return nil
}

// load reads a saved game and checks every part of it: a broken or hostile file must not give a game that
// panics or loops.
func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.checkSetup(); err != nil {
		return nil, err
	}
	if err := g.checkState(); err != nil {
		return nil, err
	}
	g.rnd = table.Reseed(g.Moves)
	return g, nil
}

func (g *state) checkState() error {
	bad := kit.Errorf("a broken save")
	n := len(g.Ps)
	if len(g.Owner) != Places || len(g.Loan) != Places || len(g.Steps) != Goods || len(g.Roll) != 2 ||
		len(g.Asked) != 16 || len(g.Log) > maxLog || g.Turn < 0 || g.Turn >= n ||
		g.From < -1 || g.From >= Places || g.To < -1 || g.To >= Places ||
		g.Round < 0 || g.Round > longCap*roundsPer || g.Drawn < 0 || g.Drawn > len(events) ||
		g.Event < -1 || g.Event >= len(events) || g.Offers < 0 || g.Offers > maxOffers ||
		g.Moves < 0 || g.Won < -1 || g.Won >= n || len(g.Deck) != len(events) {
		return bad
	}
	for _, l := range g.Log {
		if len(l) > 200 {
			return bad
		}
	}
	for _, a := range g.Asked {
		if a < -1 || a > longCap*roundsPer {
			return bad
		}
	}
	seen := make([]bool, len(events))
	for _, e := range g.Deck {
		if e < 0 || e >= len(events) || seen[e] {
			return bad
		}
		seen[e] = true
	}
	for _, d := range g.Roll {
		if d < 0 || d > 6 {
			return bad
		}
	}
	in := 0
	for _, s := range g.Ps {
		if s.Coins < 0 || s.Coins > maxCoins || s.Pos < 0 || s.Pos >= Places {
			return bad
		}
		if !s.Out {
			in++
		}
	}
	for i := range Places {
		o := g.Owner[i]
		if o < -1 || o >= n || o >= 0 && (!forSale(i) || g.Ps[o].Out) || g.Loan[i] && o < 0 {
			return bad
		}
	}
	for k, st := range g.Steps {
		if st < 0 || st > Steps {
			return bad
		}
		if st > 0 && (g.whole(k) < 0 || g.setLoaned(k)) {
			return bad
		}
	}
	over := g.Phase == phOver
	if over != (g.Won >= 0) || !over && (in < 2 || g.Ps[g.Turn].Out) || g.Tie && !over {
		return bad
	}
	switch g.Phase {
	case phRoll:
		if g.Roll[0] != 0 || g.Auction != nil {
			return bad
		}
	case phBuy:
		if g.Roll[0] == 0 || g.To < 0 || !forSale(g.To) || g.Owner[g.To] >= 0 || g.Auction != nil || g.Offer != nil {
			return bad
		}
	case phAuction:
		a := g.Auction
		if a == nil || g.Offer != nil || a.Place < 0 || a.Place >= Places || !forSale(a.Place) || g.Owner[a.Place] >= 0 ||
			a.Bid < 0 || a.Bid > maxCoins || a.High < -1 || a.High >= n || a.Next < 0 || a.Next >= n ||
			len(a.In) != n || !a.In[a.Next] || (a.High >= 0) != (a.Bid > 0) || a.High >= 0 && !a.In[a.High] {
			return bad
		}
		for i, x := range a.In {
			if x && g.Ps[i].Out {
				return bad
			}
		}
	case phAfter:
		if g.Auction != nil {
			return bad
		}
	case phOver:
		if g.Auction != nil || g.Offer != nil {
			return bad
		}
	default:
		return bad
	}
	if g.Phase != phAuction && g.Auction != nil {
		return bad
	}
	if o := g.Offer; o != nil {
		if g.Phase != phRoll && g.Phase != phAfter || o.From < 0 || o.From >= n || o.To < 0 || o.To >= n ||
			o.Counter && o.To != g.Turn || !o.Counter && o.From != g.Turn {
			return bad
		}
		if err := g.checkOffer(*o); err != nil {
			return bad
		}
	}
	return nil
}

// Save writes the whole game.
func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// ---- the board ----

func (g *state) inPlay(s int) bool { return s >= 0 && s < len(g.Ps) && !g.Ps[s].Out }

func (g *state) playing() int {
	n := 0
	for i := range g.Ps {
		if g.inPlay(i) {
			n++
		}
	}
	return n
}

// whole is the seat that holds all three quays of good k, or -1.
func (g *state) whole(k int) int {
	o := g.Owner[setOf[k][0]]
	if o >= 0 && g.Owner[setOf[k][1]] == o && g.Owner[setOf[k][2]] == o {
		return o
	}
	return -1
}

func (g *state) setLoaned(k int) bool {
	for _, i := range setOf[k] {
		if g.Loan[i] {
			return true
		}
	}
	return false
}

// rent is what a seat pays on landing at plot i (0 when it is free or under loan).
func (g *state) rent(i int) int {
	o := g.Owner[i]
	if o < 0 || g.Loan[i] {
		return 0
	}
	if ring[i].Kind == light {
		if g.Owner[lights[0]] == g.Owner[lights[1]] {
			return lightRent2
		}
		return lightRent1
	}
	k := ring[i].Good
	gd := goods[k]
	if st := g.Steps[k]; st > 0 {
		return gd.Rent[st]
	}
	if g.whole(k) == o {
		return 2 * gd.Rent[0]
	}
	return gd.Rent[0]
}

// worth counts coins, plots at price less loan, and building steps at cost.
func (g *state) worth(s int) int {
	if !g.inPlay(s) {
		return 0
	}
	w := g.Ps[s].Coins
	for i := range Places {
		if g.Owner[i] == s {
			w += price(i)
			if g.Loan[i] {
				w -= loanOf(i)
			}
		}
	}
	for k := range Goods {
		if g.whole(k) == s {
			w += g.Steps[k] * 3 * goods[k].Build
		}
	}
	return w
}

// seasons is the number of seasons the game lasts.
func (g *state) seasons() int {
	if n := lengths[g.Length]; n > 0 {
		return n
	}
	return longCap
}

// ---- the log ----

func (g *state) say(text string) {
	g.Log = append(g.Log, text)
	if len(g.Log) > maxLog {
		g.Log = g.Log[len(g.Log)-maxLog:]
	}
}

// ---- money ----

// gain pays seat s from the harbour.
func (g *state) gain(s, n int) {
	if g.inPlay(s) && n > 0 {
		g.Ps[s].Coins = min(maxCoins, g.Ps[s].Coins+n)
	}
}

// pay moves n coins from seat s to seat to (-1: the harbour). A seat that cannot pay raises money; a seat
// that still cannot pay goes broke.
func (g *state) pay(s, to, n int) {
	if n <= 0 || !g.inPlay(s) {
		return
	}
	if g.Ps[s].Coins < n {
		g.raise(s, n)
	}
	if g.Ps[s].Coins < n {
		g.broke(s, to)
		return
	}
	g.Ps[s].Coins -= n
	g.gain(to, n)
}

// raise sells building steps (cheapest good first, half their cost) and then takes loans (lone plots first,
// cheapest first) until seat s holds n coins or has nothing left.
func (g *state) raise(s, n int) {
	sold, loans := 0, 0
	for k := range Goods {
		for g.Ps[s].Coins < n && g.Steps[k] > 0 && g.whole(k) == s {
			g.Steps[k]--
			g.Ps[s].Coins += 3 * goods[k].Build / 2
			sold++
		}
	}
	for pass := range 2 {
		for _, i := range byPrice {
			if g.Ps[s].Coins >= n {
				break
			}
			inSet := ring[i].Kind == quay && g.whole(ring[i].Good) == s
			if g.Owner[i] != s || g.Loan[i] || inSet != (pass == 1) || ring[i].Kind == quay && g.Steps[ring[i].Good] > 0 {
				continue
			}
			g.Loan[i] = true
			g.Ps[s].Coins += loanOf(i)
			loans++
		}
	}
	if sold+loans > 0 {
		g.say(fmt.Sprintf("%s raised money: %d building steps sold, %d loans.", table.Name(s), sold, loans))
	}
}

// byPrice lists the plots from the cheapest.
var byPrice []int

func init() {
	for p := 0; p <= lightPrice*2; p++ {
		for i := range Places {
			if forSale(i) && price(i) == p {
				byPrice = append(byPrice, i)
			}
		}
	}
}

// broke ends seat s. Its coins go to the seat it owed; its plots go there with their loans, or back to the
// harbour when it owed the harbour.
func (g *state) broke(s, to int) {
	if !g.inPlay(to) {
		to = -1
	}
	g.gain(to, g.Ps[s].Coins)
	g.Ps[s].Coins = 0
	for k := range Goods {
		if g.whole(k) == s {
			g.Steps[k] = 0
		}
	}
	for i := range Places {
		if g.Owner[i] == s {
			g.Owner[i] = to
			if to < 0 {
				g.Loan[i] = false
			}
		}
	}
	g.Ps[s].Out = true
	if to >= 0 {
		g.say(fmt.Sprintf("%s is broke. %s takes what is left.", table.Name(s), table.Name(to)))
	} else {
		g.say(table.Name(s) + " is broke. The plots go back to the harbour.")
	}
	if o := g.Offer; o != nil && (o.From == s || o.To == s) {
		g.Offer = nil
	}
	if a := g.Auction; a != nil {
		a.In[s] = false
		if a.High == s {
			a.High, a.Bid = -1, 0
		}
	}
	if g.playing() < 2 {
		g.finish()
	}
}

// ---- the turn ----

// due is the seat whose choice the game waits for, or -1 when it is over.
func (g *state) due() int {
	switch {
	case g.Phase == phOver:
		return -1
	case g.Auction != nil:
		return g.Auction.Next
	case g.Offer != nil:
		return g.Offer.To
	}
	return g.Turn
}

// roll moves the seat on turn by the two dice and resolves the place it reaches.
func (g *state) roll(a, b int) {
	s := g.Turn
	g.Roll = []int{a, b}
	from := g.Ps[s].Pos
	to := (from + a + b) % Places
	g.From = from
	g.say(fmt.Sprintf("%s rolls %d and %d.", table.Name(s), a, b))
	g.depth = 0
	g.arrive(s, to)
	g.settle()
}

// arrive puts seat s on place to and does what the place says.
func (g *state) arrive(s, to int) {
	g.Ps[s].Pos = to
	g.To = to
	p := ring[to]
	switch p.Kind {
	case office:
		g.gain(s, pilotFee)
		g.say(fmt.Sprintf("%s lands at the harbour office: pilot fee %d.", table.Name(s), pilotFee))
	case pier:
		other := piers[0]
		if to == piers[0] {
			other = piers[1]
		}
		g.say(fmt.Sprintf("%s takes the ferry from %s to %s.", table.Name(s), p.Name, ring[other].Name))
		g.Ps[s].Pos = other
		g.To = other
	case sea:
		g.draw(s)
	case quay, light:
		o := g.Owner[to]
		switch {
		case o < 0:
			g.Phase = phBuy
		case o == s:
			g.say(fmt.Sprintf("%s is at its own %s.", table.Name(s), p.Name))
		case g.Loan[to]:
			g.say(fmt.Sprintf("%s lands on %s: under loan, no rent.", table.Name(s), p.Name))
		default:
			r := g.rent(to)
			g.say(fmt.Sprintf("%s pays %s %d rent for %s.", table.Name(s), table.Name(o), r, p.Name))
			g.pay(s, o, r)
		}
	}
}

// settle moves the turn on after the place is done: to the buy choice, or to the after-move phase.
func (g *state) settle() {
	if g.Phase == phOver {
		return
	}
	if !g.inPlay(g.Turn) {
		g.next()
		return
	}
	if g.Phase != phBuy {
		g.Phase = phAfter
	}
}

// draw takes the next sea event and does it.
func (g *state) draw(s int) {
	if g.Drawn >= len(g.Deck) {
		g.Deck = g.rnd.Perm(len(events))
		g.Drawn = 0
	}
	e := g.Deck[g.Drawn]
	g.Drawn++
	g.Event = e
	ev := events[e]
	g.say(fmt.Sprintf("%s: %s", table.Name(s), ev.Name+". "+ev.Text))
	g.depth++
	switch ev.Do {
	case "coins":
		if ev.N > 0 {
			g.gain(s, ev.N)
		} else {
			g.pay(s, -1, -ev.N)
		}
	case "perStep":
		n := 0
		for k := range Goods {
			if g.whole(k) == s {
				n += g.Steps[k]
			}
		}
		g.pay(s, -1, n*-ev.N)
	case "perBig":
		n := 0
		for k := range Goods {
			if g.whole(k) == s && g.Steps[k] > 1 {
				n += g.Steps[k] - 1
			}
		}
		g.pay(s, -1, n*-ev.N)
	case "fromEach":
		for o := range g.Ps {
			if o != s && g.inPlay(o) && g.inPlay(s) {
				if ev.N > 0 {
					g.pay(o, s, ev.N)
				} else {
					g.pay(s, o, -ev.N)
				}
			}
		}
	case "tenth":
		g.pay(s, -1, g.Ps[s].Coins/10)
	case "move":
		if g.depth <= maxDepth {
			g.arrive(s, (g.Ps[s].Pos+ev.N+Places)%Places)
		}
	case "good":
		for _, i := range setOf[ev.N] {
			g.gain(g.Owner[i], 20)
		}
	case "none":
	case "pier", "light":
		want := pier
		if ev.Do == "light" {
			want = light
		}
		at := g.Ps[s].Pos
		for d := 1; d < Places; d++ {
			if ring[(at+d)%Places].Kind == want {
				if g.depth <= maxDepth {
					g.arrive(s, (at+d)%Places)
				}
				break
			}
		}
	case "perPlot":
		n := 0
		for i := range Places {
			if g.Owner[i] == s {
				n++
			}
		}
		g.pay(s, -1, n*-ev.N)
	case "perSet":
		n := 0
		for k := range Goods {
			if g.whole(k) == s {
				n++
			}
		}
		g.gain(s, n*ev.N)
	case "office":
		if g.depth <= maxDepth {
			g.arrive(s, 0)
		}
	case "all":
		for o := range g.Ps {
			g.gain(o, ev.N)
		}
	case "quayTax":
		n := 0
		for i := range Places {
			if g.Owner[i] == s {
				n += price(i)
			}
		}
		g.pay(s, -1, n/20)
	case "richest":
		r := -1
		for o := range g.Ps {
			if g.inPlay(o) && (r < 0 || g.Ps[o].Coins > g.Ps[r].Coins) {
				r = o
			}
		}
		if r >= 0 && r != s {
			g.pay(r, s, ev.N)
		}
	}
}

// buy: the seat on turn buys the free plot it stands on.
func (g *state) buy() {
	s, i := g.Turn, g.To
	g.Ps[s].Coins -= price(i)
	g.Owner[i] = s
	g.say(fmt.Sprintf("%s buys %s for %d.", table.Name(s), ring[i].Name, price(i)))
	g.Phase = phAfter
}

// pass sends the free plot to an auction among every seat in play, starting at the next seat.
func (g *state) pass() {
	i := g.To
	a := &auction{Place: i, High: -1, In: make([]bool, len(g.Ps))}
	for o := range g.Ps {
		a.In[o] = g.inPlay(o)
	}
	a.Next = g.after(g.Turn, a.In)
	g.Auction = a
	g.Phase = phAuction
	g.say(fmt.Sprintf("%s goes to auction.", ring[i].Name))
}

// after is the next seat after s (round the table) with in[seat] true; s itself when it is the only one.
func (g *state) after(s int, in []bool) int {
	n := len(g.Ps)
	for d := 1; d <= n; d++ {
		if o := (s + d) % n; in[o] {
			return o
		}
	}
	return s
}

// bid: seat s bids n (0: it passes). The auction ends when one seat is left with the high bid, or when every
// seat passed.
func (g *state) bid(s, n int) {
	a := g.Auction
	if n == 0 {
		a.In[s] = false
		g.say(table.Name(s) + " passes.")
	} else {
		a.Bid, a.High = n, s
		g.say(fmt.Sprintf("%s bids %d.", table.Name(s), n))
	}
	left := 0
	for _, x := range a.In {
		if x {
			left++
		}
	}
	switch {
	case left == 0 || left == 1 && a.High >= 0 && a.In[a.High]:
		g.Auction = nil
		g.Phase = phAfter
		if a.High >= 0 {
			g.Ps[a.High].Coins -= a.Bid
			g.Owner[a.Place] = a.High
			g.say(fmt.Sprintf("%s wins %s for %d.", table.Name(a.High), ring[a.Place].Name, a.Bid))
		} else {
			g.say(ring[a.Place].Name + " stays free.")
		}
		g.settle()
	default:
		a.Next = g.after(s, a.In)
	}
}

// end ends the turn of the seat on turn.
func (g *state) end() {
	g.next()
}

// next gives the turn to the next seat in play. Past the last seat a round ends; every fourth round a season.
func (g *state) next() {
	if g.Phase == phOver {
		return
	}
	n := len(g.Ps)
	t := g.Turn
	for d := 1; d <= n; d++ {
		if t+d == n { // past the last seat: a round ends
			g.newRound()
			if g.Phase == phOver {
				return
			}
		}
		if o := (t + d) % n; g.inPlay(o) {
			g.Turn = o
			break
		}
	}
	g.Phase = phRoll
	g.Roll = []int{0, 0}
	g.From, g.To, g.Event = -1, -1, -1
	g.Offers = 0
	g.Offer = nil
}

// newRound counts a finished round; a new season pays every seat in play; the last season ends the game.
func (g *state) newRound() {
	g.Round++
	if g.Round%roundsPer != 0 {
		return
	}
	season := g.Round / roundsPer
	if season >= g.seasons() {
		g.finish()
		return
	}
	for s := range g.Ps {
		g.gain(s, seasonPay)
	}
	g.say(fmt.Sprintf("Season %d, %s. Every seat collects %d.", season+1, seasonNames[season%4], seasonPay))
}

// finish ends the game: the richest seat by worth wins.
func (g *state) finish() {
	r := g.rank()
	g.Phase = phOver
	g.Auction, g.Offer = nil, nil
	g.Won = r[0]
	g.Tie = len(r) > 1 && g.worth(r[0]) == g.worth(r[1]) && g.inPlay(r[1])
	if g.Tie {
		g.say(fmt.Sprintf("The game is over: %s and %s are equal.", table.Name(r[0]), table.Name(r[1])))
	} else {
		g.say(fmt.Sprintf("The game is over: %s wins with %d.", table.Name(r[0]), g.worth(r[0])))
	}
}

// rank orders the seats: by worth, then coins, then seat number. Seats out of play come last.
func (g *state) rank() []int {
	r := make([]int, len(g.Ps))
	for i := range r {
		r[i] = i
	}
	better := func(a, b int) bool {
		if g.inPlay(a) != g.inPlay(b) {
			return g.inPlay(a)
		}
		if wa, wb := g.worth(a), g.worth(b); wa != wb {
			return wa > wb
		}
		if g.Ps[a].Coins != g.Ps[b].Coins {
			return g.Ps[a].Coins > g.Ps[b].Coins
		}
		return a < b
	}
	for i := 1; i < len(r); i++ {
		for j := i; j > 0 && better(r[j], r[j-1]); j-- {
			r[j], r[j-1] = r[j-1], r[j]
		}
	}
	return r
}

// ---- owner's choices ----

func (g *state) canBuild(s, k int) error {
	switch {
	case k < 0 || k >= Goods:
		return kit.Errorf("no such good")
	case g.whole(k) != s:
		return kit.Errorf("build only on a whole set")
	case g.setLoaned(k):
		return kit.Errorf("repay the loans on this set first")
	case g.Steps[k] >= Steps:
		return kit.Errorf("this set has its trading houses")
	case g.Ps[s].Coins < 3*goods[k].Build:
		return kit.Errorf("not enough coins")
	}
	return nil
}

func (g *state) canSell(s, k int) error {
	if k < 0 || k >= Goods || g.whole(k) != s || g.Steps[k] == 0 {
		return kit.Errorf("nothing to sell on this set")
	}
	return nil
}

func (g *state) canLoan(s, i int) error {
	switch {
	case i < 0 || i >= Places || g.Owner[i] != s:
		return kit.Errorf("not your plot")
	case g.Loan[i]:
		return kit.Errorf("this plot has a loan")
	case ring[i].Kind == quay && g.Steps[ring[i].Good] > 0:
		return kit.Errorf("sell the buildings of this set first")
	}
	return nil
}

func (g *state) canRepay(s, i int) error {
	switch {
	case i < 0 || i >= Places || g.Owner[i] != s || !g.Loan[i]:
		return kit.Errorf("no loan on this plot")
	case g.Ps[s].Coins < repayOf(i):
		return kit.Errorf("not enough coins")
	}
	return nil
}

func (g *state) doBuild(s, k int) {
	g.Ps[s].Coins -= 3 * goods[k].Build
	g.Steps[k]++
	g.say(fmt.Sprintf("%s builds %s on the %s quays.", table.Name(s), stepName[g.Steps[k]], goods[k].Name))
}

func (g *state) doSell(s, k int) {
	g.Ps[s].Coins += 3 * goods[k].Build / 2
	g.say(fmt.Sprintf("%s sells the %s on the %s quays.", table.Name(s), stepName[g.Steps[k]], goods[k].Name))
	g.Steps[k]--
}

func (g *state) doLoan(s, i int) {
	g.Loan[i] = true
	g.Ps[s].Coins += loanOf(i)
	g.say(fmt.Sprintf("%s takes a loan of %d on %s.", table.Name(s), loanOf(i), ring[i].Name))
}

func (g *state) doRepay(s, i int) {
	g.Loan[i] = false
	g.Ps[s].Coins -= repayOf(i)
	g.say(fmt.Sprintf("%s repays the loan on %s.", table.Name(s), ring[i].Name))
}

var stepName = [Steps + 1]string{"nothing", "stalls", "warehouses", "trading houses"}

// ---- trades ----

// checkOffer tests that a trade can happen now: seats in play, plots owned by the right seat, no plot of a
// set with buildings, no plot twice, enough coins.
func (g *state) checkOffer(o offer) error {
	n := len(g.Ps)
	switch {
	case o.From < 0 || o.From >= n || o.To < 0 || o.To >= n || o.From == o.To || !g.inPlay(o.From) || !g.inPlay(o.To):
		return kit.Errorf("no such seat")
	case len(o.Give) > maxTradeLen || len(o.Get) > maxTradeLen:
		return kit.Errorf("too many plots")
	case len(o.Give)+len(o.Get) == 0:
		return kit.Errorf("a trade holds at least one plot")
	case o.Coins > maxCoins || o.Coins < -maxCoins:
		return kit.Errorf("too many coins")
	case o.Coins > 0 && g.Ps[o.From].Coins < o.Coins, o.Coins < 0 && g.Ps[o.To].Coins < -o.Coins:
		return kit.Errorf("not enough coins for this trade")
	}
	seen := map[int]bool{}
	for k, list := range [][]int{o.Give, o.Get} {
		who := o.From
		if k == 1 {
			who = o.To
		}
		for _, i := range list {
			if i < 0 || i >= Places || seen[i] {
				return kit.Errorf("a plot is twice in the trade")
			}
			seen[i] = true
			if g.Owner[i] != who {
				return kit.Errorf("%s is not that seat's plot", ring[i].Name)
			}
			if ring[i].Kind == quay && g.Steps[ring[i].Good] > 0 {
				return kit.Errorf("plots of a set with buildings cannot be traded")
			}
		}
	}
	return nil
}

// trade does a trade that checkOffer passed.
func (g *state) trade(o offer) {
	for _, i := range o.Give {
		g.Owner[i] = o.To
	}
	for _, i := range o.Get {
		g.Owner[i] = o.From
	}
	if o.Coins > 0 {
		g.Ps[o.From].Coins -= o.Coins
		g.Ps[o.To].Coins += o.Coins
	} else {
		g.Ps[o.To].Coins += o.Coins
		g.Ps[o.From].Coins -= o.Coins
	}
	g.say(fmt.Sprintf("%s and %s trade.", table.Name(o.From), table.Name(o.To)))
}

// ---- actions ----

type offerAct struct {
	To    int   `json:"to"`
	Give  []int `json:"give"`
	Get   []int `json:"get"`
	Coins int   `json:"coins"`
}

type action struct {
	Roll     *[]int    `json:"roll"`   // [] the tablet rolls; [a, b] the real dice
	Buy      *bool     `json:"buy"`    // true buys the free plot; false sends it to auction
	Bid      *int      `json:"bid"`    // the new high bid; 0 passes
	Build    *int      `json:"build"`  // a good: one step up on its whole set
	Sell     *int      `json:"sell"`   // a good: one step down
	Loan     *int      `json:"loan"`   // a plot
	Repay    *int      `json:"repay"`  // a plot
	Offer    *offerAct `json:"offer"`  // a trade offer to another seat
	Answer   *string   `json:"answer"` // yes or no to the offer
	Counter  *offerAct `json:"counter"`
	Withdraw bool      `json:"withdraw"` // take back own offer
	End      bool      `json:"end"`
}

// Outcome tells the room whether the game is over and who won it (kit.Ender). A seat of the tablet (2, 3)
// that wins counts for neither tablet.
func (g *state) Outcome() (bool, int) {
	if g.Phase != phOver {
		return false, -1
	}
	return true, g.Won
}

// Seats is 2 in a linked game (the two devices), else 1.
func (g *state) Seats() int {
	if g.Mode == modeLinked {
		return 2
	}
	return 1
}

func (g *state) Act(raw json.RawMessage) error { return g.ActFor(0, raw) }

// ActFor does one action of device seat dev. At one tablet the action belongs to the seat the game waits
// for; in a linked game only to the device's own market seat.
func (g *state) ActFor(dev int, raw json.RawMessage) error {
	if dev < 0 || dev >= g.Seats() {
		return kit.Errorf("no such seat")
	}
	var a action
	if err := kit.Decode(raw, &a); err != nil {
		return kit.Errorf("unknown action")
	}
	count := 0
	for _, set := range []bool{a.Roll != nil, a.Buy != nil, a.Bid != nil, a.Build != nil, a.Sell != nil, a.Loan != nil,
		a.Repay != nil, a.Offer != nil, a.Answer != nil, a.Counter != nil, a.Withdraw, a.End} {
		if set {
			count++
		}
	}
	if count != 1 {
		return kit.Errorf("unknown action")
	}
	if g.Phase == phOver {
		return kit.Errorf("the game is over")
	}
	s := g.due()
	if a.Withdraw && g.Offer != nil {
		s = g.Offer.From // the seat that offered takes it back
	}
	// At one tablet a person taps the real dice for a tablet seat.
	tabletDice := a.Roll != nil && g.Mode == modeHere && g.Dice == table.DiceReal && g.Phase == phRoll && g.Offer == nil
	switch {
	case g.Mode == modeLinked && s != dev:
		return kit.Errorf("wait for the other player")
	case g.Ps[s].Tablet && !tabletDice:
		return kit.Errorf("wait for the tablet")
	}
	if err := g.act(s, a); err != nil {
		return err
	}
	g.Moves++
	return nil
}

func (g *state) act(s int, a action) error {
	own := s == g.Turn && g.Offer == nil && g.Auction == nil
	free := own && (g.Phase == phRoll || g.Phase == phAfter)
	switch {
	case a.Roll != nil:
		if !own || g.Phase != phRoll {
			return kit.Errorf("not the time to roll")
		}
		d := *a.Roll
		switch {
		case len(d) == 0 && g.Dice == table.DiceTablet:
			g.roll(table.Roll(g.rnd), table.Roll(g.rnd))
		case len(d) == 2 && g.Dice == table.DiceReal && d[0] >= 1 && d[0] <= 6 && d[1] >= 1 && d[1] <= 6:
			g.roll(d[0], d[1])
		default:
			return kit.Errorf("bad dice")
		}
	case a.Buy != nil:
		if !own || g.Phase != phBuy {
			return kit.Errorf("nothing to buy")
		}
		if !*a.Buy {
			g.pass()
		} else if g.Ps[s].Coins < price(g.To) {
			return kit.Errorf("not enough coins")
		} else {
			g.buy()
		}
	case a.Bid != nil:
		au := g.Auction
		if au == nil || au.Next != s {
			return kit.Errorf("no auction for you now")
		}
		n := *a.Bid
		if n != 0 && (n < au.Bid+bidStep[0] || n > g.Ps[s].Coins || n > maxCoins) {
			return kit.Errorf("bid at least %d and at most your coins", au.Bid+bidStep[0])
		}
		g.bid(s, n)
	case a.Build != nil:
		if !free {
			return kit.Errorf("build on your own turn")
		}
		if err := g.canBuild(s, *a.Build); err != nil {
			return err
		}
		g.doBuild(s, *a.Build)
	case a.Sell != nil:
		if !free && !(own && g.Phase == phBuy) {
			return kit.Errorf("sell on your own turn")
		}
		if err := g.canSell(s, *a.Sell); err != nil {
			return err
		}
		g.doSell(s, *a.Sell)
	case a.Loan != nil:
		if !free && !(own && g.Phase == phBuy) {
			return kit.Errorf("take a loan on your own turn")
		}
		if err := g.canLoan(s, *a.Loan); err != nil {
			return err
		}
		g.doLoan(s, *a.Loan)
	case a.Repay != nil:
		if !free {
			return kit.Errorf("repay on your own turn")
		}
		if err := g.canRepay(s, *a.Repay); err != nil {
			return err
		}
		g.doRepay(s, *a.Repay)
	case a.Offer != nil:
		if !free {
			return kit.Errorf("offer a trade on your own turn")
		}
		if g.Offers >= maxOffers {
			return kit.Errorf("at most %d offers in one turn", maxOffers)
		}
		o := offer{From: s, To: a.Offer.To, Give: a.Offer.Give, Get: a.Offer.Get, Coins: a.Offer.Coins}
		if err := g.checkOffer(o); err != nil {
			return err
		}
		g.Offers++
		g.Offer = &o
		g.say(fmt.Sprintf("%s offers %s a trade.", table.Name(s), table.Name(o.To)))
	case a.Answer != nil:
		o := g.Offer
		if o == nil || o.To != s {
			return kit.Errorf("no offer for you")
		}
		switch *a.Answer {
		case "yes":
			g.Offer = nil
			if err := g.checkOffer(*o); err != nil {
				g.say("The trade no longer fits: " + err.Error())
				return nil
			}
			g.trade(*o)
		case "no":
			g.Offer = nil
			g.say(table.Name(s) + " says no.")
		default:
			return kit.Errorf("answer yes or no")
		}
	case a.Counter != nil:
		o := g.Offer
		if o == nil || o.To != s || o.Counter {
			return kit.Errorf("no offer to counter")
		}
		c := offer{From: s, To: a.Counter.To, Give: a.Counter.Give, Get: a.Counter.Get, Coins: a.Counter.Coins, Counter: true}
		if c.To != o.From {
			return kit.Errorf("a counter offer goes back to the seat that offered")
		}
		if err := g.checkOffer(c); err != nil {
			return err
		}
		g.Offer = &c
		g.say(fmt.Sprintf("%s makes a counter offer.", table.Name(s)))
	case a.Withdraw:
		o := g.Offer
		if o == nil || o.From != s {
			return kit.Errorf("no offer to take back")
		}
		g.Offer = nil
		g.say(table.Name(o.From) + " takes the offer back.")
	case a.End:
		if !own || g.Phase != phAfter {
			return kit.Errorf("not the time to end the turn")
		}
		g.end()
	}
	return nil
}

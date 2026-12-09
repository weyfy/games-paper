// Package delta is River delta, an own game of gathering, trade and building for two. 24 six-sided tiles fan
// out from a river mouth; each tile gives one good (reed, clay, fish or salt) in two of the four seasons. A
// season wheel turns once a round, in place of dice: a hut takes its tile's good in the seasons the tile pays.
// Boats on the channels between tiles open the tiles up the river, which lie face down at the start. Each
// winter the sea rises and covers dry tiles without a hut. A market with moving prices, offers between the
// players and open guild orders turn goods into points. After twelve seasons (three years) the most points win.
//
// Three ways to play: against the tablet (three levels), two people on one tablet (both goods open), or two
// tablets through the game room (kit.Seated), where each tablet sees only the count of the other's goods.
// rules.go holds the rule table; board.go the tiles; ai.go the tablet seat.
package delta

import (
	"encoding/json"
	"math/rand/v2"
	"slices"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "delta", Title: "River delta",
		Blurb: "Gather, trade and build on a river delta, where the sea rises each winter.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTwo, kit.WayTablets}}
}

const (
	levels   = 3
	maxGoods = 99  // of one good in one hand (a hostile save)
	maxShell = 999 // shells of one player
	maxMoves = 100_000
	maxLog   = 4
)

// tile is one tile of the board. A face-down tile keeps its face, but no view shows it.
type tile struct {
	land
	Open  bool `json:"open"`
	Wet   bool `json:"wet"`   // the water covered it
	Owner int  `json:"owner"` // the seat with a hut on it, or -1
	Hall  bool `json:"hall"`  // the hut is a hall
}

// offer is goods one player offers the other for goods of the other.
type offer struct {
	From int    `json:"from"`
	Give [4]int `json:"give"`
	Want [4]int `json:"want"`
}

// event is one thing that happened, for the screen's lines: a payout, a build, a trade, a flood.
type event struct {
	Seat  int    `json:"seat"`  // who did it, or -1 (the water)
	Kind  string `json:"kind"`  // see the constants below
	Tile  int    `json:"tile"`  // a tile or a channel, or -1
	Good  int    `json:"good"`  // a good, or -1
	N     int    `json:"n"`     // a count or a price
	Goods [4]int `json:"goods"` // goods of an offer or a payout
	Back  [4]int `json:"back"`  // the other side of an offer
	At    int    `json:"at"`    // the turn it happened in (state.Turns)
}

// Kinds of events.
const (
	evPay     = "pay"     // Goods: what the season gave the seat (N: the fish of boats)
	evHut     = "hut"     // Tile
	evHall    = "hall"    // Tile
	evBoat    = "boat"    // Tile: the channel
	evFind    = "find"    // Tile: the tile a boat opened, Good: its good
	evFeast   = "feast"   //
	evSell    = "sell"    // Good, N: the shells
	evBuy     = "buy"     // Good, N: the shells
	evOffer   = "offer"   // Goods: given, Back: wanted
	evAccept  = "accept"  // the seat took the open offer
	evRefuse  = "refuse"  // the seat refused it
	evBack    = "back"    // the seat took its offer back
	evLapse   = "lapse"   // the turn ended with the offer open
	evDeliver = "deliver" // Tile: the order, N: its points
	evFlood   = "flood"   // Tile: one covered tile
	evEnd     = "end"     // the seat ended its turn
	evHelp    = "help"    // N: the shells the player behind took at the start of the season
)

type state struct {
	cards.Match
	Short   bool      `json:"short"`
	Tiles   tiles     `json:"tiles"`
	Boats   []int     `json:"boats"` // the owner of each channel's boat, or -1
	Goods   [2][4]int `json:"goods"`
	Shells  [2]int    `json:"shells"`
	Prices  [4]int    `json:"prices"`
	Moved   [4]int    `json:"moved"`   // the last move of each price: -1, 0 or +1
	Round   int       `json:"round"`   // 1 to the last round
	First   int       `json:"first"`   // the seat that starts the first round; the start turns each round
	Starter int       `json:"starter"` // the seat that starts this round
	Turn    int       `json:"turn"`    // the seat on turn
	Second  bool      `json:"second"`  // the second turn of the round
	Steps   int       `json:"steps"`   // market steps this turn
	Made    int       `json:"made"`    // offers made this turn
	Feasts  int       `json:"feasts"`  // feasts this turn
	Offer   *offer    `json:"offer"`
	Open    []int     `json:"open"`  // the open guild orders (numbers of orders)
	Stack   []int     `json:"stack"` // the rest, face down; the last is the top
	Done    [2][]int  `json:"done"`  // the orders each seat delivered
	Feasted [2]int    `json:"feasted"`
	Turns   int       `json:"turns"`  // turns begun this game
	Events  []event   `json:"events"` // of this turn and the turn before
	Last    []event   `json:"last"`   // the payout and flood of this round
	Over    bool      `json:"over"`
	Winner  int       `json:"winner"` // -1: a draw, or not over
	// The count of all goods and shells that came in and went out, for the conservation check of a save.
	In   [4]int `json:"in"`   // from seasons, finds and the market
	Out  [4]int `json:"out"`  // to buildings, feasts, orders and the market
	SIn  int    `json:"sIn"`  // shells from sales
	SOut int    `json:"sOut"` // shells for goods
	rnd  *rand.Rand
}

type options struct {
	cards.Options
	Short bool `json:"short"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{Options: cards.Defaults()}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Match: cards.Match{Mode: o.Mode, Level: o.Level}, Short: o.Short}
	if err := g.Check(levels, true); err != nil {
		return nil, err
	}
	g.rnd = g.Rand(rnd)
	g.First = g.rnd.IntN(2)
	g.start()
	return g, nil
}

// rounds: the seasons of this game.
func (g *state) rounds() int {
	if g.Short {
		return R.Short
	}
	return R.Rounds
}

// start deals a new game: the board, the orders, the start huts, then the first season's payout.
func (g *state) start() {
	faces, _ := deal(g.rnd)
	for t := range g.Tiles {
		g.Tiles[t] = tile{land: faces[t], Open: spots[t].Row < R.OpenRows, Owner: -1}
	}
	for s := 0; s < 2; s++ {
		for _, t := range starts[s] {
			g.Tiles[t].Owner = s
		}
	}
	g.Boats = make([]int, len(edges))
	for e := range g.Boats {
		g.Boats[e] = -1
	}
	g.Goods = [2][4]int{R.StartGoods, R.StartGoods}
	g.Shells = [2]int{R.StartShells, R.StartShells}
	g.Shells[1-g.First] += R.SecondShells
	for k := range g.Prices {
		g.Prices[k] = R.PriceStart
	}
	g.Moved = [4]int{}
	g.Stack = g.rnd.Perm(len(orders))
	g.Open = []int{}
	for len(g.Open) < R.OpenOrders {
		g.Open = append(g.Open, g.Stack[len(g.Stack)-1])
		g.Stack = g.Stack[:len(g.Stack)-1]
	}
	g.Done = [2][]int{{}, {}}
	g.Feasted = [2]int{}
	g.Offer, g.Over, g.Winner = nil, false, -1
	g.In, g.Out, g.SIn, g.SOut = [4]int{}, [4]int{}, 0, 0
	g.Events, g.Last = []event{}, []event{}
	g.Turns = 0 // Moves runs on over the games of an evening: the tablet seat's step checks it
	g.Round = 1
	g.beginRound()
}

// season of round r (1 is spring).
func season(r int) int { return (r - 1) % 4 }

// beginRound: a winter's flood, then the season's payout; the round's first seat is on turn.
func (g *state) beginRound() {
	g.Last = []event{}
	if season(g.Round) == R.Every-1 {
		for _, t := range g.floodTiles() {
			g.Tiles[t].Open, g.Tiles[t].Wet = true, true
			g.Last = append(g.Last, event{Seat: -1, Kind: evFlood, Tile: t, Good: -1})
		}
	}
	if g.Round > 1 { // prices settle one step towards the start price
		for k := range g.Prices {
			switch {
			case g.Prices[k] > R.PriceStart:
				g.Prices[k]--
			case g.Prices[k] < R.PriceStart:
				g.Prices[k]++
			}
			g.Moved[k] = 0
		}
	}
	for s := 0; s < 2; s++ {
		got, fish := g.payout(s, season(g.Round))
		for k := range got {
			got[k] = g.gain(s, k, got[k])
			g.In[k] += got[k]
		}
		g.Last = append(g.Last, event{Seat: s, Kind: evPay, Tile: -1, Good: -1, N: min(fish, got[2]), Goods: got})
	}
	g.Starter = g.starter()
	if a, b := g.score(0).Total, g.score(1).Total; g.Round > 1 && a != b && R.Help > 0 {
		behind := 0
		if b < a {
			behind = 1
		}
		g.Shells[behind] += R.Help
		g.SIn += R.Help
		g.Last = append(g.Last, event{Seat: behind, Kind: evHelp, Tile: -1, Good: -1, N: R.Help})
	}
	g.Turn = g.Starter
	g.Second = false
	g.resetTurn()
}

// starter: the seat that starts a round: First in the first; later the player behind on points, and on a tie
// the seat that did not start the round before.
func (g *state) starter() int {
	if g.Round == 1 {
		return g.First
	}
	a, b := g.score(0).Total, g.score(1).Total
	switch {
	case a < b:
		return 0
	case b < a:
		return 1
	}
	return 1 - g.Starter
}

// resetTurn begins a turn: its counts start at zero, and events older than the turn before drop.
func (g *state) resetTurn() {
	g.Steps, g.Made, g.Feasts = 0, 0, 0
	g.Turns++
	keep := g.Events[:0]
	for _, e := range g.Events {
		if e.At >= g.Turns-1 {
			keep = append(keep, e)
		}
	}
	g.Events = keep
}

// gain is the one place where goods come to a seat: a payout, a find, a buy, an accepted offer. A seat holds at
// most maxGoods of one good: it adds n of good k to seat s up to that cap and returns what it added. Only a payout
// and a find can meet the cap, and the rest of them is lost (In counts only what came, so a save at the cap still
// adds up); a buy and an offer that would pass it are refused before they come here.
func (g *state) gain(s, k, n int) int {
	n = max(0, min(n, maxGoods-g.Goods[s][k]))
	g.Goods[s][k] += n
	return n
}

// payout: what seat s gets in season q: the goods of its huts and halls on dry tiles that pay in q, and the
// fish of its boats beside covered water (fish is part of got; the second value is that fish alone).
func (g *state) payout(s, q int) (got [4]int, fish int) {
	for _, t := range g.Tiles {
		if t.Owner == s && !t.Wet && t.Seasons&(1<<q) != 0 {
			if t.Hall {
				got[t.Good] += R.HallPay
			} else {
				got[t.Good] += R.HutPay
			}
		}
	}
	for e, o := range g.Boats {
		if o == s && (g.Tiles[edges[e][0]].Wet || g.Tiles[edges[e][1]].Wet) {
			fish += R.BoatFish
		}
	}
	got[2] += fish
	return got, fish
}

// floodTiles: the tiles the next flood covers if nothing changes: the dry tiles without a hut, lowest row
// first; within a row from both banks towards the middle. The banks take turns: the first winter starts at the
// left bank, the second at the right, the third at the left again (in a long and in a short game alike).
func (g *state) floodTiles() []int {
	var out []int
	right := g.winter()%2 == 0
	for r := range R.Rows {
		row := []int{}
		for i := 0; i < R.Rows[r]; i++ {
			row = append(row, at(r, i))
		}
		for lo, hi := 0, len(row)-1; lo <= hi; lo, hi = lo+1, hi-1 {
			first, second := row[lo], row[hi]
			if right {
				first, second = second, first
			}
			for _, t := range []int{first, second} {
				if len(out) < R.FloodSize && !g.Tiles[t].Wet && g.Tiles[t].Owner < 0 && !slices.Contains(out, t) {
					out = append(out, t)
				}
			}
		}
	}
	return out
}

// winter: the number of the next winter, counted from 1 (this season's, if it is winter).
func (g *state) winter() int {
	return (g.Round + R.Every - 1 - season(g.Round)) / R.Every
}

// floodIn: seasons until the next flood (0: this season had one), or -1 when no flood comes before the end.
func (g *state) floodIn() int {
	for r := g.Round; r <= g.rounds(); r++ {
		if season(r) == R.Every-1 {
			return r - g.Round
		}
	}
	return -1
}

// endTurn passes the turn; after both turns the next season begins, after the last the game ends.
func (g *state) endTurn() {
	if g.Offer != nil {
		g.note(event{Seat: g.Offer.From, Kind: evLapse, Tile: -1, Good: -1})
		g.Offer = nil
	}
	if !g.Second {
		g.Second = true
		g.Turn = 1 - g.Turn
		g.resetTurn()
		return
	}
	if g.Round == g.rounds() {
		g.finish()
		return
	}
	g.Round++
	g.beginRound()
}

// maxEvents: events of two turns; a turn has few steps (market steps, offers and feasts are capped; builds
// are capped by the goods) so this many are never reached in play; a save with more is refused.
const maxEvents = 60

// maxLast: the events of a season's start: the flood, two payouts and the help.
var maxLast = R.FloodSize + 3

func (g *state) note(e event) {
	e.At = g.Turns
	g.Events = append(g.Events, e)
	if len(g.Events) > maxEvents {
		g.Events = g.Events[len(g.Events)-maxEvents:]
	}
}

// ---- Points ----

// score: the points of seat s, by source.
type score struct {
	Huts, Halls, Orders, Feasts, Shells, Total int
}

func (g *state) score(s int) score {
	var p score
	for _, t := range g.Tiles {
		if t.Owner == s {
			if t.Hall {
				p.Halls += R.HallPoints
			} else {
				p.Huts += R.HutPoints
			}
		}
	}
	for _, o := range g.Done[s] {
		p.Orders += orders[o].Points
	}
	p.Feasts = g.Feasted[s] * R.FeastPoints
	p.Shells = g.Shells[s] / R.ShellPoint
	p.Total = p.Huts + p.Halls + p.Orders + p.Feasts + p.Shells
	return p
}

// left: goods and shells a seat holds, the tie rule.
func (g *state) left(s int) int {
	n := g.Shells[s]
	for _, k := range g.Goods[s] {
		n += k
	}
	return n
}

// winner: the seat with more points; on a tie the seat with more goods and shells left; else -1, a draw.
func (g *state) winner() int {
	a, b := g.score(0).Total, g.score(1).Total
	if a == b {
		a, b = g.left(0), g.left(1)
	}
	return kit.Lead(a, b)
}

func (g *state) finish() {
	g.Over = true
	g.Winner = g.winner()
	if g.Winner >= 0 {
		g.Wins[g.Winner]++
	}
}

// Outcome tells the room whether the game is over and who won it (kit.Ender).
func (g *state) Outcome() (bool, int) { return g.Over, g.Winner }

// FirstSeat: the seat that starts the first season (kit.Starter).
func (g *state) FirstSeat() int { return g.First }

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// Package torchdeck is Torch and deck: a dungeon in one deck of playing cards, for one player.
//
// The shuffled deck is the dungeon. Each room is three cards. Before taking a card, the player may slip past the
// room: it goes under the deck and costs torch. Else the player takes the cards one by one, in any order:
//   - spades are monsters, worth their rank (ace 14). A blade at least as strong kills one unharmed and loses one
//     point of edge. A weaker blade breaks, and the torch loses the difference. Bare hands lose the full rank.
//   - clubs are traps. A trap burns a third of its rank, rounded up. Or the player breaks the blade to disarm it.
//   - diamonds are blades: take one (it replaces the old one) or leave it.
//   - hearts are oil: drink it for half its rank, rounded up, or keep one in the flask for later.
//
// After a cleared room the torch burns one mark. The torch is the player's life: at zero the run ends.
// The player wins with the deck and the last room empty. The rules are this app's own.
package torchdeck

import (
	"encoding/json"
	"math/rand/v2"
	"strconv"

	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "torchdeck", Title: "Torch and deck",
		Blurb: "A dungeon in one deck of cards. Fight, slip past, keep your torch alight.",
		New:   newGame, Load: load}
}

// The rule numbers. The balance test (balance_test.go) holds the careful player's win rate to them.
const (
	MaxTorch  = 20 // the torch's marks at the start, and its most
	RoomSize  = 3  // the cards of a room
	SlipCost  = 2  // marks a slip past costs
	BurnRoom  = 1  // marks a cleared room costs
	DullKill  = 1  // edge a blade loses with each kill
	maxHall   = 10 // the runs the hall keeps
	maxTurns  = 1000
	maxSeed   = 999999
	noCard    = -1
	deckCards = 52
)

// A card is 0..51: suit c/13 (0 spades, 1 hearts, 2 diamonds, 3 clubs), rank c%13+1 (1 ace ... 13 king),
// the numbering of the app's card drawings (games/patience/Card.qml).
const (
	Spades = iota
	Hearts
	Diamonds
	Clubs
)

func suit(c int) int { return c / 13 }

// Value is a card's worth in this game: 2 to 10, jack 11, queen 12, king 13, ace 14.
func Value(c int) int {
	r := c%13 + 1
	if r == 1 {
		return 14
	}
	return r
}

// TrapBurn is what a trap of value v burns: a third, rounded up.
func TrapBurn(v int) int { return (v + 2) / 3 }

// OilGain is what oil of value v gives: a half, rounded up.
func OilGain(v int) int { return (v + 1) / 2 }

// Run is one finished run in the hall.
type Run struct {
	Seed  int    `json:"seed"`
	Won   bool   `json:"won"`
	Torch int    `json:"torch"` // marks left at the end (0 on a loss)
	Rooms int    `json:"rooms"` // rooms cleared
	Turns int    `json:"turns"`
	Cause string `json:"cause"` // what put the torch out, or "" on a win
}

type state struct {
	Seed    int    `json:"seed"`
	Deck    []int  `json:"deck"` // the dungeon still to come; index 0 is the top
	Room    []int  `json:"room"` // the room's places; noCard where a card was taken
	Torch   int    `json:"torch"`
	Blade   int    `json:"blade"` // the card of the blade in hand, or noCard
	Edge    int    `json:"edge"`  // its edge now
	Flask   int    `json:"flask"` // the oil card in the flask, or noCard
	Faced   bool   `json:"faced"` // a card of this room was taken: no slip past
	Slipped bool   `json:"slipped"`
	Rooms   int    `json:"rooms"` // rooms cleared
	Turns   int    `json:"turns"`
	Kills   int    `json:"kills"`
	Over    string `json:"over"` // "", "win" or "loss"
	Cause   string `json:"cause"`
	Last    string `json:"last"` // what the last action did, for the status line
	Gone    []int  `json:"gone"` // the cards that left the game, in order
	Hall    []Run  `json:"hall"` // the last runs, newest first
	Prev    int    `json:"prev"` // the room place of the last card taken, or noCard
}

// Deal shuffles the deck of a seed: the same seed gives the same dungeon on every tablet.
func Deal(seed int) []int {
	rnd := kit.Rand(uint64(seed), 0x70726368)
	return rnd.Perm(deckCards)
}

func fresh(seed int, hall []Run) *state {
	g := &state{Seed: seed, Deck: Deal(seed), Torch: MaxTorch, Blade: noCard, Flask: noCard, Prev: noCard, Hall: hall}
	if g.Hall == nil {
		g.Hall = []Run{}
	}
	g.Gone = []int{}
	g.enter()
	g.Last = "A new dungeon. Take a card, or slip past the room."
	return g
}

type options struct {
	Seed *int `json:"seed"`
}

func readOptions(raw json.RawMessage, rnd *rand.Rand) (int, error) {
	var o options
	if err := kit.Decode(raw, &o); err != nil {
		return 0, err
	}
	if o.Seed == nil {
		return 1 + rnd.IntN(maxSeed), nil
	}
	if *o.Seed < 1 || *o.Seed > maxSeed {
		return 0, kit.Errorf("a dungeon number is 1 to %d", maxSeed)
	}
	return *o.Seed, nil
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	seed, err := readOptions(raw, rnd)
	if err != nil {
		return nil, err
	}
	return fresh(seed, nil), nil
}

// enter turns the next room from the deck.
func (g *state) enter() {
	n := min(RoomSize, len(g.Deck))
	g.Room = append([]int{}, g.Deck[:n]...)
	g.Deck = append([]int{}, g.Deck[n:]...)
	g.Faced = false
	g.Prev = noCard
}

func (g *state) roomLeft() int {
	k := 0
	for _, c := range g.Room {
		if c != noCard {
			k++
		}
	}
	return k
}

// CanSlip: no card of the room taken yet, the last room was not slipped, and more dungeon lies ahead.
func (g *state) CanSlip() bool {
	return g.Over == "" && !g.Faced && !g.Slipped && len(g.Deck) > 0
}

// Ways lists what the player may do with the card at room place i (empty when nothing).
func (g *state) Ways(i int) []string {
	if g.Over != "" || i < 0 || i >= len(g.Room) || g.Room[i] == noCard {
		return nil
	}
	c := g.Room[i]
	switch suit(c) {
	case Spades:
		if g.Blade != noCard {
			return []string{"blade", "fists"}
		}
		return []string{"fists"}
	case Clubs:
		if g.Blade != noCard {
			return []string{"spring", "disarm"}
		}
		return []string{"spring"}
	case Diamonds:
		return []string{"take", "leave"}
	default:
		if g.Flask == noCard {
			if g.Torch+OilGain(Value(c)) > MaxTorch {
				return []string{"flask", "drink"} // the better way first: the screen fills its button
			}
			return []string{"drink", "flask"}
		}
		return []string{"drink"}
	}
}

// Cost is what a way does to the torch (negative: it gives marks), before the cap at MaxTorch.
func (g *state) Cost(i int, way string) int {
	c := g.Room[i]
	v := Value(c)
	switch way {
	case "blade":
		if g.Edge >= v {
			return 0
		}
		return v - g.Edge
	case "fists":
		return v
	case "spring":
		return TrapBurn(v)
	case "drink":
		return -min(OilGain(v), MaxTorch-g.Torch)
	}
	return 0
}

func (g *state) burn(n int, cause string) {
	g.Torch -= n
	if g.Torch <= 0 {
		g.Torch = 0
		g.end("loss", cause)
	}
}

func (g *state) end(result, cause string) {
	g.Over, g.Cause = result, cause
	run := Run{Seed: g.Seed, Won: result == "win", Torch: g.Torch, Rooms: g.Rooms, Turns: g.Turns, Cause: cause}
	g.Hall = append([]Run{run}, g.Hall...)
	if len(g.Hall) > maxHall {
		g.Hall = g.Hall[:maxHall]
	}
}

func (g *state) breakBlade() {
	g.Gone = append(g.Gone, g.Blade)
	g.Blade, g.Edge = noCard, 0
}

// take applies one way to room place i. The caller checked that the way is legal.
func (g *state) take(i int, way string) {
	c := g.Room[i]
	v := Value(c)
	name := CardName(c)
	g.Room[i] = noCard
	g.Faced, g.Prev = true, i
	g.Turns++
	kept := false // the card stays with the player: a blade in hand, oil in the flask
	switch way {
	case "blade":
		if g.Edge >= v {
			g.Edge -= DullKill
			g.Last = "Your blade killed the " + name + "."
			if g.Edge <= 0 {
				g.breakBlade()
				g.Last += " The blade is worn out."
			} else {
				g.Last += " Its edge is now " + strconv.Itoa(g.Edge) + "."
			}
			g.Kills++
		} else {
			harm := v - g.Edge
			g.breakBlade()
			g.Kills++
			g.Last = "Your blade broke on the " + name + ". The torch lost " + strconv.Itoa(harm) + "."
			g.burn(harm, "the monster "+name)
		}
	case "fists":
		g.Kills++
		g.Last = "You fought the " + name + " bare-handed. The torch lost " + strconv.Itoa(v) + "."
		g.burn(v, "the monster "+name)
	case "spring":
		h := TrapBurn(v)
		g.Last = "The trap " + name + " went off. The torch lost " + strconv.Itoa(h) + "."
		g.burn(h, "the trap "+name)
	case "disarm":
		g.breakBlade()
		g.Last = "You broke your blade to disarm the trap " + name + "."
	case "take":
		if g.Blade != noCard {
			g.Gone = append(g.Gone, g.Blade)
		}
		g.Blade, g.Edge = c, v
		g.Last = "You took the blade " + name + ". Its edge is " + strconv.Itoa(v) + "."
		kept = true
	case "leave":
		g.Last = "You left the blade " + name + " behind."
	case "drink":
		gain := min(OilGain(v), MaxTorch-g.Torch)
		g.Torch += gain
		g.Last = "You drank the oil " + name + ". The torch gained " + strconv.Itoa(gain) + "."
	case "flask":
		g.Flask = c
		g.Last = "You put the oil " + name + " in your flask."
		kept = true
	}
	if !kept {
		g.Gone = append(g.Gone, c)
	}
	if g.Over == "" && g.roomLeft() == 0 {
		g.Rooms++
		if len(g.Deck) == 0 {
			g.end("win", "")
			g.Last = "You came through the whole dungeon."
			return
		}
		g.Slipped = false
		g.burn(BurnRoom, "the torch burning down")
		if g.Over == "" {
			g.enter()
			g.Last += " The room is clear: the torch burns one mark."
		}
	}
}

func (g *state) slip() {
	g.Slipped = true
	g.Turns++
	g.Last = "You slipped past the room. It waits under the deck."
	g.burn(SlipCost, "slipping past a room")
	if g.Over == "" {
		g.Deck = append(g.Deck, g.Room...)
		g.enter()
	}
}

func (g *state) drinkFlask() {
	c := g.Flask
	gain := min(OilGain(Value(c)), MaxTorch-g.Torch)
	g.Torch += gain
	g.Flask = noCard
	g.Gone = append(g.Gone, c)
	g.Turns++
	g.Last = "You drank the flask. The torch gained " + strconv.Itoa(gain) + "."
}

type action struct {
	Card  *int            `json:"card"` // a room place
	Way   string          `json:"way"`
	Slip  bool            `json:"slip"`
	Flask bool            `json:"flask"`
	Again json.RawMessage `json:"again"` // a new run with options, keeping the hall
}

func (g *state) Act(raw json.RawMessage) error {
	var a action
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	switch {
	case len(a.Again) > 0:
		if a.Card != nil || a.Slip || a.Flask {
			return kit.Errorf("one action at a time")
		}
		seed, err := readOptions(a.Again, kit.Rand(uint64(g.Seed), uint64(g.Turns)+uint64(len(g.Hall))*7919))
		if err != nil {
			return err
		}
		*g = *fresh(seed, g.Hall)
		return nil
	case g.Over != "":
		return kit.Errorf("this run is over: tap Again for a new one")
	case a.Slip:
		if a.Card != nil || a.Flask {
			return kit.Errorf("one action at a time")
		}
		if g.Faced {
			return kit.Errorf("you took a card here: clear the room")
		}
		if g.Slipped {
			return kit.Errorf("you cannot slip past two rooms in a row")
		}
		if len(g.Deck) == 0 {
			return kit.Errorf("this is the last room: there is nowhere to slip")
		}
		g.slip()
	case a.Flask:
		if a.Card != nil {
			return kit.Errorf("one action at a time")
		}
		if g.Flask == noCard {
			return kit.Errorf("the flask is empty")
		}
		if g.Torch >= MaxTorch {
			return kit.Errorf("the torch is full")
		}
		g.drinkFlask()
	case a.Card != nil:
		ways := g.Ways(*a.Card)
		if len(ways) == 0 {
			return kit.Errorf("there is no card there")
		}
		ok := false
		for _, w := range ways {
			ok = ok || w == a.Way
		}
		if !ok {
			return kit.Errorf("that card can not be taken that way")
		}
		g.take(*a.Card, a.Way)
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.check(); err != nil {
		return nil, err
	}
	return g, nil
}

// check refuses a save that no play could make: every card once, numbers in range.
func (g *state) check() error {
	bad := kit.Errorf("bad file")
	if g.Seed < 1 || g.Seed > maxSeed || g.Torch < 0 || g.Torch > MaxTorch || g.Turns < 0 || g.Turns > maxTurns*10 ||
		g.Rooms < 0 || g.Rooms > deckCards || g.Kills < 0 || g.Kills > deckCards || len(g.Room) > RoomSize ||
		len(g.Deck) > deckCards || len(g.Gone) > deckCards || len(g.Hall) > maxHall || len(g.Last) > 300 || len(g.Cause) > 100 {
		return bad
	}
	if g.Over != "" && g.Over != "win" && g.Over != "loss" {
		return bad
	}
	if (g.Over == "loss") != (g.Torch == 0) {
		return bad
	}
	if g.Prev < noCard || g.Prev >= RoomSize {
		return bad
	}
	seen := make([]bool, deckCards)
	mark := func(c int) bool {
		if c < 0 || c >= deckCards || seen[c] {
			return false
		}
		seen[c] = true
		return true
	}
	for _, c := range g.Deck {
		if !mark(c) {
			return bad
		}
	}
	for _, c := range g.Room {
		if c != noCard && !mark(c) {
			return bad
		}
	}
	for _, c := range g.Gone {
		if !mark(c) {
			return bad
		}
	}
	if g.Blade != noCard {
		if !mark(g.Blade) || suit(g.Blade) != Diamonds || g.Edge < 1 || g.Edge > Value(g.Blade) {
			return bad
		}
	} else if g.Edge != 0 {
		return bad
	}
	if g.Flask != noCard && (!mark(g.Flask) || suit(g.Flask) != Hearts) {
		return bad
	}
	for _, s := range seen {
		if !s {
			return bad
		}
	}
	if g.Over == "" && g.roomLeft() == 0 {
		return bad
	}
	for _, r := range g.Hall {
		if r.Seed < 1 || r.Seed > maxSeed || r.Torch < 0 || r.Torch > MaxTorch || r.Rooms < 0 || r.Rooms > deckCards ||
			r.Turns < 0 || r.Turns > maxTurns*10 || len(r.Cause) > 100 {
			return bad
		}
	}
	return nil
}

// CardName is a card's short name: "7 of spades", "queen of hearts".
func CardName(c int) string {
	r := c%13 + 1
	n := []string{"", "ace", "2", "3", "4", "5", "6", "7", "8", "9", "10", "jack", "queen", "king"}[r]
	return n + " of " + []string{"spades", "hearts", "diamonds", "clubs"}[suit(c)]
}

// The view: what the screen draws.
type place struct {
	Card int      `json:"card"` // noCard: taken
	Role string   `json:"role"` // monster, trap, blade, oil
	Val  int      `json:"val"`
	Ways []choice `json:"ways"`
}

type choice struct {
	Way   string `json:"way"`
	Label string `json:"label"`
	Cost  int    `json:"cost"` // torch marks it costs; negative: marks it gives
}

type view struct {
	Seed    int     `json:"seed"`
	Torch   int     `json:"torch"`
	Max     int     `json:"max"`
	Blade   int     `json:"blade"`
	Edge    int     `json:"edge"`
	Flask   int     `json:"flask"`
	FlaskUp int     `json:"flaskGain"`
	Room    []place `json:"room"`
	Prev    int     `json:"prev"`
	Deck    int     `json:"deck"`
	Gone    int     `json:"gone"`
	CanSlip bool    `json:"canSlip"`
	Slip    int     `json:"slipCost"`
	Slipped bool    `json:"slipped"`
	Faced   bool    `json:"faced"`
	Rooms   int     `json:"rooms"`
	Turns   int     `json:"turns"`
	Over    string  `json:"over"`
	Story   string  `json:"story"`
	Status  string  `json:"status"`
	Hall    []Run   `json:"hall"`
}

var roleOf = []string{"monster", "oil", "blade", "trap"}

func (g *state) label(i int, way string) string {
	cost := g.Cost(i, way)
	marks := func(n int) string {
		if n == 1 {
			return "1 mark"
		}
		return strconv.Itoa(n) + " marks"
	}
	switch way {
	case "blade":
		if cost == 0 {
			return "Blade: no harm"
		}
		return "Blade breaks: −" + marks(cost)
	case "fists":
		return "Bare hands: −" + marks(cost)
	case "spring":
		return "Walk in: −" + marks(cost)
	case "disarm":
		return "Break blade to disarm"
	case "take":
		if g.Blade != noCard {
			return "Swap blades"
		}
		return "Take the blade"
	case "leave":
		return "Leave it"
	case "drink":
		return "Drink: +" + marks(-cost)
	case "flask":
		return "Into the flask"
	}
	return way
}

func (g *state) View() any {
	v := view{Seed: g.Seed, Torch: g.Torch, Max: MaxTorch, Blade: g.Blade, Edge: g.Edge, Flask: g.Flask,
		Prev: g.Prev, Slip: SlipCost, Deck: len(g.Deck), Gone: len(g.Gone), CanSlip: g.CanSlip(), Slipped: g.Slipped, Faced: g.Faced,
		Rooms: g.Rooms, Turns: g.Turns, Over: g.Over, Hall: g.Hall, Room: []place{}}
	if g.Flask != noCard {
		v.FlaskUp = OilGain(Value(g.Flask))
	}
	for i, c := range g.Room {
		p := place{Card: c, Ways: []choice{}}
		if c != noCard {
			p.Role, p.Val = roleOf[suit(c)], Value(c)
			for _, w := range g.Ways(i) {
				p.Ways = append(p.Ways, choice{Way: w, Label: g.label(i, w), Cost: g.Cost(i, w)})
			}
		}
		v.Room = append(v.Room, p)
	}
	switch g.Over {
	case "win":
		v.Story = "You came out with " + strconv.Itoa(g.Torch) + " of " + strconv.Itoa(MaxTorch) + " marks alight, after " +
			strconv.Itoa(g.Rooms) + " rooms and " + strconv.Itoa(g.Kills) + " monsters. Dungeon " + strconv.Itoa(g.Seed) + "."
		v.Status = "You won. Dungeon " + strconv.Itoa(g.Seed) + "."
	case "loss":
		v.Story = "Your torch went out in room " + strconv.Itoa(g.Rooms+1) + ": " + g.Cause + ". " +
			strconv.Itoa(len(g.Deck)+g.roomLeft()) + " cards were left. Dungeon " + strconv.Itoa(g.Seed) + "."
		v.Status = "The torch went out. Dungeon " + strconv.Itoa(g.Seed) + "."
	default:
		v.Status = g.Last
	}
	return v
}

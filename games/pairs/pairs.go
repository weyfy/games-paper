// Package pairs is the memory game for 2 to 4 players: cards lie face down; a player turns two, and a pair
// is theirs.
//
// Rules (the traditional game; docs/table-games.md names the sources):
//   - All cards lie face down in a grid. Every picture is on exactly two cards.
//   - On a turn a player turns two cards. If they show the same picture, the player takes them and turns two
//     more. If not, everybody sees them, they are turned back, and the next player goes on.
//   - When all cards are taken, the player with most pairs wins. Equal counts share the win.
//
// Sizes: 8 pairs (4 by 4), 12 pairs (4 by 6) and 18 pairs (6 by 6). A miss stays face up until the next card
// is turned, so all can see it without an extra tap.
//
// The tablet may play any seat. It remembers the cards it sees, by level: level 1 keeps half of them and
// forgets often, level 2 keeps most and forgets now and then, level 3 keeps all and forgets nothing.
package pairs

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"sort"

	"gamespaper/kit"
	"gamespaper/kit/table"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "pairs", Title: "Pairs", Blurb: "Turn two cards; a pair is yours. 2 to 4 players.",
		New: newGame, Load: load}
}

const (
	maxUndo = 80
	Shapes  = 18 // the pictures the page can draw
)

// Sizes are the numbers of pairs on offer, with their grid (columns by rows).
var Sizes = map[int][2]int{8: {4, 4}, 12: {6, 4}, 18: {6, 6}}

var rules = table.Rules{Min: 2, Max: 4, OneSide: true}

// What a tablet seat keeps in mind, by level: the chance to keep a seen card, and the chance to forget a kept card at each turn.
var (
	keep   = [4]float64{0, 0.5, 0.8, 1}
	forget = [4]float64{0, 0.3, 0.08, 0}
)

// core is one position: what undo restores.
type core struct {
	Taken []int   `json:"taken"` // per card: the player who took it, or -1
	Up    []int   `json:"up"`    // the cards face up now: one turned, or the two of a miss
	Miss  bool    `json:"miss"`  // Up is a miss on show; the next turn hides it
	Turn  int     `json:"turn"`
	Pairs []int   `json:"pairs"` // per player
	Last  []int   `json:"last"`  // the last pair taken
	Mem   [][]int `json:"mem"`   // per player, per card: the picture this tablet seat keeps in mind, or -1
	Text  string  `json:"text"`
	Moves int     `json:"moves"`
}

type state struct {
	Players []table.Player `json:"players"`
	Size    int            `json:"size"` // pairs
	Deck    []int          `json:"deck"` // per card: its picture
	Now     core           `json:"now"`
	Undo    []core         `json:"undo"`
	rnd     *rand.Rand
}

type options struct {
	Players []table.Player `json:"players"`
	Size    int            `json:"size"`
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{Size: 12}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	o.Players = table.Seats(o.Players, table.Defaults(2))
	g := &state{Players: table.Ordered(o.Players), Size: o.Size, rnd: rnd}
	if _, ok := Sizes[g.Size]; !ok {
		return nil, kit.Errorf("bad size")
	}
	// The pictures: a random choice of the shapes, each on two cards, shuffled.
	pics := rnd.Perm(Shapes)[:g.Size]
	for _, p := range pics {
		g.Deck = append(g.Deck, p, p)
	}
	rnd.Shuffle(len(g.Deck), func(i, j int) { g.Deck[i], g.Deck[j] = g.Deck[j], g.Deck[i] })
	if err := g.checkSetup(); err != nil {
		return nil, err
	}
	n := len(g.Deck)
	g.Now = core{Taken: fill(n, -1), Up: []int{}, Pairs: make([]int, len(g.Players)), Last: []int{}}
	for range g.Players {
		g.Now.Mem = append(g.Now.Mem, fill(n, -1))
	}
	g.Undo = []core{}
	g.Now.Text = table.Name(0) + " begins."
	return g, nil
}

func fill(n, v int) []int {
	s := make([]int, n)
	for i := range s {
		s[i] = v
	}
	return s
}

func (g *state) checkSetup() error {
	if err := rules.Check(g.Players); err != nil {
		return err
	}
	if _, ok := Sizes[g.Size]; !ok || len(g.Deck) != 2*g.Size {
		return kit.Errorf("bad size")
	}
	count := map[int]int{}
	for _, p := range g.Deck {
		if p < 0 || p >= Shapes {
			return kit.Errorf("bad picture")
		}
		count[p]++
	}
	for _, k := range count {
		if k != 2 {
			return kit.Errorf("a picture is not on two cards")
		}
	}
	return nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.checkSetup(); err != nil {
		return nil, err
	}
	if len(g.Undo) > maxUndo {
		return nil, kit.Errorf("too many undo steps")
	}
	for _, c := range append([]core{g.Now}, g.Undo...) {
		if err := g.checkCore(c); err != nil {
			return nil, err
		}
	}
	if g.Undo == nil {
		g.Undo = []core{}
	}
	g.rnd = table.Reseed(g.Now.Moves)
	return g, nil
}

// checkCore tests a position from a file.
func (g *state) checkCore(c core) error {
	n, np := len(g.Deck), len(g.Players)
	if len(c.Taken) != n || len(c.Pairs) != np || len(c.Mem) != np || c.Turn < 0 || c.Turn >= np || c.Moves < 0 ||
		len(c.Text) > 200 || len(c.Up) > 2 || c.Miss != (len(c.Up) == 2) {
		return kit.Errorf("bad position")
	}
	count := make([]int, np)
	for i, p := range c.Taken {
		if p < -1 || p >= np {
			return kit.Errorf("bad card")
		}
		if p >= 0 {
			count[p]++
			// Both cards of a picture go to the same player.
			for j, q := range g.Deck {
				if j != i && q == g.Deck[i] && c.Taken[j] != p {
					return kit.Errorf("half a pair taken")
				}
			}
		}
	}
	for p := range count {
		if count[p] != 2*c.Pairs[p] {
			return kit.Errorf("bad pair count")
		}
	}
	for k, i := range c.Up {
		if i < 0 || i >= n || c.Taken[i] >= 0 || (k == 1 && (i == c.Up[0] || g.Deck[i] == g.Deck[c.Up[0]])) {
			return kit.Errorf("bad card face up")
		}
	}
	if len(c.Last) != 0 && (len(c.Last) != 2 || c.Last[0] < 0 || c.Last[0] >= n || c.Last[1] < 0 || c.Last[1] >= n ||
		c.Taken[c.Last[0]] < 0 || g.Deck[c.Last[0]] != g.Deck[c.Last[1]] || c.Last[0] == c.Last[1]) {
		return kit.Errorf("bad last pair")
	}
	for _, m := range c.Mem {
		if len(m) != n {
			return kit.Errorf("bad memory")
		}
		for i, x := range m {
			if x != -1 && x != g.Deck[i] {
				return kit.Errorf("bad memory")
			}
		}
	}
	return nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) push() {
	g.Undo = append(g.Undo, copyCore(g.Now))
	if len(g.Undo) > maxUndo {
		g.Undo = g.Undo[1:]
	}
}

func copyCore(c core) core {
	d := c
	d.Taken = append([]int(nil), c.Taken...)
	d.Up = append([]int{}, c.Up...)
	d.Pairs = append([]int(nil), c.Pairs...)
	d.Last = append([]int{}, c.Last...)
	d.Mem = nil
	for _, m := range c.Mem {
		d.Mem = append(d.Mem, append([]int(nil), m...))
	}
	return d
}

func (g *state) pop() {
	g.Now = g.Undo[len(g.Undo)-1]
	g.Undo = g.Undo[:len(g.Undo)-1]
}

// Over: every card is taken.
func (c core) Over() bool {
	for _, p := range c.Taken {
		if p < 0 {
			return false
		}
	}
	return true
}

// CanFlip: card i may be turned now.
func (g *state) CanFlip(i int) bool {
	c := g.Now
	if c.Over() || i < 0 || i >= len(g.Deck) || c.Taken[i] >= 0 {
		return false
	}
	return c.Miss || len(c.Up) == 0 || c.Up[0] != i
}

// flip turns card i for the player to move.
func (g *state) flip(i int) {
	c := &g.Now
	c.Moves++
	if c.Miss {
		c.Up, c.Miss = []int{}, false
	}
	me := table.Name(c.Turn)
	// Every tablet seat sees the card and may keep it in mind.
	for p, pl := range g.Players {
		if pl.Tablet && g.rnd.Float64() < keep[pl.Level] {
			c.Mem[p][i] = g.Deck[i]
		}
	}
	if len(c.Up) == 0 {
		c.Up = []int{i}
		c.Text = me + " turns a card."
		return
	}
	a := c.Up[0]
	if g.Deck[a] == g.Deck[i] {
		c.Taken[a], c.Taken[i] = c.Turn, c.Turn
		c.Pairs[c.Turn]++
		c.Up, c.Last = []int{}, []int{a, i}
		for p := range c.Mem {
			c.Mem[p][a], c.Mem[p][i] = -1, -1
		}
		if c.Over() {
			c.Text = me + " takes the last pair."
			return
		}
		c.Text = fmt.Sprintf("%s finds a pair and goes again.", me)
		return
	}
	c.Up = []int{a, i}
	c.Miss = true
	c.Turn = (c.Turn + 1) % len(g.Players)
	c.Text = me + ": no pair. Now " + table.Name(c.Turn) + "."
	// A tablet seat may forget at its turn.
	for p, pl := range g.Players {
		if pl.Tablet {
			for k, x := range c.Mem[p] {
				if x >= 0 && g.rnd.Float64() < forget[pl.Level] {
					c.Mem[p][k] = -1
				}
			}
		}
	}
}

func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Flip *int `json:"flip"`
		Undo bool `json:"undo"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	c := &g.Now
	switch {
	case a.Undo:
		if !g.canUndo() {
			return kit.Errorf("nothing to undo")
		}
		g.pop()
		for len(g.Undo) > 0 && !g.personActs(g.Now) {
			g.pop()
		}
		return nil
	case c.Over():
		return kit.Errorf("the game is over")
	case a.Flip != nil:
		if g.Players[c.Turn].Tablet {
			return kit.Errorf("wait for the tablet")
		}
		if !g.CanFlip(*a.Flip) {
			return kit.Errorf("that card cannot be turned")
		}
		g.push()
		g.flip(*a.Flip)
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

func (g *state) personActs(c core) bool { return !c.Over() && !g.Players[c.Turn].Tablet }

func (g *state) canUndo() bool {
	for _, c := range g.Undo {
		if g.personActs(c) {
			return true
		}
	}
	return false
}

// Choose is the card a tablet seat turns: the second card of a pair it knows, else a card it has not seen.
func (g *state) Choose(p int, rnd *rand.Rand) int {
	c := g.Now
	mem := c.Mem[p]
	up := -1
	if len(c.Up) == 1 {
		up = c.Up[0]
	}
	free := func(i int) bool { return c.Taken[i] < 0 && i != up }
	if up >= 0 {
		for i, x := range mem {
			if free(i) && x == g.Deck[up] {
				return i
			}
		}
	} else {
		// A pair in mind: turn its first card.
		seen := map[int]int{}
		for i, x := range mem {
			if x >= 0 && free(i) {
				if j, ok := seen[x]; ok {
					return j
				}
				seen[x] = i
			}
		}
	}
	// A card not in mind; else any card that is not a known miss.
	var unseen, other []int
	for i, x := range mem {
		if !free(i) {
			continue
		}
		if x < 0 {
			unseen = append(unseen, i)
		} else {
			other = append(other, i)
		}
	}
	if len(unseen) > 0 {
		return unseen[rnd.IntN(len(unseen))]
	}
	return other[rnd.IntN(len(other))]
}

// Think: a tablet seat turns one card after a pause the people can follow.
func (g *state) Think() func(ctx context.Context) func() {
	c := g.Now
	if c.Over() || !g.Players[c.Turn].Tablet {
		return nil
	}
	n := c.Moves
	return func(ctx context.Context) func() {
		if !table.Wait(ctx) {
			return nil
		}
		return func() {
			if g.Now.Moves != n || g.Now.Over() {
				return
			}
			i := g.Choose(g.Now.Turn, g.rnd)
			g.push()
			g.flip(i)
		}
	}
}

// rank orders the players by pairs, more first; equal counts keep seat order.
func (g *state) rank(c core) []int {
	out := make([]int, len(g.Players))
	for p := range out {
		out[p] = p
	}
	sort.SliceStable(out, func(i, j int) bool { return c.Pairs[out[i]] > c.Pairs[out[j]] })
	return out
}

type playerView struct {
	table.Player
	Pairs int `json:"pairs"`
}

type card struct {
	Pic   int  `json:"pic"`   // the picture, or -1 while it lies face down
	Taken int  `json:"taken"` // the player who took it, or -1
	Up    bool `json:"up"`    // face up now
	Can   bool `json:"can"`   // the person to move may turn it
}

type view struct {
	Players []playerView `json:"players"`
	Cards   []card       `json:"cards"`
	Cols    int          `json:"cols"`
	Rows    int          `json:"rows"`
	Size    int          `json:"size"`
	Turn    int          `json:"turn"`
	Last    []int        `json:"last"`
	Text    string       `json:"text"`
	Prompt  string       `json:"prompt"`
	Over    bool         `json:"over"`
	Winners []int        `json:"winners"`
	Rank    []int        `json:"rank"`
	CanUndo bool         `json:"canUndo"`
}

func (g *state) View() any {
	c := g.Now
	grid := Sizes[g.Size]
	v := view{Cols: grid[0], Rows: grid[1], Size: g.Size, Turn: c.Turn, Last: c.Last, Text: c.Text, Over: c.Over(),
		Rank: g.rank(c), CanUndo: g.canUndo(), Winners: []int{}}
	for p, pl := range g.Players {
		v.Players = append(v.Players, playerView{Player: pl, Pairs: c.Pairs[p]})
	}
	person := !v.Over && !g.Players[c.Turn].Tablet
	for i, pic := range g.Deck {
		up := false
		for _, j := range c.Up {
			up = up || j == i
		}
		k := card{Pic: -1, Taken: c.Taken[i], Up: up, Can: person && g.CanFlip(i)}
		if up || c.Taken[i] >= 0 {
			k.Pic = pic
		}
		v.Cards = append(v.Cards, k)
	}
	me := table.Name(c.Turn)
	switch {
	case v.Over:
		best := c.Pairs[v.Rank[0]]
		for p := range g.Players {
			if c.Pairs[p] == best {
				v.Winners = append(v.Winners, p)
			}
		}
		v.Prompt = "All pairs are taken."
	case g.Players[c.Turn].Tablet:
		v.Prompt = me + " (tablet) turns a card."
	case len(c.Up) == 1:
		v.Prompt = me + ": turn a second card."
	default:
		v.Prompt = me + ": turn a card."
	}
	return v
}

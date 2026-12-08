// Package patience is Klondike: build four suits up from ace to king on the foundations. On the seven piles,
// cards go down in rank and alternate in colour; an empty pile takes a king. Draw one or three from the stock.
// A face-down card turns up by itself when it comes to the top. Not every deal can be won: "Winnable deals only"
// deals until a solver has won the deal (solve.go).
package patience

import (
	"encoding/json"
	"math/rand/v2"
	"strconv"

	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "patience", Title: "Solitaire", Blurb: "Klondike patience: sort the cards up from ace to king.",
		New: newGame, Load: load}
}

const maxHistory = 300

// A card is 0..51: suit c/13 (0 spades, 1 hearts, 2 diamonds, 3 clubs), rank c%13+1 (1 ace ... 13 king).
func suit(c int) int { return c / 13 }
func rank(c int) int { return c%13 + 1 }
func red(c int) bool { s := suit(c); return s == 1 || s == 2 }

type deal struct {
	Stock []int    `json:"stock"` // the last card is the top
	Waste []int    `json:"waste"`
	Found [4][]int `json:"found"` // pile s holds suit s
	Tab   [7][]int `json:"tab"`
	Down  [7]int   `json:"down"` // face-down cards at the bottom of each pile
}

type state struct {
	Draw    int    `json:"draw"`
	Moves   int    `json:"moves"`
	Deal    deal   `json:"deal"`
	History []deal `json:"history"`
	Hints   int    `json:"hints,omitempty"`
	Sure    bool   `json:"sure,omitempty"`   // the player asked for winnable deals
	Proven  bool   `json:"proven,omitempty"` // the solver won this deal from its start
	hint    *Hint  // the last hint, until the next move
}

// Hint is a move the player may make next: From "s" means draw from the stock.
type Hint struct {
	From string `json:"from"`
	N    int    `json:"n"`
	To   string `json:"to"`
}

func clone(d deal) deal {
	c := deal{Stock: append([]int{}, d.Stock...), Waste: append([]int{}, d.Waste...), Down: d.Down}
	for i := range d.Found {
		c.Found[i] = append([]int{}, d.Found[i]...)
	}
	for i := range d.Tab {
		c.Tab[i] = append([]int{}, d.Tab[i]...)
	}
	return c
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Draw int  `json:"draw"`
		Sure bool `json:"sure"`
	}{Draw: 1, Sure: true}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if o.Draw != 1 && o.Draw != 3 {
		return nil, kit.Errorf("draw one or three")
	}
	g := &state{Draw: o.Draw, Sure: o.Sure, History: []deal{}}
	if o.Sure {
		g.Deal, g.Proven, _ = sureDeal(rnd, o.Draw)
	} else {
		g.Deal = dealOf(rnd)
	}
	return g, nil
}

// dealOf shuffles and deals: seven piles of one to seven cards, the top card of each face up; the rest is the stock.
func dealOf(rnd *rand.Rand) deal {
	cards := rnd.Perm(52)
	d := deal{Waste: []int{}}
	k := 0
	for i := 0; i < 7; i++ {
		d.Tab[i] = append([]int{}, cards[k:k+i+1]...)
		d.Down[i] = i
		k += i + 1
	}
	d.Stock = append([]int{}, cards[k:]...)
	for i := range d.Found {
		d.Found[i] = []int{}
	}
	return d
}

func valid(d deal) bool {
	seen := make([]bool, 52)
	mark := func(cs []int) bool {
		for _, c := range cs {
			if c < 0 || c > 51 || seen[c] {
				return false
			}
			seen[c] = true
		}
		return true
	}
	if !mark(d.Stock) || !mark(d.Waste) {
		return false
	}
	for s, f := range d.Found {
		for i, c := range f {
			if c != s*13+i {
				return false
			}
		}
		if !mark(f) {
			return false
		}
	}
	for i, t := range d.Tab {
		if !mark(t) || d.Down[i] < 0 || (len(t) == 0 && d.Down[i] != 0) || (len(t) > 0 && d.Down[i] >= len(t)) {
			return false
		}
		for j := d.Down[i] + 1; j < len(t); j++ {
			if !fits(t[j], t[j-1]) {
				return false
			}
		}
	}
	for _, s := range seen {
		if !s {
			return false
		}
	}
	return true
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if (g.Draw != 1 && g.Draw != 3) || (g.Proven && !g.Sure) || g.Moves < 0 || g.Moves > 1e6 || len(g.History) > maxHistory || !valid(g.Deal) {
		return nil, kit.Errorf("bad file")
	}
	for _, h := range g.History {
		if !valid(h) {
			return nil, kit.Errorf("bad history")
		}
	}
	if g.History == nil {
		g.History = []deal{}
	}
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// fits reports whether card c may lie on card on in a pile: one rank lower, the other colour.
func fits(c, on int) bool { return rank(c) == rank(on)-1 && red(c) != red(on) }

func (g *state) won() bool {
	for _, f := range g.Deal.Found {
		if len(f) != 13 {
			return false
		}
	}
	return true
}

// A place is "s" (stock), "w" (waste), "f0".."f3" or "t0".."t6".
func place(p string) (kind byte, i int, ok bool) {
	if p == "s" || p == "w" {
		return p[0], 0, true
	}
	if len(p) != 2 || (p[0] != 'f' && p[0] != 't') {
		return 0, 0, false
	}
	i = int(p[1] - '0')
	if i < 0 || (p[0] == 'f' && i > 3) || (p[0] == 't' && i > 6) {
		return 0, 0, false
	}
	return p[0], i, true
}

// cardsAt returns the n cards that would leave a place.
func (d *deal) cardsAt(kind byte, i, n int) []int {
	switch kind {
	case 'w':
		if n == 1 && len(d.Waste) > 0 {
			return d.Waste[len(d.Waste)-1:]
		}
	case 'f':
		if n == 1 && len(d.Found[i]) > 0 {
			return d.Found[i][len(d.Found[i])-1:]
		}
	case 't':
		t := d.Tab[i]
		if n >= 1 && n <= len(t)-d.Down[i] {
			return t[len(t)-n:]
		}
	}
	return nil
}

func (d *deal) accepts(kind byte, i int, cs []int) bool {
	switch kind {
	case 'f':
		f := d.Found[i]
		return len(cs) == 1 && suit(cs[0]) == i && rank(cs[0]) == len(f)+1
	case 't':
		t := d.Tab[i]
		if len(t) == 0 {
			return rank(cs[0]) == 13
		}
		return fits(cs[0], t[len(t)-1])
	}
	return false
}

func (d *deal) take(kind byte, i, n int) {
	switch kind {
	case 'w':
		d.Waste = d.Waste[:len(d.Waste)-1]
	case 'f':
		d.Found[i] = d.Found[i][:len(d.Found[i])-1]
	case 't':
		d.Tab[i] = d.Tab[i][:len(d.Tab[i])-n]
		if d.Down[i] > 0 && d.Down[i] >= len(d.Tab[i]) {
			d.Down[i] = len(d.Tab[i]) - 1 // the new top card turns up
		}
	}
}

func (d *deal) put(kind byte, i int, cs []int) {
	if kind == 'f' {
		d.Found[i] = append(d.Found[i], cs...)
	} else {
		d.Tab[i] = append(d.Tab[i], cs...)
	}
}

func (g *state) remember() {
	g.History = append(g.History, clone(g.Deal))
	if len(g.History) > maxHistory {
		g.History = g.History[len(g.History)-maxHistory:]
	}
	g.Moves++
}

func (g *state) move(from string, n int, to string) error {
	fk, fi, ok1 := place(from)
	tk, ti, ok2 := place(to)
	if !ok1 || !ok2 || fk == 's' || tk == 's' || tk == 'w' || (fk == tk && fi == ti) {
		return kit.Errorf("no such move")
	}
	cs := g.Deal.cardsAt(fk, fi, n)
	if cs == nil {
		return kit.Errorf("no such cards")
	}
	if !g.Deal.accepts(tk, ti, cs) {
		return kit.Errorf("the cards do not fit there")
	}
	cs = append([]int{}, cs...)
	g.remember()
	g.Deal.take(fk, fi, n)
	g.Deal.put(tk, ti, cs)
	return nil
}

// best finds the place a tap sends the cards to: the foundation first, then a pile with cards, then an empty pile.
func (g *state) best(from string, n int) string {
	fk, fi, ok := place(from)
	if !ok {
		return ""
	}
	cs := g.Deal.cardsAt(fk, fi, n)
	if cs == nil {
		return ""
	}
	if fk != 'f' && len(cs) == 1 && g.Deal.accepts('f', suit(cs[0]), cs) {
		return "f" + strconv.Itoa(suit(cs[0]))
	}
	empty := ""
	for i := 0; i < 7; i++ {
		if fk == 't' && fi == i {
			continue
		}
		if g.Deal.accepts('t', i, cs) {
			if len(g.Deal.Tab[i]) > 0 {
				return "t" + strconv.Itoa(i)
			}
			// A king that already starts its pile does not move to another empty pile.
			if empty == "" && !(fk == 't' && n == len(g.Deal.Tab[fi])) {
				empty = "t" + strconv.Itoa(i)
			}
		}
	}
	return empty
}

// targets lists, for every group of face-up cards that can leave its place, the places that take it.
// The key is "place:n", for example "t3:2" for the top two cards of pile 3.
func (g *state) targets() map[string][]string {
	out := map[string][]string{}
	add := func(from string, n int) {
		fk, fi, _ := place(from)
		cs := g.Deal.cardsAt(fk, fi, n)
		if cs == nil {
			return
		}
		var to []string
		for i := 0; i < 4; i++ {
			if fk != 'f' && g.Deal.accepts('f', i, cs) {
				to = append(to, "f"+strconv.Itoa(i))
			}
		}
		for i := 0; i < 7; i++ {
			if !(fk == 't' && fi == i) && g.Deal.accepts('t', i, cs) {
				to = append(to, "t"+strconv.Itoa(i))
			}
		}
		if to != nil {
			out[from+":"+strconv.Itoa(n)] = to
		}
	}
	add("w", 1)
	for i := 0; i < 4; i++ {
		add("f"+strconv.Itoa(i), 1)
	}
	for i := 0; i < 7; i++ {
		for n := 1; n <= len(g.Deal.Tab[i])-g.Deal.Down[i]; n++ {
			add("t"+strconv.Itoa(i), n)
		}
	}
	return out
}

// nextHint picks a move that makes progress: a card home, a run that turns a hidden card up or frees a pile
// for a king, the waste card onto a pile, else a draw. Nil when nothing is left: no move and no stock.
func (g *state) nextHint() *Hint {
	d := &g.Deal
	for _, from := range []string{"w", "t0", "t1", "t2", "t3", "t4", "t5", "t6"} {
		fk, fi, _ := place(from)
		if cs := d.cardsAt(fk, fi, 1); cs != nil && d.accepts('f', suit(cs[0]), cs) {
			return &Hint{from, 1, "f" + strconv.Itoa(suit(cs[0]))}
		}
	}
	for i := 0; i < 7; i++ {
		n := len(d.Tab[i]) - d.Down[i]
		if n == 0 || (d.Down[i] == 0 && rank(d.Tab[i][0]) == 13) {
			continue // nothing shows, or a king already starts the pile
		}
		for j := 0; j < 7; j++ {
			if j != i && d.accepts('t', j, d.cardsAt('t', i, n)) && (len(d.Tab[j]) > 0 || d.Down[i] > 0) {
				return &Hint{"t" + strconv.Itoa(i), n, "t" + strconv.Itoa(j)}
			}
		}
	}
	if cs := d.cardsAt('w', 0, 1); cs != nil {
		for j := 0; j < 7; j++ {
			if d.accepts('t', j, cs) {
				return &Hint{"w", 1, "t" + strconv.Itoa(j)}
			}
		}
	}
	if len(d.Stock) > 0 || len(d.Waste) > 0 {
		return &Hint{"s", 0, "w"}
	}
	return nil
}

// finish moves every card it can to the foundations; it returns how many moved.
func (g *state) finish() int {
	moved := 0
	for again := true; again; {
		again = false
		for _, from := range []string{"w", "t0", "t1", "t2", "t3", "t4", "t5", "t6"} {
			fk, fi, _ := place(from)
			cs := g.Deal.cardsAt(fk, fi, 1)
			if cs != nil && g.Deal.accepts('f', suit(cs[0]), cs) {
				g.move(from, 1, "f"+strconv.Itoa(suit(cs[0])))
				moved++
				again = true
			}
		}
	}
	return moved
}

// Act applies one action. A refused action changes nothing: the mark of the last hint stays.
func (g *state) Act(raw json.RawMessage) error {
	hint := g.hint
	err := g.act(raw)
	if err != nil {
		g.hint = hint
	}
	return err
}

func (g *state) act(raw json.RawMessage) error {
	var a struct {
		Draw   bool    `json:"draw"`
		Undo   bool    `json:"undo"`
		Finish bool    `json:"finish"`
		From   *string `json:"from"`
		N      int     `json:"n"`
		To     string  `json:"to"`
		Hint   bool    `json:"hint"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	d := &g.Deal
	g.hint = nil
	switch {
	case a.Hint:
		if g.won() {
			return kit.Errorf("the game is won")
		}
		h := g.nextHint()
		if h == nil {
			return kit.Errorf("no move helps now")
		}
		g.hint = h
		g.Hints++
	case a.Undo:
		if len(g.History) == 0 {
			return kit.Errorf("nothing to undo")
		}
		g.Deal = g.History[len(g.History)-1]
		g.History = g.History[:len(g.History)-1]
		g.Moves++
	case a.Draw:
		if len(d.Stock) == 0 && len(d.Waste) == 0 {
			return kit.Errorf("the stock is empty")
		}
		g.remember()
		if len(d.Stock) == 0 {
			for i := len(d.Waste) - 1; i >= 0; i-- {
				d.Stock = append(d.Stock, d.Waste[i])
			}
			d.Waste = []int{}
			return nil
		}
		for k := 0; k < g.Draw && len(d.Stock) > 0; k++ {
			d.Waste = append(d.Waste, d.Stock[len(d.Stock)-1])
			d.Stock = d.Stock[:len(d.Stock)-1]
		}
	case a.Finish:
		if g.finish() == 0 {
			return kit.Errorf("no card can go up now")
		}
	case a.From != nil:
		if a.N == 0 {
			a.N = 1
		}
		to := a.To
		if to == "" {
			if to = g.best(*a.From, a.N); to == "" {
				return kit.Errorf("these cards have no place to go")
			}
		}
		return g.move(*a.From, a.N, to)
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

type view struct {
	Draw    int      `json:"draw"`
	Stock   int      `json:"stock"`
	Waste   []int    `json:"waste"` // the top cards that show, the top last
	WasteN  int      `json:"wasteN"`
	Found   [4]int   `json:"found"` // the top card of each foundation, or -1
	Tab     [7][]int `json:"tab"`
	Down    [7]int   `json:"down"`
	CanUndo bool     `json:"canUndo"`
	CanEnd  bool     `json:"canEnd"`
	Won     bool     `json:"won"`
	Status  string   `json:"status"`
	// For every group of cards that can move: the places that take it ("t3:2" -> ["t5", "f1"]).
	Targets map[string][]string `json:"targets"`
	Hint    *Hint               `json:"hint"` // the last hint, or null
	Hints   int                 `json:"hints"`
	Moves   int                 `json:"moves"`
	Sure    bool                `json:"sure"`
	Proven  bool                `json:"proven"`
}

func (g *state) View() any {
	d := g.Deal
	v := view{Draw: g.Draw, Stock: len(d.Stock), WasteN: len(d.Waste), Down: d.Down, CanUndo: len(g.History) > 0, Won: g.won(),
		Targets: g.targets(), Hint: g.hint, Hints: g.Hints, Moves: g.Moves, Sure: g.Sure, Proven: g.Proven}
	show := 1
	if g.Draw == 3 {
		show = 3
	}
	v.Waste = append([]int{}, d.Waste[max(0, len(d.Waste)-show):]...)
	home := 0
	for i, f := range d.Found {
		v.Found[i] = -1
		if len(f) > 0 {
			v.Found[i] = f[len(f)-1]
		}
		home += len(f)
	}
	allUp := len(d.Stock) == 0 && len(d.Waste) == 0
	for i, t := range d.Tab {
		v.Tab[i] = append([]int{}, t...)
		if d.Down[i] > 0 {
			allUp = false
		}
	}
	v.CanEnd = allUp && !v.Won
	switch {
	case v.Won:
		v.Status = "Won in " + strconv.Itoa(g.Moves) + " moves."
	case v.CanEnd:
		v.Status = "Every card shows. Tap Finish."
	default:
		v.Status = strconv.Itoa(home) + " of 52 cards home. Tap a card to move it."
		if g.Sure && !g.Proven && g.Moves == 0 {
			v.Status += " No winnable deal was found in time: this one may have no way."
		}
	}
	return v
}

// Package solo is the engine of the patience pack: card games for one player with a fixed set of piles
// (Spider, Free cells, Golf, Pyramid, Yukon, Clock patience). A kind of patience gives its piles, its deal and
// its legal moves; the engine gives the rest: numbered deals, moves by name, undo, the hint, the check for a
// dead end, the save and the view.
//
// A card is a number 0..Cards()-1 of its kind; Face maps it to a face 0..51 (suit*13 + rank-1, as in
// Patience: 0 spades, 1 hearts, 2 diamonds, 3 clubs). Spider plays 104 cards, so two cards can share a face.
//
// The save holds the deal number, a table (the deal itself, or the table some hundred moves back) and the
// moves made since. Load deals again and replays every move; a move that is not legal makes the save bad. So
// a hostile save can only reach tables that legal play reaches from a checked table.
package solo

import (
	"encoding/json"
	"errors"
	"hash/fnv"
	"math/rand/v2"
	"slices"
	"strconv"

	"gamespaper/kit"
)

// Role is what a pile is for. The engine uses it to choose the best place for a tap and to draw the view.
type Role uint8

const (
	Stock  Role = iota + 1 // face down; the deal action takes from it
	Waste                  // the cards turned from the stock
	Found                  // a foundation: cards go home here
	Column                 // a pile of the tableau
	Cell                   // a free cell: one card
	Pyr                    // a place of the pyramid: one card
	Hand                   // the card in hand (Clock patience), or the card just drawn (Pyramid)
	Out                    // where pairs go (Pyramid)
)

// PileDef names a pile: "s", "w", "f0", "t3", "c1", "p12", "h", "o".
type PileDef struct {
	Name string
	Role Role
}

// Pile is a pile of cards, the bottom first. The first D cards lie face down.
type Pile struct {
	C []int `json:"c"`
	D int   `json:"d"`
}

// Table is the state of a deal: the piles in the kind's order, and X, a counter of the kind (passes through
// the stock that are used up).
type Table struct {
	P []Pile `json:"p"`
	X int    `json:"x"`
}

// Clone copies a table, so that a change of the copy leaves t as it is.
func (t *Table) Clone() Table {
	c := Table{P: make([]Pile, len(t.P)), X: t.X}
	for i, p := range t.P {
		c.P[i] = Pile{C: append(make([]int, 0, len(p.C)+2), p.C...), D: p.D}
	}
	return c
}

// Top is the top card of pile i, or -1.
func (t *Table) Top(i int) int {
	p := t.P[i].C
	if len(p) == 0 {
		return -1
	}
	return p[len(p)-1]
}

// Up is the number of face-up cards of pile i.
func (t *Table) Up(i int) int { return len(t.P[i].C) - t.P[i].D }

// Shift moves the top n cards of pile a onto pile b, in their order.
func (t *Table) Shift(a, n, b int) {
	pa := &t.P[a]
	cs := pa.C[len(pa.C)-n:]
	t.P[b].C = append(t.P[b].C, cs...)
	pa.C = pa.C[:len(pa.C)-n]
	if pa.D > len(pa.C) {
		pa.D = len(pa.C)
	}
}

// TurnUp turns the top card of pile i face up when it lies face down.
func (t *Table) TurnUp(i int) {
	if p := &t.P[i]; p.D > 0 && p.D >= len(p.C) {
		p.D = len(p.C) - 1
	}
}

// Move is one move: N cards from pile F to pile T. F = -1 is the stock action (deal or turn).
// In a save a move is three numbers, [F, N, T].
type Move struct{ F, N, T int }

// Deal is the stock action.
var Deal = Move{-1, 0, -1}

func (m Move) MarshalJSON() ([]byte, error) {
	return []byte("[" + strconv.Itoa(m.F) + "," + strconv.Itoa(m.N) + "," + strconv.Itoa(m.T) + "]"), nil
}

func (m *Move) UnmarshalJSON(b []byte) error {
	var a []int
	if err := json.Unmarshal(b, &a); err != nil || len(a) != 3 {
		return errors.New("a move is three numbers")
	}
	for _, x := range a {
		if x < -1 || x > 200 {
			return errors.New("a move out of range")
		}
	}
	*m = Move{a[0], a[1], a[2]}
	return nil
}

// Kind is one kind of patience. Moves must list every legal move; Apply is called with legal moves only.
type Kind interface {
	Piles() []PileDef
	Cards() int                        // 52 or 104
	Face(card int) int                 // the face 0..51 of a card
	Deal(rnd *rand.Rand) Table         // a new deal; the shuffle comes from rnd only
	Moves(t *Table, out []Move) []Move // every legal move, best first; Deal for the stock action
	Apply(t *Table, m Move)            // a legal move with its automatic steps (a card turns up, a suit goes home)
	Won(t *Table) bool                 //
	Check(t *Table) error              // the rules of a table beyond the card set: a hostile save
	Eval(t *Table) int                 // higher is nearer a win: it orders the search and the plain hint
	Progress(t *Table) int             // grows with each step that can not be taken back (a card up, a deal)
	Status(t *Table, cards int) string // one short line: how far the game is
	Home(t *Table) int                 // cards home (or gone), for the view
}

// Finisher is a kind whose Finish button plays more than cards to the foundations (Clock patience: the rest).
type Finisher interface {
	FinishMove(t *Table, moves []Move) (Move, bool)
}

// Keyer gives a key that is the same for tables that play the same (free cells in another order).
type Keyer interface {
	Key(t *Table) string
}

// Spec describes one game of the pack.
type Spec struct {
	ID, Title, Blurb string
	// Make builds the kind for a level; an unknown level is an error.
	Make   func(level int) (Kind, error)
	Levels []int // the levels in the order of the New sheet
	// SureLevels: the levels whose New sheet offers "winnable deals only" (on by default): the search finds them
	// within its budget often enough. Always: every random deal is searched until one is found that can be won.
	SureLevels []int
	Always     bool
	// Budgets of the search, in tables looked at: the hint, the dead-end check after a move, one try of a sure deal.
	HintBudget, DeadBudget, SureBudget int
	// SureTotal caps the tables of all tries for a sure deal; then the game takes a deal it could not prove.
	SureTotal int
}

// MaxDeal is the largest deal number. The New sheet's number pad takes six digits.
const MaxDeal = 999999

const (
	maxLog   = 500 // moves kept for undo and replay; then the oldest 100 go into the base table
	foldLog  = 100
	maxMove  = 10000000
	maxTries = 500 // random deals tried at most for a sure deal
)

// Def gives the game's entry for the registry.
func (s Spec) Def() kit.Def {
	return kit.Def{ID: s.ID, Title: s.Title, Blurb: s.Blurb,
		New:  func(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) { return s.newGame(raw, rnd) },
		Load: func(b []byte) (kit.Game, error) { return s.load(b) }}
}

func (s Spec) salt() uint64 {
	h := fnv.New64a()
	h.Write([]byte(s.ID))
	return h.Sum64()
}

// DealOf gives the table of deal number n: the same number gives the same deal on every tablet.
func (s Spec) DealOf(k Kind, n int) Table {
	return k.Deal(kit.Rand(uint64(n), s.salt()))
}

// Game is one running game of the pack.
type Game struct {
	spec  Spec
	k     Kind
	names map[string]int
	roles []Role

	Level   int    `json:"level"`
	Sure    bool   `json:"sure"`   // the player asked for winnable deals
	Proven  bool   `json:"proven"` // a search found a way to win this deal from its start
	Number  int    `json:"deal"`   // the deal number
	Base    Table  `json:"base"`   // the table before the first move of Log
	Log     []Move `json:"log"`    // the moves since Base
	Folded  bool   `json:"folded"` // Base is not the deal: older moves were folded into it
	Count   int    `json:"moves"`  // moves made, undos counted too
	Hints   int    `json:"hints"`  // hints asked
	t       Table  // the table now: Base and Log
	hint    *Move  // the last hint, until the next action
	plan    []Move // the rest of a found way to win, while the player follows it
	planKey string
	dead    bool // a full search found no way to win from here
}

type options struct {
	Level int  `json:"level"`
	Deal  int  `json:"deal"` // 0: a new random deal
	Sure  bool `json:"sure"`
}

func (s Spec) defaults() options { return options{Level: s.Levels[0], Sure: true} }

// SureAt: the level offers "winnable deals only".
func (s Spec) SureAt(level int) bool { return slices.Contains(s.SureLevels, level) }

func (s Spec) newGame(raw json.RawMessage, rnd *rand.Rand) (*Game, error) {
	o := s.defaults()
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if o.Deal < 0 || o.Deal > MaxDeal {
		return nil, kit.Errorf("a deal number is 1 to %d", MaxDeal)
	}
	k, err := s.Make(o.Level)
	if err != nil {
		return nil, err
	}
	g := &Game{spec: s, Level: o.Level, Sure: o.Sure && s.SureAt(o.Level), Log: []Move{}}
	g.setKind(k)
	searchSure := s.Always || g.Sure
	if o.Deal > 0 {
		g.Number = o.Deal
		g.Base = s.DealOf(k, o.Deal)
		if searchSure {
			_, r := Search(k, g.Base, s.SureBudget, 0)
			g.Proven = r == Win
		}
	} else {
		spent := 0
		for range maxTries {
			g.Number = 1 + rnd.IntN(MaxDeal)
			g.Base = s.DealOf(k, g.Number)
			if !searchSure || spent >= s.SureTotal {
				break
			}
			_, r, n := SearchN(k, g.Base, min(s.SureBudget, s.SureTotal-spent), 0)
			spent += n
			if r == Win {
				g.Proven = true
				break
			}
		}
	}
	g.t = g.Base.Clone()
	g.refresh()
	return g, nil
}

func (g *Game) setKind(k Kind) {
	g.k = k
	g.names = map[string]int{}
	g.roles = nil
	for i, p := range k.Piles() {
		g.names[p.Name] = i
		g.roles = append(g.roles, p.Role)
	}
}

// CheckTable tests a table from a save: the piles of the kind, every card once, the kind's own rules.
func CheckTable(k Kind, t *Table) error {
	if len(t.P) != len(k.Piles()) {
		return errors.New("wrong piles")
	}
	seen := make([]bool, k.Cards())
	n := 0
	for _, p := range t.P {
		if p.D < 0 || p.D > len(p.C) {
			return errors.New("bad face-down count")
		}
		for _, c := range p.C {
			if c < 0 || c >= len(seen) || seen[c] {
				return errors.New("a card is missing or twice")
			}
			seen[c] = true
			n++
		}
	}
	if n != len(seen) {
		return errors.New("cards are missing")
	}
	if t.X < 0 || t.X > 10 {
		return errors.New("bad counter")
	}
	return k.Check(t)
}

func (s Spec) load(b []byte) (*Game, error) {
	g := &Game{spec: s}
	if err := kit.Decode(b, g); err != nil {
		return nil, err
	}
	k, err := s.Make(g.Level)
	if err != nil {
		return nil, err
	}
	g.setKind(k)
	if g.Number < 1 || g.Number > MaxDeal || len(g.Log) > maxLog || g.Count < 0 || g.Count > maxMove ||
		g.Hints < 0 || g.Hints > maxMove || (g.Sure && !s.SureAt(g.Level)) {
		return nil, kit.Errorf("bad file")
	}
	if !g.Folded {
		// The base must be the deal of its number: a save can not choose its cards.
		d := s.DealOf(k, g.Number)
		if !sameTable(&d, &g.Base) {
			return nil, kit.Errorf("the deal does not match its number")
		}
	}
	if err := CheckTable(k, &g.Base); err != nil {
		return nil, kit.Errorf("bad file: %v", err)
	}
	if g.Log == nil {
		g.Log = []Move{}
	}
	t, err := g.replay(g.Log)
	if err != nil {
		return nil, err
	}
	g.t = t
	g.refresh()
	return g, nil
}

func sameTable(a, b *Table) bool {
	if len(a.P) != len(b.P) || a.X != b.X {
		return false
	}
	for i := range a.P {
		if a.P[i].D != b.P[i].D || len(a.P[i].C) != len(b.P[i].C) {
			return false
		}
		for j := range a.P[i].C {
			if a.P[i].C[j] != b.P[i].C[j] {
				return false
			}
		}
	}
	return true
}

// legal reports whether m is among the legal moves of t.
func legal(k Kind, t *Table, m Move) bool {
	for _, x := range k.Moves(t, nil) {
		if x == m {
			return true
		}
	}
	return false
}

// replay plays moves from the base; a move that is not legal is an error.
func (g *Game) replay(log []Move) (Table, error) {
	t := g.Base.Clone()
	for _, m := range log {
		if !legal(g.k, &t, m) {
			return t, kit.Errorf("bad file: a move that is not legal")
		}
		g.k.Apply(&t, m)
	}
	return t, nil
}

// Save writes the deal number, the base table and the moves.
func (g *Game) Save() ([]byte, error) { return json.Marshal(g) }

// Table returns a copy of the table now (for tests).
func (g *Game) Table() Table { return g.t.Clone() }

// Kind returns the kind of the game (for tests).
func (g *Game) Kind() Kind { return g.k }

// Over: no legal move is left (and the game is not won), or a full search found no way to win.
func (g *Game) over() bool { return !g.k.Won(&g.t) && (g.dead || len(g.k.Moves(&g.t, nil)) == 0) }

// refresh looks for a dead end after a change: a full search of every table the player can still reach. It
// stops early when it reaches a step that can not be taken back, or after DeadBudget tables; then it says
// nothing. Only a finished search that found no win marks the game dead.
func (g *Game) refresh() {
	g.dead = false
	if g.k.Won(&g.t) || g.spec.DeadBudget <= 0 {
		return
	}
	_, r := Search(g.k, g.t, g.spec.DeadBudget, g.k.Progress(&g.t)+1)
	g.dead = r == Dead
}

func (g *Game) do(m Move) {
	g.Log = append(g.Log, m)
	g.k.Apply(&g.t, m)
	// The player followed the hint's way to win: its next move is the next hint.
	if len(g.plan) > 0 && g.plan[0] == m {
		g.plan, g.planKey = g.plan[1:], Key(&g.t)
	} else {
		g.plan = nil
	}
	if len(g.Log) > maxLog {
		for _, x := range g.Log[:foldLog] {
			g.k.Apply(&g.Base, x)
		}
		g.Log = append([]Move{}, g.Log[foldLog:]...)
		g.Folded = true
	}
	g.Count++
}

// Act applies one action of the player. A refused action changes nothing, also not the mark of the last hint.
func (g *Game) Act(raw json.RawMessage) error {
	hint := g.hint
	err := g.act(raw)
	if err != nil {
		g.hint = hint
	}
	return err
}

func (g *Game) place(name string) (int, bool) {
	i, ok := g.names[name]
	return i, ok
}

func (g *Game) act(raw json.RawMessage) error {
	var a struct {
		Deal   bool    `json:"deal"`
		Undo   bool    `json:"undo"`
		Hint   bool    `json:"hint"`
		Finish bool    `json:"finish"`
		From   *string `json:"from"`
		N      int     `json:"n"`
		To     string  `json:"to"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	g.hint = nil
	switch {
	case a.Hint:
		if g.k.Won(&g.t) {
			return kit.Errorf("the game is won")
		}
		if g.dead {
			return kit.Errorf("no way to win from here: undo, or deal again")
		}
		m, ok := g.findHint()
		if !ok {
			return kit.Errorf("no move helps now")
		}
		g.hint = &m
		g.Hints++
		return nil
	case a.Undo:
		if len(g.Log) == 0 {
			return kit.Errorf("nothing to undo")
		}
		t, err := g.replay(g.Log[:len(g.Log)-1])
		if err != nil {
			return err
		}
		g.Log = g.Log[:len(g.Log)-1]
		g.t = t
		g.Count++
	case g.k.Won(&g.t) && (a.Deal || a.Finish || a.From != nil):
		return kit.Errorf("the game is won")
	case a.Deal:
		if !legal(g.k, &g.t, Deal) {
			return kit.Errorf("no deal now")
		}
		g.do(Deal)
	case a.Finish:
		n := 0
		for range 200 {
			m, ok := g.finishMove()
			if !ok {
				break
			}
			g.do(m)
			n++
		}
		if n == 0 {
			return kit.Errorf("no card can go home now")
		}
	case a.From != nil:
		f, ok := g.place(*a.From)
		if !ok {
			return kit.Errorf("no such place")
		}
		if a.N == 0 {
			a.N = 1
		}
		if a.N < 1 || a.N > g.k.Cards() {
			return kit.Errorf("no such cards")
		}
		var m Move
		if a.To == "" {
			if m, ok = g.best(f, a.N); !ok {
				return kit.Errorf("these cards have no place to go")
			}
		} else {
			to, ok := g.place(a.To)
			if !ok {
				return kit.Errorf("no such place")
			}
			m = Move{f, a.N, to}
			if !legal(g.k, &g.t, m) {
				return kit.Errorf("the cards do not fit there")
			}
		}
		g.do(m)
	default:
		return kit.Errorf("unknown action")
	}
	g.refresh()
	return nil
}

// finishMove is the next move of Finish: the kind's own, else the first move of a card home.
func (g *Game) finishMove() (Move, bool) {
	ms := g.k.Moves(&g.t, nil)
	if f, ok := g.k.(Finisher); ok {
		return f.FinishMove(&g.t, ms)
	}
	for _, m := range ms {
		if m.F >= 0 && g.roles[m.T] == Found && g.roles[m.F] != Found {
			return m, true
		}
	}
	return Move{}, false
}

// canFinish: Finish would win the game from here. For a Finisher kind (Clock patience) it says only that
// Finish has a move: a test run would tell the end of a game of pure luck before it is played.
func (g *Game) canFinish() bool {
	if g.k.Won(&g.t) {
		return false
	}
	if f, ok := g.k.(Finisher); ok {
		_, ok := f.FinishMove(&g.t, g.k.Moves(&g.t, nil))
		return ok
	}
	t := g.t.Clone()
	for range 200 {
		ms := g.k.Moves(&t, nil)
		var next *Move
		if f, ok := g.k.(Finisher); ok {
			m, ok := f.FinishMove(&t, ms)
			if !ok {
				break
			}
			next = &m
		} else {
			for _, m := range ms {
				if m.F >= 0 && g.roles[m.T] == Found && g.roles[m.F] != Found {
					next = &m
					break
				}
			}
		}
		if next == nil {
			break
		}
		g.k.Apply(&t, *next)
		if g.k.Won(&t) {
			return true
		}
	}
	return false
}

// rank orders the places a tap may send cards to: home first, then a pile with cards, then an empty pile.
func (g *Game) rank(m Move) int {
	switch g.roles[m.T] {
	case Found, Out:
		return 0
	case Waste:
		return 1
	case Column, Pyr, Hand:
		if len(g.t.P[m.T].C) > 0 {
			return 2
		}
		return 4
	case Cell:
		return 5
	}
	return 6
}

// pointless: a whole pile to an empty pile of the same role, or a card from a cell to another cell.
func (g *Game) pointless(m Move) bool {
	if m.F < 0 || g.roles[m.F] != g.roles[m.T] || len(g.t.P[m.T].C) > 0 {
		return false
	}
	return g.roles[m.F] == Cell || (m.N == len(g.t.P[m.F].C) && g.t.P[m.F].D == 0)
}

// best is the place a tap sends N cards from pile f to.
func (g *Game) best(f, n int) (Move, bool) {
	var out Move
	found, r := false, 99
	for _, m := range g.k.Moves(&g.t, nil) {
		if m.F != f || m.N != n || g.pointless(m) {
			continue
		}
		if x := g.rank(m); x < r {
			out, r, found = m, x, true
		}
	}
	return out, found
}

func (g *Game) key(t *Table) string {
	if kk, ok := g.k.(Keyer); ok {
		return kk.Key(t)
	}
	return Key(t)
}

// findHint: the next move of a way to win when the search finds one, else the move that looks best and does
// not lead back to a table of this game.
func (g *Game) findHint() (Move, bool) {
	ms := g.k.Moves(&g.t, nil)
	if len(ms) == 0 {
		return Move{}, false
	}
	// The plan belongs to the exact table (Key, not the kind's Keyer: that one ignores the order of columns).
	key := Key(&g.t)
	if len(g.plan) > 0 && g.planKey == key && legal(g.k, &g.t, g.plan[0]) {
		return g.plan[0], true
	}
	g.plan = nil
	if path, r := Search(g.k, g.t, g.spec.HintBudget, 0); r == Win && len(path) > 0 {
		g.plan = path
		g.planKey = key
		return path[0], true
	}
	// Tables seen in this game: a move back to one of them is no help.
	seen := map[string]bool{}
	t := g.Base.Clone()
	seen[g.key(&t)] = true
	for _, m := range g.Log {
		g.k.Apply(&t, m)
		seen[g.key(&t)] = true
	}
	var best Move
	bv, found := 0, false
	for _, m := range ms {
		if m != Deal && g.pointless(m) {
			continue
		}
		c := g.t.Clone()
		g.k.Apply(&c, m)
		if seen[g.key(&c)] {
			continue
		}
		v := g.k.Eval(&c)
		if m == Deal {
			v -= 5 // deal only when no move on the table looks better
		}
		if !found || v > bv {
			best, bv, found = m, v, true
		}
	}
	return best, found
}

// HintFor is the hint after the last move, for the plan of a test or the actor.
func (g *Game) HintFor() (Move, bool) { return g.findHint() }

// Dead reports whether a full search found no way to win from here.
func (g *Game) Dead() bool { return g.dead }

// The view.

// PileView is one pile on the screen: the faces that show, the bottom first, -1 for a card face down.
// A stock shows no face; a waste the top three, a foundation its top card. N is the number of cards.
type PileView struct {
	Cards []int `json:"cards"`
	N     int   `json:"n"`
}

// HintView is a move by the names of its places.
type HintView struct {
	From string `json:"from"`
	N    int    `json:"n"`
	To   string `json:"to"`
}

// View is what the screen draws.
type View struct {
	Kind    string              `json:"kind"`
	Level   int                 `json:"level"`
	Sure    bool                `json:"sure"`
	Proven  bool                `json:"proven"`
	Deal    int                 `json:"deal"`
	Names   []string            `json:"names"`
	Piles   []PileView          `json:"piles"`
	Targets map[string][]string `json:"targets"` // "t3:2" -> ["t5", "f1"]: where the top two cards of t3 may go
	CanDeal bool                `json:"canDeal"`
	CanUndo bool                `json:"canUndo"`
	CanEnd  bool                `json:"canEnd"` // Finish wins from here (Clock: Finish has a move)
	Won     bool                `json:"won"`
	Over    bool                `json:"over"` // no move left, or no way to win
	Dead    bool                `json:"dead"` // over while moves are left: a search proved it
	Home    int                 `json:"home"`
	Cards   int                 `json:"cards"`
	Status  string              `json:"status"`
	Hint    *HintView           `json:"hint"`
	Hints   int                 `json:"hints"`
	Moves   int                 `json:"moves"`
}

func (g *Game) View() any {
	ps := g.k.Piles()
	v := View{Kind: g.spec.ID, Level: g.Level, Sure: g.Sure, Proven: g.Proven, Deal: g.Number,
		Targets: map[string][]string{}, CanUndo: len(g.Log) > 0, Won: g.k.Won(&g.t), Over: g.over(),
		Home: g.k.Home(&g.t), Cards: g.k.Cards(), Hints: g.Hints, Moves: g.Count}
	v.Dead = v.Over && g.dead
	for i, p := range g.t.P {
		v.Names = append(v.Names, ps[i].Name)
		pv := PileView{N: len(p.C), Cards: []int{}}
		show := len(p.C)
		switch ps[i].Role {
		case Stock:
			show = 0
		case Waste:
			show = min(3, len(p.C))
		case Found, Out:
			show = min(1, len(p.C))
		}
		for j := len(p.C) - show; j < len(p.C); j++ {
			f := g.k.Face(p.C[j])
			if j < p.D {
				f = -1
			}
			pv.Cards = append(pv.Cards, f)
		}
		v.Piles = append(v.Piles, pv)
	}
	var ms []Move
	if !v.Won { // a won game takes no move (Golf could still deal its stock)
		ms = g.k.Moves(&g.t, nil)
	}
	for _, m := range ms {
		if m == Deal {
			v.CanDeal = true
			continue
		}
		k := ps[m.F].Name + ":" + strconv.Itoa(m.N)
		v.Targets[k] = append(v.Targets[k], ps[m.T].Name)
	}
	v.CanEnd = !v.Won && g.canFinish()
	if g.hint != nil {
		h := &HintView{N: g.hint.N}
		if g.hint.F >= 0 {
			h.From, h.To = ps[g.hint.F].Name, ps[g.hint.T].Name
		} else {
			h.From = "s"
		}
		v.Hint = h
	}
	switch {
	case v.Won:
		v.Status = "Won in " + strconv.Itoa(g.Count) + " moves."
	case v.Dead:
		v.Status = "No way to win from here. Undo, or deal again."
	case v.Over:
		v.Status = "No move is left. " + g.k.Status(&g.t, g.k.Cards())
	default:
		v.Status = g.k.Status(&g.t, g.k.Cards())
	}
	return v
}

// FromTable starts a game on a given table (tests: known positions). The table must pass CheckTable.
func (s Spec) FromTable(level int, t Table) (*Game, error) {
	k, err := s.Make(level)
	if err != nil {
		return nil, err
	}
	if err := CheckTable(k, &t); err != nil {
		return nil, err
	}
	g := &Game{spec: s, Level: level, Number: 1, Base: t.Clone(), Log: []Move{}, Folded: true}
	g.setKind(k)
	g.t = t.Clone()
	g.refresh()
	return g, nil
}

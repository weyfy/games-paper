// Package raid is Night raid, a battle of hidden ranks on a night sea of 8 x 8 cells. Each side sets up
// 16 boats in its own two back rows: fifteen boats with ranks and one lighthouse. A side sees its own ranks
// and only the backs of the other side's boats. A turn moves one boat one cell, straight. A boat that moves
// onto another side's boat meets it: the higher rank stays, the lower sinks, equal ranks both sink. Fog
// banks in the middle hide the ranks of a meeting there. Two kinds act on their own: a fireship that meets a
// boat sinks with it, and a lantern lights the boat it moves onto, so its rank shows, instead of meeting it.
// Whoever reaches the other lighthouse wins.
//
// Two ways to play: against the tablet (three levels), or linked, where a game room (room/) gives each of
// two devices its own seat. The same rules run in the tablet helper and in the room (kit.Seated).
//
// Cells are numbered 0..63, row by row from the top; seat 1 sets up in rows 0 and 1, seat 0 in rows 6 and 7.
// Each seat's view is turned so that its own rows are at the bottom (cell n of seat 1 is cell 63-n).
package raid

import (
	"context"
	"encoding/json"
	"hash/fnv"
	"math/rand/v2"
	"slices"
	"time"

	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "raid", Title: "Night raid",
		Blurb: "Hidden ranks at sea. Reach their lighthouse. Against the tablet or two tablets.",
		New:   newGame, Load: load, CheckView: CheckView, Ways: []string{kit.WayTablet, kit.WayTablets}}
}

// N is the side of the board; Cells the number of cells; Boats the boats of one side.
const (
	N      = 8
	Cells  = N * N
	Boats  = 16
	levels = 3
)

// The ranks with their own rules. Ranks 3 to 7 have no rule of their own: the higher rank stays.
const (
	lighthouse = 0 // never moves; the side that meets it wins
	fireship   = 1 // when it moves onto a boat, both sink
	lantern    = 2 // when it moves onto a boat, it lights it instead: that rank shows on both tablets
	topRank    = 7
	back       = 8 // in a view: a boat whose rank this seat does not know
)

// kind is one rank of the rule table.
type kind struct {
	Rank  int
	Name  string
	Count int     // boats of this rank per side
	Worth float64 // what one boat of this rank is worth to the tablet seat
}

// table holds every number of the rules (TestRuleTable reads it; docs and rules.md follow it).
var table = struct {
	Kinds  []kind
	Fog    []int // the fog cells: point-symmetric, so both sides face the same sea
	Cap    int   // the game ends after this many moves of both sides together
	Repeat int   // a position may stand this many times; a move that would make it stand once more is refused
}{
	Kinds: []kind{
		{lighthouse, "lighthouse", 1, 0},
		{fireship, "fireship", 2, 3},
		{lantern, "lantern", 2, 2},
		{3, "skiff", 3, 1.5},
		{4, "cutter", 3, 2.5},
		{5, "sloop", 2, 4},
		{6, "schooner", 2, 6},
		{7, "galleon", 1, 9},
	},
	Fog:    []int{17, 22, 26, 27, 36, 37, 41, 46},
	Cap:    400,
	Repeat: 2,
}

var fog [Cells]bool

func init() {
	for _, n := range table.Fog {
		fog[n] = true
	}
}

func name(r int) string {
	if r >= 0 && r < len(table.Kinds) {
		return table.Kinds[r].Name
	}
	return "boat"
}

// home tells whether cell n is in seat s's own two rows.
func home(s, n int) bool {
	if s == 0 {
		return n >= Cells-2*N && n < Cells
	}
	return n >= 0 && n < 2*N
}

// turned maps a cell between the board and seat s's view (its own rows at the bottom).
func turned(s, n int) int {
	if s == 1 && n >= 0 && n < Cells {
		return Cells - 1 - n
	}
	return n
}

// Ends of a game.
const (
	running = iota
	endLighthouse
	endStuck
	endCap
	endLanterns // only lighthouses and lanterns are left: nothing can sink or take, so the cap's count decides at once
)

// boat is one boat of a set-up: its cell at the start and its rank.
type boat struct {
	At   int `json:"at"`
	Rank int `json:"rank"`
}

// step is one move of seat S from cell F to cell T (board cells).
type step struct {
	S int `json:"s"`
	F int `json:"f"`
	T int `json:"t"`
}

// What happened in a step.
const (
	didMove = iota
	didMeet
	didLight
	didTake
)

// Results of a meeting.
const (
	attackerStays = iota
	defenderStays
	bothSink
)

// The rules the first meetings explain, once each per game.
const (
	teachNone = iota
	teachHigher
	teachEqual
	teachFire
	teachFog
	teachLight
)

type event struct {
	S      int // the seat that moved
	A, D   int // the boat that moved and the boat it met (-1 none), by index in their set-ups
	AR, DR int // their ranks
	Did    int
	Res    int
	Fog    bool
	Teach  int
}

type state struct {
	Mode   string    `json:"mode"`  // "tablet" or "linked"
	Level  int       `json:"level"` // 1..3, the tablet's level
	First  int       `json:"first"` // the seat that moves first
	Setups [2][]boat `json:"setups"`
	Ready  [2]bool   `json:"ready"`
	Steps  []step    `json:"steps"`
	Again  [2]bool   `json:"again"`
	Wins   [2]int    `json:"wins"` // finished rounds won before this one

	at     [Cells]int8    // 0 empty, else 1 + s*Boats + i
	pos    [2][Boats]int  // the cell of each boat, -1 when sunk
	moved  [2][Boats]bool // the boat moved at least once: it is not the lighthouse
	shown  [2][Boats]bool // the boat's rank showed in a meeting or a light
	events []event        // one per step
	seen   map[uint64]int // positions since the last meeting or light, and how often each stood
	taught [teachLight + 1]bool
	turn   int
	winner int // -1 while the game runs, 0 or 1, 2 for a draw
	end    int
	rnd    *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Mode  string `json:"mode"`
		Level int    `json:"level"`
	}{Mode: "tablet", Level: 2}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Mode: o.Mode, Level: o.Level, rnd: rnd}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	g.round()
	return g, nil
}

// round starts a new round. A side keeps its set-up but is not ready; the tablet sets up anew.
func (g *state) round() {
	for s := range 2 {
		if len(g.Setups[s]) != Boats {
			g.Setups[s] = quickSetup(s, g.rnd.IntN(len(plans)), g.rnd)
		}
	}
	g.Ready, g.Again, g.Steps = [2]bool{}, [2]bool{}, []step{}
	if g.Mode == "tablet" {
		g.First = 0
		g.Setups[1] = quickSetup(1, g.rnd.IntN(len(plans)), g.rnd)
		g.Ready[1] = true
	} else {
		g.First = g.rnd.IntN(2)
	}
	g.rebuild()
}

func (g *state) checkSettings() error {
	if (g.Mode != "tablet" && g.Mode != "linked") || g.Level < 1 || g.Level > levels {
		return kit.Errorf("bad settings")
	}
	return nil
}

// checkSetup tells whether a set-up of seat s keeps the rules: 16 boats in its own rows, one per cell,
// and as many of each rank as the table says.
func checkSetup(s int, b []boat) error {
	if len(b) != Boats {
		return kit.Errorf("a set-up has %d boats", Boats)
	}
	var count [topRank + 1]int
	var taken [Cells]bool
	for _, x := range b {
		if x.At < 0 || x.At >= Cells || !home(s, x.At) {
			return kit.Errorf("a boat starts in your own two rows")
		}
		if taken[x.At] {
			return kit.Errorf("two boats on one cell")
		}
		taken[x.At] = true
		if x.Rank < 0 || x.Rank > topRank {
			return kit.Errorf("no such rank")
		}
		count[x.Rank]++
	}
	for _, k := range table.Kinds {
		if count[k.Rank] != k.Count {
			return kit.Errorf("a set-up has %d of rank %d", k.Count, k.Rank)
		}
	}
	return nil
}

// sorted returns a copy of a set-up in the order of its cells, so a boat's place in the list tells
// nothing but its cell.
func sorted(b []boat) []boat {
	out := slices.Clone(b)
	slices.SortFunc(out, func(x, y boat) int { return x.At - y.At })
	return out
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	if g.First < 0 || g.First > 1 || len(g.Steps) > table.Cap || g.Wins[0] < 0 || g.Wins[1] < 0 ||
		g.Wins[0] > 1e6 || g.Wins[1] > 1e6 {
		return nil, kit.Errorf("bad save")
	}
	for s := range 2 {
		if err := checkSetup(s, g.Setups[s]); err != nil {
			return nil, kit.Errorf("bad set-up in save: %v", err)
		}
		g.Setups[s] = sorted(g.Setups[s])
	}
	if g.Mode == "tablet" && (!g.Ready[1] || g.First != 0) {
		return nil, kit.Errorf("bad save")
	}
	if len(g.Steps) > 0 && !(g.Ready[0] && g.Ready[1]) {
		return nil, kit.Errorf("moves before both sides are ready")
	}
	steps := g.Steps
	g.Steps = []step{}
	g.rebuild()
	for _, st := range steps {
		if err := g.move(st.S, st.F, st.T); err != nil {
			return nil, kit.Errorf("bad move in save: %v", err)
		}
	}
	if (g.Again[0] || g.Again[1]) && g.winner < 0 {
		return nil, kit.Errorf("bad save")
	}
	g.rnd = kit.Rand(uint64(len(steps)), uint64(time.Now().UnixNano()))
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// rebuild makes the derived fields from the set-ups and the steps.
func (g *state) rebuild() {
	g.at = [Cells]int8{}
	g.moved, g.shown = [2][Boats]bool{}, [2][Boats]bool{}
	g.events, g.taught = nil, [teachLight + 1]bool{}
	for s := range 2 {
		for i := range Boats {
			g.pos[s][i] = -1
		}
		for i, b := range g.Setups[s] {
			if i < Boats && b.At >= 0 && b.At < Cells {
				g.pos[s][i] = b.At
				g.at[b.At] = int8(1 + s*Boats + i)
			}
		}
	}
	g.turn, g.winner, g.end = g.First, -1, running
	g.seen = map[uint64]int{g.key(g.turn): 1}
	steps := g.Steps
	g.Steps = []step{}
	for _, st := range steps {
		g.move(st.S, st.F, st.T)
	}
}

func (g *state) playing() bool { return g.Ready[0] && g.Ready[1] && g.winner < 0 }

// who tells the seat and boat on cell n, or -1, -1.
func (g *state) who(n int) (int, int) {
	v := int(g.at[n]) - 1
	if v < 0 {
		return -1, -1
	}
	return v / Boats, v % Boats
}

func (g *state) rank(s, i int) int { return g.Setups[s][i].Rank }

// key is the position as both sides see it: where boats of each side are, who moves, and how many ranks
// have shown. A meeting or a light changes it for good, so only plain moves can make a position again.
func (g *state) key(turn int) uint64 {
	h := fnv.New64a()
	var b [Cells + 2]byte
	for n := range Cells {
		if s, _ := g.who(n); s >= 0 {
			b[n] = byte(1 + s)
		}
	}
	b[Cells] = byte(turn)
	k := 0
	for s := range 2 {
		for i := range Boats {
			if g.shown[s][i] {
				k++
			}
		}
	}
	b[Cells+1] = byte(k)
	h.Write(b[:])
	return h.Sum64()
}

// neighbours lists the cells next to n, straight only.
func neighbours(n int) []int {
	r, c := n/N, n%N
	out := make([]int, 0, 4)
	if r > 0 {
		out = append(out, n-N)
	}
	if r < N-1 {
		out = append(out, n+N)
	}
	if c > 0 {
		out = append(out, n-1)
	}
	if c < N-1 {
		out = append(out, n+1)
	}
	return out
}

func nextTo(a, b int) bool {
	if a < 0 || b < 0 || a >= Cells || b >= Cells {
		return false
	}
	return slices.Contains(neighbours(a), b)
}

// meet is the rule of a meeting: what happens when a boat of rank a moves onto a boat of rank d.
func meet(a, d int) int {
	switch {
	case a == fireship:
		return bothSink
	case a > d:
		return attackerStays
	case a < d:
		return defenderStays
	}
	return bothSink
}

// check tells why seat s may not move from f to t now, or nil. It never looks at a hidden rank of the
// other side: whether a move is allowed is public.
func (g *state) check(s, f, t int) error {
	if s < 0 || s > 1 || f < 0 || f >= Cells || t < 0 || t >= Cells {
		return kit.Errorf("no such cell")
	}
	if !g.playing() {
		if g.winner >= 0 {
			return kit.Errorf("the game is over")
		}
		return kit.Errorf("the set-ups are not ready")
	}
	if g.turn != s {
		return kit.Errorf("wait for your turn")
	}
	ws, wi := g.who(f)
	if ws != s {
		return kit.Errorf("that is not your boat")
	}
	r := g.rank(s, wi)
	if r == lighthouse {
		return kit.Errorf("the lighthouse never moves")
	}
	if !nextTo(f, t) {
		return kit.Errorf("a boat moves one cell, straight")
	}
	ts, ti := g.who(t)
	switch {
	case ts == s:
		return kit.Errorf("your own boat is there")
	case ts >= 0 && r == lantern && fog[t]:
		return kit.Errorf("a lantern can not light a boat in the fog")
	case ts >= 0 && r == lantern && g.shown[ts][ti]:
		return kit.Errorf("that rank shows already")
	case ts < 0 && g.repeats(s, wi, f, t):
		return kit.Errorf("that move makes the same position a third time")
	}
	return nil
}

// repeats tells whether a plain move would make a position stand more often than the rule allows.
func (g *state) repeats(s, i, f, t int) bool {
	g.at[f], g.at[t] = 0, int8(1+s*Boats+i)
	k := g.key(1 - s)
	g.at[f], g.at[t] = int8(1+s*Boats+i), 0
	return g.seen[k] >= table.Repeat
}

// legal lists every move seat s may make now.
func (g *state) legal(s int) []step {
	out := []step{}
	if !g.playing() || g.turn != s {
		return out
	}
	for i, f := range g.pos[s] {
		if f < 0 || g.rank(s, i) == lighthouse {
			continue
		}
		for _, t := range neighbours(f) {
			if g.check(s, f, t) == nil {
				out = append(out, step{s, f, t})
			}
		}
	}
	return out
}

// move is one move of seat s from f to t; it checks every rule.
func (g *state) move(s, f, t int) error {
	if err := g.check(s, f, t); err != nil {
		return err
	}
	_, a := g.who(f)
	ts, d := g.who(t)
	o := 1 - s
	ev := event{S: s, A: a, D: -1, AR: g.rank(s, a), DR: -1, Fog: fog[t]}
	g.moved[s][a] = ev.AR != lantern || ts < 0 || g.moved[s][a]
	switch {
	case ts < 0:
		ev.Did = didMove
		g.at[f], g.at[t] = 0, g.at[f]
		g.pos[s][a] = t
	case ev.AR == lantern:
		ev.Did, ev.D, ev.DR = didLight, d, g.rank(o, d)
		g.shown[o][d], g.shown[s][a] = true, true
		ev.Teach = teachLight
	default:
		ev.D, ev.DR = d, g.rank(o, d)
		if ev.DR == lighthouse {
			ev.Did = didTake
			g.at[f], g.at[t] = 0, g.at[f]
			g.pos[s][a], g.pos[o][d] = t, -1
			g.winner, g.end = s, endLighthouse
			break
		}
		ev.Did, ev.Res = didMeet, meet(ev.AR, ev.DR)
		switch ev.Res {
		case attackerStays:
			g.at[f], g.at[t] = 0, g.at[f]
			g.pos[s][a], g.pos[o][d] = t, -1
		case defenderStays:
			g.at[f] = 0
			g.pos[s][a] = -1
		case bothSink:
			g.at[f], g.at[t] = 0, 0
			g.pos[s][a], g.pos[o][d] = -1, -1
		}
		switch {
		case ev.Fog:
			ev.Teach = teachFog
		case ev.AR == fireship && ev.DR != fireship:
			ev.Teach = teachFire
		case ev.Res == bothSink:
			ev.Teach = teachEqual
		default:
			ev.Teach = teachHigher
		}
		if !ev.Fog {
			g.shown[s][a], g.shown[o][d] = true, true
		}
	}
	if g.taught[ev.Teach] {
		ev.Teach = teachNone
	}
	g.taught[ev.Teach] = true
	g.Steps = append(g.Steps, step{s, f, t})
	g.events = append(g.events, ev)
	g.turn = o
	if ev.Did != didMove {
		g.seen = map[uint64]int{} // nothing before a meeting or a light can stand again
	}
	g.seen[g.key(g.turn)]++
	if g.winner >= 0 {
		return nil
	}
	if len(g.Steps) >= table.Cap || g.onlyLanterns() {
		g.end = endCap
		if len(g.Steps) < table.Cap {
			g.end = endLanterns
		}
		switch l := kit.Lead(g.count(0), g.count(1)); {
		case l >= 0:
			g.winner = l
		default:
			g.winner = 2
			if l = kit.Lead(g.rankSum(0), g.rankSum(1)); l >= 0 {
				g.winner = l
			}
		}
		return nil
	}
	if len(g.legal(g.turn)) == 0 {
		g.winner, g.end = 1-g.turn, endStuck
	}
	return nil
}

// onlyLanterns tells whether neither side has a boat afloat but its lighthouse and lanterns. A lantern only
// lights, and a lit rank can not be lit again, so from here no boat can sink or take another.
func (g *state) onlyLanterns() bool {
	for s := range 2 {
		for i, p := range g.pos[s] {
			if r := g.rank(s, i); p >= 0 && r != lighthouse && r != lantern {
				return false
			}
		}
	}
	return true
}

// count is the number of boats of seat s afloat, the lighthouse included.
func (g *state) count(s int) int {
	n := 0
	for _, p := range g.pos[s] {
		if p >= 0 {
			n++
		}
	}
	return n
}

// rankSum adds the ranks of seat s's boats afloat.
func (g *state) rankSum(s int) int {
	n := 0
	for i, p := range g.pos[s] {
		if p >= 0 {
			n += g.rank(s, i)
		}
	}
	return n
}

// FirstSeat is the seat that moves first this round (kit.Starter).
func (g *state) FirstSeat() int { return g.First }

// Outcome tells the room whether the round is over and who won it (kit.Ender).
func (g *state) Outcome() (bool, int) {
	if g.winner == 2 {
		return true, -1
	}
	return g.winner >= 0, g.winner
}

func (g *state) Seats() int {
	if g.Mode == "linked" {
		return 2
	}
	return 1
}

func (g *state) Act(raw json.RawMessage) error { return g.ActFor(0, raw) }

type moveAct struct {
	F int `json:"f"`
	T int `json:"t"`
}

// ActFor takes one action of a seat. Cells are the seat's own view cells.
func (g *state) ActFor(seat int, raw json.RawMessage) error {
	if seat < 0 || seat >= g.Seats() {
		return kit.Errorf("no such seat")
	}
	var a struct {
		Quick bool     `json:"quick"`
		Swap  []int    `json:"swap"`
		Setup []boat   `json:"setup"`
		Ready bool     `json:"ready"`
		Move  *moveAct `json:"move"`
		Again bool     `json:"again"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return kit.Errorf("unknown action")
	}
	count := 0
	for _, set := range []bool{a.Quick, a.Swap != nil, a.Setup != nil, a.Ready, a.Move != nil, a.Again} {
		if set {
			count++
		}
	}
	if count != 1 {
		return kit.Errorf("unknown action")
	}
	if a.Move != nil {
		return g.move(seat, turned(seat, a.Move.F), turned(seat, a.Move.T))
	}
	if a.Again {
		if g.winner < 0 {
			return kit.Errorf("the game is not over")
		}
		g.Again[seat] = true
		if g.Mode == "tablet" || g.Again[1-seat] {
			if g.winner < 2 {
				g.Wins[g.winner]++
			}
			first := g.First
			g.round()
			if g.Mode == "linked" {
				g.First = 1 - first // the other side starts the next round
				g.rebuild()
			}
		}
		return nil
	}
	// The rest is the set-up.
	if g.Ready[seat] {
		if g.winner >= 0 || g.playing() {
			return kit.Errorf("the game has started")
		}
		return kit.Errorf("your set-up is ready: wait for the other player")
	}
	switch {
	case a.Quick:
		g.Setups[seat] = quickSetup(seat, g.rnd.IntN(len(plans)), g.rnd)
	case a.Swap != nil:
		if len(a.Swap) != 2 {
			return kit.Errorf("swap two boats")
		}
		x, y := turned(seat, a.Swap[0]), turned(seat, a.Swap[1])
		if x < 0 || x >= Cells || y < 0 || y >= Cells || !home(seat, x) || !home(seat, y) || x == y {
			return kit.Errorf("swap two of your own boats")
		}
		b := g.Setups[seat]
		i, j := slices.IndexFunc(b, func(z boat) bool { return z.At == x }), slices.IndexFunc(b, func(z boat) bool { return z.At == y })
		b[i].Rank, b[j].Rank = b[j].Rank, b[i].Rank
	case a.Setup != nil:
		b := make([]boat, len(a.Setup))
		for k, x := range a.Setup {
			b[k] = boat{turned(seat, x.At), x.Rank}
		}
		if err := checkSetup(seat, b); err != nil {
			return err
		}
		g.Setups[seat] = sorted(b)
	case a.Ready:
		g.Ready[seat] = true
	}
	g.rebuild()
	return nil
}

// movePause is the shortest time the tablet takes for a move, so a player sees each move arrive.
var movePause = 600 * time.Millisecond

// Think: the tablet's move, in a game against the tablet.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || !g.playing() || g.turn != 1 {
		return nil
	}
	k := g.knowledge(1)
	lv, seed, n := g.Level, g.rnd.Uint64(), len(g.Steps)
	return func(ctx context.Context) func() {
		start := time.Now()
		st, _ := choose(ctx, k, lv, seed)
		if st.S != 1 || ctx.Err() != nil {
			return nil
		}
		if d := movePause - time.Since(start); d > 0 {
			t := time.NewTimer(d)
			defer t.Stop()
			select {
			case <-t.C:
			case <-ctx.Done():
				return nil
			}
		}
		return func() {
			if len(g.Steps) == n {
				g.playChosen(st)
			}
		}
	}
}

// playChosen plays the tablet seat's chosen move. The seat chooses from the legal moves, so the rules should
// never refuse it; if they do, the first legal move is played instead, so the game does not stall with the
// tablet to move and the same choice coming again.
func (g *state) playChosen(st step) {
	if err := g.move(1, st.F, st.T); err != nil {
		if lg := g.legal(1); len(lg) > 0 {
			g.move(1, lg[0].F, lg[0].T)
		}
	}
}

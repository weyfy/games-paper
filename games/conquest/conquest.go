// Package conquest is Isles, an own conquest game with dice battles on an invented archipelago of 34 regions on
// 7 isles (map.go). Two to four seats take turns: new armies, dice battles against neighbours, one move. A
// seat that holds enough whole isles at the start of its turn wins; else the last tide (a fixed round) ends the
// game and the most regions win. rules.md holds the rules; battle.go the battle rule.
//
// Two ways to play: at one tablet (people and tablet seats), or linked, where a game room gives each of two
// devices its own seat (kit.Seated); the room plays the tablet seats.
package conquest

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"

	"gamespaper/kit"
	"gamespaper/kit/table"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "conquest", Title: "Isles",
		Blurb: "Take the isles in dice battles. Hold the most when the last tide comes.",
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
	phPlace  = "place"  // the seat on turn places its new armies
	phAttack = "attack" // battles, then one move or the end of the turn
	phOver   = "over"
)

const (
	maxLog      = 6
	maxArmies   = 999     // in one region
	maxMoves    = 1 << 40 // the move counter stops here; a save above it is refused
	startArmies = 2       // in each region at the start
	minIncome   = 3
	maxRally    = 4
	rallyStep   = 3 // one army more for each 3 regions behind the leader
)

// lengthRule: the last tide (the round that ends the game) and the whole isles that win at once.
type lengthRule struct {
	Rounds int
	Goal   int
}

var lengths = map[string]lengthRule{
	"short":  {Rounds: 4, Goal: 3},
	"normal": {Rounds: 14, Goal: 5},
}

const maxRounds = 14

var rules = table.Rules{Min: 2, Max: 4, OneSide: true}

type seat struct {
	table.Player
	Out bool `json:"out"`
}

// fight is a battle whose throw is not complete: it waits for real dice. Att and Def are empty until thrown.
type fight struct {
	From int   `json:"from"`
	To   int   `json:"to"`
	A    int   `json:"a"` // attack dice
	D    int   `json:"d"` // defence dice
	Att  []int `json:"att"`
	Def  []int `json:"def"`
}

// last is the last throw, for the drawn dice and the marks on the map.
type last struct {
	From    int   `json:"from"`
	To      int   `json:"to"`
	By      int   `json:"by"`
	Against int   `json:"against"`
	Att     []int `json:"att"`
	Def     []int `json:"def"`
	AttLoss int   `json:"attLoss"`
	DefLoss int   `json:"defLoss"`
	Taken   bool  `json:"taken"`
}

type state struct {
	Mode   string   `json:"mode"`
	Dice   string   `json:"dice"`
	Length string   `json:"length"`
	Ps     []seat   `json:"seats"`
	Owner  []int    `json:"owner"`
	Armies []int    `json:"armies"`
	Turn   int      `json:"turn"`
	Phase  string   `json:"phase"`
	Left   int      `json:"left"`  // armies still to place
	Gain   []int    `json:"gain"`  // this turn's new armies: by regions, by isles, rally, first round
	Round  int      `json:"round"` // the round in play, from 1
	Fight  *fight   `json:"fight"`
	Last   *last    `json:"last"`
	Moved  []int    `json:"moved"`  // the last move: from, to, armies; or empty
	Placed []int    `json:"placed"` // per region: armies placed in this turn
	Log    []string `json:"log"`
	Moves  int      `json:"moves"` // changes so far
	Won    int      `json:"won"`   // the winner, or -1
	Tie    bool     `json:"tie"`   // the top two hold as many regions and armies
	Why    string   `json:"why"`   // how it ended: "last", "isles", "tide"
	rnd    *rand.Rand
	quiet  bool // the tablet plays a whole turn: its throws go to a tally, not one line each
	tally  tally
}

// tally sums the battles of a tablet turn for one log line.
type tally struct {
	throws, lost, killed int
	took                 []int
}

type options struct {
	Mode    string         `json:"mode"`
	Players []table.Player `json:"players"`
	Dice    string         `json:"dice"`
	Length  string         `json:"length"`
}

func defaultPlayers(mode string) []table.Player {
	if mode == modeLinked {
		return []table.Player{{Side: "near", Colour: 0}, {Side: "far", Colour: 1}}
	}
	return []table.Player{{Side: "near", Colour: 0}, {Side: "far", Colour: 1, Tablet: true, Level: 2}}
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{Mode: modeHere, Dice: table.DiceReal, Length: "normal"}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	o.Players = table.Seats(o.Players, defaultPlayers(o.Mode))
	return start(o, rnd)
}

// start makes a new game from checked options: the regions are dealt at random, as even as can be, with
// startArmies in each. The later seats get the odd regions.
func start(o options, rnd *rand.Rand) (*state, error) {
	ps := append([]table.Player(nil), o.Players...)
	for i := range ps {
		if i < len(table.Sides) {
			ps[i].Side = table.Sides[i] // the map is upright: sides only keep the table kit's check
		}
	}
	g := &state{Mode: o.Mode, Dice: o.Dice, Length: o.Length, rnd: rnd, Won: -1, Round: 1}
	for _, p := range ps {
		g.Ps = append(g.Ps, seat{Player: p})
	}
	if err := g.checkSetup(); err != nil {
		return nil, err
	}
	n := len(g.Ps)
	g.Owner = make([]int, N)
	g.Armies = make([]int, N)
	for k, r := range rnd.Perm(N) {
		g.Owner[r] = n - 1 - k%n
		g.Armies[r] = startArmies
	}
	g.Log = []string{}
	g.Moved = []int{}
	g.beginTurn(0)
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

func region(i int) bool { return i >= 0 && i < N }

func dice(xs []int, n int) bool {
	if len(xs) != n {
		return false
	}
	for _, x := range xs {
		if x < 1 || x > 6 {
			return false
		}
	}
	return true
}

func (g *state) checkState() error {
	bad := kit.Errorf("a broken save")
	n := len(g.Ps)
	lr := lengths[g.Length]
	if len(g.Owner) != N || len(g.Armies) != N || len(g.Placed) != N || len(g.Gain) != 4 ||
		g.Turn < 0 || g.Turn >= n || g.Round < 1 || g.Round > lr.Rounds ||
		len(g.Log) > maxLog || g.Moves < 0 || g.Moves > maxMoves || g.Won < -1 || g.Won >= n || len(g.Why) > 8 {
		return bad
	}
	for _, l := range g.Log {
		if len(l) > 200 {
			return bad
		}
	}
	held := make([]int, n)
	for i := range N {
		o, a := g.Owner[i], g.Armies[i]
		if o < 0 || o >= n || a < 1 || a > maxArmies || g.Placed[i] < 0 || g.Placed[i] > maxArmies || g.Placed[i] > 0 && o != g.Turn {
			return bad
		}
		held[o]++
	}
	in := 0
	for s, p := range g.Ps {
		if p.Out != (held[s] == 0) {
			return bad
		}
		if !p.Out {
			in++
		}
	}
	for _, x := range g.Gain {
		if x < 0 || x > maxArmies {
			return bad
		}
	}
	if g.Left < 0 || g.Left > maxArmies {
		return bad
	}
	// The armies still to place fit in every region: a turn's armies come from its gain, far below the limit.
	for i := range N {
		if g.Left+g.Placed[i] > maxArmies {
			return bad
		}
	}
	// The armies still to place fit in the regions of the seat to move: else no place is possible and the turn
	// could never end.
	room := 0
	for i := range N {
		if g.Owner[i] == g.Turn {
			room += maxArmies - g.Armies[i]
		}
	}
	if g.Left > room {
		return bad
	}
	if m := g.Moved; len(m) != 0 && (len(m) != 3 || !region(m[0]) || !region(m[1]) || m[2] < 1 || m[2] > maxArmies) {
		return bad
	}
	if l := g.Last; l != nil {
		d := defenceDice(len(l.Att), MaxDefence)
		if !region(l.From) || !IsNb(l.From, l.To) || l.By < 0 || l.By >= n || l.Against < 0 || l.Against >= n ||
			len(l.Att) < 1 || len(l.Att) > MaxAttack || !dice(l.Att, len(l.Att)) || len(l.Def) < 1 || len(l.Def) > d ||
			!dice(l.Def, len(l.Def)) || l.AttLoss < 0 || l.AttLoss > len(l.Def) || l.DefLoss < 0 || l.DefLoss > len(l.Att) {
			return bad
		}
	}
	over := g.Phase == phOver
	if over != (g.Won >= 0) || g.Tie && !over || !over && (in < 2 || g.Ps[g.Turn].Out || g.Why != "") {
		return bad
	}
	switch g.Phase {
	case phPlace:
		if g.Left < 1 || g.Fight != nil {
			return bad
		}
	case phAttack:
		if g.Left != 0 {
			return bad
		}
		if f := g.Fight; f != nil {
			if !region(f.From) || !IsNb(f.From, f.To) || g.Owner[f.From] != g.Turn || g.Owner[f.To] == g.Turn ||
				f.A < 1 || f.A > MaxAttack || f.A > g.Armies[f.From]-1 || f.D != defenceDice(f.A, g.Armies[f.To]) ||
				!(len(f.Att) == 0 || dice(f.Att, f.A)) || len(f.Def) != 0 {
				return bad
			}
		}
	case phOver:
		if g.Fight != nil || !slices.Contains([]string{"last", "isles", "tide"}, g.Why) {
			return bad
		}
	default:
		return bad
	}
	return nil
}

// Save writes the whole game.
func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// ---- the map in play ----

func (g *state) inPlay(s int) bool { return s >= 0 && s < len(g.Ps) && !g.Ps[s].Out }

func (g *state) regionsOf(s int) int {
	n := 0
	for _, o := range g.Owner {
		if o == s {
			n++
		}
	}
	return n
}

func (g *state) armiesOf(s int) int {
	n := 0
	for i, o := range g.Owner {
		if o == s {
			n += g.Armies[i]
		}
	}
	return n
}

// isleOwner is the seat that holds every region of isle k, or -1.
func (g *state) isleOwner(k int) int {
	o := g.Owner[Isles[k].Regions[0]]
	for _, r := range Isles[k].Regions {
		if g.Owner[r] != o {
			return -1
		}
	}
	return o
}

func (g *state) islesOf(s int) int {
	n := 0
	for k := range Isles {
		if g.isleOwner(k) == s {
			n++
		}
	}
	return n
}

// income is the new armies of seat s at the start of its turn: one for every two regions (at least three), one
// more for each harbour of a whole isle, the rally when behind the leader, and in the first round 3 for each
// seat that played before.
func (g *state) income(s int) []int {
	regs := g.regionsOf(s)
	base := max(minIncome, regs/2)
	isles := 0
	for k, is := range Isles {
		if g.isleOwner(k) == s {
			isles += is.Harbours
		}
	}
	lead := 0
	for t := range g.Ps {
		if t != s && g.inPlay(t) {
			lead = max(lead, g.regionsOf(t))
		}
	}
	rally := 0
	if lead > regs {
		rally = min(maxRally, (lead-regs)/rallyStep)
	}
	first := 0
	if g.Round == 1 {
		first = firstBonus(s)
	}
	return []int{base, isles, rally, first}
}

// firstBonus is the extra armies of seat s in the first round: 3 for each seat that played before.
func firstBonus(s int) int { return 3 * s }

// joined tells whether seat s can move armies from a to b: both its own, linked through its own regions.
func (g *state) joined(s, a, b int) bool {
	if !region(a) || !region(b) || a == b || g.Owner[a] != s || g.Owner[b] != s {
		return false
	}
	seen := make([]bool, N)
	seen[a] = true
	stack := []int{a}
	for len(stack) > 0 {
		x := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, y := range Regions[x].Nb {
			if !seen[y] && g.Owner[y] == s {
				if y == b {
					return true
				}
				seen[y] = true
				stack = append(stack, y)
			}
		}
	}
	return false
}

// ---- the log ----

func (g *state) say(text string) {
	g.Log = append(g.Log, text)
	if len(g.Log) > maxLog {
		g.Log = g.Log[len(g.Log)-maxLog:]
	}
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// ---- the turn ----

// due is the seat the game waits for: the seat on turn, or the defence when a battle waits for its real dice.
func (g *state) due() int {
	if g.Phase == phOver {
		return -1
	}
	if f := g.Fight; f != nil && len(f.Att) == f.A {
		return g.Owner[f.To]
	}
	return g.Turn
}

func (g *state) beginTurn(s int) {
	g.Turn = s
	g.Phase = phPlace
	g.Fight = nil
	g.Placed = make([]int, N)
	g.Gain = g.income(s)
	g.Left = 0
	for _, x := range g.Gain {
		g.Left += x
	}
	parts := []string{plural(g.Gain[0], "for the regions", "for the regions")}
	if g.Gain[1] > 0 {
		parts = append(parts, fmt.Sprintf("%d for whole isles", g.Gain[1]))
	}
	if g.Gain[2] > 0 {
		parts = append(parts, fmt.Sprintf("%d rally", g.Gain[2]))
	}
	if g.Gain[3] > 0 {
		parts = append(parts, fmt.Sprintf("%d for playing later", g.Gain[3]))
	}
	g.say(fmt.Sprintf("Round %d. %s gets %s: %s.", g.Round, table.Name(s), plural(g.Left, "army", "armies"), strings.Join(parts, ", ")))
}

// room is the count of armies region at can still take.
func (g *state) room(at int) int { return max(0, min(maxArmies-g.Armies[at], maxArmies-g.Placed[at])) }

func (g *state) place(s, at, n int) {
	g.Armies[at] = min(maxArmies, g.Armies[at]+n)
	g.Placed[at] += n
	g.Left -= n
	if !g.quiet {
		g.say(fmt.Sprintf("%s placed %s on %s. %s left.", table.Name(s), plural(n, "army", "armies"), Regions[at].Name, plural(g.Left, "army", "armies")))
	}
	if g.Left == 0 {
		g.Phase = phAttack
	}
}

// attack opens a battle of seat s: the throw comes now from the tablet, or waits for real dice.
func (g *state) attack(s, from, to, n int) {
	f := &fight{From: from, To: to, A: n, D: defenceDice(n, g.Armies[to]), Att: []int{}, Def: []int{}}
	g.Fight = f
	if g.rolls(s) {
		f.Att = g.roll(f.A)
	}
	if len(f.Att) == f.A && g.rolls(g.Owner[to]) {
		g.resolve(f.Att, g.roll(f.D))
	}
}

// rolls tells whether the tablet throws the dice of seat s: with tablet dice, and always for a tablet seat.
func (g *state) rolls(s int) bool { return g.Dice == table.DiceTablet || g.Ps[s].Tablet }

func (g *state) roll(n int) []int {
	d := make([]int, n)
	for i := range d {
		d[i] = table.Roll(g.rnd)
	}
	return d
}

// resolve ends the battle in play with its two throws.
func (g *state) resolve(att, def []int) {
	f := g.Fight
	g.Fight = nil
	s, o := g.Owner[f.From], g.Owner[f.To]
	al, dl, taken := outcome(att, def, g.Armies[f.To])
	g.Last = &last{From: f.From, To: f.To, By: s, Against: o, Att: att, Def: def, AttLoss: al, DefLoss: dl, Taken: taken}
	g.Moved = []int{}
	g.Armies[f.From] -= al
	if taken {
		g.Armies[f.From] -= f.A
		g.Armies[f.To] = f.A
		g.Owner[f.To] = s
		g.Placed[f.To] = 0
	} else {
		g.Armies[f.To] -= dl
	}
	if g.quiet {
		g.tally.throws++
		g.tally.lost += al
		g.tally.killed += dl
		if taken {
			g.tally.took = append(g.tally.took, f.To)
		}
	} else {
		line := fmt.Sprintf("%s attacked %s from %s, %d dice against %d. %s lost %d, %s lost %d.", table.Name(s), Regions[f.To].Name,
			Regions[f.From].Name, f.A, f.D, table.Name(s), al, table.Name(o), dl)
		if taken {
			line = fmt.Sprintf("%s took %s from %s, %d dice against %d. %s lost %d.", table.Name(s), Regions[f.To].Name, table.Name(o),
				f.A, f.D, table.Name(o), dl)
		}
		g.say(line)
	}
	if taken && g.regionsOf(o) == 0 {
		g.Ps[o].Out = true
		g.say(fmt.Sprintf("%s has no region left and is out.", table.Name(o)))
		left := 0
		for t := range g.Ps {
			if g.inPlay(t) {
				left++
			}
		}
		if left == 1 {
			g.finish("last")
		}
	}
}

// move is the one move of a turn; it ends the turn.
func (g *state) move(s, from, to, n int) {
	g.Armies[from] -= n
	g.Armies[to] = min(maxArmies, g.Armies[to]+n)
	g.Moved = []int{from, to, n}
	g.say(fmt.Sprintf("%s moved %s from %s to %s.", table.Name(s), plural(n, "army", "armies"), Regions[from].Name, Regions[to].Name))
	g.end()
}

// end closes the turn of the seat on turn. The next seat in play that holds the goal's whole isles at the start
// of its turn wins; after the last seat of the last tide the game ends; else the next seat begins.
func (g *state) end() {
	s := g.Turn
	next, tide := s, false
	for {
		next = (next + 1) % len(g.Ps)
		if next <= s {
			if g.Round >= lengths[g.Length].Rounds {
				tide = true
			} else {
				g.Round++
			}
			s = -1 // a wrap counts once
		}
		if g.inPlay(next) {
			break
		}
	}
	if g.islesOf(next) >= lengths[g.Length].Goal {
		g.Turn = next
		g.Placed = make([]int, N)
		g.finish("isles")
		return
	}
	if tide {
		g.finish("tide")
		return
	}
	g.beginTurn(next)
}

// rank orders the seats: in play first, then by regions, then by armies.
func (g *state) rank() []int {
	r := make([]int, len(g.Ps))
	for i := range r {
		r[i] = i
	}
	slices.SortStableFunc(r, func(a, b int) int { return g.score(b) - g.score(a) })
	return r
}

func (g *state) score(s int) int {
	if !g.inPlay(s) {
		return 0
	}
	if g.Phase == phOver && g.Why == "isles" && g.Won == s {
		return 1 << 30
	}
	return (g.regionsOf(s)+1)*100000 + g.armiesOf(s)
}

func (g *state) finish(why string) {
	g.Phase = phOver
	g.Fight = nil
	g.Left = 0
	g.Why = why
	if why == "isles" {
		g.Won = g.Turn
	}
	r := g.rank()
	if why != "isles" {
		g.Won = r[0]
		g.Tie = len(r) > 1 && g.score(r[0]) == g.score(r[1])
	}
	switch {
	case why == "last":
		g.say(table.Name(g.Won) + " holds every region left and wins.")
	case why == "isles":
		g.say(fmt.Sprintf("%s holds %d whole isles and wins.", table.Name(g.Won), g.islesOf(g.Won)))
	case g.Tie:
		g.say("The last tide. The top seats hold as many regions and armies: a tie.")
	default:
		g.say(fmt.Sprintf("The last tide. %s holds the most regions and wins.", table.Name(g.Won)))
	}
}

// ---- actions ----

type placeAct struct {
	At int `json:"at"`
	N  int `json:"n"`
}

type attackAct struct {
	From int `json:"from"`
	To   int `json:"to"`
	Dice int `json:"dice"`
}

type moveAct struct {
	From int `json:"from"`
	To   int `json:"to"`
	N    int `json:"n"`
}

type action struct {
	Place  *placeAct  `json:"place"`
	Attack *attackAct `json:"attack"`
	Throw  *[]int     `json:"throw"`
	Move   *moveAct   `json:"move"`
	End    bool       `json:"end"`
}

// Outcome tells the room whether the game is over and who won it (kit.Ender). A tablet seat (2, 3) that wins
// counts for neither device.
func (g *state) Outcome() (bool, int) {
	if g.Phase != phOver {
		return false, -1
	}
	if g.Tie {
		return true, -1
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

// ActFor does one action of device seat dev. At one tablet the action belongs to the seat the game waits for;
// in a linked game only to the device's own seat.
func (g *state) ActFor(dev int, raw json.RawMessage) error {
	if dev < 0 || dev >= g.Seats() {
		return kit.Errorf("no such seat")
	}
	var a action
	if err := kit.Decode(raw, &a); err != nil {
		return kit.Errorf("unknown action")
	}
	count := 0
	for _, set := range []bool{a.Place != nil, a.Attack != nil, a.Throw != nil, a.Move != nil, a.End} {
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
	switch {
	case g.Mode == modeLinked && s != dev:
		return kit.Errorf("wait for the other player")
	case g.Ps[s].Tablet:
		return kit.Errorf("wait for the tablet")
	}
	if err := g.act(s, a); err != nil {
		return err
	}
	g.Moves = min(g.Moves+1, maxMoves)
	return nil
}

// act checks and does one action of seat s, the seat the game waits for.
func (g *state) act(s int, a action) error {
	own := s == g.Turn && g.Fight == nil
	if g.Fight != nil && a.Throw == nil {
		return kit.Errorf("type the throw first")
	}
	switch {
	case a.Place != nil:
		p := *a.Place
		switch {
		case !own || g.Phase != phPlace:
			return kit.Errorf("not the time to place armies")
		case !region(p.At) || g.Owner[p.At] != s:
			return kit.Errorf("place armies on your own regions")
		case p.N < 1 || p.N > g.Left:
			return kit.Errorf("place 1 to %d armies", g.Left)
		case p.N > g.room(p.At):
			if g.room(p.At) == 0 {
				return kit.Errorf("%s holds at most %d armies: it is full", Regions[p.At].Name, maxArmies)
			}
			return kit.Errorf("%s holds at most %d armies: it can take %s", Regions[p.At].Name, maxArmies,
				plural(g.room(p.At), "more army", "more armies"))
		}
		g.place(s, p.At, p.N)
	case a.Attack != nil:
		at := *a.Attack
		switch {
		case !own || g.Phase != phAttack:
			return kit.Errorf("not the time to attack")
		case !region(at.From) || g.Owner[at.From] != s:
			return kit.Errorf("attack from your own region")
		case !region(at.To) || !IsNb(at.From, at.To):
			return kit.Errorf("attack a neighbour")
		case g.Owner[at.To] == s:
			return kit.Errorf("that region is yours")
		case at.Dice < 1 || at.Dice > MaxAttack || at.Dice > g.Armies[at.From]-1:
			return kit.Errorf("throw 1 to %d dice and keep one army at home", min(MaxAttack, g.Armies[at.From]-1))
		}
		g.attack(s, at.From, at.To, at.Dice)
	case a.Throw != nil:
		f := g.Fight
		d := *a.Throw
		switch {
		case f == nil:
			return kit.Errorf("no battle waits for dice")
		case len(f.Att) < f.A:
			if !dice(d, f.A) {
				return kit.Errorf("type %s from 1 to 6", plural(f.A, "die", "dice"))
			}
			f.Att = slices.Clone(d)
			if g.rolls(g.Owner[f.To]) {
				g.resolve(f.Att, g.roll(f.D))
			}
		default:
			if !dice(d, f.D) {
				return kit.Errorf("type %s from 1 to 6", plural(f.D, "die", "dice"))
			}
			g.resolve(f.Att, slices.Clone(d))
		}
	case a.Move != nil:
		m := *a.Move
		switch {
		case !own || g.Phase != phAttack:
			return kit.Errorf("move after placing, before the end of your turn")
		case !g.joined(s, m.From, m.To):
			return kit.Errorf("move along a chain of your own regions")
		case m.N < 1 || m.N > g.Armies[m.From]-1:
			return kit.Errorf("move 1 to %d armies and keep one", g.Armies[m.From]-1)
		}
		g.move(s, m.From, m.To, m.N)
	default: // end
		if !own || g.Phase != phAttack {
			return kit.Errorf("place your armies first")
		}
		g.say(table.Name(s) + " ends the turn.")
		g.end()
	}
	return nil
}

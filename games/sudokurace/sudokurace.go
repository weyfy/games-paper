// Package sudokurace is a race on one sudoku. Both players get the same puzzle; each fills a grid of their own.
// A player sees only how many cells the other has filled, never which numbers. The first correct grid wins.
//
// Two ways to play: against the tablet, or linked, where a game room (room/) makes the puzzle and gives each
// of two tablets its own seat (kit.Seated). The tablet does not solve on screen: it fills one cell at a steady
// pace (three levels), counted on a clock that runs only while the game is open (kit.Clocked).
// The puzzles come from the sudoku package: its generator and solver, unchanged.
package sudokurace

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"time"

	"gamespaper/games/sudoku"
	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "sudokurace", Title: "Sudoku race",
		Blurb: "Race to fill one sudoku first. Against the tablet or two tablets.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

const (
	levels     = 3
	maxWin     = 1_000_000
	maxElapsed = int64(100 * 24 * time.Hour / time.Millisecond) // a saved clock above this is broken
)

// Givens per puzzle level, as in the sudoku game.
var givens = map[string]int{"easy": 38, "medium": 30, "hard": 24}

// The tablet's time for one cell: by its level, times a factor for the puzzle level (easy 0.7, hard 1.4).
// A medium puzzle has about 51 cells to fill: level 1 takes about 30 minutes, level 2 19, level 3 11.
var (
	cellMs = [levels + 1]int64{0, 35_000, 22_000, 13_000}
	factor = map[string]int64{"easy": 7, "medium": 10, "hard": 14} // tenths
)

type state struct {
	Mode    string        `json:"mode"`    // "tablet" or "linked"
	Level   string        `json:"level"`   // the puzzle: easy, medium, hard
	Pace    int           `json:"pace"`    // the tablet's level 1..3; 0 in a linked game
	Givens  [81]int8      `json:"givens"`  // the puzzle; 0 = a cell to fill
	Cells   [2][81]int8   `json:"cells"`   // each seat's numbers; 0 = empty
	Notes   [2][81]uint16 `json:"notes"`   // each seat's notes: bit n = note n (1..9)
	Elapsed int64         `json:"elapsed"` // against the tablet: ms of open-game time, up to the last pause
	Winner  int           `json:"winner"`  // the seat that won this race (1: the tablet); -1 while it runs
	Wins    [2]int        `json:"wins"`    // races won
	Next    [2]bool       `json:"next"`    // ready for the next race
	Round   int           `json:"round"`
	sol     [81]int8
	rnd     *rand.Rand
	running bool      // the clock runs: the game is open
	started time.Time // when it last started to run
	now     func() time.Time
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Mode  string `json:"mode"`
		Level string `json:"level"`
		Pace  int    `json:"pace"`
	}{Mode: "tablet", Level: "easy", Pace: 2}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if o.Mode == "linked" {
		o.Pace = 0
	}
	g := &state{Mode: o.Mode, Level: o.Level, Pace: o.Pace, rnd: rnd, now: time.Now}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	// A new game starts on an open page: the clock runs (a loaded game starts paused).
	g.running, g.started = true, g.now()
	g.newRace()
	return g, nil
}

func (g *state) checkSettings() error {
	_, ok := givens[g.Level]
	if !ok || (g.Mode != "tablet" && g.Mode != "linked") || (g.Mode == "tablet" && (g.Pace < 1 || g.Pace > levels)) ||
		(g.Mode == "linked" && g.Pace != 0) {
		return kit.Errorf("bad settings")
	}
	return nil
}

func (g *state) newRace() {
	g.Givens, g.sol = sudoku.Generate(g.rnd, givens[g.Level])
	g.Cells, g.Notes = [2][81]int8{}, [2][81]uint16{}
	g.Winner, g.Next, g.Elapsed = -1, [2]bool{}, 0
	g.started = g.now()
	g.Round++
}

// saved is a save as read: slices, so a cell too many or too few is an error, not dropped or zero.
type saved struct {
	Mode    string     `json:"mode"`
	Level   string     `json:"level"`
	Pace    int        `json:"pace"`
	Givens  []int8     `json:"givens"`
	Cells   [][]int8   `json:"cells"`
	Notes   [][]uint16 `json:"notes"`
	Elapsed int64      `json:"elapsed"`
	Winner  int        `json:"winner"`
	Wins    []int      `json:"wins"`
	Next    []bool     `json:"next"`
	Round   int        `json:"round"`
}

func load(data []byte) (kit.Game, error) {
	var s saved
	if err := kit.Decode(data, &s); err != nil {
		return nil, err
	}
	bad := kit.Errorf("bad save")
	if len(s.Givens) != 81 || len(s.Cells) != 2 || len(s.Notes) != 2 || len(s.Wins) != 2 || len(s.Next) != 2 {
		return nil, bad
	}
	g := &state{Mode: s.Mode, Level: s.Level, Pace: s.Pace, Elapsed: s.Elapsed, Winner: s.Winner, Round: s.Round, now: time.Now}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	copy(g.Givens[:], s.Givens)
	for k := range 2 {
		if len(s.Cells[k]) != 81 || len(s.Notes[k]) != 81 {
			return nil, bad
		}
		copy(g.Cells[k][:], s.Cells[k])
		copy(g.Notes[k][:], s.Notes[k])
		g.Wins[k], g.Next[k] = s.Wins[k], s.Next[k]
		if g.Wins[k] < 0 || g.Wins[k] > maxWin {
			return nil, bad
		}
	}
	if g.Round < 1 || g.Round > maxWin || g.Elapsed < 0 || g.Elapsed > maxElapsed || g.Winner < -1 || g.Winner > 1 ||
		(g.Winner < 0 && (g.Next[0] || g.Next[1])) {
		return nil, bad
	}
	for i := range 81 {
		if g.Givens[i] < 0 || g.Givens[i] > 9 {
			return nil, bad
		}
		for k := range 2 {
			c, n := g.Cells[k][i], g.Notes[k][i]
			if c < 0 || c > 9 || n&^0x3fe != 0 || (g.Givens[i] != 0 && (c != 0 || n != 0)) ||
				(k == 1 && g.Mode == "tablet" && (c != 0 || n != 0)) {
				return nil, bad
			}
		}
	}
	// The solver's work is bounded: one search for at most two solutions.
	sol, n := sudoku.Solve(g.Givens, 2)
	if n != 1 {
		return nil, kit.Errorf("the puzzle has no single solution")
	}
	g.sol = sol
	if g.Winner >= 0 && !(g.Mode == "tablet" && g.Winner == 1) && !g.solved(g.Winner) {
		return nil, bad
	}
	g.rnd = kit.Rand(uint64(g.Round), uint64(time.Now().UnixNano()))
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// Outcome tells the room whether the race is over and who won it (kit.Ender).
func (g *state) Outcome() (bool, int) { return g.Winner >= 0, g.Winner }

func (g *state) Seats() int {
	if g.Mode == "linked" {
		return 2
	}
	return 1
}

// ---- The tablet's clock ----

// Pause stops the clock: the player left the game, or the rules cover it.
func (g *state) Pause() {
	g.Elapsed = g.elapsed()
	g.running = false
}

// Resume starts the clock when the game opens.
func (g *state) Resume() {
	if !g.running {
		g.running, g.started = true, g.now()
	}
}

// elapsed: ms of open-game time in this race; the clock stops at the end of the race.
func (g *state) elapsed() int64 {
	e := g.Elapsed
	if g.running && g.Winner < 0 && g.Mode == "tablet" {
		e += max(g.now().Sub(g.started).Milliseconds(), 0)
	}
	return min(e, maxElapsed)
}

// pace: the tablet's ms for one cell.
func (g *state) pace() int64 { return cellMs[g.Pace] * factor[g.Level] / 10 }

// empty: the cells to fill.
func (g *state) empty() int {
	n := 0
	for _, x := range g.Givens {
		if x == 0 {
			n++
		}
	}
	return n
}

// tabletDone: the cells the tablet has filled by now.
func (g *state) tabletDone() int {
	if g.Mode != "tablet" {
		return 0
	}
	return int(min(g.elapsed()/g.pace(), int64(g.empty())))
}

// settle ends the race when the tablet has filled its grid. The clock stops there.
func (g *state) settle() {
	if g.Mode == "tablet" && g.Winner < 0 && g.tabletDone() >= g.empty() {
		g.Elapsed = g.elapsed()
		g.Winner = 1
		g.Wins[1]++
	}
}

// filled: the cells seat k has filled; the tablet's are counted by its clock.
func (g *state) filled(k int) int {
	if k == 1 && g.Mode == "tablet" {
		return g.tabletDone()
	}
	n := 0
	for i, x := range g.Cells[k] {
		if x != 0 && g.Givens[i] == 0 {
			n++
		}
	}
	return n
}

// value: the number in cell i of seat k's grid.
func (g *state) value(k, i int) int8 {
	if g.Givens[i] != 0 {
		return g.Givens[i]
	}
	return g.Cells[k][i]
}

func (g *state) solved(k int) bool {
	for i := range 81 {
		if g.value(k, i) != g.sol[i] {
			return false
		}
	}
	return true
}

func peers(i, j int) bool {
	return i != j && (i/9 == j/9 || i%9 == j%9 || box(i) == box(j))
}

func box(i int) int { return (i/27)*3 + (i%9)/3 }

// ---- Actions ----

type cellAct struct {
	I int `json:"i"`
	N int `json:"n"`
}

func (g *state) Act(raw json.RawMessage) error { return g.ActFor(0, raw) }

func (g *state) ActFor(seat int, raw json.RawMessage) error {
	if seat < 0 || seat >= g.Seats() {
		return kit.Errorf("no such seat")
	}
	var a struct {
		Set  *cellAct `json:"set"`  // N 0 erases
		Note *cellAct `json:"note"` // toggles note N
		Next bool     `json:"next"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return kit.Errorf("unknown action")
	}
	n := 0
	for _, set := range []bool{a.Set != nil, a.Note != nil, a.Next} {
		if set {
			n++
		}
	}
	if n != 1 {
		return kit.Errorf("unknown action")
	}
	if a.Next {
		if g.Winner < 0 {
			return kit.Errorf("the race is not over")
		}
		g.Next[seat] = true
		if g.Mode == "tablet" || (g.Next[0] && g.Next[1]) {
			g.newRace()
		}
		return nil
	}
	p := a.Set
	if p == nil {
		p = a.Note
	}
	if p.I < 0 || p.I > 80 || p.N < 0 || p.N > 9 {
		return kit.Errorf("no such cell or number")
	}
	g.settle()
	if g.Winner >= 0 {
		return kit.Errorf("the race is over")
	}
	if g.Givens[p.I] != 0 {
		return kit.Errorf("that number is given")
	}
	c, nt := &g.Cells[seat], &g.Notes[seat]
	if a.Set != nil {
		c[p.I] = int8(p.N)
		nt[p.I] = 0
		if p.N != 0 { // the number goes out of the notes in its row, column and box
			for j := range 81 {
				if peers(p.I, j) {
					nt[j] &^= 1 << p.N
				}
			}
		}
		if g.solved(seat) {
			g.Elapsed = g.elapsed()
			g.Winner = seat
			g.Wins[seat]++
		}
		return nil
	}
	if p.N == 0 || c[p.I] != 0 {
		return kit.Errorf("notes go in empty cells")
	}
	nt[p.I] ^= 1 << p.N
	return nil
}

// Think: against the tablet, its next filled cell, when the clock reaches it. The wait is cancelled when the
// player acts or leaves, and starts again from the clock, so the pace stays the same.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.Winner >= 0 || !g.running {
		return nil
	}
	wait := time.Duration(int64(g.tabletDone()+1)*g.pace()-g.elapsed()) * time.Millisecond
	round := g.Round
	return func(ctx context.Context) func() {
		if wait > 0 {
			t := time.NewTimer(wait)
			defer t.Stop()
			select {
			case <-t.C:
			case <-ctx.Done():
				return nil
			}
		}
		return func() {
			if g.Round == round {
				g.settle()
			}
		}
	}
}

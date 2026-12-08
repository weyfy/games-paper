// Package racetrack is Racetrack, the folk game of racing cars on dot paper. A car has a speed of (dx, dy) dots
// a move. Each move changes each part by -1, 0 or +1, so the car can go to one of nine dots: the rings on the
// screen. A line that leaves the track is a crash: the car stops on the last dot of its line on the track, its
// speed back to 0, and it misses the next two moves. The first car on a flag dot wins; alone it is the fewest moves, a record
// for each track. Against the tablet and on two tablets both cars pick, then both move: the picks show only
// when both are in.
package racetrack

import (
	"context"
	_ "embed"
	"encoding/json"
	"math/rand/v2"
	"time"

	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "racetrack", Title: "Racetrack",
		Blurb: "Steer a car on dot paper: speed up, brake, reach the flag.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

//go:embed rules.md
var Rules string

const (
	MaxMoves = 80 // a race ends after so many moves (no car finished: no winner)
	levels   = 3
	maxWin   = 1_000_000
)

// pause before the tablet's pick counts, so a fast answer does not look like a jump.
var pause = 400 * time.Millisecond

// step: where a car stood after a move, and whether that move crashed.
type step struct {
	At    pt
	Crash bool
}

// car is worked out from the picks; the save holds only the picks and the count of moves.
type car struct {
	P, V  pt
	Done  bool // on the flag
	K, N  int  // the part of the last line driven before the flag
	Path  []step
	Crash int
	Wait  int // moves the car still misses after a crash
}

type state struct {
	Mode  string    `json:"mode"`  // "alone", "tablet" or "linked"
	Level int       `json:"level"` // 1..3 against the tablet, else 0
	Track string    `json:"track"` // "t1" .. "t6" or a day "dYYYYMMDD"
	Moves int       `json:"moves"` // moves of the race, the missed ones too
	Picks [2]string `json:"picks"` // a digit 0..8 for each move a car drove
	In    [2]bool   `json:"in"`    // this move's pick is in (the move waits for the other car)
	Pick  [2]int    `json:"pick"`  // that pick
	Seed  uint64    `json:"seed"`  // the tablet's chance
	Again [2]bool   `json:"again"`
	Wins  [2]int    `json:"wins"`
	Games int       `json:"games"`
	trk   *Track
	cars  [2]car
	best  int // the fewest moves of the track: 0 not worked out yet, -1 not found
	rnd   *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Mode  string `json:"mode"`
		Level int    `json:"level"`
		Track string `json:"track"`
	}{Mode: "alone", Track: "t1"}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if o.Mode == "tablet" && o.Level == 0 {
		o.Mode = "alone" // "Against the tablet" with level "Alone": the record game
	}
	if o.Mode != "tablet" {
		o.Level = 0
	}
	if o.Track == "today" {
		o.Track = TodayID()
	}
	g := &state{Mode: o.Mode, Level: o.Level, Track: o.Track, rnd: rnd}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	t, err := trackOf(g.Track)
	if err != nil {
		return nil, err
	}
	g.trk = t
	g.begin()
	return g, nil
}

func (g *state) checkSettings() error {
	switch {
	case g.Mode == "tablet" && g.Level >= 1 && g.Level <= levels:
	case (g.Mode == "alone" || g.Mode == "linked") && g.Level == 0:
	default:
		return kit.Errorf("bad settings")
	}
	return nil
}

func (g *state) begin() {
	g.Seed = g.rnd.Uint64()
	g.Moves, g.Picks, g.In, g.Pick, g.Again = 0, [2]string{}, [2]bool{}, [2]int{}, [2]bool{}
	g.replay()
}

// players: the cars on the track.
func (g *state) players() int {
	if g.Mode == "alone" {
		return 1
	}
	return 2
}

func (g *state) moves() int { return g.Moves }

// needs: the car of seat s picks this move (it is in the race and does not wait after a crash).
func (g *state) needs(s int) bool { return s < g.players() && g.cars[s].Wait == 0 }

// replay drives the cars from the start through the moves and picks of the save. It tells whether the save is
// a race the game can reach: every pick used, no move after the end, no move in which no car picks.
func (g *state) replay() bool {
	g.cars = [2]car{}
	used := [2]int{}
	for s := range g.players() {
		g.cars[s] = car{P: g.trk.Start, Path: []step{{At: g.trk.Start}}}
	}
	ok, total := true, g.Moves
	for g.Moves = 0; g.Moves < total; {
		if g.over() || !(g.needs(0) || g.needs(1)) {
			return false
		}
		for s := range g.players() {
			if g.cars[s].Wait > 0 {
				g.cars[s].Wait--
				continue
			}
			if used[s] >= len(g.Picks[s]) {
				return false
			}
			g.cars[s].move(g.trk, int(g.Picks[s][used[s]]-'0'))
			used[s]++
		}
		g.Moves++
		g.skip()
	}
	for s := range 2 {
		ok = ok && used[s] == len(g.Picks[s])
	}
	return ok && g.Moves == total
}

// skip: while no car can pick (alone after a crash, or both cars waiting), the missed moves go by.
func (g *state) skip() {
	for !g.over() && !g.needs(0) && !g.needs(1) {
		for s := range g.players() {
			g.cars[s].Wait--
		}
		g.Moves++
	}
}

// Penalty: the moves a car misses after a crash.
const Penalty = 2

func (c *car) move(t *Track, pick int) {
	c.V = c.V.add(acc(pick))
	end, crash, fin, k, n := t.drive(c.P, c.V)
	c.P = end
	if crash {
		c.V = pt{}
		c.Crash++
		c.Wait = Penalty
	}
	if fin {
		c.Done, c.K, c.N = true, k, n
	}
	c.Path = append(c.Path, step{end, crash})
}

func (g *state) over() bool {
	return g.cars[0].Done || (g.players() == 2 && g.cars[1].Done) || g.Moves >= MaxMoves
}

// winner: the car on the flag; both there in the same move: the one that needed less of its line; -1 a draw.
func (g *state) winner() int {
	a, b := g.cars[0], g.cars[1]
	switch {
	case a.Done && b.Done:
		return kit.Lead(b.K*a.N, a.K*b.N)
	case a.Done:
		return 0
	case b.Done:
		return 1
	}
	return -1
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	t, err := trackOf(g.Track)
	if err != nil {
		return nil, kit.Errorf("bad save")
	}
	g.trk = t
	bad := g.Games < 0 || g.Games > maxWin || g.Moves < 0 || g.Moves > MaxMoves
	for s := range 2 {
		for _, c := range []byte(g.Picks[s]) {
			bad = bad || c < '0' || c > '8'
		}
		active := s < g.players()
		bad = bad || len(g.Picks[s]) > MaxMoves || g.Wins[s] < 0 || g.Wins[s] > maxWin || g.Pick[s] < 0 || g.Pick[s] > 8 ||
			(!g.In[s] && g.Pick[s] != 0) || (!active && (g.Picks[s] != "" || g.In[s] || g.Again[s] || g.Wins[s] != 0))
	}
	if bad || !g.replay() {
		return nil, kit.Errorf("bad save")
	}
	// A pick is in only for a car that picks this move, and never for all of them: then the move is driven.
	all := true
	for s := range 2 {
		bad = bad || (g.In[s] && (!g.needs(s) || g.over())) || (g.Again[s] && !g.over())
		all = all && (g.In[s] || !g.needs(s))
	}
	if bad || (all && !g.over()) {
		return nil, kit.Errorf("bad save")
	}
	g.rnd = kit.Rand(g.Seed, uint64(g.Games)<<8|uint64(g.Moves))
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) Seats() int {
	if g.Mode == "linked" {
		return 2
	}
	return 1
}

// Outcome tells the room whether the game is over and who won it (kit.Ender).
func (g *state) Outcome() (bool, int) {
	if g.Mode != "linked" || !g.over() {
		return false, -1
	}
	return true, g.winner()
}

func (g *state) Act(raw json.RawMessage) error { return g.ActFor(0, raw) }

func (g *state) ActFor(seat int, raw json.RawMessage) error {
	if seat < 0 || seat >= g.Seats() {
		return kit.Errorf("no such seat")
	}
	var a struct {
		Pick *struct {
			DX int `json:"dx"`
			DY int `json:"dy"`
		} `json:"pick"`
		Again bool `json:"again"`
	}
	if err := kit.Decode(raw, &a); err != nil || (a.Pick != nil) == a.Again {
		return kit.Errorf("unknown action")
	}
	if a.Again {
		if !g.over() {
			return kit.Errorf("the race is on")
		}
		if g.Again[seat] {
			return kit.Errorf("you asked already")
		}
		g.Again[seat] = true
		if g.Mode == "linked" && !(g.Again[0] && g.Again[1]) {
			return nil
		}
		g.Games = min(g.Games+1, maxWin)
		g.begin()
		return nil
	}
	if a.Pick.DX < -1 || a.Pick.DX > 1 || a.Pick.DY < -1 || a.Pick.DY > 1 {
		return kit.Errorf("a ring is one dot from the next point")
	}
	return g.pick(seat, (a.Pick.DX+1)*3+a.Pick.DY+1)
}

// pick takes a car's change of speed; when every car that drives this move picked, all of them move.
func (g *state) pick(seat, p int) error {
	if g.over() {
		return kit.Errorf("the race is over")
	}
	if g.cars[seat].Wait > 0 {
		return kit.Errorf("your car waits after its crash")
	}
	if g.In[seat] {
		return kit.Errorf("you picked this move")
	}
	g.In[seat], g.Pick[seat] = true, p
	for s := range g.players() {
		if g.needs(s) && !g.In[s] {
			return nil
		}
	}
	for s := range g.players() {
		if g.cars[s].Wait > 0 {
			g.cars[s].Wait--
			continue
		}
		g.Picks[s] += string(rune('0' + g.Pick[s]))
		g.cars[s].move(g.trk, g.Pick[s])
	}
	g.Moves++
	g.In, g.Pick = [2]bool{}, [2]int{}
	g.skip()
	if g.over() && g.Mode == "tablet" {
		if w := g.winner(); w >= 0 {
			g.Wins[w] = min(g.Wins[w]+1, maxWin)
		}
	}
	return nil
}

// Think: against the tablet it picks for its car from the place and speed at the start of the move (think.go).
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.over() || g.In[1] || !g.needs(1) {
		return nil
	}
	t, c, level, moves := g.trk, g.cars[1], g.Level, g.moves()
	r := kit.Rand(g.Seed^0x5eed, uint64(g.Games)<<8|uint64(moves))
	return func(ctx context.Context) func() {
		start := time.Now()
		p, _ := choose(t, c.P, c.V, level, r)
		if wait := pause - time.Since(start); wait > 0 {
			tm := time.NewTimer(wait)
			defer tm.Stop()
			select {
			case <-tm.C:
			case <-ctx.Done():
				return nil
			}
		}
		return func() {
			if g.moves() != moves || g.In[1] || g.over() || !g.needs(1) {
				return
			}
			_ = g.pick(1, p)
		}
	}
}

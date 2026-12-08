// Package dicesheets is Dice sheets, a roll-and-write game of this app's own design. Each round three dice roll
// once for every player. Each player writes one of the three numbers in a free cell of an own sheet of 4 x 4
// cells; ink is final. After 16 rounds the sheet is full, and every row and every column scores its best
// pattern: a pair, a run of three, three alike, a run of four or four alike (score.go). Alone the
// total is a record. Against the tablet or on two tablets both write from the same roll at the same time, the
// sheets show at the end, and the higher total wins. On two tablets the tablet rolls (the room).
package dicesheets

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
	return kit.Def{ID: "dicesheets", Title: "Dice sheets",
		Blurb: "One roll for all: write a number, fill your sheet, score the lines.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

//go:embed rules.md
var Rules string

const (
	Cells  = 16
	Rounds = Cells
	levels = 3
	maxWin = 1_000_000
)

// pause before the tablet's number shows, so a fast answer does not look like a jump.
var pause = 400 * time.Millisecond

type state struct {
	Mode  string        `json:"mode"`  // "alone", "tablet" or "linked"
	Level int           `json:"level"` // 1..3 against the tablet, else 0
	Seed  uint64        `json:"seed"`  // the rolls of this game come from it, round by round
	Round int           `json:"round"` // rounds written by every player, 0..16
	Sheet [2][Cells]int `json:"sheet"` // 0 free, else the number written
	In    [2]bool       `json:"in"`    // this round's number is written (the round goes on while one is missing)
	Again [2]bool       `json:"again"`
	Wins  [2]int        `json:"wins"`
	Games int           `json:"games"`
	rnd   *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Mode  string `json:"mode"`
		Level int    `json:"level"`
	}{Mode: "alone"}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if o.Mode == "tablet" && o.Level == 0 {
		o.Mode = "alone" // "Against the tablet" with level "Alone": the record game
	}
	if o.Mode != "tablet" {
		o.Level = 0
	}
	g := &state{Mode: o.Mode, Level: o.Level, rnd: rnd}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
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
	g.Seed, g.Round = g.rnd.Uint64(), 0
	g.Sheet, g.In, g.Again = [2][Cells]int{}, [2]bool{}, [2]bool{}
}

// players: the sheets in play.
func (g *state) players() int {
	if g.Mode == "alone" {
		return 1
	}
	return 2
}

// Dice is the roll of the round: the same for every player, and the same after a load.
func (g *state) Dice() [3]int {
	if g.over() {
		return [3]int{}
	}
	r := kit.Rand(g.Seed, uint64(g.Round)+1)
	return roll3(r)
}

func (g *state) over() bool { return g.Round >= Rounds }

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	bad := g.Round < 0 || g.Round > Rounds || g.Games < 0 || g.Games > maxWin
	for s := range 2 {
		used := 0
		for _, n := range g.Sheet[s] {
			bad = bad || n < 0 || n > 6
			if n != 0 {
				used++
			}
		}
		in := g.In[s]
		want := g.Round
		if in {
			want++
		}
		active := s < g.players()
		bad = bad || g.Wins[s] < 0 || g.Wins[s] > maxWin ||
			(active && used != want) || (!active && (used != 0 || in || g.Again[s] || g.Wins[s] != 0)) ||
			(in && g.over()) || (g.Again[s] && !g.over())
	}
	// A round with every number in is written at once: both In true can not be saved.
	bad = bad || (g.In[0] && (g.players() == 1 || g.In[1]))
	if bad {
		return nil, kit.Errorf("bad save")
	}
	g.rnd = kit.Rand(g.Seed, uint64(g.Games)<<8|uint64(g.Round))
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) Seats() int {
	if g.Mode == "linked" {
		return 2
	}
	return 1
}

func (g *state) winner() int { return kit.Lead(total(&g.Sheet[0]), total(&g.Sheet[1])) }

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
		Write *struct {
			Cell int `json:"cell"`
			N    int `json:"n"`
		} `json:"write"`
		Again bool `json:"again"`
	}
	if err := kit.Decode(raw, &a); err != nil || (a.Write != nil) == a.Again {
		return kit.Errorf("unknown action")
	}
	if a.Again {
		if !g.over() {
			return kit.Errorf("the sheet is not full")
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
	return g.write(seat, a.Write.Cell, a.Write.N)
}

// write puts n in a free cell of seat's sheet; when every player wrote, the next round rolls.
func (g *state) write(seat, cell, n int) error {
	if g.over() {
		return kit.Errorf("the sheet is full")
	}
	if g.In[seat] {
		return kit.Errorf("you wrote this round")
	}
	if cell < 0 || cell >= Cells || g.Sheet[seat][cell] != 0 {
		return kit.Errorf("that cell is not free")
	}
	d := g.Dice()
	if n != d[0] && n != d[1] && n != d[2] {
		return kit.Errorf("that number is not on the dice")
	}
	g.Sheet[seat][cell] = n
	g.In[seat] = true
	for s := range g.players() {
		if !g.In[s] {
			return nil
		}
	}
	g.In = [2]bool{}
	g.Round++
	if g.over() && g.Mode == "tablet" {
		if w := g.winner(); w >= 0 {
			g.Wins[w] = min(g.Wins[w]+1, maxWin)
		}
	}
	return nil
}

// Think: against the tablet it writes its number of the round on its own sheet (think.go).
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.over() || g.In[1] {
		return nil
	}
	sheet, dice, level, round := g.Sheet[1], g.Dice(), g.Level, g.Round
	r := kit.Rand(g.Seed^0x5eed, uint64(g.Games)<<8|uint64(round))
	return func(ctx context.Context) func() {
		start := time.Now()
		m, _ := choose(sheet, dice, level, r)
		if wait := pause - time.Since(start); wait > 0 {
			t := time.NewTimer(wait)
			defer t.Stop()
			select {
			case <-t.C:
			case <-ctx.Done():
				return nil
			}
		}
		return func() {
			if g.Round != round || g.In[1] || g.Sheet[1] != sheet {
				return
			}
			_ = g.write(1, m.cell, m.n)
		}
	}
}

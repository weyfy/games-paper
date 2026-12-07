// Package dots is dots and boxes: players take turns to draw one line between two neighbouring dots. Who closes
// a box owns it and draws again. When every line is drawn, more boxes win. Two players, or one against the tablet.
package dots

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strconv"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/duo"
)

// Def lists the game.
func Def() kit.Def {
	return duo.Def(kit.Def{ID: "dots", Title: "Dots and boxes", Blurb: "Close the most boxes. Against the tablet, a friend or two tablets.",
		New: newGame, Load: load}, link)
}

const levels = 3

type state struct {
	Size  int    `json:"size"` // boxes per side: 3 to 6
	Mode  string `json:"mode"` // "tablet" or "two"
	Level int    `json:"level"`
	Human int    `json:"human"` // 1 or 2; 1 moves first
	Lines []int  `json:"lines"` // line numbers in the order drawn
	// Derived on load and with each line.
	drawn []int8 // per line: 0, or the player who drew it
	box   []int8 // per box: 0, or its owner
	turn  int8
	rnd   *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Size  int    `json:"size"`
		Mode  string `json:"mode"`
		Level int    `json:"level"`
		Human int    `json:"human"`
	}{Size: 4, Mode: "tablet", Level: 2, Human: 1}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Size: o.Size, Mode: o.Mode, Level: o.Level, Human: o.Human, Lines: []int{}, rnd: rnd}
	if err := g.check(); err != nil {
		return nil, err
	}
	g.reset()
	return g, nil
}

func (g *state) check() error {
	if g.Size < 3 || g.Size > 6 || (g.Mode != "tablet" && g.Mode != "two") || g.Level < 1 || g.Level > levels ||
		(g.Human != 1 && g.Human != 2) {
		return kit.Errorf("bad settings")
	}
	return nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.check(); err != nil {
		return nil, err
	}
	lines := g.Lines
	if len(lines) > g.nLines() {
		return nil, kit.Errorf("too many lines")
	}
	g.reset()
	for _, l := range lines {
		if l < 0 || l >= g.nLines() || g.drawn[l] != 0 {
			return nil, kit.Errorf("bad line")
		}
		g.draw(l)
	}
	g.rnd = kit.Rand(uint64(len(lines)), uint64(time.Now().UnixNano()))
	return g, nil
}

func (g *state) reset() {
	g.Lines = []int{}
	g.drawn = make([]int8, g.nLines())
	g.box = make([]int8, g.Size*g.Size)
	g.turn = 1
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// Lines: first the across lines, row r (0..n) and column c (0..n-1) at r*n+c; then the down lines,
// row r (0..n-1) and column c (0..n) at n*(n+1) + r*(n+1) + c.
func (g *state) nLines() int { return 2 * g.Size * (g.Size + 1) }

func (g *state) sides(b int) [4]int {
	n, r, c := g.Size, b/g.Size, b%g.Size
	h := n * (n + 1)
	return [4]int{r*n + c, (r+1)*n + c, h + r*(n+1) + c, h + r*(n+1) + c + 1}
}

// boxesOf lists the one or two boxes next to line l.
func (g *state) boxesOf(l int) []int {
	n := g.Size
	h := n * (n + 1)
	var bs []int
	if l < h {
		r, c := l/n, l%n
		if r > 0 {
			bs = append(bs, (r-1)*n+c)
		}
		if r < n {
			bs = append(bs, r*n+c)
		}
	} else {
		r, c := (l-h)/(n+1), (l-h)%(n+1)
		if c > 0 {
			bs = append(bs, r*n+c-1)
		}
		if c < n {
			bs = append(bs, r*n+c)
		}
	}
	return bs
}

func countSides(drawn []int8, s [4]int) int {
	k := 0
	for _, l := range s {
		if drawn[l] != 0 {
			k++
		}
	}
	return k
}

// draw adds line l for the player to move and reports how many boxes it closed.
func (g *state) draw(l int) int {
	g.drawn[l] = g.turn
	g.Lines = append(g.Lines, l)
	closed := 0
	for _, b := range g.boxesOf(l) {
		if countSides(g.drawn, g.sides(b)) == 4 {
			g.box[b] = g.turn
			closed++
		}
	}
	if closed == 0 {
		g.turn = 3 - g.turn
	}
	return closed
}

func (g *state) over() bool { return len(g.Lines) == g.nLines() }

func (g *state) humanToMove() bool { return g.Mode == "two" || int(g.turn) == g.Human }

func (g *state) score() [3]int {
	var s [3]int
	for _, o := range g.box {
		s[o]++
	}
	return s
}

func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Line *int `json:"line"`
		Undo bool `json:"undo"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	switch {
	case a.Undo:
		if len(g.Lines) == 0 {
			return kit.Errorf("nothing to undo")
		}
		g.undoOne()
		for g.Mode == "tablet" && len(g.Lines) > 0 && !g.humanToMove() {
			g.undoOne()
		}
	case a.Line != nil:
		l := *a.Line
		if g.over() {
			return kit.Errorf("the game is over")
		}
		if !g.humanToMove() {
			return kit.Errorf("wait for the tablet")
		}
		if l < 0 || l >= g.nLines() || g.drawn[l] != 0 {
			return kit.Errorf("this line is drawn already")
		}
		g.draw(l)
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

// undoOne replays every line but the last: the turn order depends on all of them.
func (g *state) undoOne() {
	lines := g.Lines[:len(g.Lines)-1]
	g.reset()
	for _, l := range lines {
		g.draw(l)
	}
}

// Think: the tablet draws its lines one at a time, with a short pause, so the player sees each.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.over() || g.humanToMove() {
		return nil
	}
	n, l := len(g.Lines), g.choose()
	return func(ctx context.Context) func() {
		select {
		case <-time.After(600 * time.Millisecond):
		case <-ctx.Done():
			return nil
		}
		return func() {
			if len(g.Lines) == n && !g.over() {
				g.draw(l)
			}
		}
	}
}

// choose picks the tablet's line.
// Level 1: takes a box one time in three, else a line that takes no box (the simple child of the strength test won 8 of 12).
// Level 2: takes every box; else a line that gives no box away; else any line.
// Level 3: as level 2, but when every line gives boxes away, it gives the fewest (it counts the chain).
func (g *state) choose() int {
	var free, safe, take []int
	for l, d := range g.drawn {
		if d != 0 {
			continue
		}
		free = append(free, l)
		gives, closes := false, false
		for _, b := range g.boxesOf(l) {
			switch countSides(g.drawn, g.sides(b)) {
			case 3:
				closes = true
			case 2:
				gives = true
			}
		}
		if closes {
			take = append(take, l)
		} else if !gives {
			safe = append(safe, l)
		}
	}
	pick := func(ls []int) int { return ls[g.rnd.IntN(len(ls))] }
	if g.Level == 1 {
		// A box only one time in three; else a line that takes no box, so a child gets its chances.
		if len(take) > 0 && g.rnd.IntN(3) == 0 {
			return pick(take)
		}
		if rest := slices.DeleteFunc(slices.Clone(free), func(l int) bool { return slices.Contains(take, l) }); len(rest) > 0 {
			return pick(rest)
		}
		return pick(free)
	}
	if len(take) > 0 {
		return pick(take)
	}
	if len(safe) > 0 {
		return pick(safe)
	}
	if g.Level == 2 {
		return pick(free)
	}
	best, cost := free[0], 1<<30
	for _, l := range free {
		if c := g.giveaway(l); c < cost {
			best, cost = l, c
		}
	}
	return best
}

// giveaway counts the boxes the other player can take in a row after line l.
func (g *state) giveaway(l int) int {
	drawn := append([]int8(nil), g.drawn...)
	drawn[l] = 1
	taken := 0
	for {
		found := false
		for b := range g.box {
			s := g.sides(b)
			if countSides(drawn, s) == 3 {
				for _, x := range s {
					drawn[x] = 1
				}
				taken++
				found = true
			}
		}
		if !found {
			return taken
		}
	}
}

type view struct {
	Size    int    `json:"size"`
	Drawn   []int8 `json:"drawn"`
	Boxes   []int8 `json:"boxes"`
	Score   [3]int `json:"score"`
	Turn    int8   `json:"turn"`
	Last    int    `json:"last"`
	Mode    string `json:"mode"`
	Level   int    `json:"level"`
	Human   int    `json:"human"`
	Over    bool   `json:"over"`
	CanUndo bool   `json:"canUndo"`
	Status  string `json:"status"`
}

func (g *state) View() any {
	v := view{Size: g.Size, Drawn: g.drawn, Boxes: g.box, Score: g.score(), Turn: g.turn, Last: -1, Mode: g.Mode,
		Level: g.Level, Human: g.Human, Over: g.over(), CanUndo: len(g.Lines) > 0}
	if len(g.Lines) > 0 {
		v.Last = g.Lines[len(g.Lines)-1]
	}
	name := func(p int8) string {
		if g.Mode == "tablet" {
			if int(p) == g.Human {
				return "You"
			}
			return "The tablet"
		}
		return [3]string{"", "Player 1", "Player 2"}[p]
	}
	s := v.Score
	won := func(p int8) string {
		verb := " wins, "
		if name(p) == "You" {
			verb = " win, "
		}
		return name(p) + verb + strconv.Itoa(s[p]) + " to " + strconv.Itoa(s[3-p]) + "."
	}
	switch {
	case v.Over && s[1] == s[2]:
		v.Status = "A draw."
	case v.Over && s[1] > s[2]:
		v.Status = won(1)
	case v.Over:
		v.Status = won(2)
	case g.Mode == "tablet" && !g.humanToMove():
		v.Status = "The tablet draws."
	case g.Mode == "tablet":
		v.Status = "Your turn: tap between two dots."
	default:
		v.Status = name(g.turn) + ": tap between two dots."
	}
	return v
}

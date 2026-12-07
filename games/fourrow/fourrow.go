// Package fourrow is four in a row on a board of 7 columns and 6 rows: drop a disc into a column; four of one
// colour in a line (across, down or slanted) wins. Two players on one tablet, or one player against the tablet.
// The tablet searches with negamax and alpha-beta pruning (own code), deeper at higher levels.
package fourrow

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/duo"
)

// Def lists the game.
func Def() kit.Def {
	return duo.Def(kit.Def{ID: "fourrow", Title: "Four in a row", Blurb: "Four in a line wins. Against the tablet, a friend or two tablets.",
		New: newGame, Load: load}, link)
}

const (
	W, H   = 7, 6
	levels = 5
)

// Board cells: 0 empty, 1 first player (black), 2 second player (white). Row 0 is the top.
type board [W * H]int8

type state struct {
	Mode  string `json:"mode"`  // "tablet" or "two"
	Level int    `json:"level"` // 1..5, only for "tablet"
	Human int    `json:"human"` // 1 or 2: the player's colour against the tablet (1 moves first)
	Moves []int  `json:"moves"` // columns, in order
	b     board
	rnd   *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Mode  string `json:"mode"`
		Level int    `json:"level"`
		Human int    `json:"human"`
	}{Mode: "tablet", Level: 3, Human: 1}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Mode: o.Mode, Level: o.Level, Human: o.Human, Moves: []int{}, rnd: rnd}
	if err := g.check(); err != nil {
		return nil, err
	}
	return g, nil
}

func (g *state) check() error {
	if (g.Mode != "tablet" && g.Mode != "two") || g.Level < 1 || g.Level > levels || (g.Human != 1 && g.Human != 2) {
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
	if len(g.Moves) > W*H {
		return nil, kit.Errorf("too many moves")
	}
	for k, c := range g.Moves {
		if g.winner() != 0 {
			return nil, kit.Errorf("moves after the end")
		}
		if c < 0 || c >= W || g.b.top(c) < 0 {
			return nil, kit.Errorf("bad move")
		}
		g.b.drop(c, int8(k%2+1))
	}
	if g.Moves == nil {
		g.Moves = []int{}
	}
	g.rnd = kit.Rand(uint64(len(g.Moves)), uint64(time.Now().UnixNano()))
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// top is the free row of column c, or -1 if the column is full.
func (b *board) top(c int) int {
	for r := H - 1; r >= 0; r-- {
		if b[r*W+c] == 0 {
			return r
		}
	}
	return -1
}

func (b *board) drop(c int, p int8) int {
	r := b.top(c)
	b[r*W+c] = p
	return r
}

func (b *board) lift(c int) {
	for r := 0; r < H; r++ {
		if b[r*W+c] != 0 {
			b[r*W+c] = 0
			return
		}
	}
}

var dirs = [4][2]int{{1, 0}, {0, 1}, {1, 1}, {1, -1}}

// line returns the four cells of a won line through (r, c), or nil.
func (b *board) line(r, c int) []int {
	p := b[r*W+c]
	if p == 0 {
		return nil
	}
	for _, d := range dirs {
		cells := []int{r*W + c}
		for _, s := range []int{1, -1} {
			for k := 1; k < 4; k++ {
				rr, cc := r+s*k*d[1], c+s*k*d[0]
				if rr < 0 || rr >= H || cc < 0 || cc >= W || b[rr*W+cc] != p {
					break
				}
				cells = append(cells, rr*W+cc)
			}
		}
		if len(cells) >= 4 {
			return cells
		}
	}
	return nil
}

// winLine returns the winning cells of the board, or nil.
func (b *board) winLine() []int {
	for i := range b {
		if l := b.line(i/W, i%W); l != nil {
			return l
		}
	}
	return nil
}

func (g *state) winner() int8 {
	if l := g.b.winLine(); l != nil {
		return g.b[l[0]]
	}
	return 0
}

func (g *state) toMove() int8 { return int8(len(g.Moves)%2 + 1) }

func (g *state) over() bool { return g.winner() != 0 || len(g.Moves) == W*H }

func (g *state) humanToMove() bool { return g.Mode == "two" || int(g.toMove()) == g.Human }

func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Drop *int `json:"drop"`
		Undo bool `json:"undo"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	switch {
	case a.Undo:
		if len(g.Moves) == 0 {
			return kit.Errorf("nothing to undo")
		}
		g.pop()
		// Against the tablet, undo goes back to the player's own turn.
		for g.Mode == "tablet" && len(g.Moves) > 0 && !g.humanToMove() {
			g.pop()
		}
	case a.Drop != nil:
		c := *a.Drop
		if g.over() {
			return kit.Errorf("the game is over")
		}
		if !g.humanToMove() {
			return kit.Errorf("wait for the tablet")
		}
		if c < 0 || c >= W || g.b.top(c) < 0 {
			return kit.Errorf("this column is full")
		}
		g.play(c)
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

func (g *state) play(c int) {
	g.b.drop(c, g.toMove())
	g.Moves = append(g.Moves, c)
}

func (g *state) pop() {
	g.b.lift(g.Moves[len(g.Moves)-1])
	g.Moves = g.Moves[:len(g.Moves)-1]
}

// Think: the tablet's move.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.over() || g.humanToMove() {
		return nil
	}
	b, p, lv, seed, n := g.b, g.toMove(), g.Level, g.rnd.Uint64(), len(g.Moves)
	return func(ctx context.Context) func() {
		start := time.Now()
		c := bestMove(ctx, b, p, lv, kit.Rand(seed, 1))
		if c < 0 || ctx.Err() != nil {
			return nil
		}
		if d := 500*time.Millisecond - time.Since(start); d > 0 {
			select {
			case <-time.After(d):
			case <-ctx.Done():
				return nil
			}
		}
		return func() {
			if len(g.Moves) == n && !g.over() {
				g.play(c)
			}
		}
	}
}

// Levels: search depth, and how often the tablet plays a random safe-looking move instead.
var depth = [levels + 1]int{0, 1, 2, 4, 6, 9}
var slip = [levels + 1]int{0, 45, 20, 8, 0, 0}

var order = [W]int{3, 2, 4, 1, 5, 0, 6}

const winScore = 1_000_000

// bestMove returns a column for player p, or -1 when the board is full or ctx ends.
func bestMove(ctx context.Context, b board, p int8, lv int, rnd *rand.Rand) int {
	var legal []int
	for _, c := range order {
		if b.top(c) >= 0 {
			legal = append(legal, c)
		}
	}
	if len(legal) == 0 {
		return -1
	}
	if rnd.IntN(100) < slip[lv] {
		return legal[rnd.IntN(len(legal))]
	}
	s := searcher{ctx: ctx}
	best, bestScore := legal[0], -2*winScore
	var ties []int
	for _, c := range legal {
		r := b.drop(c, p)
		var sc int
		if b.line(r, c) != nil {
			sc = winScore + depth[lv] // a win now beats a forced win later (negamax scores those winScore + d)
		} else {
			sc = -s.negamax(&b, 3-p, depth[lv]-1, -2*winScore, 2*winScore)
		}
		b.lift(c)
		if ctx.Err() != nil {
			return -1
		}
		switch {
		case sc > bestScore:
			best, bestScore, ties = c, sc, []int{c}
		case sc == bestScore:
			ties = append(ties, c)
		}
	}
	if len(ties) > 1 {
		best = ties[rnd.IntN(len(ties))]
	}
	return best
}

type searcher struct {
	ctx   context.Context
	nodes int
}

// negamax scores the board for player p to move. A win found sooner scores higher.
func (s *searcher) negamax(b *board, p int8, d, alpha, beta int) int {
	s.nodes++
	if s.nodes&1023 == 0 && s.ctx.Err() != nil {
		return 0
	}
	if d <= 0 {
		return evaluate(b, p)
	}
	any := false
	for _, c := range order {
		if b.top(c) < 0 {
			continue
		}
		any = true
		r := b.drop(c, p)
		var sc int
		if b.line(r, c) != nil {
			sc = winScore + d
		} else {
			sc = -s.negamax(b, 3-p, d-1, -beta, -alpha)
		}
		b.lift(c)
		if sc > alpha {
			alpha = sc
		}
		if alpha >= beta {
			break
		}
	}
	if !any {
		return 0 // full board: a draw
	}
	return alpha
}

// evaluate counts open windows of four: more own discs in a window that the other side has not blocked is better.
// The centre column counts extra.
func evaluate(b *board, p int8) int {
	score := 0
	for r := 0; r < H; r++ {
		if b[r*W+3] == p {
			score += 4
		} else if b[r*W+3] == 3-p {
			score -= 4
		}
	}
	weight := [5]int{0, 1, 8, 60, 0}
	for r := 0; r < H; r++ {
		for c := 0; c < W; c++ {
			for _, d := range dirs {
				er, ec := r+3*d[1], c+3*d[0]
				if er < 0 || er >= H || ec >= W {
					continue
				}
				mine, theirs := 0, 0
				for k := 0; k < 4; k++ {
					switch b[(r+k*d[1])*W+c+k*d[0]] {
					case p:
						mine++
					case 3 - p:
						theirs++
					}
				}
				if theirs == 0 {
					score += weight[mine]
				} else if mine == 0 {
					score -= weight[theirs]
				}
			}
		}
	}
	return score
}

type view struct {
	Cells   []int8 `json:"cells"`
	Turn    int8   `json:"turn"`
	Winner  int8   `json:"winner"`
	Win     []int  `json:"win"`
	Last    int    `json:"last"` // the cell of the last disc, or -1
	Mode    string `json:"mode"`
	Level   int    `json:"level"`
	Human   int    `json:"human"`
	Over    bool   `json:"over"`
	CanUndo bool   `json:"canUndo"`
	Status  string `json:"status"`
}

func (g *state) View() any {
	v := view{Cells: g.b[:], Turn: g.toMove(), Winner: g.winner(), Win: g.b.winLine(), Last: -1, Mode: g.Mode,
		Level: g.Level, Human: g.Human, Over: g.over(), CanUndo: len(g.Moves) > 0}
	if v.Win == nil {
		v.Win = []int{}
	}
	if n := len(g.Moves); n > 0 {
		c := g.Moves[n-1]
		v.Last = (g.b.top(c)+1)*W + c
	}
	name := func(p int8) string {
		if g.Mode == "tablet" {
			if int(p) == g.Human {
				return "You"
			}
			return "The tablet"
		}
		return [3]string{"", "Black", "White"}[p]
	}
	switch {
	case v.Winner != 0 && g.Mode == "tablet" && int(v.Winner) == g.Human:
		v.Status = "You win."
	case v.Winner != 0 && g.Mode == "tablet":
		v.Status = "The tablet wins."
	case v.Winner != 0:
		v.Status = name(v.Winner) + " wins."
	case v.Over:
		v.Status = "The board is full: a draw."
	case g.Mode == "tablet" && !g.humanToMove():
		v.Status = "The tablet thinks."
	case g.Mode == "tablet":
		v.Status = "Your turn: tap a column."
	default:
		v.Status = name(v.Turn) + " to move: tap a column."
	}
	return v
}

// Package draughts is the old game of draughts (checkers) on the 64-square board, with two rule sets:
// English (short kings, any capture sequence) and German (flying kings, the most pieces must be taken).
// Rules and sources: docs/board-rules.md. The tablet searches with negamax and alpha-beta pruning (own code).
package draughts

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
	return duo.Def(kit.Def{ID: "draughts", Title: "Draughts", Blurb: "German or English rules. Against the tablet, a friend or two tablets.",
		New: newGame, Load: load}, link)
}

const (
	levels = 4
	// A draw: this many turns in a row without a capture and without a man moving (40 of each player).
	quietLimit = 80
	maxPlies   = 3000
	maxPath    = 24
)

// The board: square r*8+c, row 0 at the top. Pieces stand on the dark squares, (r+c) odd. Player 1 starts in rows
// 5 to 7, moves up and moves first; player 2 starts in rows 0 to 2. A man is 1 or 2 (its player), a king 3 or 4.
type pos struct {
	b      [64]int8
	turn   int8
	german bool
}

func side(v int8) int8 {
	if v > 2 {
		return v - 2
	}
	return v
}

func isKing(v int8) bool { return v > 2 }

// forward: the row step dr goes towards the far side of v's player.
func forward(v int8, dr int) bool { return (side(v) == 1) == (dr < 0) }

func dark(sq int) bool { return (sq/8+sq%8)%2 == 1 }

func newPos(german bool) pos {
	p := pos{turn: 1, german: german}
	for sq := 0; sq < 64; sq++ {
		if dark(sq) {
			switch {
			case sq/8 <= 2:
				p.b[sq] = 2
			case sq/8 >= 5:
				p.b[sq] = 1
			}
		}
	}
	return p
}

// move is one turn: the squares the piece stands on, from the start to the end, and the pieces it captures.
type move struct {
	path []int8
	caps []int8
}

var diag = [4][2]int{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}}

func onBoard(r, c int) bool { return r >= 0 && r < 8 && c >= 0 && c < 8 }

// moves returns the legal turns of the side to move. A capture is compulsory. Under German rules only the
// sequences that take the most pieces count, and of those a king's before a man's.
func (p *pos) moves() []move {
	var caps []move
	for sq := 0; sq < 64; sq++ {
		if v := p.b[sq]; v != 0 && side(v) == p.turn {
			caps = p.captures(sq, caps)
		}
	}
	if len(caps) > 0 {
		if p.german {
			caps = p.most(caps)
		}
		return caps
	}
	var out []move
	for sq := 0; sq < 64; sq++ {
		v := p.b[sq]
		if v == 0 || side(v) != p.turn {
			continue
		}
		r, c := sq/8, sq%8
		for _, d := range diag {
			if !isKing(v) && !forward(v, d[0]) {
				continue
			}
			for k := 1; ; k++ {
				rr, cc := r+d[0]*k, c+d[1]*k
				if !onBoard(rr, cc) || p.b[rr*8+cc] != 0 {
					break
				}
				out = append(out, move{path: []int8{int8(sq), int8(rr*8 + cc)}})
				if !isKing(v) || !p.german {
					break // only a German king moves further than one square
				}
			}
		}
	}
	return out
}

// captures adds every complete capture sequence of the piece on from. Captured pieces stay on the board until the
// turn ends: they block the way and cannot be jumped twice. A man captures forward only.
func (p *pos) captures(from int, out []move) []move {
	v := p.b[from]
	p.b[from] = 0 // the piece may pass its own start square
	var taken [64]bool
	path := []int8{int8(from)}
	var caps []int8
	var rec func(at int)
	rec = func(at int) {
		r, c := at/8, at%8
		found := false
		for _, d := range diag {
			if !isKing(v) && !forward(v, d[0]) {
				continue
			}
			rr, cc := r+d[0], c+d[1]
			if isKing(v) && p.german {
				for onBoard(rr, cc) && p.b[rr*8+cc] == 0 {
					rr, cc = rr+d[0], cc+d[1]
				}
			}
			if !onBoard(rr, cc) {
				continue
			}
			q := rr*8 + cc
			if p.b[q] == 0 || side(p.b[q]) == side(v) || taken[q] {
				continue
			}
			lr, lc := rr+d[0], cc+d[1] // the landing square: directly behind the captured piece
			if !onBoard(lr, lc) || p.b[lr*8+lc] != 0 {
				continue
			}
			l := lr*8 + lc
			found = true
			taken[q] = true
			path, caps = append(path, int8(l)), append(caps, int8(q))
			if !isKing(v) && (lr == 0 || lr == 7) {
				// A man on the far row: the turn ends and it is crowned.
				out = append(out, move{append([]int8{}, path...), append([]int8{}, caps...)})
			} else {
				rec(l)
			}
			path, caps = path[:len(path)-1], caps[:len(caps)-1]
			taken[q] = false
		}
		if !found && len(caps) > 0 {
			out = append(out, move{append([]int8{}, path...), append([]int8{}, caps...)})
		}
	}
	rec(from)
	p.b[from] = v
	return out
}

// most keeps the sequences that take the most pieces; among them, a king's if a king can take as many.
func (p *pos) most(ms []move) []move {
	best, king := 0, false
	for _, m := range ms {
		n, k := len(m.caps), isKing(p.b[m.path[0]])
		if n > best || n == best && k && !king {
			best, king = n, k
		}
	}
	var out []move
	for _, m := range ms {
		if len(m.caps) == best && (!king || isKing(p.b[m.path[0]])) {
			out = append(out, m)
		}
	}
	return out
}

// do plays a legal move.
func (p *pos) do(m move) {
	v := p.b[m.path[0]]
	p.b[m.path[0]] = 0
	for _, q := range m.caps {
		p.b[q] = 0
	}
	to := int(m.path[len(m.path)-1])
	if v == 1 && to/8 == 0 || v == 2 && to/8 == 7 {
		v += 2
	}
	p.b[to] = v
	p.turn = 3 - p.turn
}

func (p *pos) key() string {
	var k [65]byte
	for i, v := range p.b {
		k[i] = byte(v)
	}
	k[64] = byte(p.turn)
	return string(k[:])
}

func (p *pos) count(s int8) (men, kings int) {
	for _, v := range p.b {
		switch {
		case v == s:
			men++
		case v == s+2:
			kings++
		}
	}
	return
}

// ---- the game ----

type state struct {
	Mode  string  `json:"mode"`  // "tablet" or "two"
	Level int     `json:"level"` // 1..4, only for "tablet"
	Human int     `json:"human"` // 1 or 2: the player's side against the tablet (1 moves first)
	Rules string  `json:"rules"` // "german" or "english"
	Plies [][]int `json:"plies"` // each turn as its path of squares
	p     pos
	legal []move
	last  move
	reps  map[string]int
	quiet int
	end   string // "", "nomove", "repeat", "quiet", "long"
	win   int8
	hint  []int
	rnd   *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Mode  string `json:"mode"`
		Level int    `json:"level"`
		Human int    `json:"human"`
		Rules string `json:"rules"`
	}{Mode: "tablet", Level: 2, Human: 1, Rules: "german"}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Mode: o.Mode, Level: o.Level, Human: o.Human, Rules: o.Rules, Plies: [][]int{}, rnd: rnd}
	if err := g.check(); err != nil {
		return nil, err
	}
	g.reset()
	return g, nil
}

func (g *state) check() error {
	if (g.Mode != "tablet" && g.Mode != "two") || g.Level < 1 || g.Level > levels || (g.Human != 1 && g.Human != 2) ||
		(g.Rules != "german" && g.Rules != "english") {
		return kit.Errorf("bad settings")
	}
	return nil
}

func (g *state) reset() {
	g.p = newPos(g.Rules == "german")
	g.legal = g.p.moves()
	g.last = move{}
	g.reps = map[string]int{g.p.key(): 1}
	g.quiet, g.end, g.win, g.hint = 0, "", 0, nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.check(); err != nil {
		return nil, err
	}
	if len(g.Plies) > maxPlies {
		return nil, kit.Errorf("too many moves")
	}
	plies := g.Plies
	g.Plies = [][]int{}
	g.reset()
	for _, pl := range plies {
		if err := g.play(pl); err != nil {
			return nil, err
		}
	}
	g.rnd = kit.Rand(uint64(len(g.Plies)), uint64(time.Now().UnixNano()))
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) over() bool { return g.end != "" }

func same(a []int8, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if int(a[i]) != b[i] {
			return false
		}
	}
	return true
}

// play checks and applies one turn, given as its path.
func (g *state) play(path []int) error {
	if g.over() {
		return kit.Errorf("the game is over")
	}
	if len(path) < 2 || len(path) > maxPath {
		return kit.Errorf("not a legal move")
	}
	var m *move
	for i := range g.legal {
		if same(g.legal[i].path, path) {
			m = &g.legal[i]
			break
		}
	}
	if m == nil {
		if len(g.legal) > 0 && len(g.legal[0].caps) > 0 {
			return kit.Errorf("a capture is compulsory")
		}
		return kit.Errorf("not a legal move")
	}
	man := !isKing(g.p.b[m.path[0]])
	g.p.do(*m)
	g.last = *m
	g.Plies = append(g.Plies, append([]int{}, path...))
	g.hint = nil
	if man || len(m.caps) > 0 {
		g.quiet = 0
	} else {
		g.quiet++
	}
	g.legal = g.p.moves()
	k := g.p.key()
	g.reps[k]++
	switch {
	case len(g.legal) == 0:
		g.end, g.win = "nomove", 3-g.p.turn
	case g.reps[k] >= 3:
		g.end = "repeat"
	case g.quiet >= quietLimit:
		g.end = "quiet"
	case len(g.Plies) >= maxPlies:
		g.end = "long"
	}
	return nil
}

func (g *state) humanToMove() bool { return g.Mode == "two" || int(g.p.turn) == g.Human }

func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Move []int `json:"move"`
		Undo bool  `json:"undo"`
		Hint bool  `json:"hint"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	if !a.Undo && !g.over() && !g.humanToMove() {
		return kit.Errorf("wait for the tablet")
	}
	switch {
	case a.Undo:
		return g.undo()
	case a.Hint:
		if g.over() {
			return kit.Errorf("the game is over")
		}
		m := bestMove(context.Background(), g.p, 0, 0, g.rnd)
		g.hint = nil
		for _, q := range m.path {
			g.hint = append(g.hint, int(q))
		}
		return nil
	case a.Move != nil:
		return g.play(a.Move)
	}
	return kit.Errorf("unknown action")
}

// undo takes back the last turn; against the tablet, back to the player's own turn.
func (g *state) undo() error {
	if len(g.Plies) == 0 {
		return kit.Errorf("nothing to undo")
	}
	g.rebuild(len(g.Plies) - 1)
	for g.Mode == "tablet" && len(g.Plies) > 0 && !g.humanToMove() {
		g.rebuild(len(g.Plies) - 1)
	}
	return nil
}

func (g *state) rebuild(n int) {
	plies := g.Plies[:n]
	g.Plies = [][]int{}
	g.reset()
	for _, pl := range plies {
		g.play(pl)
	}
}

// Think: the tablet's turn.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.over() || g.humanToMove() {
		return nil
	}
	p, lv, seed, n := g.p, g.Level, g.rnd.Uint64(), len(g.Plies)
	return func(ctx context.Context) func() {
		start := time.Now()
		m := bestMove(ctx, p, lv, budget[lv], kit.Rand(seed, 1))
		if m.path == nil || ctx.Err() != nil {
			return nil
		}
		if d := 600*time.Millisecond - time.Since(start); d > 0 {
			select {
			case <-time.After(d):
			case <-ctx.Done():
				return nil
			}
		}
		return func() {
			if len(g.Plies) != n || g.over() {
				return
			}
			path := make([]int, len(m.path))
			for i, q := range m.path {
				path[i] = int(q)
			}
			g.play(path)
		}
	}
}

// ---- the tablet's search ----

// Levels: the deepest search (turns), the share of random moves, and the time limit of one search. The limits are
// short on purpose: the processor's work is the battery's cost. The search stops at once when the player leaves.
var (
	depth  = [levels + 1]int{4, 1, 3, 6, 14} // [0]: the hint
	slip   = [levels + 1]int{0, 50, 15, 0, 0}
	budget = [levels + 1]time.Duration{0, time.Second / 2, time.Second / 2, time.Second, 2 * time.Second}
)

const winScore = 100_000

// bestMove returns the tablet's turn at level lv (0: the hint), or an empty move when there is none.
func bestMove(ctx context.Context, p pos, lv int, limit time.Duration, rnd *rand.Rand) move {
	moves := p.moves()
	if len(moves) == 0 {
		return move{}
	}
	if len(moves) == 1 {
		return moves[0]
	}
	if rnd.IntN(100) < slip[lv] {
		return moves[rnd.IntN(len(moves))]
	}
	s := &searcher{ctx: ctx}
	if limit > 0 {
		var cancel context.CancelFunc
		s.ctx, cancel = context.WithTimeout(ctx, limit)
		defer cancel()
	}
	scores := make([]int, len(moves))
	best := []move{moves[0]}
	for d := 1; d <= depth[lv]; d++ {
		sortBy(moves, scores) // the best moves of the last depth first
		alpha := -2 * winScore
		var ties []move
		done := true
		s.armed = d > 1 // the first depth always ends: it gives a move
		for i, m := range moves {
			q := p
			q.do(m)
			sc := -s.negamax(&q, d-1, -2*winScore, -alpha+1, 1)
			if d > 1 && s.stopped() {
				done = false
				break
			}
			scores[i] = sc
			switch {
			case sc > alpha:
				alpha, ties = sc, []move{m}
			case sc == alpha:
				ties = append(ties, m)
			}
		}
		if !done {
			break
		}
		best = ties
		if alpha >= winScore-100 || alpha <= -winScore+100 {
			break // a forced end is found
		}
	}
	return best[rnd.IntN(len(best))]
}

func sortBy(moves []move, scores []int) {
	for i := 1; i < len(moves); i++ {
		for j := i; j > 0 && scores[j] > scores[j-1]; j-- {
			moves[j], moves[j-1] = moves[j-1], moves[j]
			scores[j], scores[j-1] = scores[j-1], scores[j]
		}
	}
}

type searcher struct {
	ctx   context.Context
	nodes int
	stop  bool
	armed bool
}

func (s *searcher) stopped() bool {
	if s.armed && !s.stop && s.ctx.Err() != nil {
		s.stop = true
	}
	return s.stop
}

// negamax scores the position for the side to move. A sooner win scores higher. Captures are searched on past
// the depth, a few turns at most, so the score does not stop in the middle of an exchange.
func (s *searcher) negamax(p *pos, d, alpha, beta, ply int) int {
	s.nodes++
	if s.nodes&1023 == 0 && s.stopped() || s.stop {
		return 0
	}
	ms := p.moves()
	if len(ms) == 0 {
		return -winScore + ply
	}
	if d <= 0 && (len(ms[0].caps) == 0 || d < -6) {
		return evaluate(p)
	}
	for _, m := range ms {
		q := *p
		q.do(m)
		sc := -s.negamax(&q, d-1, -beta, -alpha, ply+1)
		if sc > alpha {
			alpha = sc
		}
		if alpha >= beta {
			break
		}
	}
	return alpha
}

// evaluate: material, men's progress, and the guard of the own back row, for the side to move.
func evaluate(p *pos) int {
	king := 160
	if p.german {
		king = 320 // a flying king
	}
	sc := 0
	for sq, v := range p.b {
		if v == 0 {
			continue
		}
		r, c := sq/8, sq%8
		val := king
		if !isKing(v) {
			adv := 7 - r // rows from player 1's back row
			if side(v) == 2 {
				adv = r
			}
			val = 100 + 3*adv
			if adv == 0 {
				val += 8 // the back row keeps the other side from crowning
			}
		} else if c >= 2 && c <= 5 && r >= 2 && r <= 5 {
			val += 6 // a king in the middle
		}
		if side(v) == p.turn {
			sc += val
		} else {
			sc -= val
		}
	}
	return sc
}

// ---- the view ----

type view struct {
	Cells   []int8    `json:"cells"`
	Turn    int8      `json:"turn"`
	Rules   string    `json:"rules"`
	Moves   [][]int   `json:"moves"`   // the legal turns as paths
	Capture bool      `json:"capture"` // a capture is compulsory now
	Last    []int     `json:"last"`    // the last turn's path, [] at the start
	Caught  []int     `json:"caught"`  // the squares of the pieces it captured
	Hint    []int     `json:"hint"`
	Count   [2][2]int `json:"count"` // men and kings of players 1 and 2
	Mode    string    `json:"mode"`
	Level   int       `json:"level"`
	Human   int       `json:"human"`
	Over    bool      `json:"over"`
	Winner  int8      `json:"winner"`
	End     string    `json:"end"`
	CanUndo bool      `json:"canUndo"`
	Status  string    `json:"status"`
}

func ints(a []int8) []int {
	out := make([]int, len(a))
	for i, q := range a {
		out[i] = int(q)
	}
	return out
}

func (g *state) View() any {
	p := &g.p
	v := view{Cells: p.b[:], Turn: p.turn, Rules: g.Rules, Moves: [][]int{}, Last: ints(g.last.path),
		Caught: ints(g.last.caps), Hint: []int{}, Mode: g.Mode, Level: g.Level, Human: g.Human, Over: g.over(),
		Winner: g.win, End: g.end, CanUndo: len(g.Plies) > 0}
	if g.hint != nil {
		v.Hint = g.hint
	}
	for s := int8(1); s <= 2; s++ {
		m, k := p.count(s)
		v.Count[s-1] = [2]int{m, k}
	}
	if !v.Over {
		for _, m := range g.legal {
			v.Moves = append(v.Moves, ints(m.path))
		}
		v.Capture = len(g.legal) > 0 && len(g.legal[0].caps) > 0
	}
	v.Status = g.status()
	return v
}

// name: in two-player games "{1}" or "{2}"; the page puts in the colour's name.
func (g *state) name(s int8) string {
	if g.Mode == "tablet" {
		if int(s) == g.Human {
			return "You"
		}
		return "The tablet"
	}
	return [3]string{"", "{1}", "{2}"}[s]
}

func (g *state) status() string {
	switch g.end {
	case "nomove":
		lost := 3 - g.win
		m, k := g.p.count(lost)
		why := "no move left."
		if m+k == 0 {
			why = "no pieces left."
		}
		if g.Mode == "tablet" {
			if int(g.win) == g.Human {
				return "You win: the tablet has " + why
			}
			return "The tablet wins: you have " + why
		}
		return g.name(g.win) + " wins: " + g.name(lost) + " has " + why
	case "repeat":
		return "Draw: the same position came three times."
	case "quiet":
		return "Draw: 40 moves each without a capture or a man moving."
	case "long":
		return "Draw: the game is too long."
	}
	if g.Mode == "tablet" && !g.humanToMove() {
		return "The tablet thinks."
	}
	who := g.name(g.p.turn) + " to move"
	if g.Mode == "tablet" {
		who = "Your turn"
	}
	if len(g.legal) > 0 && len(g.legal[0].caps) > 0 {
		if g.p.german && len(g.legal[0].caps) > 1 {
			return who + ": a capture is compulsory, and the one that takes the most."
		}
		return who + ": a capture is compulsory."
	}
	return who + "."
}

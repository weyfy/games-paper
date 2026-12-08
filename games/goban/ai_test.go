package goban

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

func tabletGame(t *testing.T, opts string) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(3, 4))
	if err != nil {
		t.Fatalf("%s: %v", opts, err)
	}
	return g.(*state)
}

// randomGame plays n random legal moves (a pass now and then) with the real rules.
func randomGame(r *rand.Rand, n int) *state {
	g, _ := newGame(json.RawMessage(`{"size":9}`), nil)
	s := g.(*state)
	for i := 0; i < n && s.Phase == "play"; i++ {
		if r.IntN(40) == 0 {
			s.Act(json.RawMessage(`{"pass":true}`))
			continue
		}
		for k := 0; k < 30; k++ {
			if s.play(r.IntN(81)) == nil {
				break
			}
		}
	}
	return s
}

// tabletMove runs the tablet's whole turn: the job, then its result.
func tabletMove(t *testing.T, g *state) {
	t.Helper()
	job := g.Think()
	if job == nil {
		t.Fatalf("the tablet's turn, but it does not think: %v", g.View().(view).Status)
	}
	n, phase := len(g.Moves), g.Phase
	apply := job(context.Background())
	if apply == nil {
		t.Fatal("the job returned nothing")
	}
	apply()
	if len(g.Moves) != n+1 && g.Phase == phase {
		t.Fatalf("the tablet's move was not played: %d moves before, %d after", n, len(g.Moves))
	}
}

// TestBudget: a search does exactly its level's playouts, never more; the time of that count is logged for the
// report (the tablet's arm64 core is assumed ten times slower).
func TestBudget(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	positions := []*state{randomGame(r, 0), randomGame(r, 20), randomGame(r, 50)}
	for lv := 1; lv <= levels; lv++ {
		var worst time.Duration
		for _, s := range positions {
			if s.Phase != "play" {
				continue
			}
			t0 := time.Now()
			f := search(context.Background(), s, budget[lv], rand.New(rand.NewPCG(5, 6)))
			d := time.Since(t0)
			worst = max(worst, d)
			if f.playouts != budget[lv] {
				t.Fatalf("level %d: %d playouts, the budget is %d", lv, f.playouts, budget[lv])
			}
		}
		t.Logf("level %d: %d playouts, slowest %v here, about %v on the tablet at ten times slower", lv, budget[lv], worst, 10*worst)
	}
	// A stopped search ends early: the player left the game.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if f := search(ctx, positions[0], budget[levels], rand.New(rand.NewPCG(5, 6))); f.playouts != 0 {
		t.Fatalf("a stopped search ran %d playouts", f.playouts)
	}
}

// TestNeverIllegal: over many random positions, every move the search offers is legal by the real rules
// (superko included), and the tablet's turn always plays a legal move or passes.
func TestNeverIllegal(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 8))
	checked := 0
	for i := 0; i < 300; i++ {
		s := randomGame(r, r.IntN(120))
		if s.Phase != "play" {
			continue
		}
		f := search(context.Background(), s, 48, rand.New(rand.NewPCG(uint64(i), 9)))
		for _, m := range f.moves {
			c := s.snap()
			c.trail, c.Dead = nil, []int{}
			if err := c.play(m); err != nil {
				t.Fatalf("position %d: the search offers %d: %v", i, m, err)
			}
			checked++
		}
		for p := range s.b {
			if s.legalAt(p) && s.b[p] == 0 && !newBoard(s.b).eye(fp(p), s.turn) && !contains(f.moves, p) {
				t.Fatalf("position %d: the legal move %d is missing from the search", i, p)
			}
		}
		// The same position as a game against the tablet: the tablet's turn plays a legal move or passes.
		g := tabletGame(t, fmt.Sprintf(`{"mode":"tablet","level":1,"human":%d}`, 3-s.turn))
		moves := append([]int{}, s.Moves...)
		if err := g.replay(moves); err != nil {
			t.Fatal(err)
		}
		if g.Phase == "play" && !g.twoPasses() {
			tabletMove(t, g)
		}
	}
	if checked < 5000 {
		t.Fatalf("only %d moves checked", checked)
	}
}

func contains(a []int, x int) bool {
	for _, v := range a {
		if v == x {
			return true
		}
	}
	return false
}

// board builds a position from rows of '.', 'X' (black) and 'O' (white).
func board(t *testing.T, opts string, turn int8, rows ...string) *state {
	t.Helper()
	g := tabletGame(t, opts)
	for r, row := range rows {
		for c, ch := range row {
			switch ch {
			case 'X':
				g.b[r*9+c] = 1
			case 'O':
				g.b[r*9+c] = 2
			}
		}
	}
	g.turn = turn
	g.seen = map[string]bool{string(byteBoard(g.b)): true}
	// Moves only set the turn and the passes: the board above is the position.
	g.Moves = []int{}
	if turn == 2 {
		g.Moves = []int{pass}
	}
	return g
}

// A finished game: a black wall in column 4, a white wall in column 5.
var walls = []string{
	"....XO...",
	"....XO...",
	"....XO...",
	"....XO...",
	"....XO...",
	"....XO...",
	"....XO...",
	"....XO...",
	"....XO...",
}

// TestPassesWhenOver: on a settled board the tablet passes; when the player passed and the count is the tablet's,
// the tablet passes too, which starts the count with its guess of the dead stones.
func TestPassesWhenOver(t *testing.T) {
	g := board(t, `{"mode":"tablet","level":3,"human":2}`, 1, walls...)
	f := search(context.Background(), g, budget[3], rand.New(rand.NewPCG(1, 1)))
	if m, _ := decide(g, f, rand.New(rand.NewPCG(1, 1)), 3); m != pass {
		t.Fatalf("a settled board, but the tablet plays %d", m)
	}
	// An open board: the tablet plays.
	g = board(t, `{"mode":"tablet","level":3,"human":2}`, 1, ".........")
	f = search(context.Background(), g, budget[3], rand.New(rand.NewPCG(1, 1)))
	if m, _ := decide(g, f, rand.New(rand.NewPCG(1, 1)), 3); m == pass {
		t.Fatal("an empty board, but the tablet passes")
	}
	// Black (the tablet) leads; white passed; a white stone sits dead in black's area.
	rows := append([]string{}, walls...)
	rows[4] = "..O.XO..."
	g = board(t, `{"mode":"tablet","level":2,"human":2}`, 2, rows...)
	g.Moves = []int{pass} // black's turn after white's pass
	g.turn = 1
	tabletMove(t, g)
	if g.Phase != "count" {
		t.Fatalf("the tablet leads and the player passed; phase %s, last move %d", g.Phase, g.Moves[len(g.Moves)-1])
	}
	if len(g.Dead) != 1 || g.Dead[0] != 4*9+2 {
		t.Fatalf("dead stones: %v, want the white stone at %d", g.Dead, 4*9+2)
	}
	v := g.View().(view)
	if v.Black != 45 || v.White != 36+komi || !strings.Contains(v.Status, "The tablet marked") {
		t.Fatalf("count: black %g, white %g, %q", v.Black, v.White, v.Status)
	}
	if err := act(g, `{"done":true}`); err != nil || g.Phase != "over" {
		t.Fatalf("done: %v, %s", err, g.Phase)
	}
	if v := g.View().(view); v.Status != "The tablet wins by 2.5: 45 to 42.5." {
		t.Fatalf("over: %q", v.Status)
	}
}

// TestNoMoveButEyes: when every free point is the tablet's own eye or a point it may not take, it passes.
func TestNoMoveButEyes(t *testing.T) {
	g := board(t, `{"mode":"tablet","level":1,"human":2}`, 1,
		"X.XXXOO.O",
		"XXXXXO.OO",
		"XXXXXOOOO",
		"X.XXXOOOO",
		"XXXXXOO.O",
		"XXXXXOOOO",
		"XXXXXOOOO",
		"XX.XXOOOO",
		"XXXXXOO.O",
	)
	f := search(context.Background(), g, budget[1], rand.New(rand.NewPCG(2, 2)))
	if len(f.moves) != 0 {
		t.Fatalf("moves offered: %v", f.moves)
	}
	if m, _ := decide(g, f, rand.New(rand.NewPCG(2, 2)), 1); m != pass {
		t.Fatalf("the tablet plays %d", m)
	}
}

// TestTabletTurns: the tablet thinks only on its own turn after a move, not on the player's and not in two-player
// games; the player may not move for it; undo and Play on return to the player's turn.
func TestTabletTurns(t *testing.T) {
	g := tabletGame(t, `{"mode":"tablet","level":1}`)
	if g.Think() != nil {
		t.Fatal("the tablet thinks on the player's turn")
	}
	if v := g.View().(view); v.Status != "Your turn." || v.CanUndo || v.Mode != "tablet" || v.Human != 1 || v.Level != 1 {
		t.Fatalf("start: %+v", v)
	}
	if err := act(g, `{"play":40}`); err != nil {
		t.Fatal(err)
	}
	if err := act(g, `{"play":41}`); err == nil || !strings.Contains(err.Error(), "wait for the tablet") {
		t.Fatalf("the player moved for the tablet: %v", err)
	}
	if v := g.View().(view); v.Status != "The tablet thinks." {
		t.Fatalf("thinking: %q", v.Status)
	}
	tabletMove(t, g)
	if g.Think() != nil || len(g.Moves) != 2 {
		t.Fatalf("after the tablet's move: %v", g.Moves)
	}
	for p := range g.b {
		if g.legalAt(p) {
			act(g, fmt.Sprintf(`{"play":%d}`, p))
			break
		}
	}
	if err := act(g, `{"undo":true}`); err != nil || len(g.Moves) != 2 {
		t.Fatalf("undo while the tablet thinks: %v, %v", err, g.Moves)
	}
	if err := act(g, `{"undo":true}`); err != nil || len(g.Moves) != 0 {
		t.Fatalf("undo takes back the player's move and the tablet's: %v, %v", err, g.Moves)
	}
	if act(g, `{"undo":true}`) == nil {
		t.Fatal("undo on an empty board")
	}
	// The tablet plays black: it thinks at once, and undo never goes back before its first stone.
	g = tabletGame(t, `{"mode":"tablet","level":1,"human":2}`)
	tabletMove(t, g)
	if g.View().(view).CanUndo || act(g, `{"undo":true}`) == nil {
		t.Fatal("undo of the tablet's first stone")
	}
	// Play on after the player's pass ended the game: the player's turn again.
	g = tabletGame(t, `{"mode":"tablet","level":1}`)
	g.replay([]int{40, pass})
	if err := act(g, `{"pass":true}`); err != nil || g.Phase != "count" {
		t.Fatalf("pass: %v, %s", err, g.Phase)
	}
	if err := act(g, `{"resume":true}`); err != nil || g.Phase != "play" || !g.humanToMove() || len(g.Moves) != 2 {
		t.Fatalf("play on: %v, %s, %v", err, g.Phase, g.Moves)
	}
	// Play on after the tablet's pass ended it: back past both passes.
	g.replay([]int{40, 41, pass, pass})
	g.Phase = "count"
	if err := act(g, `{"resume":true}`); err != nil || !g.humanToMove() || len(g.Moves) != 2 {
		t.Fatalf("play on after the tablet's pass: %v, %v", err, g.Moves)
	}
	// Resign: the player gives up.
	if err := act(g, `{"resign":true}`); err != nil || g.Resigned != 1 || g.View().(view).Status != "You resigned. The tablet wins." {
		t.Fatalf("resign: %v, %d", err, g.Resigned)
	}
	// Two players: nobody thinks.
	if start(t, 9).Think() != nil {
		t.Fatal("a two-player game thinks")
	}
}

// TestTabletOptions: the tablet plays 9x9 at levels 1 to 3, either colour, on one tablet; its saves keep the mode;
// two-player saves stay as before (no mode, level or player fields).
func TestTabletOptions(t *testing.T) {
	for _, bad := range []string{`{"mode":"tablet","size":13}`, `{"mode":"tablet","level":4}`, `{"mode":"tablet","level":-1}`,
		`{"mode":"tablet","human":3}`, `{"mode":"tablet","linked":true}`, `{"mode":"two"}`, `{"mode":"robot"}`, `{"level":2}`, `{"human":1}`} {
		if _, err := newGame(json.RawMessage(bad), nil); err == nil {
			t.Fatalf("%s was taken", bad)
		}
	}
	g := tabletGame(t, `{"mode":"tablet","level":3,"human":1}`)
	act(g, `{"play":40}`)
	tabletMove(t, g)
	data, _ := g.Save()
	h, err := load(data)
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := h.Save(); string(again) != string(data) || h.(*state).Think() != nil {
		t.Fatalf("the save does not come back: %s", again)
	}
	two, _ := start(t, 9).Save()
	if strings.Contains(string(two), "mode") || strings.Contains(string(two), "level") || strings.Contains(string(two), "human") {
		t.Fatalf("a two-player save changed: %s", two)
	}
	if b, _ := json.Marshal(start(t, 9).View()); strings.Contains(string(b), "mode") {
		t.Fatalf("a two-player view changed: %s", b)
	}
	head := `{"size":9,"moves":[],"dead":[],"phase":"play","resigned":0`
	for _, bad := range []string{head + `,"mode":"tablet"}`, head + `,"mode":"tablet","level":2}`, head + `,"mode":"tablet","level":2,"human":3}`,
		head + `,"mode":"tablet","level":9,"human":1}`, head + `,"mode":"two","level":2,"human":1}`, head + `,"level":2}`,
		head + `,"mode":"tablet","level":2,"human":1,"linked":true}`,
		`{"size":13,"moves":[],"dead":[],"phase":"play","resigned":0,"mode":"tablet","level":2,"human":1}`} {
		if _, err := load([]byte(bad)); err == nil {
			t.Fatalf("bad save taken: %s", bad)
		}
	}
	if _, err := load([]byte(head + `,"mode":"tablet","level":2,"human":2}`)); err != nil {
		t.Fatal(err)
	}
}

// TestWholeGame: a random player against the tablet at each level: every turn ends, the game reaches the count
// and the end.
func TestWholeGame(t *testing.T) {
	for lv := 1; lv <= levels; lv++ {
		r := rand.New(rand.NewPCG(uint64(lv), 11))
		g := tabletGame(t, fmt.Sprintf(`{"mode":"tablet","level":%d,"human":%d}`, lv, 1+lv%2))
		for turn := 0; g.Phase == "play"; turn++ {
			if turn > 400 {
				t.Fatalf("level %d: no end after 400 turns", lv)
			}
			if !g.humanToMove() {
				tabletMove(t, g)
				continue
			}
			played := false
			for k := 0; k < 20 && !played; k++ {
				p := r.IntN(81)
				if g.b[p] == 0 && !newBoard(g.b).eye(fp(p), g.turn) {
					played = act(g, fmt.Sprintf(`{"play":%d}`, p)) == nil
				}
			}
			if !played {
				act(g, `{"pass":true}`)
			}
		}
		if g.Phase != "count" {
			t.Fatalf("level %d: %s", lv, g.Phase)
		}
		if err := act(g, `{"done":true}`); err != nil {
			t.Fatal(err)
		}
		t.Logf("level %d: %d moves, %s", lv, len(g.Moves), g.View().(view).Status)
	}
}

// TestChildCanWin: a child (childGame) wins some games against level 1, and level 2 beats the child.
func TestChildCanWin(t *testing.T) {
	for _, lv := range []int{1, 2} {
		won, games := 0, map[int]int{1: 20, 2: 4}[lv]
		for i := 0; i < games; i++ {
			g := tabletGame(t, fmt.Sprintf(`{"mode":"tablet","level":%d,"human":%d}`, lv, 1+i%2))
			g.rnd = kit.Rand(uint64(i), 1)
			if w, _ := childGame(t, g, rand.New(rand.NewPCG(uint64(i), 2))); w {
				won++
			}
		}
		t.Logf("level %d: the child won %d of %d", lv, won, games)
		if lv == 1 && (won < 2 || won > games-2) || lv == 2 && won > 0 {
			t.Fatalf("level %d: the child won %d of %d", lv, won, games)
		}
	}
}

// TestLevels (GAMES_PLAY=long): each level against the one below, both colours. Results in the report.
func TestLevels(t *testing.T) {
	if os.Getenv("GAMES_PLAY") != "long" {
		t.Skip("GAMES_PLAY=long")
	}
	for _, pair := range [][2]int{{2, 1}, {3, 2}, {3, 1}} {
		won := 0
		games := 10
		for i := 0; i < games; i++ {
			strong := int8(1 + i%2)
			g := tabletGame(t, `{"mode":"tablet","level":1,"human":1}`)
			g.rnd = kit.Rand(uint64(i), 13)
			for g.Phase == "play" && len(g.Moves) < 300 {
				lv := pair[1]
				if g.turn == strong {
					lv = pair[0]
				}
				g.Level, g.Human = lv, int(3-g.turn) // the side to move is the tablet at its level
				tabletMove(t, g)
			}
			area, _ := g.count()
			if (strong == 1) == (float64(area[1]) > float64(area[2])+komi) {
				won++
			}
		}
		t.Logf("level %d against level %d: %d of %d won", pair[0], pair[1], won, games)
	}
}

// childGame: a child against the tablet. The child takes stones when it can, saves a group with one liberty
// when it can, else plays a random point near the stones that neither fills its own eye nor leaves its stone with
// one liberty; it passes after the tablet passed. It returns whether the child won, and by how much (negative:
// lost).
func childGame(t *testing.T, g *state, r *rand.Rand) (bool, float64) {
	t.Helper()
	for turn := 0; g.Phase == "play"; turn++ {
		if turn > 400 {
			t.Fatal("no end after 400 turns")
		}
		if !g.humanToMove() {
			tabletMove(t, g)
			continue
		}
		if n := len(g.Moves); n > 0 && g.Moves[n-1] == pass {
			act(g, `{"pass":true}`)
			continue
		}
		move := childMove(g, r)
		if move < 0 {
			act(g, `{"pass":true}`)
			continue
		}
		if err := act(g, fmt.Sprintf(`{"play":%d}`, move)); err != nil {
			t.Fatal(err)
		}
	}
	act(g, `{"done":true}`)
	area, _ := g.count()
	d := float64(area[1]) - float64(area[2]) - komi
	if g.Human == 2 {
		d = -d
	}
	return d > 0, d
}

func childMove(g *state, r *rand.Rand) int {
	fb := newBoard(g.b)
	libsAfter := func(p int) (int, int) {
		b, taken, err := g.try(p)
		if err != nil {
			return -1, 0
		}
		_, libs := group(g, b, p)
		return libs, taken
	}
	for p := range g.b { // a capture
		if _, taken := libsAfter(p); taken > 0 {
			return p
		}
	}
	for p, c := range g.b { // a group of mine with one liberty: extend it when that gives more
		if c == g.turn {
			if stones, libs := group(g, g.b, p); libs == 1 {
				for _, s := range stones {
					for _, q := range g.neighbours(s) {
						if l, _ := libsAfter(q); g.b[q] == 0 && l > 1 {
							return q
						}
					}
				}
			}
		}
	}
	var near []int
	for p := range g.b {
		if g.b[p] != 0 || fb.eye(fp(p), g.turn) {
			continue
		}
		close := false
		for _, q := range g.neighbours(p) {
			for _, s := range append(g.neighbours(q), q) {
				close = close || g.b[s] != 0
			}
		}
		if l, _ := libsAfter(p); l > 1 && (close || r.IntN(10) == 0) {
			near = append(near, p)
		}
	}
	if len(near) == 0 {
		return -1
	}
	return near[r.IntN(len(near))]
}

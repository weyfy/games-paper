package draughts

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

func sq(r, c int) int { return r*8 + c }

func newState(t *testing.T, opts string) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(1, 2))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

// setup puts pieces on an empty board: square -> piece (1, 2 men; 3, 4 kings).
func setup(t *testing.T, rules string, turn int8, pieces map[int]int8) *state {
	t.Helper()
	g := newState(t, `{"mode":"two","rules":"`+rules+`"}`)
	g.p.b = [64]int8{}
	for q, v := range pieces {
		if !dark(q) {
			t.Fatalf("square %d is light", q)
		}
		g.p.b[q] = v
	}
	g.p.turn = turn
	g.legal = g.p.moves()
	return g
}

func act(t *testing.T, g *state, a string) error {
	t.Helper()
	return g.Act(json.RawMessage(a))
}

func paths(g *state) []string {
	var out []string
	for _, m := range g.legal {
		b, _ := json.Marshal(ints(m.path))
		out = append(out, string(b))
	}
	return out
}

func TestStart(t *testing.T) {
	for _, rules := range []string{"german", "english"} {
		g := newState(t, `{"mode":"two","rules":"`+rules+`"}`)
		m, k := g.p.count(1)
		if m != 12 || k != 0 {
			t.Fatalf("%s: %d men %d kings", rules, m, k)
		}
		if len(g.legal) != 7 {
			t.Fatalf("%s: %d first moves, want 7: %v", rules, len(g.legal), paths(g))
		}
		if g.p.b[sq(7, 0)] != 1 || g.p.b[sq(0, 7)] != 2 || g.p.b[sq(7, 7)] != 0 {
			t.Fatal("the corners are wrong")
		}
	}
	g := newState(t, `{"mode":"two"}`)
	if err := act(t, g, `{"move":[40,33]}`); err != nil { // row 5 col 0 -> row 4 col 1
		t.Fatal(err)
	}
	if err := act(t, g, `{"move":[33,26]}`); err == nil {
		t.Fatal("the same side moved twice")
	}
	if err := act(t, g, `{"move":[17,24,31]}`); err == nil {
		t.Fatal("a nonsense path was taken")
	}
	if err := act(t, g, `{"move":[22,29]}`); err == nil {
		t.Fatal("a man moved onto a light square")
	}
}

func TestMenMoveAndCaptureForwardOnly(t *testing.T) {
	for _, rules := range []string{"german", "english"} {
		// A man of player 1 at row 4 col 3; enemies in front left and behind right.
		g := setup(t, rules, 1, map[int]int8{sq(4, 3): 1, sq(3, 2): 2, sq(5, 4): 2, sq(0, 7): 2})
		got := strings.Join(paths(g), " ")
		if got != "[35,17]" {
			t.Fatalf("%s: moves %s, want only the forward capture", rules, got)
		}
		// No capture: a man steps forward only.
		g = setup(t, rules, 1, map[int]int8{sq(4, 3): 1, sq(0, 7): 2})
		if got := strings.Join(paths(g), " "); got != "[35,26] [35,28]" {
			t.Fatalf("%s: plain moves %s", rules, got)
		}
	}
}

func TestCaptureIsCompulsory(t *testing.T) {
	g := setup(t, "english", 1, map[int]int8{sq(5, 0): 1, sq(5, 6): 1, sq(4, 1): 2, sq(0, 7): 2})
	if err := act(t, g, `{"move":[46,37]}`); err == nil || !strings.Contains(err.Error(), "compulsory") {
		t.Fatalf("a plain move beside a capture: %v", err)
	}
	if !strings.Contains(g.status(), "compulsory") {
		t.Fatal(g.status())
	}
	if err := act(t, g, `{"move":[40,26]}`); err != nil {
		t.Fatal(err)
	}
	if g.p.b[sq(4, 1)] != 0 || g.p.b[sq(3, 2)] != 1 {
		t.Fatal("the capture did not take the piece")
	}
	if v := g.View().(view); len(v.Caught) != 1 || v.Caught[0] != sq(4, 1) || len(v.Last) != 2 {
		t.Fatalf("last %v caught %v", v.Last, v.Caught)
	}
}

func TestMultipleCaptureMustBeCompleted(t *testing.T) {
	// A double jump: (6,1) over (5,2) to (4,3), over (3,4) to (2,5).
	g := setup(t, "english", 1, map[int]int8{sq(6, 1): 1, sq(5, 2): 2, sq(3, 4): 2, sq(0, 1): 2})
	if got := strings.Join(paths(g), " "); got != "[49,35,21]" {
		t.Fatalf("moves %s", got)
	}
	if err := act(t, g, `{"move":[49,35]}`); err == nil {
		t.Fatal("a capture stopped half way")
	}
	if err := act(t, g, `{"move":[49,35,21]}`); err != nil {
		t.Fatal(err)
	}
	if m, _ := g.p.count(2); m != 1 {
		t.Fatalf("player 2 has %d men", m)
	}
}

func TestEnglishFreeChoiceGermanMost(t *testing.T) {
	// One man can take one piece; another can take two.
	pieces := map[int]int8{
		sq(6, 1): 1, sq(5, 2): 2, sq(3, 4): 2, // a double jump
		sq(4, 7): 1, sq(3, 6): 2, // a single jump
		sq(0, 1): 2,
	}
	g := setup(t, "english", 1, pieces)
	if got := strings.Join(paths(g), " "); got != "[39,21] [49,35,21]" {
		t.Fatalf("english: %s", got)
	}
	g = setup(t, "german", 1, pieces)
	if got := strings.Join(paths(g), " "); got != "[49,35,21]" {
		t.Fatalf("german: %s", got)
	}
	if !strings.Contains(g.status(), "the most") {
		t.Fatal(g.status())
	}
}

func TestGermanKingFirstAtEqualCount(t *testing.T) {
	// A man and a king can each take one piece: under German rules the king must.
	pieces := map[int]int8{sq(6, 1): 1, sq(5, 2): 2, sq(7, 4): 3, sq(5, 6): 2, sq(0, 7): 2}
	g := setup(t, "german", 1, pieces)
	if got := strings.Join(paths(g), " "); got != "[60,33] [60,39]" {
		t.Fatalf("german: %s (the king must take)", got)
	}
	g = setup(t, "english", 1, pieces)
	if got := strings.Join(paths(g), " "); got != "[49,35]" {
		t.Fatalf("english: %s (the short king cannot reach)", got)
	}
}

func TestGermanFlyingKing(t *testing.T) {
	// A king at (7,0) moves along the long diagonal; it captures from afar and lands right behind.
	g := setup(t, "german", 1, map[int]int8{sq(7, 0): 3, sq(0, 1): 2})
	if len(g.legal) != 7 {
		t.Fatalf("a flying king has %d moves: %v", len(g.legal), paths(g))
	}
	g = setup(t, "german", 1, map[int]int8{sq(7, 0): 3, sq(3, 4): 2, sq(0, 1): 2})
	if got := strings.Join(paths(g), " "); got != "[56,21]" {
		t.Fatalf("flying capture: %s", got)
	}
	// Under English rules the king moves one square and cannot take from afar.
	g = setup(t, "english", 1, map[int]int8{sq(7, 0): 3, sq(3, 4): 2, sq(0, 1): 2})
	if got := strings.Join(paths(g), " "); got != "[56,49]" {
		t.Fatalf("english king: %s", got)
	}
	// An English king captures backward.
	g = setup(t, "english", 1, map[int]int8{sq(2, 3): 3, sq(3, 4): 2, sq(0, 7): 2})
	if got := strings.Join(paths(g), " "); got != "[19,37]" {
		t.Fatalf("english king backward: %s", got)
	}
}

func TestCapturedPiecesBlockAndAreTakenOnce(t *testing.T) {
	// A German king could run round a square of four pieces; each piece is taken once.
	g := setup(t, "german", 1, map[int]int8{sq(5, 2): 3, sq(4, 3): 2, sq(2, 3): 2, sq(2, 1): 2, sq(4, 1): 2, sq(0, 7): 2})
	if len(g.legal) == 0 {
		t.Fatal("no capture")
	}
	for _, m := range g.legal {
		seen := map[int8]bool{}
		for _, c := range m.caps {
			if seen[c] {
				t.Fatalf("a piece taken twice: %v", m)
			}
			seen[c] = true
		}
		if len(m.caps) != 4 {
			t.Fatalf("the most is 4, got %v", m)
		}
	}
}

func TestCrowning(t *testing.T) {
	for _, rules := range []string{"german", "english"} {
		g := setup(t, rules, 1, map[int]int8{sq(1, 2): 1, sq(7, 0): 4})
		if err := act(t, g, `{"move":[10,1]}`); err != nil {
			t.Fatal(err)
		}
		if g.p.b[1] != 3 {
			t.Fatalf("%s: not crowned: %d", rules, g.p.b[1])
		}
		// A man crowned by a capture stops there, even if the new king could take on.
		g = setup(t, rules, 1, map[int]int8{sq(2, 1): 1, sq(1, 2): 2, sq(1, 4): 2, sq(7, 0): 4})
		if got := strings.Join(paths(g), " "); got != "[17,3]" {
			t.Fatalf("%s: crowning capture %s", rules, got)
		}
	}
}

func TestEndNoPiecesAndBlocked(t *testing.T) {
	g := setup(t, "english", 1, map[int]int8{sq(5, 2): 1, sq(4, 3): 2})
	if err := act(t, g, `{"move":[42,28]}`); err != nil {
		t.Fatal(err)
	}
	if g.end != "nomove" || g.win != 1 || !strings.Contains(g.status(), "no pieces left") {
		t.Fatalf("end %q win %d: %s", g.end, g.win, g.status())
	}
	if err := act(t, g, `{"move":[28,19]}`); err == nil {
		t.Fatal("a move after the end")
	}
	// Player 2's last man stands on (6,1); it moves down, and (7,0), (7,2) and the squares behind them are taken.
	g = setup(t, "english", 1, map[int]int8{sq(7, 0): 1, sq(7, 2): 1, sq(6, 1): 2, sq(5, 0): 1, sq(5, 2): 1, sq(5, 6): 1})
	if err := act(t, g, `{"move":[46,37]}`); err != nil {
		t.Fatal(err)
	}
	if g.end != "nomove" || g.win != 1 || !strings.Contains(g.status(), "no move left") {
		t.Fatalf("blocked: end %q win %d: %s", g.end, g.win, g.status())
	}
}

func TestDraws(t *testing.T) {
	// Two kings each walk back and forth: the same position for the third time.
	g := setup(t, "english", 1, map[int]int8{sq(7, 0): 3, sq(0, 7): 4})
	g.reps = map[string]int{g.p.key(): 1}
	seq := []string{`[56,49]`, `[7,14]`, `[49,56]`, `[14,7]`, `[56,49]`, `[7,14]`, `[49,56]`, `[14,7]`}
	for i, s := range seq {
		if err := act(t, g, `{"move":`+s+`}`); err != nil {
			t.Fatalf("turn %d: %v", i, err)
		}
	}
	if g.end != "repeat" || g.win != 0 {
		t.Fatalf("end %q", g.end)
	}
	// 40 king moves each without a capture: a draw.
	// The flying kings stand off each other's lines.
	g = setup(t, "german", 1, map[int]int8{sq(7, 2): 3, sq(0, 1): 4})
	walk := [][2]int{{58, 51}, {1, 8}, {51, 58}, {8, 1}}
	for i := 0; i < quietLimit && !g.over(); i++ {
		w := walk[i%len(walk)]
		g.reps = map[string]int{} // only the quiet count here
		if err := g.play([]int{w[0], w[1]}); err != nil {
			t.Fatalf("turn %d: %v", i, err)
		}
	}
	if g.end != "quiet" {
		t.Fatalf("end %q after %d quiet turns", g.end, g.quiet)
	}
}

func TestUndoAndTablet(t *testing.T) {
	g := newState(t, `{"mode":"two"}`)
	act(t, g, `{"move":[40,33]}`)
	act(t, g, `{"move":[17,24]}`)
	if err := act(t, g, `{"undo":true}`); err != nil || len(g.Plies) != 1 || g.p.turn != 2 {
		t.Fatalf("undo: %v, %d plies", err, len(g.Plies))
	}
	g = newState(t, `{"mode":"tablet","level":1,"human":2}`)
	if err := act(t, g, `{"move":[17,24]}`); err == nil {
		t.Fatal("moved on the tablet's turn")
	}
	f := g.Think()
	if f == nil {
		t.Fatal("the tablet does not play first")
	}
	f(context.Background())()
	if len(g.Plies) != 1 || g.p.turn != 2 || g.Think() != nil {
		t.Fatal("the tablet's move")
	}
	act(t, g, `{"move":[17,24]}`)
	g.Think()(context.Background())()
	if err := act(t, g, `{"undo":true}`); err != nil || len(g.Plies) != 1 || g.p.turn != 2 {
		t.Fatalf("undo against the tablet: %v, %d plies", err, len(g.Plies))
	}
	// A cancelled search gives nothing.
	act(t, g, `{"move":[17,24]}`)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if apply := g.Think()(ctx); apply != nil {
		t.Fatal("a cancelled search played")
	}
}

func TestHint(t *testing.T) {
	g := setup(t, "english", 1, map[int]int8{sq(6, 1): 1, sq(5, 2): 2, sq(3, 4): 2, sq(6, 7): 1, sq(5, 6): 2, sq(0, 1): 2})
	if err := act(t, g, `{"hint":true}`); err != nil {
		t.Fatal(err)
	}
	if v := g.View().(view); len(v.Hint) < 2 {
		t.Fatalf("hint %v", v.Hint)
	}
	if err := g.play(g.hint); err != nil {
		t.Fatalf("the hint is not legal: %v", err)
	}
	if len(g.View().(view).Hint) != 0 {
		t.Fatal("the hint stays after a move")
	}
}

func TestSaveAndHostileFiles(t *testing.T) {
	g := newState(t, `{"mode":"tablet","level":3,"rules":"english"}`)
	act(t, g, `{"move":[40,33]}`)
	g.Think()(context.Background())()
	data, _ := g.Save()
	h, err := load(data)
	if err != nil {
		t.Fatal(err)
	}
	if h.(*state).p != g.p || h.(*state).Rules != "english" {
		t.Fatal("the loaded game differs")
	}
	for _, bad := range []string{
		`{`, `{"mode":"tablet","level":9,"human":1,"rules":"german","plies":[]}`,
		`{"mode":"two","level":1,"human":1,"rules":"pool","plies":[]}`,
		`{"mode":"two","level":1,"human":1,"rules":"german","plies":[[40,33],[40,33]]}`,
		`{"mode":"two","level":1,"human":1,"rules":"german","plies":[[40]]}`,
		`{"mode":"two","level":1,"human":1,"rules":"german","plies":[[-1,99]]}`,
		`{"mode":"two","level":1,"human":1,"rules":"german","plies":[[40,33,26,19,12,5,40,33,26,19,12,5,40,33,26,19,12,5,40,33,26,19,12,5,1]]}`,
		`{"mode":"two","level":1,"human":1,"rules":"german","plies":[],"extra":1}`,
	} {
		if _, err := load([]byte(bad)); err == nil {
			t.Fatalf("loaded %s", bad)
		}
	}
}

// A full game, the tablet against itself; the save of the end loads to the same end.
func TestFullGame(t *testing.T) {
	old := budget
	defer func() { budget = old }()
	budget = [levels + 1]time.Duration{0, 30 * time.Millisecond, 30 * time.Millisecond, 30 * time.Millisecond, 30 * time.Millisecond}
	for _, rules := range []string{"german", "english"} {
		g := newState(t, `{"mode":"two","rules":"`+rules+`"}`)
		rnd := kit.Rand(7, 7)
		for !g.over() {
			m := bestMove(context.Background(), g.p, 2, budget[2], rnd)
			if err := g.play(ints(m.path)); err != nil {
				t.Fatal(err)
			}
		}
		data, _ := g.Save()
		h, err := load(data)
		if err != nil {
			t.Fatal(err)
		}
		if h.(*state).end != g.end || h.(*state).win != g.win {
			t.Fatal("the reloaded end differs")
		}
		t.Logf("%s: %d turns, %s", rules, len(g.Plies), g.status())
	}
}

// The strongest level beats the lowest in most games.
func TestTopBeatsLowest(t *testing.T) {
	old := budget
	defer func() { budget = old }()
	budget = [levels + 1]time.Duration{0, 100 * time.Millisecond, 100 * time.Millisecond, 100 * time.Millisecond, 150 * time.Millisecond}
	for _, rules := range []string{"german", "english"} {
		wins, games := 0, 6
		for i := 0; i < games; i++ {
			g := newState(t, `{"mode":"two","rules":"`+rules+`"}`)
			rnd := kit.Rand(uint64(i), 3)
			top := int8(1 + i%2)
			for !g.over() {
				lv := 1
				if g.p.turn == top {
					lv = 4
				}
				m := bestMove(context.Background(), g.p, lv, budget[lv], rnd)
				if err := g.play(ints(m.path)); err != nil {
					t.Fatal(err)
				}
			}
			if g.win == top {
				wins++
			}
		}
		t.Logf("%s: level 4 won %d of %d against level 1", rules, wins, games)
		if wins*4 < games*3 {
			t.Fatalf("%s: level 4 won only %d of %d", rules, wins, games)
		}
	}
}

// TestSpeed logs the time of one tablet move per level from the start and from a middle game.
func TestSpeed(t *testing.T) {
	for _, rules := range []string{"german", "english"} {
		g := newState(t, `{"mode":"two","rules":"`+rules+`"}`)
		for _, s := range []string{`[40,33]`, `[21,28]`} {
			if err := act(t, g, `{"move":`+s+`}`); err != nil {
				t.Fatal(err)
			}
		}
		for lv := 1; lv <= levels; lv++ {
			start := time.Now()
			bestMove(context.Background(), g.p, lv, budget[lv], kit.Rand(1, 1))
			t.Logf("%s level %d: %v", rules, lv, time.Since(start).Round(time.Millisecond))
		}
	}
}

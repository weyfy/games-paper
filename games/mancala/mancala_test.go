package mancala

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

func newState(t *testing.T, opts string) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(1, 2))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

func act(t *testing.T, g *state, a string) {
	t.Helper()
	if err := g.Act(json.RawMessage(a)); err != nil {
		t.Fatalf("%s: %v", a, err)
	}
}

func sowAt(g *state, i int) error { return g.Act(json.RawMessage(fmt.Sprintf(`{"sow":%d}`, i))) }

// setup puts g on a position, as if it arose in play.
func setup(g *state, b [14]int8, turn int8) { g.p = pos{b: b, turn: turn} }

func total(p pos) int {
	n := 0
	for _, s := range p.b {
		n += int(s)
	}
	return n
}

func TestStart(t *testing.T) {
	g := newState(t, `{"mode":"two"}`)
	v := g.View().(view)
	if fmt.Sprint(v.Pits) != "[4 4 4 4 4 4 0 4 4 4 4 4 4 0]" || v.Turn != 1 || fmt.Sprint(v.Legal) != "[0 1 2 3 4 5]" {
		t.Fatalf("start: %+v", v)
	}
	if v.Status != "{1} to move." || v.From != -1 || v.Caught != -1 {
		t.Fatalf("start status: %+v", v)
	}
}

func TestSowAndExtraTurn(t *testing.T) {
	g := newState(t, `{"mode":"two"}`)
	act(t, g, `{"sow":2}`) // 4 seeds from pit 2: 3, 4, 5 and the store
	v := g.View().(view)
	if fmt.Sprint(v.Pits) != "[4 4 0 5 5 5 1 4 4 4 4 4 4 0]" || v.Turn != 1 || !v.Again || v.To != 6 {
		t.Fatalf("after pit 2: %+v", v)
	}
	if v.Status != "The last seed fell in the store: {1} plays again." {
		t.Fatalf("status: %q", v.Status)
	}
	act(t, g, `{"sow":5}`) // 5 seeds: the store and the other side's 7..10
	v = g.View().(view)
	if fmt.Sprint(v.Pits) != "[4 4 0 5 5 0 2 5 5 5 5 4 4 0]" || v.Turn != 2 || v.Again {
		t.Fatalf("after pit 5: %+v", v)
	}
}

func TestSkipOtherStore(t *testing.T) {
	g := newState(t, `{"mode":"two"}`)
	var b [14]int8
	b[5], b[8] = 10, 1
	setup(g, b, 1)
	act(t, g, `{"sow":5}`) // 6, 7..12, skip 13, 0, 1, 2: ten seeds; 2 was empty, so pit 10 is captured
	want := "[1 1 0 0 0 0 3 1 2 1 0 1 1 0]"
	if fmt.Sprint(g.p.b) != want || g.p.turn != 2 {
		t.Fatalf("sowing past the other store: %v, want %v", g.p.b, want)
	}
	// the second player skips the first player's store too
	b = [14]int8{}
	b[12], b[3] = 9, 1
	setup(g, b, 2)
	act(t, g, `{"sow":12}`) // 13, 0..5, skip 6, 7, 8; 8 was empty, so pit 4 is captured
	if fmt.Sprint(g.p.b) != "[1 1 1 2 0 1 0 1 0 0 0 0 0 3]" || g.p.turn != 1 || g.p.b[6] != 0 {
		t.Fatalf("second player's sowing: %v", g.p.b)
	}
	if total(g.p) != 10 {
		t.Fatal("seeds lost")
	}
}

func TestCapture(t *testing.T) {
	g := newState(t, `{"mode":"tablet","human":1,"level":1}`)
	var b [14]int8
	b[0], b[1], b[9], b[10] = 1, 2, 5, 2
	setup(g, b, 1)
	act(t, g, `{"sow":1}`) // 2 seeds: pits 2 and 3; 3 was empty, the opposite pit 9 holds 5
	if g.p.b[6] != 6 || g.p.b[3] != 0 || g.p.b[9] != 0 || g.last.caught != 9 || g.p.turn != 2 {
		t.Fatalf("capture: %v %+v", g.p.b, g.last)
	}
	if v := g.View().(view); v.Status != "You captured. The tablet thinks." || v.Caught != 9 {
		t.Fatalf("status: %+v", v)
	}
	// no capture when the opposite pit is empty: the seed stays
	b = [14]int8{}
	b[1], b[0], b[10] = 2, 1, 3
	setup(g, b, 1)
	g.end = ""
	if err := g.play(1); err != nil {
		t.Fatal(err)
	}
	if g.p.b[3] != 1 || g.p.b[6] != 0 || g.last.caught != -1 {
		t.Fatalf("an empty opposite pit captured: %v", g.p.b)
	}
	// no capture in an empty pit on the other side
	b = [14]int8{}
	b[5], b[0], b[4] = 3, 1, 2
	setup(g, b, 1)
	if err := g.play(5); err != nil {
		t.Fatal(err)
	}
	if g.p.b[8] != 1 || g.p.b[6] != 1 || g.last.caught != -1 {
		t.Fatalf("a capture on the other side: %v", g.p.b)
	}
	// a lap of 13 seeds ends in the emptied start pit and captures
	b = [14]int8{}
	b[0], b[12], b[2] = 13, 3, 1
	setup(g, b, 1)
	if err := g.play(0); err != nil {
		t.Fatal(err)
	}
	if g.p.b[0] != 0 || g.p.b[12] != 0 || g.p.b[6] != 1+1+4 || g.last.caught != 12 {
		t.Fatalf("a lap capture: %v %+v", g.p.b, g.last)
	}
}

func TestIllegal(t *testing.T) {
	g := newState(t, `{"mode":"two"}`)
	for _, a := range []string{`{"sow":7}`, `{"sow":6}`, `{"sow":13}`, `{"sow":-1}`, `{"sow":14}`, `{}`, `{"sow":1,"x":1}`, `{"sow":"a"}`} {
		if err := g.Act(json.RawMessage(a)); err == nil {
			t.Fatalf("%s was allowed", a)
		}
	}
	act(t, g, `{"sow":0}`)
	if err := sowAt(g, 0); err == nil {
		t.Fatal("an empty pit was sown")
	}
	if err := sowAt(g, 1); err == nil {
		t.Fatal("the first player moved twice")
	}
	if len(g.Plies) != 1 {
		t.Fatal("an illegal move was kept")
	}
}

func TestEnds(t *testing.T) {
	g := newState(t, `{"mode":"two"}`)
	// the first player sows the last seed off the own side: the second sweeps 8 into the store
	var b [14]int8
	b[5], b[6], b[7], b[12], b[13] = 1, 20, 3, 5, 19
	setup(g, b, 1)
	act(t, g, `{"sow":5}`)
	v := g.View().(view)
	if !v.Over || v.Winner != 2 || v.Pits[6] != 21 || v.Pits[13] != 27 || v.Status != "{2} wins, 27 to 21." || len(v.Legal) != 0 {
		t.Fatalf("end: %+v", v)
	}
	if err := sowAt(g, 7); err == nil {
		t.Fatal("a move after the end")
	}
	// a sowing that empties the other side ends the game too, by capture: the mover sweeps
	g = newState(t, `{"mode":"tablet","human":2,"level":1}`)
	b = [14]int8{}
	b[0], b[10], b[6], b[13] = 2, 4, 20, 19 // pit 0 sows into 1 and 2; 2 was empty: pit 10 is captured
	setup(g, b, 1)
	if err := g.play(0); err != nil {
		t.Fatal(err)
	}
	if v := g.View().(view); !v.Over || v.Winner != 1 || v.Pits[6] != 26 || v.Pits[13] != 19 || v.Status != "The tablet wins, 26 to 19." {
		t.Fatalf("end by capture: %+v", v)
	}
	// a draw, 24 to 24
	g = newState(t, `{"mode":"tablet","human":1,"level":1}`)
	b = [14]int8{}
	b[5], b[6], b[8], b[13] = 1, 23, 1, 23
	setup(g, b, 1)
	if err := g.play(5); err != nil {
		t.Fatal(err)
	}
	if v := g.View().(view); !v.Over || v.Winner != 0 || v.Status != "Draw: 24 to 24." {
		t.Fatalf("draw: %+v", v)
	}
	// the last seed in the store with an empty side ends the game, no extra turn
	g = newState(t, `{"mode":"tablet","human":1,"level":1}`)
	b = [14]int8{}
	b[5], b[6], b[8], b[13] = 1, 30, 1, 16
	setup(g, b, 1)
	if err := g.play(5); err != nil {
		t.Fatal(err)
	}
	if v := g.View().(view); !v.Over || v.Again || v.Status != "You win, 31 to 17." {
		t.Fatalf("store end: %+v", v)
	}
	// a game without end is cut off as a draw
	g = newState(t, `{"mode":"two"}`)
	g.Plies = make([]int, maxPlies-1)
	act(t, g, `{"sow":0}`)
	if v := g.View().(view); !v.Over || v.Winner != 0 || v.Status != "Draw: the game is too long." {
		t.Fatalf("long: %+v", v)
	}
}

func TestUndoAndTablet(t *testing.T) {
	budget = [levels + 1]time.Duration{0, 50 * time.Millisecond, 50 * time.Millisecond, 50 * time.Millisecond, 50 * time.Millisecond}
	g := newState(t, `{"mode":"tablet","human":1,"level":3}`)
	if g.Think() != nil {
		t.Fatal("the tablet thinks on the player's turn")
	}
	act(t, g, `{"sow":2}`) // extra turn: still the player's
	if g.Think() != nil {
		t.Fatal("the tablet thinks during an extra turn of the player")
	}
	act(t, g, `{"sow":0}`)
	if err := sowAt(g, 1); err == nil {
		t.Fatal("the player moved on the tablet's turn")
	}
	// the tablet plays until it is the player's turn; the helper asks again after each sowing
	for i := 0; g.Think() != nil; i++ {
		job := g.Think()
		apply := job(context.Background())
		if apply == nil {
			t.Fatal("no move")
		}
		apply()
		if i > 20 {
			t.Fatal("the tablet does not stop")
		}
	}
	if g.p.turn != 1 && g.end == "" {
		t.Fatal("the turn is not back with the player")
	}
	n := len(g.Plies)
	act(t, g, `{"undo":true}`)
	if len(g.Plies) != 1 || g.p.turn != 1 {
		t.Fatalf("undo went back to %d plies (of %d), turn %d", len(g.Plies), n, g.p.turn)
	}
	act(t, g, `{"undo":true}`)
	if len(g.Plies) != 0 || g.Think() != nil {
		t.Fatal("undo to the start")
	}
	if err := g.Act(json.RawMessage(`{"undo":true}`)); err == nil {
		t.Fatal("undo with nothing to undo")
	}
	// a stale result is dropped, and a cancelled search gives none
	act(t, g, `{"sow":0}`)
	job := g.Think()
	apply := job(context.Background())
	act(t, g, `{"undo":true}`)
	apply()
	if len(g.Plies) != 0 {
		t.Fatal("a stale tablet move was applied")
	}
	act(t, g, `{"sow":0}`)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if g.Think()(ctx) != nil {
		t.Fatal("a cancelled search gave a move")
	}
	// the tablet moves first when the player takes the second side
	h := newState(t, `{"mode":"tablet","human":2,"level":1}`)
	if h.Think() == nil || h.View().(view).Status != "The tablet thinks." {
		t.Fatal("the tablet does not open")
	}
}

func TestHint(t *testing.T) {
	g := newState(t, `{"mode":"two"}`)
	act(t, g, `{"hint":true}`)
	if v := g.View().(view); v.Hint < 0 || v.Hint > 5 {
		t.Fatalf("hint: %d", v.Hint)
	}
	// the hint is a legal pit, and it goes when a move is made
	var b [14]int8
	b[0], b[3], b[9], b[6], b[13] = 1, 3, 6, 20, 21
	setup(g, b, 1)
	act(t, g, `{"hint":true}`)
	if !g.p.legal(g.hint) {
		t.Fatalf("hint %d is not a move", g.hint)
	}
	act(t, g, fmt.Sprintf(`{"sow":%d}`, g.hint))
	if g.hint != -1 {
		t.Fatal("the hint stays after a move")
	}
	g.end = "empty"
	if err := g.Act(json.RawMessage(`{"hint":true}`)); err == nil {
		t.Fatal("a hint after the end")
	}
}

// TestHintFindsCapture: pit 0 drops its seed in empty pit 1 and takes the 10 seeds opposite.
func TestHintFindsCapture(t *testing.T) {
	g := newState(t, `{"mode":"two"}`)
	var b [14]int8
	b[0], b[3], b[4], b[11], b[12], b[6], b[13] = 1, 1, 1, 10, 1, 10, 14
	setup(g, b, 1)
	act(t, g, `{"hint":true}`)
	if g.hint != 0 {
		t.Fatalf("the hint is pit %d, not the capture", g.hint)
	}
}

func TestSaveAndHostileFiles(t *testing.T) {
	g := newState(t, `{"mode":"tablet","human":1,"level":4}`)
	act(t, g, `{"sow":2}`)
	act(t, g, `{"sow":5}`)
	data, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	h, err := load(data)
	if err != nil {
		t.Fatal(err)
	}
	if h.(*state).p != g.p || fmt.Sprint(h.View()) != fmt.Sprint(g.View()) {
		t.Fatal("the loaded game differs")
	}
	long := make([]string, maxPlies+1)
	for i := range long {
		long[i] = "0"
	}
	for _, bad := range []string{
		`{`, `[]`, `{"mode":"x","level":1,"human":1,"plies":[]}`,
		`{"mode":"tablet","level":9,"human":1,"plies":[]}`,
		`{"mode":"tablet","level":1,"human":3,"plies":[]}`,
		`{"mode":"two","level":1,"human":1,"plies":[7]}`,
		`{"mode":"two","level":1,"human":1,"plies":[6]}`,
		`{"mode":"two","level":1,"human":1,"plies":[0,0]}`,
		`{"mode":"two","level":1,"human":1,"plies":[2,2]}`,
		`{"mode":"two","level":1,"human":1,"plies":[-5]}`,
		`{"mode":"two","level":1,"human":1,"plies":[99]}`,
		`{"mode":"two","level":1,"human":1,"plies":[1.5]}`,
		`{"mode":"two","level":1,"human":1,"plies":[` + strings.Join(long, ",") + `]}`,
		`{"mode":"two","level":1,"human":1,"plies":[],"extra":1}`,
	} {
		if _, err := load([]byte(bad)); err == nil {
			t.Fatalf("loaded %s", bad)
		}
	}
	for _, bad := range []string{`{"mode":"x"}`, `{"level":0}`, `{"human":0}`, `{"seeds":3}`} {
		if _, err := newGame(json.RawMessage(bad), kit.Rand(1, 1)); err == nil {
			t.Fatalf("new game with %s", bad)
		}
	}
}

// playOut lets two levels play a whole game; it returns the winner (0 for a draw) and the plies.
func playOut(t *testing.T, first, second int, seed uint64) (int8, int) {
	t.Helper()
	g := newState(t, `{"mode":"two"}`)
	rnd := kit.Rand(seed, 7)
	for g.end == "" {
		lv := first
		if g.p.turn == 2 {
			lv = second
		}
		i := bestMove(context.Background(), g.p, lv, budget[lv], rnd)
		if err := g.play(int(i)); err != nil {
			t.Fatalf("level %d played %d: %v", lv, i, err)
		}
		if total(g.p) != 48 {
			t.Fatalf("seeds lost: %v", g.p.b)
		}
	}
	if g.end != "empty" || g.p.b[6]+g.p.b[13] != 48 {
		t.Fatalf("bad end: %s %v", g.end, g.p.b)
	}
	data, _ := g.Save()
	if _, err := load(data); err != nil {
		t.Fatalf("a full game does not load: %v", err)
	}
	return g.win, len(g.Plies)
}

func TestFullGame(t *testing.T) {
	budget = [levels + 1]time.Duration{0, 20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond, 20 * time.Millisecond}
	w, n := playOut(t, 2, 2, 3)
	t.Logf("level 2 against itself: winner %d after %d sowings", w, n)
}

func TestTopBeatsLowest(t *testing.T) {
	budget = [levels + 1]time.Duration{0, 100 * time.Millisecond, 100 * time.Millisecond, 100 * time.Millisecond, 150 * time.Millisecond}
	wins := 0
	for i := 0; i < 6; i++ {
		top := int8(1 + i%2)
		var w int8
		if top == 1 {
			w, _ = playOut(t, 4, 1, uint64(i))
		} else {
			w, _ = playOut(t, 1, 4, uint64(i))
		}
		if w == top {
			wins++
		}
	}
	t.Logf("level 4 beat level 1 in %d of 6 games", wins)
	if wins < 5 {
		t.Fatalf("level 4 won only %d of 6", wins)
	}
}

// TestSpeed logs the time of one tablet move per level from the opening, with the real limits.
func TestSpeed(t *testing.T) {
	budget = [levels + 1]time.Duration{0, time.Second / 2, time.Second / 2, time.Second, 2 * time.Second}
	g := newState(t, `{"mode":"two"}`)
	for _, i := range []int{2, 5, 9} {
		if err := g.play(i); err != nil {
			t.Fatal(err)
		}
	}
	start := time.Now()
	h := bestMove(context.Background(), g.p, 0, 0, kit.Rand(1, 1))
	t.Logf("hint: %v (pit %d)", time.Since(start), h)
	for lv := 1; lv <= levels; lv++ {
		start := time.Now()
		i := bestMove(context.Background(), g.p, lv, budget[lv], kit.Rand(1, uint64(lv)))
		el := time.Since(start)
		t.Logf("level %d: %v (pit %d)", lv, el, i)
		if el > budget[lv]+200*time.Millisecond {
			t.Fatalf("level %d took %v", lv, el)
		}
	}
}

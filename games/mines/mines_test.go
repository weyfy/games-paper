package mines

import (
	"encoding/json"
	"fmt"
	"math/bits"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

func act(t *testing.T, g kit.Game, s string) {
	t.Helper()
	if err := g.Act(json.RawMessage(s)); err != nil {
		t.Fatalf("%s: %v", s, err)
	}
}

func refuse(t *testing.T, g kit.Game, s string) {
	t.Helper()
	before, _ := g.Save()
	if err := g.Act(json.RawMessage(s)); err == nil {
		t.Fatalf("%s was taken", s)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("%s failed but changed the game", s)
	}
}

func vw(g kit.Game) view { return g.View().(view) }

// fixed makes a small game with the mines at the given cells, as if the first tap had made them.
func fixed(t *testing.T, mines ...int) *state {
	t.Helper()
	g0, err := newGame(json.RawMessage(`{"size":"small"}`), kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	g := g0.(*state)
	g.Mines = mines
	g.init()
	return g
}

// The numbers, a flag, the guard of a flag, the chord, a mine, undo and the win, on a known field.
func TestRulesOnAKnownField(t *testing.T) {
	// 9 x 9; mines at (1,0), (0,1) and (8,8). Cell (0,0) touches two mines.
	g := fixed(t, 1, 9, 80)
	refuse(t, g, `{"open":81}`)
	refuse(t, g, `{"open":-1}`)
	refuse(t, g, `{"flag":81}`)
	act(t, g, `{"open":40}`) // the middle: a 0, it opens the wide area
	v := vw(g)
	if v.Cells[40] != '0' || v.Cells[10] != '2' || v.Cells[2] != '1' || v.Cells[0] != '.' || v.Cells[1] != '.' || v.Cells[9] != '.' {
		t.Fatalf("numbers after the first tap:\n%s", grid(v))
	}
	if v.Cells[79] != '1' || v.Cells[71] != '1' || v.Cells[70] != '1' || v.Cells[80] != '.' {
		t.Fatalf("numbers at the far corner:\n%s", grid(v))
	}
	refuse(t, g, `{"flag":40}`) // an open cell takes no flag
	refuse(t, g, `{"open":10}`) // the 2 at (1,1): no flags round it yet
	act(t, g, `{"flag":1}`)
	refuse(t, g, `{"open":1}`) // a flag guards its cell
	act(t, g, `{"flag":0}`)    // a wrong flag
	if v := vw(g); v.Left != v.Mines-2 {
		t.Fatalf("mines left: %d of %d", v.Left, v.Mines)
	}
	act(t, g, `{"open":10}`) // the chord: two flags round the 2 open (0,1), a mine
	v = vw(g)
	if !v.Lost || v.Cells[9] != '!' || v.Cells[0] != 'x' || v.Cells[1] != 'f' || v.Cells[80] != '*' {
		t.Fatalf("after the bad chord: lost %v\n%s", v.Lost, grid(v))
	}
	refuse(t, g, `{"open":2}`)
	refuse(t, g, `{"flag":2}`)
	act(t, g, `{"undo":true}`)
	if v = vw(g); v.Lost || v.Cells[9] != '.' || v.Cells[0] != 'f' {
		t.Fatalf("undo kept the mine that went off:\n%s", grid(v))
	}
	act(t, g, `{"flag":0}`) // the wrong flag away
	act(t, g, `{"flag":9}`)
	act(t, g, `{"open":10}`) // the chord opens (0,0): the last safe cell
	v = vw(g)
	if !v.Won || v.Cells[0] != '2' || v.Cells[80] != 'f' || v.Status != "Field cleared." {
		t.Fatalf("not won:\n%s", grid(v))
	}
	refuse(t, g, `{"open":5}`)
	refuse(t, g, `{"flag":5}`)
	refuse(t, g, `{"hint":true}`)
	refuse(t, g, `{"undo":true,"open":3}`)
	refuse(t, g, `{}`)
}

func grid(v view) string {
	var b strings.Builder
	for y := 0; y < v.H; y++ {
		b.WriteString(v.Cells[y*v.W:(y+1)*v.W] + "\n")
	}
	return b.String()
}

// The first tap is always safe and opens an area; the field has the size's count of mines.
func TestFirstTapOpensAnArea(t *testing.T) {
	for name, sz := range sizes {
		for seed := uint64(1); seed <= 40; seed++ {
			g0, _ := newGame(json.RawMessage(`{"size":"`+name+`"}`), kit.Rand(seed, 3))
			g := g0.(*state)
			refuse(t, g, `{"hint":true}`)
			first := int(seed*37) % (sz.W * sz.H)
			act(t, g, fmt.Sprintf(`{"open":%d}`, first))
			v := vw(g)
			if v.Lost || v.Cells[first] != '0' || len(g.Mines) != sz.Mines {
				t.Fatalf("%s seed %d: first tap at %d gave %q, %d mines", name, seed, first, v.Cells[first], len(g.Mines))
			}
			if n := strings.Count(v.Cells, "."); n > sz.W*sz.H-4 { // a corner tap opens at least its 4 cells
				t.Fatalf("%s seed %d: the first tap opened no area", name, seed)
			}
		}
	}
}

// The generator's proof: per size 2000 fields, each from a random first tap, each solved by the sure rules alone.
// GAMES_MINES_FIELDS=n changes the count. The slowest field is the time a first tap waits.
func TestEveryFieldSolvesWithoutGuess(t *testing.T) {
	fields := 2000
	if n, err := fmt.Sscan(os.Getenv("GAMES_MINES_FIELDS"), &fields); n != 1 || err != nil {
		fields = 2000
	}
	names := []string{"small", "medium", "large"}
	for _, name := range names {
		sz := sizes[name]
		var times []time.Duration
		for k := 0; k < fields; k++ {
			g0, _ := newGame(json.RawMessage(`{"size":"`+name+`"}`), kit.Rand(uint64(k), 11))
			g := g0.(*state)
			first := int(kit.Rand(uint64(k), 12).IntN(sz.W * sz.H))
			t0 := time.Now()
			if err := g.generate(first); err != nil {
				t.Fatalf("%s field %d: %v", name, k, err)
			}
			times = append(times, time.Since(t0))
			ok, err := Solve(sz.W, sz.H, g.field, first)
			if err != nil || !ok {
				t.Fatalf("%s field %d: solved %v, %v", name, k, ok, err)
			}
			if len(g.Mines) != sz.Mines || g.field[first] || count(g.field, g.nb, first) != 0 {
				t.Fatalf("%s field %d: %d mines, first tap not a 0", name, k, len(g.Mines))
			}
			// The game itself: hints alone clear the field, never a mine.
			if k < 50 {
				act(t, g, fmt.Sprintf(`{"open":%d}`, first))
				for !vw(g).Won {
					act(t, g, `{"hint":true}`)
					if vw(g).Lost {
						t.Fatalf("%s field %d: a hint set a mine off", name, k)
					}
				}
			}
		}
		slices.Sort(times)
		var sum time.Duration
		for _, d := range times {
			sum += d
		}
		t.Logf("%s %dx%d, %d mines: %d fields solved by sure steps; time per field mean %v, 99%% %v, slowest %v",
			name, sz.W, sz.H, sz.Mines, fields, sum/time.Duration(len(times)), times[len(times)*99/100], times[len(times)-1])
	}
}

// The solver's rules are sound: on small boards, every cell it calls safe or a mine is so in every field that
// fits the open numbers and the count of mines. The check counts all fields; it shares no rule with the solver.
func TestDeductionsAreSure(t *testing.T) {
	checked := 0
	for seed := uint64(1); seed <= 1500; seed++ {
		r := kit.Rand(seed, 5)
		w, h := 4+r.IntN(3), 3+r.IntN(3)
		n := 2 + r.IntN(w*h/4)
		field := make([]bool, w*h)
		for _, c := range r.Perm(w * h)[:n] {
			field[c] = true
		}
		b := newBoard(w, h, n)
		// Open a few random safe cells, then follow the solver while it finds steps.
		for k := 0; k < 1+r.IntN(4); k++ {
			c := r.IntN(w * h)
			if !field[c] {
				b.open(field, c)
			}
		}
		for round := 0; round < 30; round++ {
			safe, mines, ok := b.deduce()
			if !ok {
				t.Fatalf("seed %d: a real field contradicts itself", seed)
			}
			if len(safe)+len(mines) == 0 {
				break
			}
			sureSafe, sureMine := brute(b, w*h)
			for _, s := range safe {
				if !sureSafe[s] {
					t.Fatalf("seed %d: cell %d called safe, but some field fits with a mine there", seed, s)
				}
			}
			for _, m := range mines {
				if !sureMine[m] {
					t.Fatalf("seed %d: cell %d called a mine, but some field fits without one", seed, m)
				}
			}
			checked += len(safe) + len(mines)
			for _, m := range mines {
				b.mine[m] = true
			}
			for _, s := range safe {
				if !b.open(field, s) {
					t.Fatalf("seed %d: a safe cell is a mine", seed)
				}
			}
		}
	}
	if checked < 2000 {
		t.Fatalf("only %d steps checked", checked)
	}
	t.Logf("%d steps of the solver checked against every fitting field", checked)
}

// brute lists every placement of the mines that fits what the board shows, and tells which hidden cells are
// safe in all of them and which are mines in all of them.
func brute(b *board, n int) (safe, mine []bool) {
	safe, mine = make([]bool, n), make([]bool, n)
	var free []int
	for i := 0; i < n; i++ {
		if b.num[i] == closed {
			free = append(free, i)
		}
	}
	any := false
	allMine, noMine := uint64(1<<len(free)-1), uint64(1<<len(free)-1)
	f := make([]bool, n)
	for set := uint64(0); set < 1<<len(free); set++ {
		if bits.OnesCount64(set) != b.n {
			continue
		}
		clear(f)
		fits := true
		for k, c := range free {
			f[c] = set>>k&1 == 1
			if b.mine[c] && !f[c] {
				fits = false
			}
		}
		for i := 0; i < n && fits; i++ {
			if b.num[i] != closed {
				fits = count(f, b.nb, i) == b.num[i]
			}
		}
		if !fits {
			continue
		}
		any = true
		allMine &= set
		noMine &= ^set
	}
	if !any {
		panic("no field fits")
	}
	for k, c := range free {
		safe[c] = noMine>>k&1 == 1
		mine[c] = allMine>>k&1 == 1
	}
	return safe, mine
}

// Save and load in the middle of a field: the same view and the same save; Undo still works after it.
func TestSaveAndLoadMidField(t *testing.T) {
	g0, _ := newGame(json.RawMessage(`{"size":"medium"}`), kit.Rand(9, 9))
	g := g0.(*state)
	act(t, g, `{"open":70}`)
	act(t, g, `{"hint":true}`)
	act(t, g, `{"hint":true}`)
	for i := range g.field {
		if g.field[i] && g.Cells[i] == '.' {
			act(t, g, fmt.Sprintf(`{"flag":%d}`, i))
			break
		}
	}
	b, _ := g.Save()
	h, err := load(b)
	if err != nil {
		t.Fatal(err)
	}
	b2, _ := h.Save()
	v1, v2 := vw(g), vw(h)
	v1.Hint, v2.Hint = 0, 0
	if string(b) != string(b2) || v1 != v2 {
		t.Fatalf("save and load differ")
	}
	act(t, h, `{"undo":true}`)
	act(t, h, `{"undo":true}`)
	if vw(h).Undos != 2 {
		t.Fatal("undo after load")
	}
}

// A hostile save never loads.
func TestHostileSaves(t *testing.T) {
	g0, _ := newGame(json.RawMessage(`{"size":"small"}`), kit.Rand(4, 4))
	g := g0.(*state)
	act(t, g, `{"open":0}`)
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatal(err)
	}
	var mineCell, safeHidden int
	for i := range g.field {
		if g.field[i] {
			mineCell = i
		} else if g.Cells[i] == '.' {
			safeHidden = i
		}
	}
	bad := map[string]func(s *state){
		"size":          func(s *state) { s.Size = "huge" },
		"short cells":   func(s *state) { s.Cells = s.Cells[1:] },
		"odd cell":      func(s *state) { s.Cells = "z" + s.Cells[1:] },
		"too few mines": func(s *state) { s.Mines = s.Mines[1:] },
		"twin mines":    func(s *state) { s.Mines[1] = s.Mines[0] },
		"mine outside":  func(s *state) { s.Mines[0] = 81 },
		"open mine":     func(s *state) { c := []byte(s.Cells); c[mineCell] = 'o'; s.Cells = string(c) },
		"boom outside":  func(s *state) { s.Boom = 99 },
		"boom no mine":  func(s *state) { s.Boom = 0 },
		// The boom must be an open mine. A hidden cell as the boom passes every other check (M4 of the 0.6.0
		// review): only the check of the boom itself refuses it.
		"boom hidden mine": func(s *state) { s.Boom = mineCell },
		"boom hidden safe": func(s *state) { s.Boom = safeHidden },
		"history":          func(s *state) { s.History = append(s.History, step{Open: []int{safeHidden}}) },
		"empty step":       func(s *state) { s.History = append(s.History, step{}) },
		"long history":     func(s *state) { s.History = make([]step, maxHistory+1) },
		"open, no field":   func(s *state) { s.Mines = []int{} },
		"undos":            func(s *state) { s.Undos = -1 },
	}
	keys := make([]string, 0, len(bad))
	for k := range bad {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		var s state
		if err := json.Unmarshal(good, &s); err != nil {
			t.Fatal(err)
		}
		bad[k](&s)
		b, _ := json.Marshal(&s)
		if _, err := load(b); err == nil {
			t.Errorf("%s: loaded", k)
		}
	}
	for _, s := range []string{`{}`, `[]`, `{"size":"small","extra":1}`, `{"size":"small"} {}`} {
		if _, err := load([]byte(s)); err == nil {
			t.Errorf("%s: loaded", s)
		}
	}
}

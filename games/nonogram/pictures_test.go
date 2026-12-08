package nonogram

import (
	"encoding/json"
	"strings"
	"testing"

	"gamespaper/kit"
)

// partial runs line logic and returns the grid it reaches: '#' filled, '.' empty, '?' unknown.
func partial(rows, cols [][]int) []string {
	n := len(rows)
	grid := make([]int8, n*n)
	for changed := true; changed; {
		changed = false
		for k := 0; k < 2*n; k++ {
			idx := func(j int) int {
				if k < n {
					return k*n + j
				}
				return j*n + (k - n)
			}
			clue := rows
			ci := k
			if k >= n {
				clue, ci = cols, k-n
			}
			line := make([]int8, n)
			for j := range line {
				line[j] = grid[idx(j)]
			}
			out, ok := solveLine(line, clue[ci])
			if !ok {
				return []string{"contradiction"}
			}
			for j := range line {
				if out[j] != line[j] {
					grid[idx(j)], changed = out[j], true
				}
			}
		}
	}
	var out []string
	for i := 0; i < n; i++ {
		b := []byte{}
		for j := 0; j < n; j++ {
			b = append(b, "?#."[grid[i*n+j]])
		}
		out = append(out, string(b))
	}
	return out
}

func picClues(p picture) (rows, cols [][]int) {
	g := &state{Size: len(p.Rows), Sol: p.sol()}
	g.clues()
	return g.rows, g.cols
}

// Every picture is square at 5, 10 or 15, uses palette letters only, has a short name unique over all sizes, and line logic
// alone solves it; the independent counter of unique_test.go finds exactly one solution.
func TestPicturesSolveByLineLogic(t *testing.T) {
	count := map[int]int{}
	names := map[string]bool{}
	for _, p := range pictures {
		n := len(p.Rows)
		if !sizes[n] {
			t.Errorf("%s: %d rows", p.Name, n)
			continue
		}
		for _, r := range p.Rows {
			if len(r) != n {
				t.Errorf("%s: row %q is not %d long", p.Name, r, n)
			}
			for _, c := range r {
				if c != '.' && !strings.ContainsRune(paintLetters, c) {
					t.Errorf("%s: letter %q is not in the palette", p.Name, c)
				}
			}
		}
		if p.Name == "" || len(p.Name) > 16 || names[p.Name] {
			t.Errorf("name %q: empty, long or twice", p.Name)
		}
		names[p.Name] = true
		rows, cols := picClues(p)
		if !Solvable(rows, cols) {
			t.Errorf("%s (%d): line logic stops at\n%s", p.Name, n, strings.Join(partial(rows, cols), "\n"))
			continue
		}
		if c := countPruned(rows, cols, 2); c != 1 {
			t.Errorf("%s: %d solutions", p.Name, c)
		}
		count[n]++
	}
	t.Logf("pictures that solve: %v", count)
	if count[5]+count[10]+count[15] < 40 || count[5] < 8 || count[10] < 8 || count[15] < 8 {
		t.Errorf("pictures by size: %v; want at least 40, at least 8 of each size", count)
	}
}

// newPic starts a picture game with the given seen list and returns it.
func newPic(t *testing.T, size int, seen []string, seed uint64) *state {
	t.Helper()
	o, _ := json.Marshal(map[string]any{"size": size, "kind": "picture", "seen": seen})
	g, err := newGame(o, kit.Rand(seed, 3))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

// No picture comes twice until every picture of its size was given; then the size starts over, and the other
// sizes keep their list.
func TestNoRepeatUntilAllSeen(t *testing.T) {
	for _, size := range []int{5, 10, 15} {
		all := 0
		for _, p := range pictures {
			if len(p.Rows) == size {
				all++
			}
		}
		seen := []string{"Cat"} // a 10 x 10 picture: it stays in the list while the other sizes go round
		if size == 10 {
			seen = []string{"Heart"}
		}
		got := map[string]bool{}
		for k := 0; k < all; k++ {
			g := newPic(t, size, seen, uint64(100*size+k))
			if got[g.Pic] {
				t.Fatalf("size %d: %s came twice in %d games", size, g.Pic, k+1)
			}
			if len(g.Rows()) != size || !equalBools(pictureNamed(g.Pic).sol(), g.Sol) {
				t.Fatalf("%s is not the drawn picture", g.Pic)
			}
			got[g.Pic] = true
			v := g.View().(view)
			seen = v.Seen
		}
		if len(got) != all {
			t.Fatalf("size %d: %d of %d pictures", size, len(got), all)
		}
		g := newPic(t, size, seen, 7)
		v := g.View().(view)
		if len(v.Seen) != 2 || v.Seen[0] != seen[0] || v.Seen[1] != g.Pic {
			t.Fatalf("size %d: after all were seen the list is %v", size, v.Seen)
		}
	}
	// Unknown names are dropped; a hostile long list is refused.
	if g := newPic(t, 5, []string{"Nothing", "Heart", "Heart"}, 1); len(g.Seen) != 2 || g.Seen[0] != "Heart" {
		t.Fatalf("seen %v", g.Seen)
	}
	long, _ := json.Marshal(map[string]any{"size": 5, "seen": make([]string, 5*len(pictures))})
	if _, err := newGame(long, kit.Rand(1, 1)); err == nil {
		t.Fatal("a long seen list passed")
	}
	for _, o := range []string{`{"kind":"other"}`, `{"kind":"picture","size":7}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Fatalf("%s passed", o)
		}
	}
}

// Rows is the row count of the puzzle (for the test above).
func (g *state) Rows() [][]int { return g.rows }

// A solved picture shows its name and colours; before that the view gives neither away. A random pattern has
// none, and an old save (without "pic" and "seen") loads and plays as before.
func TestSolvedPictureShowsNameAndColours(t *testing.T) {
	g := newPic(t, 10, nil, 5)
	v := g.View().(view)
	if v.Kind != "picture" || v.Name != "" || v.Paint != "" || len(v.Seen) != 1 {
		t.Fatalf("before solving: %+v", v)
	}
	for i, f := range g.Sol {
		if f {
			g.Marks[i] = 1
		}
	}
	v = g.View().(view)
	p := pictureNamed(g.Pic)
	if !v.Solved || v.Name != p.Name || v.Paint != p.paint() || len(v.Paint) != 100 || v.Status != "Solved: "+p.Name+"." {
		t.Fatalf("solved: %+v", v)
	}
	if g.Act(json.RawMessage(`{"reset":true}`)) == nil || !g.Solved() {
		t.Fatal("a solved picture was cleared")
	}
	data, _ := g.Save()
	h, err := load(data)
	if err != nil || h.(*state).Pic != g.Pic || h.View().(view).Name != p.Name {
		t.Fatalf("save and load: %v", err)
	}
	// A save that names a picture with another drawing plays on as a plain puzzle.
	other := strings.Replace(string(data), `"pic":"`+g.Pic+`"`, `"pic":"Heart"`, 1)
	if h, err := load([]byte(other)); err != nil || h.(*state).Pic != "" || h.View().(view).Name != "" {
		t.Fatalf("a mismatched picture: %v", err)
	}

	r, _ := newGame(json.RawMessage(`{"size":5,"kind":"random","seen":["Cat"]}`), kit.Rand(3, 3))
	rs := r.(*state)
	for i, f := range rs.Sol {
		if f {
			rs.Marks[i] = 1
		}
	}
	if v := rs.View().(view); v.Kind != "random" || v.Name != "" || v.Paint != "" || v.Status != "Solved." || len(v.Seen) != 1 {
		t.Fatalf("random: %+v", v)
	}

	// A save of release 0.6.0: a random 5 x 5 pattern, no picture fields.
	old := `{"size":5,"sol":[true,true,false,true,true,true,true,true,true,true,false,true,true,true,false,false,true,true,false,false,true,true,true,true,true],` +
		`"marks":[1,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],"undo":[{"cells":[0],"old":[0]}]}`
	h, err = load([]byte(old))
	if err != nil {
		t.Fatalf("old save: %v", err)
	}
	if v := h.View().(view); v.Kind != "random" || v.Marks[0] != 1 || len(v.Seen) != 0 {
		t.Fatalf("old save view: %+v", v)
	}
}

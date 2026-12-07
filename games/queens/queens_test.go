package queens

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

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

func fresh(t *testing.T, size int) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(`{"size":`+strconv.Itoa(size)+`}`), kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

func tap(t *testing.T, g kit.Game, s int) { t.Helper(); act(t, g, `{"tap":`+strconv.Itoa(s)+`}`) }

// The counts of solutions, as Wikipedia gives them; 12 of the 92 on 8 x 8 differ by more than a turn or mirror.
func TestSolutionCounts(t *testing.T) {
	want := map[int]int{6: 4, 7: 40, 8: 92, 9: 352, 10: 724}
	for n, w := range want {
		if got := len(solutions(n)); got != w {
			t.Fatalf("%d x %d: %d solutions, want %d", n, n, got, w)
		}
	}
	seen := map[string]bool{}
	for _, s := range solutions(8) {
		best := ""
		for k := 0; k < 8; k++ { // the eight turns and mirrors of the board
			img := make([]byte, 8)
			for r, c := range s {
				rr, cc := r, c
				if k&4 != 0 {
					rr, cc = cc, rr
				}
				if k&1 != 0 {
					rr = 7 - rr
				}
				if k&2 != 0 {
					cc = 7 - cc
				}
				img[rr] = byte('0' + cc)
			}
			if best == "" || string(img) < best {
				best = string(img)
			}
		}
		seen[best] = true
	}
	if len(seen) != 12 {
		t.Fatalf("fundamental solutions: %d", len(seen))
	}
}

// Attacks along rows, columns and both diagonals, the marks of the view, the limit of n queens, undo.
func TestRulesFromKnownPositions(t *testing.T) {
	g := fresh(t, 6)
	refuse(t, g, `{"tap":36}`)
	refuse(t, g, `{"tap":-1}`)
	refuse(t, g, `{"undo":true}`)
	tap(t, g, 0) // (0,0)
	v := vw(g)
	for s := 0; s < 36; s++ {
		r, c := s/6, s%6
		want := byte('.')
		if r == 0 || c == 0 || r == c {
			want = 'a'
		}
		if s == 0 {
			want = 'Q'
		}
		if v.Cells[s] != want {
			t.Fatalf("square %d: %c, want %c\n%s", s, v.Cells[s], want, v.Cells)
		}
	}
	tap(t, g, 14) // (2,2): on the same diagonal
	if v := vw(g); v.Cells[0] != 'X' || v.Cells[14] != 'X' || v.Clashes != 1 || !strings.Contains(v.Status, "crossed") {
		t.Fatalf("a diagonal clash: %+v", v)
	}
	tap(t, g, 14) // taps again: the queen goes
	tap(t, g, 13) // (2,1): a knight's move away, no clash
	if v := vw(g); v.Cells[0] != 'Q' || v.Cells[13] != 'Q' || v.Clashes != 0 || v.Placed != 2 {
		t.Fatalf("no clash: %+v", v)
	}
	act(t, g, `{"undo":true}`)
	act(t, g, `{"undo":true}`)
	if v := vw(g); v.Placed != 2 || v.Cells[14] != 'X' || v.Undos != 2 {
		t.Fatalf("two undos: %+v", v)
	}
	// A solution of 6: columns 1 3 5 0 2 4.
	g = fresh(t, 6)
	for r, c := range []int{1, 3, 5, 0, 2} {
		tap(t, g, r*6+c)
	}
	tap(t, g, 5*6+0) // a sixth queen, wrong: it shares column 0
	refuse(t, g, `{"tap":34}`)
	tap(t, g, 30)
	tap(t, g, 34)
	v = vw(g)
	if !v.Won || v.CanUndo || !strings.HasPrefix(v.Status, "Solved") {
		t.Fatalf("solved: %+v", v)
	}
	refuse(t, g, `{"tap":0}`)
	refuse(t, g, `{"undo":true}`)
	refuse(t, g, `{"hint":true}`)
}

// Hints alone solve every size; from a muddled board they take the wrong queens away first.
func TestHintsSolve(t *testing.T) {
	r := kit.Rand(5, 5)
	for n := 6; n <= 10; n++ {
		for k := 0; k < 20; k++ {
			g := fresh(t, n)
			for i := r.IntN(n + 1); i > 0; i-- {
				s := r.IntN(n * n)
				if g.has(s) < 0 {
					tap(t, g, s)
				}
			}
			for steps := 0; !vw(g).Won; steps++ {
				if steps > 3*n {
					t.Fatalf("%d x %d: hints go round", n, n)
				}
				before := len(g.Queens)
				act(t, g, `{"hint":true}`)
				v := vw(g)
				if v.Hint < 0 || (len(g.Queens) > before && v.Cells[v.Hint] == '.') {
					t.Fatalf("hint mark: %+v", v)
				}
			}
		}
	}
}

func TestSaveAndLoad(t *testing.T) {
	g := fresh(t, 8)
	for _, s := range []int{0, 10, 63, 10} {
		tap(t, g, s)
	}
	data, _ := g.Save()
	h, err := load(data)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(g.View())
	b, _ := json.Marshal(h.View())
	if string(a) != string(b) {
		t.Fatalf("view after load:\n%s\n%s", a, b)
	}
	act(t, h, `{"undo":true}`)
	if vw(h).Placed != 3 {
		t.Fatal("undo after load")
	}
	for _, bad := range []string{
		`{"size":5,"queens":[],"history":[],"undos":0,"hints":0}`,
		`{"size":6,"queens":[0,0],"history":[],"undos":0,"hints":0}`,
		`{"size":6,"queens":[36],"history":[],"undos":0,"hints":0}`,
		`{"size":6,"queens":[0,1,2,3,4,5,6],"history":[],"undos":0,"hints":0}`,
		`{"size":6,"queens":[0,1,2,3,4,5],"history":[7],"undos":0,"hints":0}`,
		`{"size":6,"queens":[],"history":[-1],"undos":0,"hints":0}`,
		`{"size":6,"queens":[],"history":[],"undos":0,"hints":-1}`,
	} {
		if _, err := load([]byte(bad)); err == nil {
			t.Fatalf("load took %s", bad)
		}
	}
}

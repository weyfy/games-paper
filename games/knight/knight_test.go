package knight

import (
	"encoding/json"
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

func refuse(t *testing.T, g kit.Game, s string) error {
	t.Helper()
	before, _ := g.Save()
	err := g.Act(json.RawMessage(s))
	if err == nil {
		t.Fatalf("%s was taken", s)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("%s failed but changed the game", s)
	}
	return err
}

func vw(g kit.Game) view { return g.View().(view) }

func fresh(t *testing.T, size int) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(`{"size":`+string(rune('0'+size))+`}`), kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

// The moves of a knight, each square once, undo, and the crossed square that can no longer be reached.
func TestRulesFromKnownPositions(t *testing.T) {
	g := fresh(t, 5)
	if v := vw(g); v.At != -1 || len(v.Next) != 0 || v.Stuck || v.CanUndo {
		t.Fatalf("a fresh board: %+v", v)
	}
	refuse(t, g, `{"go":25}`)
	refuse(t, g, `{"go":-1}`)
	refuse(t, g, `{"undo":true}`)
	act(t, g, `{"go":7}`) // (1,2): any square starts
	v := vw(g)
	if v.At != 7 || v.Nums[7] != 1 || !same(v.Next, []int{0, 4, 10, 14, 16, 18}) {
		t.Fatalf("after the start: %+v", v)
	}
	refuse(t, g, `{"go":8}`) // one step to the side is no knight's move
	refuse(t, g, `{"go":7}`) // the knight's own square
	if v := vw(g); len(v.Cut) != 0 {
		t.Fatalf("nothing is cut yet: %v", v.Cut)
	}
	act(t, g, `{"go":18}`)   // (3,3)
	refuse(t, g, `{"go":7}`) // a knight's move, but visited
	// The corners (0,0) and (0,4) keep one square each, so both would have to be the last: no tour.
	if v := vw(g); !same(v.Cut, []int{0, 4}) || !strings.Contains(v.Status, "crossed") {
		t.Fatalf("two corners with one way each: %+v", v)
	}
	act(t, g, `{"go":11}`) // (2,1)
	act(t, g, `{"go":2}`)  // (0,2): the corner (0,0) has lost both its squares
	v = vw(g)
	if !same(v.Cut, []int{0}) || v.Nums[2] != 4 {
		t.Fatalf("the corner is cut off: %+v", v)
	}
	// (1,2) is not of the corners' colour: on 5 x 5 no tour starts there, and hint says so.
	err := refuse(t, g, `{"hint":true}`)
	if !strings.Contains(err.Error(), "no tour starts from this square") {
		t.Fatalf("hint on a cut board: %v", err)
	}
	act(t, g, `{"undo":true}`)
	if v := vw(g); v.At != 11 || v.Nums[2] != 0 || v.Undos != 1 {
		t.Fatalf("after undo: %+v", v)
	}
}

// A knight with no free square a knight's move away is stuck at once: no move, no hint, but undo.
func TestStuckAtOnce(t *testing.T) {
	g := fresh(t, 5)
	// Greedy by the most onward moves walks into a dead end soon.
	act(t, g, `{"go":12}`)
	for !vw(g).Stuck {
		v := vw(g)
		if v.Won || len(v.Next) == 0 {
			t.Fatalf("no dead end: %+v", v)
		}
		act(t, g, `{"go":`+itoa(v.Next[len(v.Next)-1])+`}`)
	}
	v := vw(g)
	if !strings.HasPrefix(v.Status, "Stuck") || !v.CanUndo || v.Won {
		t.Fatalf("stuck: %+v", v)
	}
	for s := 0; s < 25; s++ {
		if v.Nums[s] == 0 {
			refuse(t, g, `{"go":`+itoa(s)+`}`)
		}
	}
	refuse(t, g, `{"hint":true}`)
	act(t, g, `{"undo":true}`)
	if vw(g).Stuck {
		t.Fatal("still stuck after undo")
	}
}

// Hints alone finish the tour from a corner on every size, quickly; on 5 x 5 the tour is open, never closed.
func TestHintsFinishEveryTour(t *testing.T) {
	for _, n := range []int{5, 6, 8} {
		g := fresh(t, n)
		start := time.Now()
		for !vw(g).Won {
			act(t, g, `{"hint":true}`)
		}
		v := vw(g)
		if v.Hints != n*n || (n == 5 && v.Closed) {
			t.Fatalf("%d x %d by hints: %+v", n, n, v)
		}
		refuse(t, g, `{"hint":true}`)
		refuse(t, g, `{"undo":true}`)
		refuse(t, g, `{"go":0}`)
		t.Logf("%d x %d: tour by %d hints in %v, closed %v", n, n, n*n, time.Since(start), v.Closed)
	}
}

// On 5 x 5 a tour starts only on the squares of the corners' colour (Wikipedia: no closed tour when both sides are
// odd; an open tour must start and end on the colour with one square more). The search proves each case.
func TestFiveByFiveStarts(t *testing.T) {
	for s := 0; s < 25; s++ {
		g := fresh(t, 5)
		g.Path = []int{s}
		budget := 1 << 30
		ok, sure, _ := g.finishes(&budget)
		if !sure || ok != ((s/5+s%5)%2 == 0) {
			t.Fatalf("start %d: ok %v sure %v", s, ok, sure)
		}
	}
	g := fresh(t, 5)
	act(t, g, `{"go":1}`)
	err := refuse(t, g, `{"hint":true}`)
	if !strings.Contains(err.Error(), "start on another") {
		t.Fatalf("hint on a square no tour starts from: %v", err)
	}
}

// Hint from many random starts and wanderings: it either names a square from which the tour finishes, or says
// why not; one hint stays within its budget.
func TestHintFromRandomPlay(t *testing.T) {
	r := kit.Rand(3, 3)
	var slow time.Duration
	for k := 0; k < 300; k++ {
		n := []int{5, 6, 8}[k%3]
		g := fresh(t, n)
		act(t, g, `{"go":`+itoa(r.IntN(n*n))+`}`)
		for steps := r.IntN(n * n / 2); steps > 0 && len(vw(g).Next) > 0; steps-- {
			nx := vw(g).Next
			act(t, g, `{"go":`+itoa(nx[r.IntN(len(nx))])+`}`)
		}
		if vw(g).Stuck {
			continue
		}
		t0 := time.Now()
		err := g.Act(json.RawMessage(`{"hint":true}`))
		slow = max(slow, time.Since(t0))
		if err == nil {
			budget := 1 << 30
			if ok, _, _ := g.finishes(&budget); !ok {
				t.Fatalf("%d x %d: the hint leads nowhere: %v", n, n, g.Path)
			}
		}
	}
	t.Logf("slowest hint %v", slow)
	if slow > 2*time.Second {
		t.Fatalf("a hint took %v", slow)
	}
}

func TestSaveAndLoad(t *testing.T) {
	g := fresh(t, 6)
	for _, s := range []string{`{"go":0}`, `{"go":13}`, `{"go":2}`} {
		act(t, g, s)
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
	if vw(h).At != 13 {
		t.Fatal("undo after load")
	}
	for _, bad := range []string{
		`{"size":7,"path":[],"undos":0,"hints":0}`,
		`{"size":5,"path":[0,1],"undos":0,"hints":0}`,
		`{"size":5,"path":[0,7,0],"undos":0,"hints":0}`,
		`{"size":5,"path":[25],"undos":0,"hints":0}`,
		`{"size":5,"path":[],"undos":-1,"hints":0}`,
		`{"size":5,"path":[],"undos":0,"hints":0,"x":1}`,
	} {
		if _, err := load([]byte(bad)); err == nil {
			t.Fatalf("load took %s", bad)
		}
	}
}

func same(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func itoa(i int) string { b, _ := json.Marshal(i); return string(b) }

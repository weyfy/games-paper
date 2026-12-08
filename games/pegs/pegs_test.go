package pegs

import (
	"encoding/json"
	"fmt"
	"math/bits"
	"slices"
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

func fresh(t *testing.T, board string) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(`{"board":"`+board+`"}`), kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

func jumpJS(from, to int) string { return fmt.Sprintf(`{"jump":{"from":%d,"to":%d}}`, from, to) }

// cell of row r, column c.
func cell(r, c int) int { return r*side + c }

// The shape of both boards, the jump, its refusals, undo, and the count of pegs.
func TestRulesFromKnownPositions(t *testing.T) {
	if n := pegs(boards["cross"].holes); n != 33 {
		t.Fatalf("cross: %d holes", n)
	}
	if n := pegs(makeBoard("french", true, cell(2, 0)).holes); n != 37 {
		t.Fatalf("french: %d holes", n)
	}
	if _, err := newGame(json.RawMessage(`{"board":"square"}`), kit.Rand(1, 1)); err == nil {
		t.Fatal("an unknown board was taken")
	}
	g := fresh(t, "cross")
	v := vw(g)
	if v.Pegs != 32 || v.Cells[24] != '.' || v.Cells[0] != ' ' || v.Cells[2] != 'o' || len(v.Jumps) != 4 || v.CanUndo {
		t.Fatalf("start: %+v", v)
	}
	// Into the middle: from two above, two below, two left and two right.
	for _, j := range v.Jumps {
		if j[2] != 24 || !slices.Contains([]int{cell(1, 3), cell(5, 3), cell(3, 1), cell(3, 5)}, j[0]) {
			t.Fatalf("start jumps: %v", v.Jumps)
		}
	}
	refuse(t, g, jumpJS(cell(0, 3), cell(2, 3))) // onto a peg
	refuse(t, g, jumpJS(cell(1, 3), cell(3, 4))) // not a straight jump
	refuse(t, g, jumpJS(cell(2, 2), cell(4, 4))) // across a diagonal
	refuse(t, g, jumpJS(cell(0, 0), cell(0, 2))) // no hole
	refuse(t, g, jumpJS(cell(0, 3), cell(4, 3))) // too far
	refuse(t, g, `{"undo":true}`)
	refuse(t, g, `{"jump":{"from":10,"to":24},"hint":true}`)
	refuse(t, g, `{"go":1}`)
	act(t, g, jumpJS(cell(1, 3), 24))
	v = vw(g)
	if v.Pegs != 31 || v.Cells[cell(1, 3)] != '.' || v.Cells[cell(2, 3)] != '.' || v.Cells[24] != 'o' || !v.CanUndo || len(v.Jumps) != 3 {
		t.Fatalf("one jump: %+v", v)
	}
	if err := refuse(t, g, jumpJS(cell(3, 3), cell(1, 3))); !strings.Contains(err.Error(), "over a peg") {
		t.Fatalf("over a hole: %v", err)
	}
	if err := refuse(t, g, jumpJS(cell(0, 3), cell(2, 3))); !strings.Contains(err.Error(), "over a peg") {
		t.Fatalf("over a hole: %v", err)
	}
	if err := refuse(t, g, jumpJS(cell(2, 3), cell(2, 5))); !strings.Contains(err.Error(), "no peg") {
		t.Fatalf("from a hole: %v", err)
	}
	act(t, g, jumpJS(cell(4, 3), cell(2, 3)))
	act(t, g, `{"undo":true}`)
	act(t, g, `{"undo":true}`)
	if v := vw(g); v.Pegs != 32 || v.Undos != 2 || v.CanUndo || v.Cells != vw(fresh(t, "cross")).Cells {
		t.Fatalf("two undos: %+v", v)
	}
}

// The class rule: from the middle the cross can end on five holes, the 37-hole board on none; from the left end
// of its third row the 37-hole board can end with one peg (it is not offered: board.go).
func TestClassesAndStarts(t *testing.T) {
	if e := boards["cross"].ends(); !slices.Equal(e, []int{cell(0, 3), cell(3, 0), cell(3, 3), cell(3, 6), cell(6, 3)}) {
		t.Fatalf("cross ends: %v", e)
	}
	middle := makeBoard("french", true, cell(3, 3))
	if e := middle.ends(); len(e) != 0 {
		t.Fatalf("37 holes from the middle: ends %v", e)
	}
	for _, b := range []*board{boards["cross"], makeBoard("french", true, cell(2, 0))} {
		s := newSolver(b, b.endsTable(), 50_000_000)
		if ok, sure, _ := s.solve(b.full()); !ok || !sure {
			t.Fatalf("%s: the start does not solve", b.name)
		}
	}
}

// The table of small positions agrees with a plain search without it.
func TestEndTable(t *testing.T) {
	r := kit.Rand(3, 3)
	for _, b := range []*board{boards["cross"], makeBoard("french", true, cell(2, 0))} {
		name := b.name
		table := b.endsTable()
		ends := b.ends()
		var plain func(p uint64) bool
		plain = func(p uint64) bool {
			if pegs(p) == 1 {
				return slices.Contains(ends, bits.TrailingZeros64(p))
			}
			for _, j := range b.jumps {
				if j.legal(p) && plain(j.apply(p)) {
					return true
				}
			}
			return false
		}
		yes := 0
		for k := 0; k < 3000; k++ {
			// A random position of 2 to endPegs pegs, often made by jumps back from one peg so that some can be solved.
			var p uint64
			if k%2 == 0 {
				p = 1 << ends[r.IntN(len(ends))]
				for n := 1 + r.IntN(endPegs-1); n > 0; n-- {
					var back []jump
					for _, j := range b.jumps {
						if j.undoable(p) {
							back = append(back, j)
						}
					}
					if len(back) == 0 {
						break
					}
					p = back[r.IntN(len(back))].undo(p)
				}
			} else {
				for pegs(p) < 2+r.IntN(endPegs-1) {
					c := r.IntN(side * side)
					if b.has(c) {
						p |= 1 << c
					}
				}
			}
			if pegs(p) < 2 || b.class(p) != b.class(b.full()) {
				continue
			}
			want := plain(p)
			if table[b.key(p)] != want {
				t.Fatalf("%s %x: table %v, search %v", name, p, table[b.key(p)], want)
			}
			if want {
				yes++
			}
		}
		if yes < 300 {
			t.Fatalf("%s: only %d positions could be solved", name, yes)
		}
	}
}

// Hints alone finish a game; after one peg nothing more is taken.
func TestHintsFinish(t *testing.T) {
	for _, name := range []string{"cross"} {
		g := fresh(t, name)
		for steps := 0; !vw(g).Won; steps++ {
			if steps > 40 {
				t.Fatalf("%s: hints go round", name)
			}
			act(t, g, `{"hint":true}`)
			v := vw(g)
			if v.HintFrom < 0 || v.Cells[v.HintTo] != 'o' || v.Cells[v.HintFrom] != '.' {
				t.Fatalf("%s: hint mark %+v", name, v)
			}
		}
		v := vw(g)
		if v.Pegs != 1 || v.CanUndo || !v.Over || !strings.Contains(v.Status, "One peg left") {
			t.Fatalf("%s: won %+v", name, v)
		}
		refuse(t, g, `{"undo":true}`)
		refuse(t, g, `{"hint":true}`)
		refuse(t, g, jumpJS(cell(3, 1), cell(3, 3)))
	}
}

// A game with no jump left and more than one peg: it is over; Undo still works, Hint says why not.
func TestStuck(t *testing.T) {
	g := fresh(t, "cross")
	r := kit.Rand(9, 9) // random jumps until none is left; this seed does not end with one peg

	for !vw(g).Over {
		js := vw(g).Jumps
		j := js[r.IntN(len(js))]
		act(t, g, jumpJS(j[0], j[2]))
	}
	v := vw(g)
	if v.Won || !v.CanUndo || !strings.HasPrefix(v.Status, "No jump is left") {
		t.Fatalf("stuck: %+v", v)
	}
	if err := refuse(t, g, `{"hint":true}`); !strings.Contains(err.Error(), "Undo") {
		t.Fatalf("hint when stuck: %v", err)
	}
	act(t, g, `{"undo":true}`)
	if vw(g).Over {
		t.Fatal("undo after the end")
	}
}

// When the hint finds no way on, it names how many jumps back it found one. A search without a budget agrees:
// one peg can be reached from there, and when the hint says "no longer", from none of the positions after it.
func TestHintSaysHowFarBack(t *testing.T) {
	r := kit.Rand(13, 13)
	named, lost := 0, 0
	for k := 0; k < 400 && named < 12; k++ {
		g := fresh(t, "cross")
		for n := 4 + r.IntN(14); n > 0 && !vw(g).Over; n-- {
			js := vw(g).Jumps
			j := js[r.IntN(len(js))]
			act(t, g, jumpJS(j[0], j[2]))
		}
		if vw(g).Over {
			continue
		}
		err := g.Act(json.RawMessage(`{"hint":true}`))
		if err == nil || strings.Contains(err.Error(), "a few") {
			continue
		}
		var back int
		msg := err.Error()
		if _, e := fmt.Sscanf(msg[strings.LastIndex(msg, "undo "):], "undo %d", &back); e != nil || back < 1 || back > len(g.History) {
			t.Fatalf("hint: %v", err)
		}
		full := newSolver(g.b, g.b.endsTable(), 1<<40)
		p := g.p
		for i := 0; i < back; i++ {
			if strings.Contains(msg, "no longer") {
				if ok, sure, _ := full.solve(p); ok || !sure {
					t.Fatalf("%q, but %d jumps back can be solved", msg, i)
				}
			}
			j, _ := g.b.find(g.History[len(g.History)-1-i])
			p = j.undo(p)
		}
		if ok, _, _ := full.solve(p); !ok {
			t.Fatalf("%q, but that position cannot be solved", msg)
		}
		named++
		if strings.Contains(msg, "no longer") {
			lost++
		}
	}
	t.Logf("hints that named a way back: %d, of them proven lost: %d", named, lost)
	if named < 12 {
		t.Fatalf("only %d hints named a way back", named)
	}
}

// The hint stays within its time: a desktop core takes it in about 0.2 s at most, the tablet's in about 3 s; the
// limit here leaves room for a busy test machine. The work of a hint is fixed by its node budget, so a slow hint
// on a loaded machine is the machine's: the same positions are measured up to three times, and each position
// counts with its fastest time.
func TestHintTime(t *testing.T) {
	const limit = 600 * time.Millisecond
	for _, name := range []string{"cross"} {
		best := map[int]time.Duration{}
		var slowest time.Duration
		for try := 1; try <= 3; try++ {
			r := kit.Rand(11, 11)
			found, back, few := 0, 0, 0
			for k := 0; k < 150; k++ {
				g := fresh(t, name)
				for n := r.IntN(28); n > 0 && !vw(g).Over; n-- {
					js := vw(g).Jumps
					j := js[r.IntN(len(js))]
					act(t, g, jumpJS(j[0], j[2]))
				}
				if vw(g).Over {
					continue
				}
				start := time.Now()
				err := g.Act(json.RawMessage(`{"hint":true}`))
				took := time.Since(start)
				if old, ok := best[k]; !ok || took < old {
					best[k] = took
				}
				switch {
				case err == nil:
					found++
				case strings.Contains(err.Error(), "a few"):
					few++
				default:
					back++
				}
			}
			slowest = 0
			for _, d := range best {
				slowest = max(slowest, d)
			}
			t.Logf("%s, try %d: hint jumped %d, named how far back %d, said \"a few\" %d; slowest %v", name, try, found, back, few, slowest)
			if slowest <= limit {
				break
			}
		}
		if slowest > limit {
			t.Fatalf("%s: a hint took %v in each of three tries", name, slowest)
		}
	}
}

func TestSaveAndLoad(t *testing.T) {
	g := fresh(t, "cross")
	act(t, g, `{"hint":true}`)
	act(t, g, `{"hint":true}`)
	data, _ := g.Save()
	h, err := load(data)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(g.View())
	b, _ := json.Marshal(h.View())
	if vw(g).HintFrom < 0 || vw(h).HintFrom != -1 {
		t.Fatal("the hint mark is transient: shown before the save, gone after the load")
	}
	va, vb := vw(g), vw(h)
	va.HintFrom, va.HintTo = -1, -1
	if fmt.Sprint(va) != fmt.Sprint(vb) {
		t.Fatalf("view after load:\n%s\n%s", a, b)
	}
	act(t, h, `{"undo":true}`)
	if vw(h).Pegs != 31 {
		t.Fatal("undo after load")
	}
	for _, bad := range []string{
		`{"board":"square","pegs":[],"history":[],"undos":0,"hints":0}`,
		`{"board":"french","pegs":[],"history":[],"undos":0,"hints":0}`,
		`{"board":"cross","pegs":[0],"history":[],"undos":0,"hints":0}`,
		`{"board":"cross","pegs":[2,2],"history":[],"undos":0,"hints":0}`,
		`{"board":"cross","pegs":[2,3],"history":[],"undos":0,"hints":0}`,
		`{"board":"cross","pegs":[],"history":[{"from":10,"to":24}],"undos":0,"hints":0}`,
		`{"board":"cross","pegs":[2],"history":[],"undos":-1,"hints":0}`,
		`{"board":"cross","pegs":[2],"history":[],"undos":0,"hints":0,"extra":1}`,
	} {
		if _, err := load([]byte(bad)); err == nil {
			t.Fatalf("load took %s", bad)
		}
	}
}

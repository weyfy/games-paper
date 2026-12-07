package categories

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"gamespaper/games/pen"
	"gamespaper/kit"
)

func newG(t *testing.T, opts string, seed uint64) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(seed, 7))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

func act(t *testing.T, g *state, seat int, a string) {
	t.Helper()
	if err := g.ActFor(seat, json.RawMessage(a)); err != nil {
		t.Fatalf("seat %d %s: %v", seat, a, err)
	}
}

func refuse(t *testing.T, g *state, seat int, a string) {
	t.Helper()
	if err := g.ActFor(seat, json.RawMessage(a)); err == nil {
		t.Fatalf("seat %d %s: taken, want a refusal", seat, a)
	}
}

func viewOf(t *testing.T, g *state, seat int) (view, string) {
	t.Helper()
	b, err := json.Marshal(g.ViewFor(seat))
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckView(b); err != nil {
		t.Fatalf("seat %d: own view fails the check: %v\n%s", seat, err, b)
	}
	var v view
	if err := kit.Decode(b, &v); err != nil {
		t.Fatal(err)
	}
	return v, string(b)
}

// saved checks that a save loads back to the same bytes.
func saved(t *testing.T, g *state) *state {
	t.Helper()
	b, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	x, err := load(b)
	if err != nil {
		t.Fatalf("load of own save: %v\n%s", err, b)
	}
	b2, _ := x.Save()
	if string(b) != string(b2) {
		t.Fatalf("save changed on load:\n%s\n%s", b, b2)
	}
	return x.(*state)
}

// Each seat writes with its own sign: points that appear nowhere else (seat 0 at 901,171; seat 1 at 611,121).
var sign = [2][2]int{{901, 171}, {611, 121}}

func stroke(seat, box, k int, joined bool) string {
	x, y := sign[seat][0], sign[seat][1]
	j := ""
	if joined {
		j = `,"j":true`
	}
	return fmt.Sprintf(`{"box":%d,"stroke":{"c":0,"w":0%s,"p":[%d,%d,%d,%d]}}`, box, j, x, y, 10+k, 10+k)
}

func signOf(seat int) string { return fmt.Sprintf("%d,%d", sign[seat][0], sign[seat][1]) }

// The secrecy test: at every stage of the writing, no seat's encoded view holds the other's strokes. Once the
// writing is over, both do. Against the tablet, the view never holds the tablet's answers before the marking.
func TestSeatViewNeverHoldsTheOtherAnswers(t *testing.T) {
	stages := 0
	look := func(g *state, open bool) {
		t.Helper()
		for seat := range 2 {
			_, raw := viewOf(t, g, seat)
			has := strings.Contains(raw, signOf(1-seat))
			if has && !open {
				t.Fatalf("stage %d: seat %d sees the other's strokes before the round ends:\n%s", stages, seat, raw)
			}
			if !has && open && g.Lines[1-seat] > 0 {
				t.Fatalf("stage %d: seat %d does not see the other's strokes after the round:\n%s", stages, seat, raw)
			}
			stages++
		}
	}
	for seed := range uint64(6) {
		g := newG(t, `{"mode":"linked","rounds":2}`, seed)
		for round := 1; round <= 2; round++ {
			look(g, false)
			for k := range 3 {
				for seat := range 2 {
					act(t, g, seat, stroke(seat, k, k, false))
					look(g, false)
					act(t, g, seat, stroke(seat, k, k, true))
					look(g, false)
				}
			}
			stopper := int(seed+uint64(round)) % 2
			act(t, g, stopper, `{"stop":true}`)
			look(g, false)
			late := 1 - stopper
			for k := range 4 {
				act(t, g, late, stroke(late, 3+k%2, k, false))
				look(g, false)
			}
			g = saved(t, g)
			act(t, g, late, `{"stop":true}`) // Done
			look(g, true)
			act(t, g, 0, `{"done":true}`)
			look(g, true)
			act(t, g, 1, `{"done":true}`)
			look(g, true)
			act(t, g, 0, `{"next":true}`)
		}
		look(g, true)
	}
	// Against the tablet: its answers stay out of the view while the player writes.
	for seed := range uint64(30) {
		g := newG(t, `{"mode":"tablet","level":3,"rounds":1}`, seed)
		words := 0
		for k := range tabletStops[3] + Grace {
			_, raw := viewOf(t, g, 0)
			for _, w := range g.Tab {
				if w != "" && strings.Contains(raw, `"`+w+`"`) {
					t.Fatalf("seed %d: the view holds the tablet's answer %q while the player writes:\n%s", seed, w, raw)
				}
			}
			stages++
			act(t, g, 0, stroke(0, k%Boxes, k%40, false))
		}
		if g.Stopped != 1 || g.Grace != 0 {
			t.Fatalf("seed %d: stopped %d grace %d after all lines", seed, g.Stopped, g.Grace)
		}
		act(t, g, 0, `{"stop":true}`)
		v, raw := viewOf(t, g, 0)
		for b, w := range g.Tab {
			if w != "" {
				words++
				if !strings.Contains(raw, `"`+w+`"`) || v.Tab[b] != w {
					t.Fatalf("seed %d: the marking hides the tablet's answer %q", seed, w)
				}
			}
		}
		if words == 0 {
			t.Fatalf("seed %d: the tablet wrote nothing for %s", seed, g.Letter)
		}
	}
	t.Logf("checked %d stages", stages)
}

// A whole linked round: grace, marks, points, the end of the match and Again.
func TestScoringAndTheMatch(t *testing.T) {
	g := newG(t, `{"mode":"linked","rounds":1}`, 3)
	for b := range Boxes {
		act(t, g, 0, stroke(0, b, b, false))
	}
	act(t, g, 1, stroke(1, 0, 0, false))
	act(t, g, 1, stroke(1, 1, 0, false))
	act(t, g, 0, `{"stop":true}`)
	refuse(t, g, 0, stroke(0, 0, 9, false)) // the stopper writes no more
	refuse(t, g, 0, `{"stop":true}`)
	v, _ := viewOf(t, g, 1)
	if v.Stopped != "other" || v.Grace != Grace {
		t.Fatalf("after the stop the late player sees %q with %d lines", v.Stopped, v.Grace)
	}
	for k := range Grace {
		act(t, g, 1, stroke(1, 2, k, false))
		act(t, g, 1, stroke(1, 2, k, true)) // the rest of a line is free
	}
	refuse(t, g, 1, stroke(1, 3, 0, false))
	refuse(t, g, 1, `{"box":2,"undo":true}`)
	act(t, g, 1, stroke(1, 2, 0, true)) // a line already begun may go on
	refuse(t, g, 0, `{"mark":0,"right":false}`)
	act(t, g, 1, `{"stop":true}`)
	if g.Phase != phMark {
		t.Fatalf("phase %s after Done, want mark", g.Phase)
	}
	// A box of one or two lines starts as wrong (O8), a box of more lines as right; the judge can tap it to right.
	if g.Marks[0][0] || g.Marks[1][0] || g.Marks[1][1] || g.Marks[1][2] != (Grace > strayLines) {
		t.Fatalf("the first marks: %v", g.Marks)
	}
	for b := range Boxes {
		act(t, g, 1, fmt.Sprintf(`{"mark":%d,"right":true}`, b))
	}
	for b := range 3 {
		act(t, g, 0, fmt.Sprintf(`{"mark":%d,"right":true}`, b))
	}
	// Seat 1 marks two of seat 0's five answers wrong; seat 0 marks one of seat 1's three wrong.
	act(t, g, 1, `{"mark":1,"right":false}`)
	act(t, g, 1, `{"mark":4,"right":false}`)
	act(t, g, 0, `{"mark":2,"right":false}`)
	refuse(t, g, 0, `{"mark":3,"right":true}`) // seat 1's box 3 is empty
	act(t, g, 0, `{"done":true}`)
	refuse(t, g, 0, `{"mark":0,"right":false}`)
	v, _ = viewOf(t, g, 0)
	if !v.Done || v.TheyDone || v.Phase != phMark {
		t.Fatalf("after one Done: %+v", v)
	}
	act(t, g, 1, `{"done":true}`)
	g = saved(t, g)
	v0, _ := viewOf(t, g, 0)
	v1, _ := viewOf(t, g, 1)
	if g.Phase != phDone || v0.Points != [2]int{30, 20} || v1.Points != [2]int{20, 30} {
		t.Fatalf("points %v / %v, want 30:20", v0.Points, v1.Points)
	}
	act(t, g, 1, `{"next":true}`)
	v0, _ = viewOf(t, g, 0)
	v1, _ = viewOf(t, g, 1)
	if v0.Result != "win" || v1.Result != "loss" || v0.Score != [2]int{30, 20} {
		t.Fatalf("end: %q %q %v", v0.Result, v1.Result, v0.Score)
	}
	letter := g.Letter
	act(t, g, 0, `{"again":true}`)
	if g.Phase != phWrite || g.Score != [2]int{} || g.Round != 1 || g.Used != g.Letter {
		t.Fatalf("again: %+v", g)
	}
	_ = letter
}

// Each round of a match has a new letter.
func TestLettersDoNotRepeat(t *testing.T) {
	for seed := range uint64(20) {
		g := newG(t, `{"mode":"linked","rounds":10}`, seed)
		for r := 1; r <= 10; r++ {
			act(t, g, 0, `{"stop":true}`)
			act(t, g, 1, `{"stop":true}`)
			act(t, g, 0, `{"done":true}`)
			act(t, g, 1, `{"done":true}`)
			if r < 10 {
				act(t, g, 0, `{"next":true}`)
			}
		}
		if len(g.Used) != 10 {
			t.Fatalf("seed %d: letters %q", seed, g.Used)
		}
		for i := range g.Used {
			if strings.Count(g.Used, g.Used[i:i+1]) != 1 || !strings.Contains(Letters, g.Used[i:i+1]) {
				t.Fatalf("seed %d: letters %q", seed, g.Used)
			}
		}
	}
}

// Against the tablet: it stops after the level's lines, the player marks their own answers, the tablet's
// answers count as right.
func TestAgainstTheTablet(t *testing.T) {
	for level := 1; level <= levels; level++ {
		g := newG(t, fmt.Sprintf(`{"mode":"tablet","level":%d,"rounds":2}`, level), uint64(level))
		for round := 1; round <= 2; round++ {
			for k := range tabletStops[level] - 1 {
				act(t, g, 0, stroke(0, k%Boxes, k%40, false))
			}
			if g.Stopped != -1 {
				t.Fatalf("level %d: the tablet stopped early", level)
			}
			act(t, g, 0, stroke(0, 0, 0, true))
			if g.Stopped != -1 {
				t.Fatalf("level %d: a joined piece counted as a line", level)
			}
			act(t, g, 0, `{"box":1,"undo":true}`)
			v, _ := viewOf(t, g, 0)
			if v.Stopped != "other" || v.Grace != Grace || v.TabletStops != tabletStops[level] {
				t.Fatalf("level %d: after %d lines %q %d", level, tabletStops[level], v.Stopped, v.Grace)
			}
			act(t, g, 0, `{"box":2,"clear":true}`)
			act(t, g, 0, `{"stop":true}`)
			n := 0
			for _, w := range g.Tab {
				if w != "" {
					n++
					if !strings.HasPrefix(w, strings.ToLower(g.Letter)) {
						t.Fatalf("level %d: the tablet's %q does not start with %s", level, w, g.Letter)
					}
				}
			}
			if n > tabletFills[level] {
				t.Fatalf("level %d: the tablet filled %d boxes", level, n)
			}
			refuse(t, g, 0, `{"mark":2,"right":true}`) // box 2 was cleared
			act(t, g, 0, `{"mark":0,"right":false}`)
			act(t, g, 0, `{"done":true}`)
			if g.Phase != phDone || g.Points != [2]int{30, 10 * n} {
				t.Fatalf("level %d: phase %s points %v, want 30:%d", level, g.Phase, g.Points, 10*n)
			}
			g = saved(t, g)
			act(t, g, 0, `{"next":true}`)
		}
		v, _ := viewOf(t, g, 0)
		if g.Phase != phEnd || v.Result == "" {
			t.Fatalf("level %d: no end: %s %q", level, g.Phase, v.Result)
		}
		refuse(t, g, 1, `{"done":true}`) // no second seat on one tablet
	}
}

// Actions, saves and views from a hostile tablet, room or file are refused, never a panic.
func TestHostileSavesAndViews(t *testing.T) {
	g := newG(t, `{"mode":"linked","rounds":2}`, 5)
	for _, a := range []string{
		`{}`, `{"box":0}`, `{"stroke":{"c":0,"w":0,"p":[1,1]}}`, `{"box":5,"stroke":{"c":0,"w":0,"p":[1,1]}}`,
		`{"box":-1,"undo":true}`, `{"box":0,"stroke":{"c":0,"w":0,"p":[1000,1]}}`, `{"box":0,"stroke":{"c":0,"w":0,"p":[1,200]}}`,
		`{"box":0,"stroke":{"c":9,"w":0,"p":[1,1]}}`, `{"box":0,"stroke":{"c":0,"w":0,"p":[1]}}`, `{"box":0,"stroke":{"c":0,"w":0,"j":true,"p":[1,1]}}`,
		`{"box":0,"undo":true,"clear":true}`, `{"stop":true,"done":true}`, `{"mark":0}`, `{"right":true}`, `{"mark":0,"right":true}`,
		`{"done":true}`, `{"next":true}`, `{"again":true}`, `{"box":0,"stroke":{"c":0,"w":0,"p":[1,1]},"x":1}`, `[]`, `null`,
		`{"box":0,"stroke":{"c":0,"w":0,"p":[` + strings.Repeat("1,", 2*pen.MaxPoints) + `1]}}`,
	} {
		refuse(t, g, 0, a)
	}
	refuse(t, g, 2, stroke(0, 0, 0, false))
	for k := range MaxLines {
		act(t, g, 0, stroke(0, 0, k, false))
	}
	refuse(t, g, 0, stroke(0, 0, 0, false)) // the box is full
	act(t, g, 1, stroke(1, 0, 0, false))    // a tablet has no strokes in seat 1: the "tablet" edit below
	for _, opts := range []string{`{"mode":"x"}`, `{"level":0}`, `{"level":4}`, `{"rounds":0}`, `{"rounds":11}`, `{"mode":"tablet","x":1}`} {
		if _, err := newGame(json.RawMessage(opts), kit.Rand(1, 1)); err == nil {
			t.Fatalf("settings %s taken", opts)
		}
	}
	good, _ := g.Save()
	for _, edit := range [][2]string{
		{`"round":1`, `"round":3`}, {`"round":1`, `"round":0`}, {`"stopped":-1`, `"stopped":2`}, {`"grace":0`, `"grace":16`},
		{`"phase":"write"`, `"phase":"x"`}, {`"mode":"linked"`, `"mode":"tablet"`}, {`"lines":[40`, `"lines":[-1`},
		{`"score":[0`, `"score":[-1`}, {`"marks":[[false`, `"marks":[[true`}, {`"tab":["`, `"tab":["zz`},
		{`"rev":1,`, `"rev":-1,`}, {`"c":0`, `"c":7`}, {`"level":2`, `"level":9`}, {`"letter":"`, `"letter":"Q`},
	} {
		if !strings.Contains(string(good), edit[0]) {
			t.Fatalf("the save has no %s: %s", edit[0], good)
		}
		bad := strings.Replace(string(good), edit[0], edit[1], 1)
		if _, err := load([]byte(bad)); err == nil {
			t.Fatalf("a save with %s loaded", edit[1])
		}
	}
	cats := regexp.MustCompile(`"cats":\[\d+`)
	if _, err := load(cats.ReplaceAll(good, []byte(`"cats":[99`))); err == nil {
		t.Fatal("a save with category 99 loaded")
	}
	// Views from the room.
	_, vgood := viewOf(t, g, 1)
	for _, edit := range [][2]string{
		{`"phase":"write"`, `"phase":"x"`}, {`"round":1`, `"round":0`}, {`"grace":0`, `"grace":99`},
		{`"stopped":""`, `"stopped":"x"`}, {`"tab":["`, `"tab":["Zz`}, {`"theirLines":40`, `"theirLines":-1`},
		{`"theirs":[{"rev":0,"strokes":[]`, `"theirs":[{"rev":0,"strokes":[{"c":0,"w":0,"p":[1,1]}]`},
		{`"myRight":[false`, `"myRight":[true`}, {`"letter":"`, `"letter":"Q`}, {`"result":""`, `"result":"x"`},
		{`"mode":"linked"`, `"mode":"x"`}, {`"score":[0`, `"score":[-5`}, {`{`, `{"x":1,`},
	} {
		if !strings.Contains(vgood, edit[0]) {
			t.Fatalf("the view has no %s: %s", edit[0], vgood)
		}
		if CheckView(json.RawMessage(strings.Replace(vgood, edit[0], edit[1], 1))) == nil {
			t.Fatalf("a view with %s passed the check", edit[1])
		}
	}
}

// The largest view (both seats' boxes full, in the marking) stays far below the link's reply limit.
func TestWorstViewSize(t *testing.T) {
	g := newG(t, `{"mode":"linked","rounds":1}`, 2)
	for seat := range 2 {
		for b := range Boxes {
			p := make([]int, 0, 2*pen.MaxPoints)
			for len(p) < 2*pen.MaxPoints {
				p = append(p, 999, 199)
			}
			piece := pen.Stroke{C: 3, W: 1, P: p}
			for len(g.Box[seat][b].Strokes) < maxPieces && g.Box[seat][b].Points()+pen.MaxPoints <= maxTotal {
				g.Box[seat][b].Strokes = append(g.Box[seat][b].Strokes, piece)
				piece.J = true
			}
		}
	}
	act(t, g, 0, `{"stop":true}`)
	act(t, g, 1, `{"stop":true}`)
	_, raw := viewOf(t, g, 0)
	t.Logf("the largest view: %d bytes", len(raw))
	if len(raw) > 128<<10 {
		t.Fatalf("view of %d bytes", len(raw))
	}
	saved(t, g)
}

// The category lists: plain words, many letters each. bin/games-paper-export checks them for house names.
func TestCategoryLists(t *testing.T) {
	if len(Cats) < 8 {
		t.Fatalf("%d categories", len(Cats))
	}
	for _, c := range Cats {
		if len(c.Answers) < 20 || len(c.Name) > 40 {
			t.Fatalf("%s: %d answers", c.Name, len(c.Answers))
		}
		letters := map[byte]bool{}
		for _, w := range c.Answers {
			if !plain(w, maxWord) {
				t.Fatalf("%s: %q", c.Name, w)
			}
			letters[w[0]] = true
		}
		if len(letters) < 14 {
			t.Fatalf("%s: words for %d letters only", c.Name, len(letters))
		}
	}
	for i := 0; i < len(Letters); i++ {
		l := strings.ToLower(Letters[i : i+1])
		n := 0
		for _, c := range Cats {
			for _, w := range c.Answers {
				if strings.HasPrefix(w, l) {
					n++
					break
				}
			}
		}
		if n < 4 {
			t.Fatalf("letter %s: words in %d categories only", Letters[i:i+1], n)
		}
	}
}

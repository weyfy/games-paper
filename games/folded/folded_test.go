package folded

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"gamespaper/games/pen"
	"gamespaper/kit"
)

func linked(t *testing.T) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(`{"mode":"linked"}`), kit.Rand(1, 7))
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

// refuse checks that an action is refused and changes nothing.
func refuse(t *testing.T, g *state, seat int, a string) {
	t.Helper()
	before, _ := g.Save()
	if err := g.ActFor(seat, json.RawMessage(a)); err == nil {
		t.Fatalf("seat %d %.80s: taken, want a refusal", seat, a)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("seat %d %.80s: refused, but the game changed", seat, a)
	}
}

func viewOf(t *testing.T, g *state, seat int) (view, string) {
	t.Helper()
	b, err := json.Marshal(g.ViewFor(seat))
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckView(b); err != nil {
		t.Fatalf("seat %d: own view fails the check: %v\n%.600s", seat, err, b)
	}
	var v view
	if err := kit.Decode(b, &v); err != nil {
		t.Fatal(err)
	}
	return v, string(b)
}

func stroke(p ...int) string {
	b, _ := json.Marshal(map[string]any{"stroke": map[string]any{"c": 0, "w": 0, "p": p}})
	return string(b)
}

// saved checks that a save loads back to the same bytes.
func saved(t *testing.T, g *state) *state {
	t.Helper()
	b, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	h, err := load(b)
	if err != nil {
		t.Fatalf("own save does not load: %v\n%.600s", err, b)
	}
	b2, _ := h.Save()
	if string(b) != string(b2) {
		t.Fatalf("save changed on load:\n%.600s\n%.600s", b, b2)
	}
	return h.(*state)
}

// A whole round: both draw at once, the sheets change hands after each part, each part after the head comes
// from the other player, and at the end both see both figures, their own first.
func TestTwoFiguresInThreeParts(t *testing.T) {
	g := linked(t)
	// mark: seat s in part p draws a line at x = 100 + 300*s + 10*p, from the top to the bottom edge.
	for p := range Parts {
		for s := range 2 {
			v, _ := viewOf(t, g, s)
			if v.Part != p || v.Name != PartNames[p] || v.Sheet != 1+p%2 || v.Lines != 0 || v.Done || v.OtherDone {
				t.Fatalf("part %d seat %d: %+v", p, s, v)
			}
			x := 100 + 300*s + 10*p
			act(t, g, s, stroke(x, 0, x, H-1))
		}
		act(t, g, 0, `{"fold":true}`)
		g = saved(t, g)
		if v, _ := viewOf(t, g, 1); !v.OtherDone || v.Done {
			t.Fatalf("part %d: seat 1 does not see that seat 0 folded", p)
		}
		refuse(t, g, 0, stroke(5, 5, 6, 6))
		refuse(t, g, 0, `{"fold":true}`)
		act(t, g, 1, `{"fold":true}`)
	}
	if g.Part != partEnd {
		t.Fatalf("part %d after three folds", g.Part)
	}
	for s := range 2 {
		for p := range Parts {
			// Sheet s, part p was drawn by drawer(s, p): its line is at that seat's x.
			want := 100 + 300*drawer(s, p) + 10*p
			if got := g.Sheets[s][p].Strokes[0].P[0]; got != want {
				t.Fatalf("sheet %d part %d: line at %d, want %d", s, p, got, want)
			}
		}
		if drawer(s, 1) == s {
			t.Fatalf("sheet %d: the body is by the same player as the head", s)
		}
	}
	for s := range 2 {
		v, _ := viewOf(t, g, s)
		if len(v.Figures) != 2 || v.Figures[0][0].Strokes[0].P[0] != 100+300*s || v.Figures[1][0].Strokes[0].P[0] != 100+300*(1-s) {
			t.Fatalf("seat %d: the figures at the end: %+v", s, v.Figures)
		}
	}
	refuse(t, g, 0, stroke(5, 5, 6, 6))
	refuse(t, g, 0, `{"fold":true}`)
	act(t, g, 0, `{"again":true}`)
	refuse(t, g, 0, `{"again":true}`)
	if v, _ := viewOf(t, g, 1); !v.TheyAgain || len(v.Figures) != 2 {
		t.Fatalf("seat 1 after seat 0 asked again: %+v", v)
	}
	g = saved(t, g)
	act(t, g, 1, `{"again":true}`)
	v, _ := viewOf(t, g, 0)
	if v.Part != 0 || len(v.Figures) != 0 || len(v.Mine.Strokes) != 0 || g.Games != 1 {
		t.Fatalf("again: %+v", v)
	}
}

// Back opens a folded part again while the other player still draws; once both folded it is too late.
func TestFoldAndBack(t *testing.T) {
	g := linked(t)
	refuse(t, g, 0, `{"fold":true}`) // no line yet
	refuse(t, g, 0, `{"back":true}`)
	act(t, g, 0, stroke(10, 10, 500, 599))
	act(t, g, 0, `{"fold":true}`)
	refuse(t, g, 0, `{"undo":true}`)
	act(t, g, 0, `{"back":true}`)
	act(t, g, 0, `{"undo":true}`)
	refuse(t, g, 0, `{"undo":true}`)
	refuse(t, g, 0, `{"fold":true}`)
	act(t, g, 0, stroke(10, 10, 500, 599))
	act(t, g, 0, `{"fold":true}`)
	act(t, g, 1, stroke(20, 20, 400, 599))
	act(t, g, 1, `{"fold":true}`)
	refuse(t, g, 0, `{"back":true}`)
	if g.Part != 1 {
		t.Fatalf("part %d", g.Part)
	}
}

// The secrecy of the room: at every step of many random rounds, each seat's view holds its own part of now
// and the join marks of the part above it, and not one point of any other part above the strip.
func TestViewsHoldOnlyTheJoinMarks(t *testing.T) {
	const top = H - Strip
	for seed := uint64(1); seed <= 30; seed++ {
		g := linked(t)
		r := rand.New(rand.NewPCG(seed, 9))
		checked := 0
		for step := 0; step < 400 && g.Games < 2; step++ {
			for seat := range 2 {
				v, raw := viewOf(t, g, seat)
				if g.Part == partEnd {
					continue
				}
				s := SheetOf(seat, g.Part)
				mine, _ := json.Marshal(g.Sheets[s][g.Part])
				if got, _ := json.Marshal(v.Mine); string(got) != string(mine) {
					t.Fatalf("seed %d step %d seat %d: the view's own part is not the seat's part", seed, step, seat)
				}
				for _, st := range v.Strip.Strokes {
					for i := 1; i < len(st.P); i += 2 {
						if st.P[i] >= Strip {
							t.Fatalf("seed %d step %d: a strip point below the strip: %v", seed, step, st.P)
						}
					}
				}
				// Every other part, in every sheet: none of its strokes with a point above the strip is in the view.
				for hs := range 2 {
					for hp := range Parts {
						if hs == s && hp == g.Part {
							continue
						}
						for _, st := range g.Sheets[hs][hp].Strokes {
							above := false
							for i := 1; i < len(st.P); i += 2 {
								above = above || st.P[i] < top
							}
							p, _ := json.Marshal(st.P)
							if above && len(st.P) >= 6 && strings.Contains(raw, string(p)) && !strings.Contains(string(mine), string(p)) {
								t.Fatalf("seed %d step %d seat %d sees a stroke of sheet %d part %d: %s", seed, step, seat, hs, hp, p)
							}
						}
					}
				}
				if g.Part > 0 {
					j := Join(g.Sheets[s][g.Part-1])
					j.Rev = g.Part
					want, _ := json.Marshal(j)
					if got, _ := json.Marshal(v.Strip); string(got) != string(want) {
						t.Fatalf("seed %d step %d: the strip is not the join marks of the part above", seed, step)
					}
				}
				checked++
			}
			seat := r.IntN(2)
			var a string
			switch k := r.IntN(10); {
			case k < 6:
				n := 2 + r.IntN(10)
				p := make([]int, 0, 2*n)
				for range n {
					p = append(p, r.IntN(W), r.IntN(H))
				}
				a = stroke(p...)
			case k == 6:
				a = `{"undo":true}`
			case k == 7:
				a = `{"back":true}`
			case k == 8:
				a = `{"fold":true}`
			default:
				a = `{"again":true}`
			}
			before, _ := g.Save()
			if err := g.ActFor(seat, json.RawMessage(a)); err != nil {
				if after, _ := g.Save(); string(after) != string(before) {
					t.Fatalf("seed %d: a refused %s changed the game", seed, a)
				}
			}
			g = saved(t, g)
		}
		if checked < 100 {
			t.Fatalf("seed %d: only %d views checked", seed, checked)
		}
	}
}

// The strip tells nothing of how the part above was drawn: the same lines give the same strip, however often
// the other took back on the way. Its revision is the part number, so the pad still draws a new strip anew.
func TestStripHoldsNoRevisionOfTheOther(t *testing.T) {
	a, b := linked(t), linked(t)
	line := stroke(100, 500, 300, 590)
	for range 3 { // a: the other draws and takes back three times before the line that stays
		act(t, a, 1, stroke(10, 10, 20, 20))
		act(t, a, 1, `{"undo":true}`)
	}
	for _, g := range []*state{a, b} {
		act(t, g, 0, line)
		act(t, g, 1, line)
		act(t, g, 0, `{"fold":true}`)
		act(t, g, 1, `{"fold":true}`)
	}
	for part := 1; part < Parts; part++ {
		for seat := range 2 {
			va, sa := viewOf(t, a, seat)
			vb, _ := viewOf(t, b, seat)
			if va.Part != part || len(va.Strip.Strokes) == 0 {
				t.Fatalf("part %d seat %d: no strip: %s", part, seat, sa)
			}
			ja, _ := json.Marshal(va.Strip)
			jb, _ := json.Marshal(vb.Strip)
			if string(ja) != string(jb) {
				t.Fatalf("part %d seat %d: the strip tells the take-backs:\n%s\n%s", part, seat, ja, jb)
			}
			if va.Strip.Rev != part {
				t.Fatalf("part %d seat %d: strip revision %d", part, seat, va.Strip.Rev)
			}
		}
		for _, g := range []*state{a, b} {
			act(t, g, 0, line)
			act(t, g, 1, line)
			act(t, g, 0, `{"fold":true}`)
			act(t, g, 1, `{"fold":true}`)
		}
	}
}

// Join cuts each line at the top of the strip and moves the rest up; nothing above the strip stays.
func TestJoinCutsAtTheStrip(t *testing.T) {
	const top = H - Strip
	d := pen.Drawing{Rev: 7, Strokes: []pen.Stroke{
		{P: []int{100, 0, 100, 599}},               // crosses: starts at the cut
		{P: []int{200, 10, 300, 100}},              // above: gone
		{P: []int{400, 550, 410, 590}},             // inside: moved up
		{P: []int{500, 580}},                       // a dot inside
		{P: []int{600, 100}},                       // a dot above
		{P: []int{0, 590, 100, 500, 200, 590}},     // down, up and down again: two pieces
		{C: 2, W: 1, P: []int{900, 599, 700, 539}}, // leaves the strip upward
	}}
	got := Join(d)
	want := pen.Drawing{Rev: 0, Strokes: []pen.Stroke{
		{P: []int{100, 0, 100, 59}},
		{P: []int{400, 10, 410, 50}},
		{P: []int{500, 40}},
		{P: []int{0, 50, 55, 0}},
		{P: []int{144, 0, 200, 50}},
		{C: 2, W: 1, P: []int{900, 59, 704, 0}},
	}}
	g, _ := json.Marshal(got)
	w, _ := json.Marshal(want)
	if string(g) != string(w) {
		t.Fatalf("Join:\n got %s\nwant %s", g, w)
	}
	// A full part of zigzags across the cut: the most pieces and points Join can give stay inside the strip's limits.
	r := rand.New(rand.NewPCG(3, 3))
	for range 200 {
		var full pen.Drawing
		for full.Points()+pen.MaxPoints <= maxTotal && len(full.Strokes) < maxPieces {
			p := []int{}
			for i := range pen.MaxPoints {
				y := top - 1 - r.IntN(3)
				if i%2 == 1 {
					y = top + r.IntN(Strip)
				}
				p = append(p, r.IntN(W), y)
			}
			if err := full.Add(pen.Stroke{P: p}, lim); err != nil {
				t.Fatal(err)
			}
		}
		j := Join(full)
		if err := pen.Check(j, stripLim); err != nil {
			t.Fatalf("a full part's join marks fail the strip's limits: %v (%d pieces, %d points)", err, len(j.Strokes), j.Points())
		}
	}
}

// The limits of a part, and hostile actions: wrong type, huge text, a seat that is not there, extra fields.
func TestLimitsAndHostileActions(t *testing.T) {
	g := linked(t)
	for i := range MaxLines {
		act(t, g, 0, stroke(i, 0, i, 10))
	}
	refuse(t, g, 0, stroke(5, 5, 6, 6))
	act(t, g, 0, `{"stroke":{"c":0,"w":0,"j":true,"p":[6,6,7,7]}}`) // the last line goes on
	long := make([]int, 2*(pen.MaxPoints+1))
	for _, a := range []string{
		stroke(1, 600), stroke(1000, 1), stroke(-1, 5), stroke(1), stroke(long...),
		`{"stroke":{"c":4,"w":0,"p":[1,1]}}`, `{"stroke":{"c":0,"w":2,"p":[1,1]}}`,
		`{"stroke":"x"}`, `{"fold":1}`, `{"undo":"yes"}`, `{"fold":true,"undo":true}`, `{}`, `[]`, `null`,
		`{"fold":true,"x":1}`, `{"again":true}`, `{"stroke":{"c":0,"w":0,"p":[1,1],"q":1}}`,
		`{"stroke":{"c":0,"w":0,"p":[1,1]},"sheet":1}`,
		`{"fold":"` + strings.Repeat("A", 100_000) + `"}`,
	} {
		refuse(t, g, 1, a)
	}
	for _, seat := range []int{-1, 2, 99} {
		if err := g.ActFor(seat, json.RawMessage(`{"fold":true}`)); err == nil {
			t.Fatalf("seat %d: taken", seat)
		}
	}
	// The pieces and points of a part are capped too (pen.Limits): a fresh part takes no more than maxPieces.
	h := linked(t)
	n := 0
	for i := 0; i < 2*maxPieces; i++ {
		if h.ActFor(1, json.RawMessage(`{"stroke":{"c":0,"w":0,"j":true,"p":[1,1,2,2]}}`)) == nil || h.ActFor(1, json.RawMessage(stroke(1, 1, 2, 2))) == nil {
			n++
		}
	}
	if got := len(h.Sheets[1][0].Strokes); got > maxPieces || got == 0 || n > maxPieces {
		t.Fatalf("%d pieces in a part, cap %d", got, maxPieces)
	}
}

// One tablet alone: every action is refused, the view says the game waits.
func TestOneTabletAloneWaits(t *testing.T) {
	gg, err := newGame(json.RawMessage(`{}`), kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	g := gg.(*state)
	if g.Seats() != 1 {
		t.Fatalf("seats %d", g.Seats())
	}
	for _, a := range []string{stroke(1, 1, 2, 2), `{"fold":true}`, `{"undo":true}`, `{"back":true}`, `{"again":true}`} {
		refuse(t, g, 0, a)
	}
	v, _ := viewOf(t, g, 0)
	if v.Mode != "none" || v.Part != 0 {
		t.Fatalf("%+v", v)
	}
	saved(t, g)
	if end, _ := g.Outcome(); end {
		t.Fatal("one tablet alone is over")
	}
	if _, err := newGame(json.RawMessage(`{"mode":"tablet"}`), kit.Rand(1, 1)); err == nil {
		t.Fatal("mode tablet taken")
	}
}

// A save from a file the helper did not write: kit.Decode, then every number and every rule of the shape.
func TestHostileSaves(t *testing.T) {
	g := linked(t)
	act(t, g, 0, stroke(1, 1, 2, 599))
	act(t, g, 1, stroke(3, 1, 4, 599))
	act(t, g, 0, `{"fold":true}`)
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatal(err)
	}
	full := linked(t)
	for i := range MaxLines + 1 {
		full.Sheets[0][0].Strokes = append(full.Sheets[0][0].Strokes, pen.Stroke{P: []int{i, 1}})
	}
	tooMany, _ := full.Save()
	s := string(good)
	for name, bad := range map[string]string{
		"mode":       strings.Replace(s, `"mode":"linked"`, `"mode":"tablet"`, 1),
		"part":       strings.Replace(s, `"part":0`, `"part":4`, 1),
		"part -1":    strings.Replace(s, `"part":0`, `"part":-1`, 1),
		"games":      strings.Replace(s, `"games":0`, `"games":-1`, 1),
		"games big":  strings.Replace(s, `"games":0`, `"games":99999999999`, 1),
		"both done":  strings.Replace(s, `"done":[true,false]`, `"done":[true,true]`, 1),
		"done empty": strings.Replace(strings.Replace(s, `"done":[true,false]`, `"done":[false,true]`, 1), `{"c":0,"w":0,"p":[3,1,4,599]}`, ``, 1),
		"again":      strings.Replace(s, `"again":[false,false]`, `"again":[true,false]`, 1),
		"point":      strings.Replace(s, `[1,1,2,599]`, `[1,1,2,600]`, 1),
		"colour":     strings.Replace(s, `"c":0`, `"c":9`, 1),
		"rev":        strings.Replace(s, `"rev":1`, `"rev":-3`, 1),
		"field":      strings.Replace(s, `"games":0`, `"games":0,"x":1`, 1),
		"string":     strings.Replace(s, `"games":0`, `"games":"0"`, 1),
		"empty fold": strings.Replace(s, `"part":0`, `"part":2`, 1),
		"too many":   string(tooMany),
		"none drawn": strings.Replace(s, `"mode":"linked"`, `"mode":"none"`, 1),
		"truncated":  s[:len(s)/2],
		"empty":      ``,
		"not object": `[1,2]`,
	} {
		if _, err := load([]byte(bad)); err == nil {
			t.Errorf("%s: loaded:\n%.400s", name, bad)
		}
	}
	// A save at the end with an empty part (nothing can fold an empty part).
	e := linked(t)
	for range Parts {
		for seat := range 2 {
			act(t, e, seat, stroke(1, 1, 2, 2))
			act(t, e, seat, `{"fold":true}`)
		}
	}
	e.Sheets[1][2] = pen.Empty(e.Sheets[1][2].Rev)
	b, _ := e.Save()
	if _, err := load(b); err == nil {
		t.Errorf("an end with an empty part loaded")
	}
	// A part not begun that holds lines.
	f := linked(t)
	f.Sheets[0][2].Strokes = []pen.Stroke{{P: []int{1, 1}}}
	b, _ = f.Save()
	if _, err := load(b); err == nil {
		t.Errorf("a part not begun with a line loaded")
	}
}

// The screen's check refuses a view out of shape: the other's parts before the end, numbers out of range.
func TestHostileViews(t *testing.T) {
	g := linked(t)
	act(t, g, 0, stroke(1, 1, 2, 599))
	act(t, g, 1, stroke(3, 1, 4, 599))
	act(t, g, 0, `{"fold":true}`)
	act(t, g, 1, `{"fold":true}`)
	_, raw := viewOf(t, g, 0)
	fig := `[{"rev":1,"strokes":[]},{"rev":1,"strokes":[]},{"rev":1,"strokes":[]}]`
	for name, bad := range map[string]string{
		"figures early": strings.Replace(raw, `"figures":[]`, `"figures":[`+fig+`,`+fig+`]`, 1),
		"part":          strings.Replace(raw, `"part":1`, `"part":7`, 1),
		"name":          strings.Replace(raw, `"name":"body"`, `"name":"tail"`, 1),
		"sheet":         strings.Replace(raw, `"sheet":2`, `"sheet":1`, 1),
		"lines":         strings.Replace(raw, `"lines":0`, `"lines":3`, 1),
		"max":           strings.Replace(raw, `"maxLines":30`, `"maxLines":3000`, 1),
		"strip deep":    strings.Replace(raw, `"p":[3,0,4,59]`, `"p":[3,0,4,60]`, 1),
		"again":         strings.Replace(raw, `"again":false`, `"again":true`, 1),
		"field":         strings.Replace(raw, `"games":0`, `"games":0,"secret":1`, 1),
		"mode":          strings.Replace(raw, `"mode":"linked"`, `"mode":"x"`, 1),
		"phase":         strings.Replace(raw, `"phase":"draw"`, `"phase":"end"`, 1),
	} {
		if bad == raw {
			t.Fatalf("%s: the test did not change the view: %s", name, raw)
		}
		if CheckView(json.RawMessage(bad)) == nil {
			t.Errorf("%s: passed: %s", name, bad)
		}
	}
}

func TestDefAndRules(t *testing.T) {
	d := Def()
	if d.ID != "folded" || len(d.Ways) != 1 || d.Ways[0] != kit.WayTablets {
		t.Fatalf("%+v", d)
	}
	if !strings.Contains(Rules, "parlour game") {
		t.Fatal("the rules name no source")
	}
	if end, w := linked(t).Outcome(); end || w != -1 {
		t.Fatalf("outcome at the start: %v %d", end, w)
	}
}

// TestEveryDrawingHasItsOwnRevision: no two drawings share a revision, after any action, and the two figures at
// the end differ in every part's revision. A screen redraws a drawing only when its revision changes or it loses
// lines (shell/PenPad.qml), so with shared revisions the end page showed the body of the wrong figure.
func TestEveryDrawingHasItsOwnRevision(t *testing.T) {
	for seed := range uint64(20) {
		r := rand.New(rand.NewPCG(seed, 7))
		gm, err := newGame(json.RawMessage(`{"mode":"linked"}`), r)
		if err != nil {
			t.Fatal(err)
		}
		g := gm.(*state)
		distinct := func(when string) {
			t.Helper()
			seen := map[int]bool{}
			for s := range 2 {
				for p := range Parts {
					if rv := g.Sheets[s][p].Rev; seen[rv] {
						t.Fatalf("seed %d, %s: revision %d twice", seed, when, rv)
					} else {
						seen[rv] = true
					}
				}
			}
		}
		distinct("new")
		for step := 0; g.Part < partEnd && step < 2000; step++ {
			seat := r.IntN(2)
			var a string
			switch k := r.IntN(10); {
			case k < 6:
				y := r.IntN(H)
				a = fmt.Sprintf(`{"stroke":{"c":0,"w":0,"j":false,"p":[%d,%d,%d,%d]}}`, r.IntN(W), y, r.IntN(W), r.IntN(H))
			case k < 8:
				a = `{"undo":true}`
			default:
				a = `{"fold":true}`
			}
			_ = g.ActFor(seat, json.RawMessage(a))
			distinct(a)
		}
		if g.Part != partEnd {
			t.Fatalf("seed %d: no end", seed)
		}
		v := g.ViewFor(1).(view)
		for p := range Parts {
			if v.Figures[0][p].Rev == v.Figures[1][p].Rev {
				t.Fatalf("seed %d: part %d of both figures has revision %d", seed, p, v.Figures[0][p].Rev)
			}
		}
		for _, seat := range []int{0, 1} {
			if err := g.ActFor(seat, json.RawMessage(`{"again":true}`)); err != nil {
				t.Fatal(err)
			}
		}
		distinct("again")
	}
}

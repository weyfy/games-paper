package drawguess

import (
	"encoding/json"
	"strings"
	"testing"

	"gamespaper/games/pen"
	"gamespaper/kit"
)

func linked(t *testing.T, opts string, seed uint64) *state {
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

func line(x int) string {
	return `{"stroke":{"c":0,"w":0,"p":[` + itoa(x) + `,10,` + itoa(x) + `,900]}}`
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

// saved checks that a save loads back to the same bytes.
func saved(t *testing.T, g *state) *state {
	t.Helper()
	b, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	h, err := load(b)
	if err != nil {
		t.Fatalf("own save does not load: %v\n%s", err, b)
	}
	b2, _ := h.Save()
	if string(b) != string(b2) {
		t.Fatalf("save changed on load:\n%s\n%s", b, b2)
	}
	return h.(*state)
}

// TestGuesserViewNeverHoldsTheWord searches the guesser's encoded view for the word (and the drawer's
// three offered words) at every stage of every round, in list mode and with own words.
func TestGuesserViewNeverHoldsTheWord(t *testing.T) {
	stages := 0
	for _, own := range []bool{false, true} {
		g := linked(t, `{"mode":"linked","rounds":4,"own":`+map[bool]string{false: "false", true: "true"}[own]+`}`, 3)
		for r := 1; r <= 4; r++ {
			d := g.Drawer
			q := 1 - d
			secrets := append([]string{}, g.Offer...)
			check := func(stage string) {
				t.Helper()
				stages++
				for _, s := range append(secrets, g.Word) {
					if s == "" {
						continue
					}
					_, b := viewOf(t, g, q)
					if strings.Contains(b, `"`+s+`"`) {
						t.Fatalf("own=%v round %d %s: the guesser's view holds %q:\n%s", own, r, stage, s, b)
					}
				}
				viewOf(t, g, d)
				g = saved(t, g)
			}
			check("pick")
			if own {
				act(t, g, d, `{"word":"zqxsecretword"}`)
			} else {
				act(t, g, d, `{"pick":1}`)
			}
			if g.Word == "" {
				t.Fatal("no word")
			}
			v, _ := viewOf(t, g, d)
			if v.Word != g.Word {
				t.Fatalf("the drawer does not see the word: %+v", v)
			}
			check("chosen")
			act(t, g, d, line(100))
			act(t, g, d, `{"stroke":{"c":1,"w":1,"j":true,"p":[100,900,500,900]}}`)
			check("drawn")
			act(t, g, q, `{"guess":"qqwrong"}`)
			check("wrong guess")
			act(t, g, d, `{"undo":true}`)
			check("undo")
			act(t, g, d, line(200))
			check("redrawn")
			if r%2 == 1 {
				act(t, g, q, `{"guess":"`+strings.ToUpper(g.Word)+`"}`)
			} else {
				act(t, g, d, `{"giveUp":true}`)
			}
			v, _ = viewOf(t, g, q)
			if g.Phase != phDone || v.Word != g.Word {
				t.Fatalf("round over: the guesser should see the word now: %+v", v)
			}
			act(t, g, q, `{"next":true}`)
		}
		if g.Phase != phEnd {
			t.Fatalf("phase %s after the last round", g.Phase)
		}
	}
	t.Logf("checked %d stages", stages)
}

func TestScoringAndTheMatch(t *testing.T) {
	g := linked(t, `{"mode":"linked","rounds":2}`, 5)
	a := g.Drawer
	b := 1 - a
	refuse(t, g, b, `{"pick":0}`)       // the guesser does not choose
	refuse(t, g, a, `{"word":"house"}`) // list mode: no own word
	refuse(t, g, a, `{"pick":3}`)       // out of range
	refuse(t, g, a, line(10))           // no drawing before the word
	old := strings.Join(g.Offer, ",")
	act(t, g, a, `{"giveUp":true}`) // new words, same drawer
	if g.Drawer != a || g.Phase != phPick || strings.Join(g.Offer, ",") == old {
		t.Fatalf("new words: %+v", g)
	}
	act(t, g, a, `{"pick":0}`)
	refuse(t, g, b, `{"guess":"x"}`) // nothing drawn yet
	refuse(t, g, b, line(10))        // the guesser does not draw
	act(t, g, a, line(10))
	refuse(t, g, a, `{"guess":"x"}`) // the drawer does not guess
	refuse(t, g, b, `{"guess":"ab1"}`)
	act(t, g, b, `{"guess":"qqa"}`)
	refuse(t, g, b, `{"guess":"qqa"}`) // the same wrong guess twice
	act(t, g, b, `{"guess":"qqb"}`)
	act(t, g, b, `{"guess":"`+g.Word+`"}`)
	if g.Score[b] != MaxGuesses-2 || g.Score[a] != drawerWins || !g.Hit {
		t.Fatalf("score %v", g.Score)
	}
	refuse(t, g, b, `{"guess":"more"}`)
	act(t, g, a, `{"next":true}`)
	if g.Drawer != b || g.Round != 2 {
		t.Fatalf("roles did not swap: drawer %d round %d", g.Drawer, g.Round)
	}
	act(t, g, b, `{"pick":2}`)
	act(t, g, b, line(10))
	for i := range MaxGuesses {
		act(t, g, a, `{"guess":"qqq`+string(rune('a'+i))+`"}`)
	}
	if g.Phase != phDone || g.Hit {
		t.Fatalf("six wrong guesses should end the round: %s", g.Phase)
	}
	act(t, g, b, `{"next":true}`)
	va, _ := viewOf(t, g, a)
	vb, _ := viewOf(t, g, b)
	if g.Phase != phEnd || va.Result != "loss" || vb.Result != "win" {
		t.Fatalf("end: %s %s %s", g.Phase, va.Result, vb.Result)
	}
	act(t, g, b, `{"again":true}`)
	if g.Phase != phPick || g.Round != 1 || g.Score != [2]int{} || g.Drawer != b {
		t.Fatalf("again: %+v", g)
	}
}

func TestLineAndStrokeLimits(t *testing.T) {
	g := linked(t, `{"mode":"linked","rounds":2,"own":true}`, 9)
	d := g.Drawer
	refuse(t, g, d, `{"word":"a"}`)
	refuse(t, g, d, `{"word":"abcdefghijklmnopq"}`)
	refuse(t, g, d, `{"word":"ab cd"}`)
	refuse(t, g, d, `{"pick":0}`)
	act(t, g, d, `{"word":"Kite"}`)
	if g.Word != "kite" {
		t.Fatalf("word %q", g.Word)
	}
	refuse(t, g, d, `{"stroke":{"c":0,"w":0,"j":true,"p":[1,1,2,2]}}`) // a join needs a line before it
	for _, s := range []string{
		`{"stroke":{"c":4,"w":0,"p":[1,1]}}`, `{"stroke":{"c":0,"w":2,"p":[1,1]}}`,
		`{"stroke":{"c":0,"w":0,"p":[1000,1]}}`, `{"stroke":{"c":0,"w":0,"p":[-1,1]}}`,
		`{"stroke":{"c":0,"w":0,"p":[1,1,2]}}`, `{"stroke":{"c":0,"w":0,"p":[]}}`,
		`{"stroke":{"c":0,"w":0,"p":[1.5,1]}}`, `{"stroke":{"c":0,"w":0,"p":[1,1],"x":1}}`,
		`{"stroke":{"c":0,"w":0,"p":[1,1]},"undo":true}`, `{"stroke":null}`, `{}`, `[]`, `{"nope":1}`,
	} {
		refuse(t, g, d, s)
	}
	for i := range MaxLines {
		act(t, g, d, line(i*20))
	}
	refuse(t, g, d, line(5))
	act(t, g, d, `{"stroke":{"c":2,"w":1,"j":true,"p":[1,1,2,2]}}`) // a join goes on
	act(t, g, d, `{"undo":true}`)
	if g.Pic.Lines() != MaxLines-1 {
		t.Fatalf("undo took %d lines", MaxLines-g.Pic.Lines())
	}
	big := make([]int, 2*pen.MaxPoints)
	for i := range big {
		big[i] = i % 999
	}
	b, _ := json.Marshal(map[string]any{"stroke": pen.Stroke{P: big}})
	for g.Pic.Lines() < MaxLines {
		act(t, g, d, string(b))
	}
	j, _ := json.Marshal(map[string]any{"stroke": pen.Stroke{J: true, P: big}})
	full := false
	for range maxPieces {
		if g.ActFor(d, j) != nil {
			full = true
			break
		}
	}
	if !full || g.Pic.Points() > maxTotal || len(g.Pic.Strokes) > maxPieces {
		t.Fatalf("the drawing did not stop: %d pieces, %d points", len(g.Pic.Strokes), g.Pic.Points())
	}
	saved(t, g)
}

func TestOneTabletAloneWaits(t *testing.T) {
	g0, err := newGame(json.RawMessage(`{}`), kit.Rand(1, 2))
	if err != nil {
		t.Fatal(err)
	}
	g := g0.(*state)
	if g.Seats() != 1 {
		t.Fatal("seats")
	}
	v, _ := viewOf(t, g, 0)
	if v.Phase != "" || v.Mode != "none" {
		t.Fatalf("%+v", v)
	}
	refuse(t, g, 0, `{"pick":0}`)
	refuse(t, g, 0, line(1))
	saved(t, g)
	for _, o := range []string{`{"mode":"tablet"}`, `{"rounds":3}`, `{"rounds":12}`, `{"rounds":0}`, `{"x":1}`, `[]`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 2)); err == nil {
			t.Fatalf("settings %s taken", o)
		}
	}
}

func TestHostileSavesAndViews(t *testing.T) {
	g := linked(t, `{"mode":"linked","rounds":4}`, 11)
	act(t, g, g.Drawer, `{"pick":0}`)
	act(t, g, g.Drawer, line(50))
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatal(err)
	}
	for _, r := range [][2]string{
		{`"rounds":4`, `"rounds":5`}, {`"phase":"draw"`, `"phase":"x"`}, {`"first":`, `"first":7,"x":`},
		{`"gave":-1`, `"gave":2`}, {`"score":[0,0]`, `"score":[-1,0]`}, {`"c":0`, `"c":9`},
		{`"p":[50,10`, `"p":[5000,10`}, {`"rev":`, `"rev":-5,"x":`}, {`"word":"`, `"word":"A`},
		{`"used":[`, `"used":[99999,`}, {`"drawer":`, `"drawer":5,"y":`}, {`"round":1`, `"round":0`},
	} {
		bad := strings.Replace(string(good), r[0], r[1], 1)
		if bad == string(good) {
			t.Fatalf("pattern %s not in save %s", r[0], good)
		}
		if _, err := load([]byte(bad)); err == nil {
			t.Fatalf("hostile save taken: %s", bad)
		}
	}
	for _, b := range []string{"", "null", "[]", `{"mode":"linked"}`, strings.Repeat("[", 5000)} {
		if _, err := load([]byte(b)); err == nil {
			t.Fatalf("save %q taken", b)
		}
	}
	_, vb := viewOf(t, g, g.Drawer)
	for _, r := range [][2]string{
		{`"phase":"draw"`, `"phase":"x"`}, {`"lines":1`, `"lines":2`}, {`"c":0`, `"c":-1`},
		{`"p":[50,10`, `"p":[50,1000`}, {`"letters":`, `"letters":99,"z":`}, {`"gave":""`, `"gave":"x"`},
		{`"maxLines":40`, `"maxLines":400`}, {`"word":"`, `"word":"<b>`},
	} {
		bad := strings.Replace(vb, r[0], r[1], 1)
		if bad == vb {
			t.Fatalf("pattern %s not in view %s", r[0], vb)
		}
		if CheckView(json.RawMessage(bad)) == nil {
			t.Fatalf("hostile view passed: %s", bad)
		}
	}
}

func TestWordList(t *testing.T) {
	if len(Words) < 300 {
		t.Fatalf("%d words, want 300 or more", len(Words))
	}
	seen := map[string]bool{}
	for _, w := range Words {
		if seen[w] || len(w) < minWord {
			t.Fatalf("word %q twice or too short", w)
		}
		seen[w] = true
	}
	if strings.Count(wordFile, "\n") < len(Words) {
		t.Fatal("lines lost")
	}
}

// TestSaveWithAllGuessesInDraw: a save in draw with all guesses used can not come from play (the last wrong
// guess ends the round). Load must refuse it: one more guess would make a save that no longer loads.
func TestSaveWithAllGuessesInDraw(t *testing.T) {
	g := linked(t, `{"mode":"linked","rounds":2}`, 3)
	act(t, g, g.Drawer, `{"pick":0}`)
	act(t, g, g.Drawer, line(50))
	g.Guesses = []string{"aa", "bb", "cc", "dd", "ee", "ff"}
	b, _ := g.Save()
	h, err := load(b)
	if err != nil {
		return
	}
	hg := h.(*state)
	if hg.ActFor(1-hg.Drawer, json.RawMessage(`{"guess":"zz"}`)) == nil {
		b2, _ := hg.Save()
		if _, err := load(b2); err != nil {
			t.Fatalf("a save in draw with %d guesses loads, and one more guess makes a save that does not: %v",
				MaxGuesses, err)
		}
	}
}

package wordsteps

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

func newOf(t *testing.T, opts string, seed uint64) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(seed, 3))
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
	before, _ := g.Save()
	if err := g.ActFor(seat, json.RawMessage(a)); err == nil {
		t.Fatalf("seat %d %s: taken, want a refusal", seat, a)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("seat %d %s: refused, but the game changed", seat, a)
	}
}

func word(w string) string { b, _ := json.Marshal(map[string]string{"word": w}); return string(b) }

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

// climb walks one shortest way for seat.
func climb(t *testing.T, g *state, seat int) {
	t.Helper()
	for _, w := range g.Way[1:] {
		act(t, g, seat, word(w))
	}
}

// TestEveryLadderHasAWay goes through every ladder the game can give: every start word with a goal in range,
// and every goal of it (Pick chooses among exactly these). For each it checks one way word by word: each step a
// word of the step list, one letter from the last, and the count in range.
func TestEveryLadderHasAWay(t *testing.T) {
	start := time.Now()
	for _, lang := range []string{"de", "en"} {
		for _, n := range []int{4, 5} {
			starts, ladders := 0, 0
			for _, s := range endWords(lang, n) {
				r := search(lang, n, s)
				gs := r.goals(lang, n)
				if len(gs) == 0 {
					continue
				}
				starts++
				for _, goal := range gs {
					ladders++
					w := r.way(goal)
					if len(w) < minSteps+1 || len(w) > maxSteps+1 || w[0] != s || w[len(w)-1] != goal {
						t.Fatalf("%s %d %s to %s: way %v", lang, n, s, goal, w)
					}
					for i := 1; i < len(w); i++ {
						if !isStep(lang, n, w[i]) || !oneApart(w[i-1], w[i]) {
							t.Fatalf("%s %d %s to %s: bad step %s to %s", lang, n, s, goal, w[i-1], w[i])
						}
					}
				}
			}
			if starts < 100 {
				t.Fatalf("%s %d: only %d start words have a goal", lang, n, starts)
			}
			t.Logf("%s %d letters: %d start words, %d ladders", lang, n, starts, ladders)
		}
	}
	t.Logf("all ladders checked in %v", time.Since(start))
}

// TestPickGivesLaddersInRange: Pick over many numbers gives only ladders of the set above.
func TestPickGivesLaddersInRange(t *testing.T) {
	r := kit.Rand(9, 9)
	for _, lang := range []string{"de", "en"} {
		for _, n := range []int{4, 5} {
			var worst time.Duration
			for i := 0; i < 40; i++ {
				t0 := time.Now()
				l, ok := Pick(lang, n, r.Uint64())
				worst = max(worst, time.Since(t0))
				if !ok || l.Short < minSteps || l.Short > maxSteps || len(l.Way) != l.Short+1 || !isEnd(lang, n, l.Start) || !isEnd(lang, n, l.Goal) {
					t.Fatalf("%s %d: %+v", lang, n, l)
				}
				if m, _ := shortest(lang, n, l.Start, l.Goal); m != l.Short {
					t.Fatalf("%s %d %s to %s: short %d, search says %d", lang, n, l.Start, l.Goal, l.Short, m)
				}
			}
			t.Logf("%s %d letters: slowest new ladder %v", lang, n, worst)
		}
	}
}

func TestTodayIsTheSameForTheSameDate(t *testing.T) {
	defer func() { now = time.Now }()
	now = func() time.Time { return time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC) }
	a := newOf(t, `{"lang":"en","len":5,"today":true}`, 1)
	b := newOf(t, `{"lang":"en","len":5,"today":true}`, 2)
	if a.Start != b.Start || a.Goal != b.Goal || a.Date != "2026-12-08" {
		t.Fatalf("today differs: %s-%s, %s-%s", a.Start, a.Goal, b.Start, b.Goal)
	}
	now = func() time.Time { return time.Date(2026, 12, 9, 9, 0, 0, 0, time.UTC) }
	c := newOf(t, `{"lang":"en","len":5,"today":true}`, 1)
	if c.Start == a.Start && c.Goal == a.Goal {
		t.Fatalf("the next day gives the same ladder %s-%s", a.Start, a.Goal)
	}
	saved(t, c)
}

func TestAloneClimbAndEnd(t *testing.T) {
	for _, o := range []string{`{"lang":"de","len":4}`, `{"lang":"en","len":5}`} {
		g := newOf(t, o, 5)
		v, b := viewOf(t, g, 0)
		if v.Mode != "" || v.Over || v.Short != 0 || len(v.Way) != 0 {
			t.Fatalf("the start shows the end: %s", b)
		}
		act(t, g, 0, word(g.Way[1]))
		act(t, g, 0, `{"back":true}`)
		climb(t, g, 0)
		g = saved(t, g)
		v, _ = viewOf(t, g, 0)
		if !v.Done || !v.Over || v.Result != "win" || v.Short != g.Short || len(v.Steps) != g.Short || len(v.Way) != g.Short+1 {
			t.Fatalf("end: %+v", v)
		}
		refuse(t, g, 0, word(g.Start))
		refuse(t, g, 0, `{"back":true}`)
		act(t, g, 0, `{"again":true}`)
		if v, _ := viewOf(t, g, 0); v.Over || len(v.Steps) != 0 {
			t.Fatalf("again: %+v", v)
		}
	}
}

func TestGiveUpLosesAlone(t *testing.T) {
	g := newOf(t, `{}`, 6)
	act(t, g, 0, `{"giveUp":true}`)
	v, _ := viewOf(t, g, 0)
	if !v.Over || v.Result != "loss" || v.Short != g.Short {
		t.Fatalf("give up: %+v", v)
	}
	saved(t, g)
}

func TestIllegalSteps(t *testing.T) {
	g := newOf(t, `{"lang":"en","len":5}`, 7)
	s := []rune(g.Start)
	two := string(append([]rune{s[0]}, s[1:]...))
	refuse(t, g, 0, word(g.Start))     // no letter changed
	refuse(t, g, 0, word(g.Start[:4])) // four letters
	refuse(t, g, 0, word(g.Start+"s")) // six letters
	refuse(t, g, 0, word("zzzzz"))     // not one letter apart
	refuse(t, g, 0, word(two[:4]+"q")) // the last letter q: no word (or one apart only by luck)
	refuse(t, g, 0, word(strings.Repeat("a", 5000)))
	refuse(t, g, 0, `{"word":5}`)
	refuse(t, g, 0, `{"word":"`+g.Way[1]+`","back":true}`)
	refuse(t, g, 0, `{"jump":true}`)
	refuse(t, g, 0, `{}`)
	refuse(t, g, 0, `[]`)
	refuse(t, g, 0, `{"back":true}`)
	refuse(t, g, 0, `{"again":true}`)
	refuse(t, g, 1, `{"giveUp":true}`) // alone there is no second seat
	act(t, g, 0, word(g.Way[1]))
	refuse(t, g, 0, word(g.Start)) // back to the start word
	act(t, g, 0, word(strings.ToUpper(g.Way[2])))
	refuse(t, g, 0, word(g.Way[1])) // a word twice on the ladder
}

func TestTwentyStepsAtMost(t *testing.T) {
	g := newOf(t, `{"lang":"en","len":5}`, 8)
	// Walk away and back over and over: words may not repeat, so build a long chain from the search.
	r := search(g.Lang, g.Len, g.Start)
	chain := []string{}
	last := g.Start
	used := map[string]bool{g.Start: true}
	for len(chain) < MaxSteps {
		found := false
		for _, x := range next(g.Lang, g.Len, last) {
			if !used[x] && x != g.Goal {
				chain, used[x], last, found = append(chain, x), true, x, true
				break
			}
		}
		if !found {
			t.Skip("no long chain from", g.Start, len(r.dist))
		}
	}
	for _, w := range chain {
		act(t, g, 0, word(w))
	}
	for _, x := range next(g.Lang, g.Len, last) {
		if !used[x] {
			refuse(t, g, 0, word(x))
			break
		}
	}
	saved(t, g)
}

// TestTwoTabletsSecrecy: a seat's view never holds the other's words before both ended; the shortest count and
// way show only at the end.
func TestTwoTabletsSecrecy(t *testing.T) {
	g := newOf(t, `{"mode":"linked","lang":"en","len":5}`, 11)
	if g.Seats() != 2 {
		t.Fatal("two seats")
	}
	// Seat 0 walks a long way round: words the shortest way does not hold.
	detour := []string{}
	for _, x := range next(g.Lang, g.Len, g.Start) {
		if x != g.Way[1] && x != g.Goal {
			detour = append(detour, x)
			break
		}
	}
	if len(detour) == 0 {
		t.Skip("no detour")
	}
	act(t, g, 0, word(detour[0]))
	hidden := func(stage string) {
		t.Helper()
		v, b := viewOf(t, g, 1)
		if strings.Contains(b, `"`+detour[0]+`"`) {
			t.Fatalf("%s: seat 1 sees seat 0's step %q: %s", stage, detour[0], b)
		}
		if v.Short != 0 || len(v.Way) != 0 || len(v.Theirs) != 0 {
			t.Fatalf("%s: the end shows early: %s", stage, b)
		}
		g = saved(t, g)
	}
	hidden("one step")
	act(t, g, 0, `{"back":true}`)
	act(t, g, 0, word(detour[0]))
	climb(t, g, 1) // seat 1 is done; seat 0 is not
	hidden("the other done")
	if v, _ := viewOf(t, g, 0); v.Other != "done" || len(v.Theirs) != 0 {
		t.Fatalf("seat 0 sees: %+v", v)
	}
	if over, _ := g.Outcome(); over {
		t.Fatal("over with one ladder open")
	}
	act(t, g, 0, `{"giveUp":true}`)
	v0, _ := viewOf(t, g, 0)
	v1, b1 := viewOf(t, g, 1)
	if !v1.Over || !strings.Contains(b1, detour[0]) || v0.Result != "loss" || v1.Result != "win" || v1.Short != g.Short {
		t.Fatalf("the end: %+v / %+v", v0, v1)
	}
	if over, w := g.Outcome(); !over || w != 1 {
		t.Fatalf("outcome %v %d", over, w)
	}
}

func TestFewerStepsWin(t *testing.T) {
	g := newOf(t, `{"mode":"linked","lang":"de","len":5}`, 12)
	climb(t, g, 1)
	// Seat 0: one step, back, then the shortest way: the count is the ladder's length, so equal steps draw.
	act(t, g, 0, word(g.Way[1]))
	act(t, g, 0, `{"back":true}`)
	climb(t, g, 0)
	if over, w := g.Outcome(); !over || w != -1 {
		t.Fatalf("equal steps: %v %d", over, w)
	}
	v, _ := viewOf(t, g, 0)
	if v.Result != "draw" {
		t.Fatalf("result %q", v.Result)
	}
	// Again waits for both.
	act(t, g, 0, `{"again":true}`)
	if v, _ := viewOf(t, g, 1); !v.TheyAgain || !v.Over {
		t.Fatalf("again of one: %+v", v)
	}
	g = saved(t, g)
	act(t, g, 1, `{"again":true}`)
	if v, _ := viewOf(t, g, 0); v.Over || v.Again {
		t.Fatalf("again of both: %+v", v)
	}
	// Both give up: a draw.
	act(t, g, 0, `{"giveUp":true}`)
	act(t, g, 1, `{"giveUp":true}`)
	if over, w := g.Outcome(); !over || w != -1 {
		t.Fatalf("both gave up: %v %d", over, w)
	}
}

// TestHostileSeat: seats out of range, actions after the own end, and a seat can only touch its own ladder.
func TestHostileSeat(t *testing.T) {
	g := newOf(t, `{"mode":"linked","lang":"en","len":4}`, 13)
	refuse(t, g, 2, word(g.Way[1]))
	refuse(t, g, -1, word(g.Way[1]))
	refuse(t, g, 0, `{"word":["a"]}`)
	refuse(t, g, 0, `{"word":"`+strings.Repeat("ä", 100000)+`"}`)
	refuse(t, g, 0, `{"seat":1,"giveUp":true}`)
	act(t, g, 1, word(g.Way[1]))
	if len(g.Run[0].Steps) != 0 || len(g.Run[1].Steps) != 1 {
		t.Fatalf("seat 1's step went to %v / %v", g.Run[0].Steps, g.Run[1].Steps)
	}
	act(t, g, 1, `{"giveUp":true}`)
	refuse(t, g, 1, `{"back":true}`)
	refuse(t, g, 1, word(g.Way[2]))
	refuse(t, g, 1, `{"again":true}`) // seat 0 still climbs
}

func TestHostileSave(t *testing.T) {
	g := newOf(t, `{"mode":"linked","lang":"en","len":5}`, 14)
	act(t, g, 0, word(g.Way[1]))
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatal(err)
	}
	s := string(good)
	w1 := g.Way[1]
	cases := map[string]string{
		"lang":       strings.Replace(s, `"lang":"en"`, `"lang":"fr"`, 1),
		"len":        strings.Replace(s, `"len":5`, `"len":6`, 1),
		"mode":       strings.Replace(s, `"mode":"linked"`, `"mode":"three"`, 1),
		"short":      strings.Replace(s, `"short":`+itoa(g.Short), `"short":`+itoa(g.Short+1), 1),
		"short big":  strings.Replace(s, `"short":`+itoa(g.Short), `"short":99999999`, 1),
		"start":      strings.Replace(s, `"start":"`+g.Start+`"`, `"start":"zzzzz"`, 1),
		"goal=start": strings.Replace(s, `"goal":"`+g.Goal+`"`, `"goal":"`+g.Start+`"`, 1),
		"step":       strings.Replace(s, `"steps":["`+w1+`"]`, `"steps":["qqqqq"]`, 1),
		"jump":       strings.Replace(s, `"steps":["`+w1+`"]`, `"steps":["`+g.Goal+`"]`, 1),
		"done":       strings.Replace(s, `"done":false`, `"done":true`, 1),
		"both":       strings.Replace(s, `"done":false,"gave":false`, `"done":true,"gave":true`, 1),
		"again":      strings.Replace(s, `"again":false`, `"again":true`, 1),
		"date":       strings.Replace(s, `"date":""`, `"date":"tomorrow"`, 1),
		"games":      strings.Replace(s, `"games":0`, `"games":-1`, 1),
		"many":       strings.Replace(s, `"steps":["`+w1+`"]`, `"steps":[`+strings.TrimSuffix(strings.Repeat(`"`+w1+`",`, 30), ",")+`]`, 1),
		"repeat":     strings.Replace(s, `"steps":["`+w1+`"]`, `"steps":["`+w1+`","`+g.Start+`","`+w1+`"]`, 1),
		"field":      strings.Replace(s, `{"mode"`, `{"x":1,"mode"`, 1),
		"trailing":   s + "{}",
		"type":       strings.Replace(s, `"len":5`, `"len":"5"`, 1),
		"empty":      `{}`,
		// Every step is a word one letter apart, but there are more than MaxSteps of them.
		"long": strings.Replace(s, `"steps":["`+w1+`"]`, `"steps":["`+strings.Join(walk(t, g, MaxSteps+1), `","`)+`"]`, 1),
	}
	for name, c := range cases {
		if c == s {
			t.Fatalf("%s: the case changed nothing", name)
		}
		if _, err := load([]byte(c)); err == nil {
			t.Errorf("%s: a hostile save loads", name)
		}
	}
}

// walk finds n different step words from the start, each one letter from the one before,
// that touch neither the start nor the goal.
func walk(t *testing.T, g *state, n int) []string {
	t.Helper()
	var way []string
	seen := map[string]bool{g.Start: true, g.Goal: true}
	var deeper func(w string) bool
	deeper = func(w string) bool {
		if len(way) == n {
			return true
		}
		for _, x := range next(g.Lang, g.Len, w) {
			if seen[x] {
				continue
			}
			seen[x] = true
			way = append(way, x)
			if deeper(x) {
				return true
			}
			way = way[:len(way)-1]
		}
		return false
	}
	if !deeper(g.Start) {
		t.Fatalf("no walk of %d steps from %s", n, g.Start)
	}
	return way
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

func TestCheckViewRejects(t *testing.T) {
	g := newOf(t, `{"mode":"linked","lang":"en","len":5}`, 15)
	_, s := viewOf(t, g, 0)
	cases := map[string]string{
		"early way":   strings.Replace(s, `"way":[]`, `"way":["`+g.Start+`"]`, 1),
		"early short": strings.Replace(s, `"short":0`, `"short":3`, 1),
		"other":       strings.Replace(s, `"other":"climbs"`, `"other":"cheats"`, 1),
		"word":        strings.Replace(s, `"steps":[]`, `"steps":["<b>xx"]`, 1),
		"start":       strings.Replace(s, `"start":"`+g.Start+`"`, `"start":"x"`, 1),
		"field":       strings.Replace(s, `{"mode"`, `{"evil":1,"mode"`, 1),
		"result":      strings.Replace(s, `"result":""`, `"result":"win"`, 1),
	}
	for name, c := range cases {
		if c == s {
			t.Fatalf("%s: the case changed nothing", name)
		}
		if CheckView(json.RawMessage(c)) == nil {
			t.Errorf("%s: a bad view passes", name)
		}
	}
}

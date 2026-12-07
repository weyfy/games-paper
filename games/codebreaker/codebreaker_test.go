package codebreaker

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/table"
)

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
		t.Fatalf("seat %d %s: taken", seat, a)
	}
	after, _ := g.Save()
	if string(before) != string(after) {
		t.Fatalf("seat %d %s: a refused action changed the game", seat, a)
	}
}

func viewOf(t *testing.T, g *state, seat int) view {
	t.Helper()
	b, err := json.Marshal(g.ViewFor(seat))
	if err != nil {
		t.Fatal(err)
	}
	v, err := check(b) // every view the game makes passes the tablet's check
	if err != nil {
		t.Fatalf("seat %d: the check refused a real view: %v\n%s", seat, err, b)
	}
	return v
}

func newOf(t *testing.T, opts string) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(1, 2))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

// secret checks that seat's encoded view never holds code: no field, no status, no row.
func secret(t *testing.T, g *state, seat int, code, stage string) {
	t.Helper()
	b, _ := json.Marshal(g.ViewFor(seat))
	if strings.Contains(string(b), code) {
		t.Fatalf("%s: the view of seat %d holds the code %q:\n%s", stage, seat, code, b)
	}
	if v := viewOf(t, g, seat); v.Code != "" {
		t.Fatalf("%s: the view of seat %d has a code: %q", stage, seat, v.Code)
	}
}

func TestAnswer(t *testing.T) {
	for _, c := range []struct {
		code, try   string
		exact, near int
	}{
		{"ABCD", "ABCD", 4, 0}, {"ABCD", "DCBA", 0, 4}, {"AABB", "ABAB", 2, 2}, {"AAAA", "AABB", 2, 0},
		{"AABC", "CAAA", 1, 2}, {"ABCD", "EEFF", 0, 0}, {"ABBB", "BAAA", 0, 2}, {"FEDC", "FFFF", 1, 0},
	} {
		if e, n := answer(c.code, c.try); e != c.exact || n != c.near {
			t.Errorf("answer(%s, %s) = %d, %d; want %d, %d", c.code, c.try, e, n, c.exact, c.near)
		}
	}
}

// The breaker's view never holds the maker's code at any stage of a match; the maker's does. Once a round
// ends, both see it. Rounds 1 and 3 are found, rounds 2 and 4 are not.
func TestBreakerNeverSeesTheCode(t *testing.T) {
	g := newOf(t, `{"mode":"linked","rounds":4}`)
	codes := []string{"FEDC", "BBAF", "CAFE", "DDDE"}
	wrong := []string{"AAAA", "ABCD", "EEFF", "FABE", "CCCC", "BCDE", "ACEA", "BDFB", "EFAB", "FFFF"}
	for r, code := range codes {
		maker, breaker := r%2, 1-r%2
		stage := func(s string) string { return "round " + string(rune('1'+r)) + ", " + s }
		if v := viewOf(t, g, maker); v.Phase != "make" {
			t.Fatalf("%s: the maker's phase is %q", stage("start"), v.Phase)
		}
		if v := viewOf(t, g, breaker); v.Phase != "wait" {
			t.Fatalf("%s: the breaker's phase is %q", stage("start"), v.Phase)
		}
		refuse(t, g, breaker, `{"set":"ABCD"}`)
		act(t, g, maker, `{"set":"`+code+`"}`)
		secret(t, g, breaker, code, stage("code hidden"))
		if v := viewOf(t, g, maker); v.Code != code || v.Phase != "watch" {
			t.Fatalf("%s: the maker sees %q in phase %q", stage("code hidden"), v.Code, v.Phase)
		}
		n := len(wrong)
		if r%2 == 0 {
			n = 3 // found on the fourth try
		}
		for i := 0; i < n; i++ {
			refuse(t, g, maker, `{"try":"`+wrong[i]+`"}`)
			act(t, g, breaker, `{"try":"`+wrong[i]+`"}`)
			if i < n-1 || r%2 == 0 {
				secret(t, g, breaker, code, stage("try "+wrong[i]))
				if v := viewOf(t, g, breaker); v.Phase != "break" || len(v.Rows) != i+1 {
					t.Fatalf("%s: phase %q with %d rows", stage("try"), v.Phase, len(v.Rows))
				}
			}
		}
		if r%2 == 0 {
			act(t, g, breaker, `{"try":"`+code+`"}`)
		}
		for seat := 0; seat < 2; seat++ {
			v := viewOf(t, g, seat)
			want := "shown"
			if r == len(codes)-1 {
				want = "over"
			}
			if v.Code != code || v.Phase != want || v.Cracked != (r%2 == 0) {
				t.Fatalf("%s: seat %d sees %q, phase %q, cracked %v", stage("end"), seat, v.Code, v.Phase, v.Cracked)
			}
		}
		if r < len(codes)-1 {
			act(t, g, breaker, `{"next":true}`)
		}
	}
	// Seat 0 hid rounds 1 and 3 (found in 4 tries each), seat 1 rounds 2 and 4 (not found: 11 each).
	v0, v1 := viewOf(t, g, 0), viewOf(t, g, 1)
	if v0.Me != 8 || v0.They != 22 || v0.Result != "loss" || v1.Result != "win" {
		t.Fatalf("score %d:%d, results %q and %q", v0.Me, v0.They, v0.Result, v1.Result)
	}
	act(t, g, 0, `{"again":true}`)
	if v := viewOf(t, g, 1); !v.TheyAgain || v.Phase != "over" {
		t.Fatalf("after one again: %+v", v)
	}
	act(t, g, 1, `{"again":true}`)
	if v := viewOf(t, g, 1); v.Phase != "make" || v.Round != 1 || v.Me != 0 {
		t.Fatalf("the next match: %+v", v)
	}
}

// Against the tablet the tablet hides a code; the player's view never holds it until the end.
func TestAgainstTheTablet(t *testing.T) {
	for level := 1; level <= 3; level++ {
		g := newOf(t, `{"mode":"tablet","role":"break","level":`+string(rune('0'+level))+`}`)
		code := g.Now.Code
		if !validCode(code) {
			t.Fatalf("level %d: the code %q", level, code)
		}
		if level == 1 && (code[0] == code[1] || code[0] == code[2] || code[0] == code[3] || code[1] == code[2] ||
			code[1] == code[3] || code[2] == code[3]) {
			t.Fatalf("level 1 repeats a colour: %q", code)
		}
		if g.Think() != nil {
			t.Fatal("the tablet thinks while the player breaks")
		}
		v := viewOf(t, g, 0)
		if v.Phase != "break" || v.Tries != map[int]int{1: 10, 2: 10, 3: 8}[level] {
			t.Fatalf("level %d: %+v", level, v)
		}
		secret(t, g, 0, code, "start")
		for _, x := range all[:3] {
			if x == code {
				continue
			}
			act(t, g, 0, `{"try":"`+x+`"}`)
			secret(t, g, 0, code, "try "+x)
		}
		act(t, g, 0, `{"try":"`+code+`"}`)
		if v := viewOf(t, g, 0); v.Phase != "over" || v.Result != "win" || v.Code != code {
			t.Fatalf("level %d at the end: %+v", level, v)
		}
		act(t, g, 0, `{"again":true}`)
		if v := viewOf(t, g, 0); v.Phase != "break" || len(v.Rows) != 0 {
			t.Fatalf("again: %+v", v)
		}
	}
	// Not found in all tries: the tablet wins.
	g := newOf(t, `{"mode":"tablet","role":"break","level":3}`)
	for i := 0; g.Now != nil; i++ {
		if all[i] != g.Now.Code {
			act(t, g, 0, `{"try":"`+all[i]+`"}`)
		}
	}
	if v := viewOf(t, g, 0); v.Result != "loss" || len(v.Rows) != 8 {
		t.Fatalf("not found: %+v", v)
	}
}

// play lets the tablet break code at level; it returns the tries used, or 0 when it did not find it.
func play(t *testing.T, level int, code string, seed uint64) int {
	t.Helper()
	g, err := newGame(json.RawMessage(`{"mode":"tablet","role":"make","level":`+string(rune('0'+level))+`}`), kit.Rand(seed, 7))
	if err != nil {
		t.Fatal(err)
	}
	s := g.(*state)
	if err := s.Act(json.RawMessage(`{"set":"` + code + `"}`)); err != nil {
		t.Fatal(err)
	}
	for s.Now != nil {
		job := s.Think()
		if job == nil {
			t.Fatal("no job while the tablet breaks")
		}
		apply := job(context.Background())
		if apply == nil {
			t.Fatal("no try")
		}
		apply()
	}
	r := s.Done[0]
	seen := map[string]bool{}
	for _, x := range r.Tries {
		if seen[x] {
			t.Fatalf("level %d tried %s twice", level, x)
		}
		seen[x] = true
	}
	if s.Think() != nil {
		t.Fatal("the tablet thinks after the end")
	}
	if cracked(r) {
		return len(r.Tries)
	}
	return 0
}

// The tablet as breaker: level 3 finds every code tested within six tries, level 2 within ten.
func TestTabletBreaks(t *testing.T) {
	old := table.Pause
	table.Pause = 0
	defer func() { table.Pause = old }()
	most := [4]int{}
	for i, code := range all {
		if i%7 == 0 {
			n := play(t, 3, code, uint64(i))
			if n == 0 || n > 6 {
				t.Fatalf("level 3 needed %d tries for %s", n, code)
			}
			most[3] = max(most[3], n)
		}
		if i%3 == 0 {
			n := play(t, 2, code, uint64(i))
			if n == 0 {
				t.Fatalf("level 2 did not find %s", code)
			}
			most[2] = max(most[2], n)
		}
	}
	found := 0
	for i := 0; i < 60; i++ {
		if play(t, 1, all[i*21], uint64(i)) > 0 {
			found++
		}
	}
	t.Logf("most tries: level 3 %d, level 2 %d; level 1 found %d of 60", most[3], most[2], found)
}

// A cancelled job makes no try: leaving the page stops the tablet at once.
func TestThinkStops(t *testing.T) {
	old := table.Pause
	table.Pause = 1 << 40
	defer func() { table.Pause = old }()
	g := newOf(t, `{"mode":"tablet","role":"make","level":3}`)
	if g.Think() != nil {
		t.Fatal("the tablet thinks before the code is hidden")
	}
	act(t, g, 0, `{"set":"ABCD"}`)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if apply := g.Think()(ctx); apply != nil {
		t.Fatal("a cancelled job tried")
	}
	refuse(t, g, 0, `{"try":"ABCD"}`) // the player hid the code; the tablet breaks it
}

func TestSaveLoad(t *testing.T) {
	g := newOf(t, `{"mode":"linked","rounds":2}`)
	steps := []string{`{"set":"ABCD"}`, `{"try":"AAAA"}`, `{"try":"ABCD"}`, `{"next":true}`}
	seats := []int{0, 1, 1, 0}
	for i := 0; ; i++ {
		data, err := g.Save()
		if err != nil {
			t.Fatal(err)
		}
		h, err := load(data)
		if err != nil {
			t.Fatalf("step %d: %v\n%s", i, err, data)
		}
		again, _ := h.Save()
		if string(again) != string(data) {
			t.Fatalf("step %d: the save changed on load", i)
		}
		if i == len(steps) {
			break
		}
		act(t, g, seats[i], steps[i])
	}
	good := `{"mode":"linked","level":2,"role":"","rounds":2,"first":0,"done":[{"maker":0,"code":"ABCD","tries":["AAAA","ABCD"]}],"now":{"maker":1,"code":"","tries":[]},"again":[false,false]}`
	if _, err := load([]byte(good)); err != nil {
		t.Fatalf("the good save: %v", err)
	}
	for name, s := range map[string]string{
		"try after the find": strings.Replace(good, `"AAAA","ABCD"`, `"ABCD","AAAA"`, 1),
		"not finished":       strings.Replace(good, `"AAAA","ABCD"`, `"AAAA"`, 1),
		"wrong maker":        strings.Replace(good, `{"maker":1,`, `{"maker":0,`, 1),
		"bad code":           strings.Replace(good, `"code":"ABCD"`, `"code":"ABCG"`, 1),
		"lower case":         strings.Replace(good, `"code":"ABCD","tries":["AAAA","ABCD"]`, `"code":"abcd","tries":["aaaa","abcd"]`, 1),
		"long code":          strings.Replace(good, `"code":"ABCD"`, `"code":"ABCDE"`, 1),
		"tries before code":  strings.Replace(good, `"code":"","tries":[]`, `"code":"","tries":["AAAA"]`, 1),
		"null tries":         strings.Replace(good, `"tries":[]`, `"tries":null`, 1),
		"rounds":             strings.Replace(good, `"rounds":2`, `"rounds":3`, 1),
		"role when linked":   strings.Replace(good, `"role":""`, `"role":"make"`, 1),
		"again during match": strings.Replace(good, `[false,false]`, `[true,false]`, 1),
		"unknown field":      strings.Replace(good, `"mode"`, `"x":1,"mode"`, 1),
		"tablet hides none":  `{"mode":"tablet","level":2,"role":"break","rounds":1,"first":1,"done":[],"now":{"maker":1,"code":"","tries":[]},"again":[false,false]}`,
		"tablet rounds":      `{"mode":"tablet","level":2,"role":"break","rounds":2,"first":1,"done":[],"now":{"maker":1,"code":"ABCD","tries":[]},"again":[false,false]}`,
		"level 3 nine tries": `{"mode":"tablet","level":3,"role":"break","rounds":1,"first":1,"done":[],"now":{"maker":1,"code":"ABCD","tries":["AAAA","AAAA","AAAA","AAAA","AAAA","AAAA","AAAA","AAAA","AAAA"]},"again":[false,false]}`,
		"eleven tries":       `{"mode":"linked","level":2,"role":"","rounds":2,"first":0,"done":[],"now":{"maker":0,"code":"ABCD","tries":["AAAA","AAAA","AAAA","AAAA","AAAA","AAAA","AAAA","AAAA","AAAA","AAAA","AAAA"]},"again":[false,false]}`,
		"no round at all":    strings.Replace(good, `"done":[{"maker":0,"code":"ABCD","tries":["AAAA","ABCD"]}],"now":{"maker":1,"code":"","tries":[]}`, `"done":[],"now":null`, 1),
	} {
		if _, err := load([]byte(s)); err == nil {
			t.Errorf("%s: the save loaded", name)
		}
	}
}

func TestCheckRefusesHostileViews(t *testing.T) {
	g := newOf(t, `{"mode":"linked","rounds":2}`)
	act(t, g, 0, `{"set":"ABCD"}`)
	act(t, g, 1, `{"try":"AABB"}`)
	b, _ := json.Marshal(g.ViewFor(1))
	good := string(b)
	if _, err := check(b); err != nil {
		t.Fatalf("the good view: %v\n%s", err, good)
	}
	long := `"rows":[` + strings.Repeat(`{"guess":"AABB","exact":1,"near":1},`, 10) + `{"guess":"AABB","exact":1,"near":1}]`
	for name, s := range map[string]string{
		"phase":        strings.Replace(good, `"phase":"break"`, `"phase":"boom"`, 1),
		"mode":         strings.Replace(good, `"mode":"linked"`, `"mode":"x"`, 1),
		"role":         strings.Replace(good, `"role":""`, `"role":"x"`, 1),
		"code":         strings.Replace(good, `"code":""`, `"code":"ABCDEFGH"`, 1),
		"guess":        strings.Replace(good, `"guess":"AABB"`, `"guess":"AAB<"`, 1),
		"counts":       strings.Replace(good, `"exact":1`, `"exact":5`, 1),
		"negative":     strings.Replace(good, `"near":1`, `"near":-1`, 1),
		"too many":     strings.Replace(good, `"exact":1,"near":1`, `"exact":3,"near":2`, 1),
		"eleven rows":  strings.Replace(good, `"rows":[{"guess":"AABB","exact":1,"near":1}]`, long, 1),
		"tries":        strings.Replace(good, `"tries":10`, `"tries":1000000`, 1),
		"round":        strings.Replace(good, `"round":1`, `"round":9`, 1),
		"score":        strings.Replace(good, `"me":0`, `"me":1000`, 1),
		"result":       strings.Replace(good, `"result":""`, `"result":"x"`, 1),
		"status":       strings.Replace(good, `"status":"`, `"status":"`+strings.Repeat("x", 201), 1),
		"extra field":  strings.Replace(good, `"mode"`, `"x":[1,2,3],"mode"`, 1),
		"two values":   good + `{}`,
		"null rows":    strings.Replace(good, `"rows":[{"guess":"AABB","exact":1,"near":1}]`, `"rows":null`, 1),
		"not an array": strings.Replace(good, `"rows":[{"guess":"AABB","exact":1,"near":1}]`, `"rows":{}`, 1),
	} {
		if s == good {
			t.Fatalf("%s: the case changed nothing", name)
		}
		if err := CheckView(json.RawMessage(s)); err == nil {
			t.Errorf("%s: the view passed", name)
		}
	}
}

func TestActRefuses(t *testing.T) {
	g := newOf(t, `{"mode":"linked","rounds":2}`)
	for _, a := range []string{`{}`, `{"set":"ABCD","next":true}`, `{"set":"ABCG"}`, `{"set":"abcd"}`, `{"set":"ABC"}`,
		`{"set":"ABCDE"}`, `{"set":"ÄBCD"}`, `{"x":1}`, `{"next":true}`, `{"again":true}`, `{"try":"ABCD"}`, `[]`, `{"set":1}`} {
		refuse(t, g, 0, a)
	}
	refuse(t, g, 2, `{"set":"ABCD"}`)
	refuse(t, g, -1, `{"set":"ABCD"}`)
	act(t, g, 0, `{"set":"ABCD"}`)
	refuse(t, g, 0, `{"set":"ABCD"}`)
	refuse(t, g, 1, `{"set":"ABCD"}`)
	refuse(t, g, 0, `{"try":"ABCD"}`)
	refuse(t, g, 1, `{"try":"ABCDA"}`)
	act(t, g, 1, `{"try":"ABCD"}`)
	refuse(t, g, 1, `{"try":"ABCD"}`)
	refuse(t, g, 0, `{"again":true}`)
	for _, o := range []string{`{"mode":"x"}`, `{"mode":"tablet","level":4}`, `{"mode":"tablet","role":"x"}`,
		`{"mode":"linked","rounds":3}`, `{"x":1}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 2)); err == nil {
			t.Errorf("%s: a game", o)
		}
	}
	tg := newOf(t, `{"mode":"tablet","role":"break"}`)
	refuse(t, tg, 1, `{"try":"ABCD"}`)
	refuse(t, tg, 0, `{"set":"ABCD"}`)
}

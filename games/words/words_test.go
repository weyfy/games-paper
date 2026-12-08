package words

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"gamespaper/games/wordlists"
	"gamespaper/kit"
)

func act(t *testing.T, g kit.Game, a string) error {
	t.Helper()
	return g.Act(json.RawMessage(a))
}

func at(date string) func() time.Time {
	return func() time.Time {
		d, _ := time.ParseInLocation(dateFmt, date, time.Local)
		return d.Add(15 * time.Hour)
	}
}

func viewOf(t *testing.T, g kit.Game) view {
	t.Helper()
	return g.View().(view)
}

func start(t *testing.T, opts string) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), rand.New(rand.NewPCG(1, 2)))
	if err != nil {
		t.Fatalf("%s: %v", opts, err)
	}
	return g.(*state)
}

// wrong is a real word of the game's length and language that is not its answer.
func wrong(g *state, i int) string {
	for _, w := range wordlists.Words(g.Lang, g.Len, g.Len) {
		if w != g.Answer {
			if i == 0 {
				return w
			}
			i--
		}
	}
	return ""
}

func TestMarks(t *testing.T) {
	for _, c := range []struct {
		a, g string
		m    string
	}{
		{"apfel", "apfel", "[2 2 2 2 2]"},
		{"apfel", "lampe", "[1 1 0 1 1]"},
		{"abbey", "babes", "[1 1 2 2 0]"},
		{"allee", "lllll", "[0 2 2 0 0]"},
		{"eagle", "eeeee", "[2 0 0 0 2]"},
		{"bäume", "räume", "[0 2 2 2 2]"},
		{"haus", "hase", "[2 2 1 0]"},
		{"garten", "regnet", "[1 0 1 1 2 1]"},
		{"haus", "esse", "[0 1 0 0]"}, // one S in the word: only the first S off its place gets the dot
	} {
		if got := fmt.Sprint(Marks(c.a, c.g)); got != c.m {
			t.Errorf("%s/%s: %s, want %s", c.a, c.g, got, c.m)
		}
	}
}

// The first start of a new player is four letters, Gentle: no level gives five letters with six tries first.
func TestFirstStart(t *testing.T) {
	g := start(t, `{}`)
	v := viewOf(t, g)
	if v.Len != 4 || v.Level != 1 || v.Lang != "de" || v.Tries != triesFor[4][0] || v.Mode != "tablet" {
		t.Fatalf("first start: %+v", v)
	}
	if v.Len == 5 && v.Tries == 6 {
		t.Fatal("the first start is five letters, six tries")
	}
}

// The tries follow the level: more at Gentle, fewer at Strong, for every length; a game ends after its tries.
func TestTriesFollowTheLevel(t *testing.T) {
	for n := minLen; n <= maxLen; n++ {
		ts := triesFor[n]
		if !(ts[0] > ts[1] && ts[1] > ts[2] && ts[2] >= 4) {
			t.Fatalf("%d letters: tries %v", n, ts)
		}
		for level := 1; level <= levels; level++ {
			for _, lang := range []string{"de", "en"} {
				g := start(t, fmt.Sprintf(`{"lang":%q,"len":%d,"level":%d}`, lang, n, level))
				if v := viewOf(t, g); v.Tries != ts[level-1] || v.Len != n || v.Level != level || len([]rune(g.Answer)) != n {
					t.Fatalf("%s %d level %d: %+v", lang, n, level, v)
				}
				for i := 0; i < ts[level-1]; i++ {
					if viewOf(t, g).Over {
						t.Fatalf("%s %d level %d: over after %d guesses", lang, n, level, i)
					}
					if err := act(t, g, `{"guess":"`+wrong(g, i)+`"}`); err != nil {
						t.Fatal(err)
					}
				}
				v := viewOf(t, g)
				if !v.Over || v.Won || v.Answer != g.Answer || v.Status != "The word was "+upper(g.Answer)+"." {
					t.Fatalf("%s %d level %d: after the last try %+v", lang, n, level, v)
				}
				if err := act(t, g, `{"guess":"`+g.Answer+`"}`); err == nil {
					t.Fatal("a guess after the end")
				}
			}
		}
	}
	for _, o := range []string{`{"len":3}`, `{"len":7}`, `{"level":0}`, `{"level":4}`, `{"lang":"fr"}`, `{"size":5}`} {
		if _, err := newGame(json.RawMessage(o), rand.New(rand.NewPCG(1, 2))); err == nil {
			t.Errorf("%s: a game", o)
		}
	}
}

// solve is the plain solver of the test: it guesses the first word of the check list that fits every mark so far.
// It gives the number of guesses it needed, or 0 when it did not find the word in max guesses.
func solve(pool []string, answer string, max int) int {
	cand := pool
	for n := 1; n <= max && len(cand) > 0; n++ {
		g := cand[0]
		if g == answer {
			return n
		}
		m := Marks(answer, g)
		var next []string
		for _, w := range cand[1:] {
			if slices.Equal(Marks(w, g), m) {
				next = append(next, w)
			}
		}
		cand = next
	}
	return 0
}

// The numbers of triesFor come from play by the plain solver over every answer: Fair is the number of tries at
// which it finds the word nearest to nine times in ten (German and English together), Gentle has two more
// (almost every word), Strong one less. A change of a list or of the numbers shows here.
func TestTriesFromSolver(t *testing.T) {
	for n := minLen; n <= maxLen; n++ {
		need := map[string][]int{} // per language: the guesses per answer (0: not found in 20)
		for _, lang := range []string{"de", "en"} {
			pool := wordlists.CheckWords(lang, n)
			for _, a := range wordlists.Words(lang, n, n) {
				need[lang] = append(need[lang], solve(pool, a, 20))
			}
		}
		rate := func(tries int) float64 { // the mean of the two languages' shares found in at most tries
			sum := 0.0
			for _, ks := range need {
				in := 0
				for _, k := range ks {
					if k > 0 && k <= tries {
						in++
					}
				}
				sum += float64(in) / float64(len(ks))
			}
			return sum / float64(len(need))
		}
		best := 1
		for k := 2; k <= 20; k++ {
			if math.Abs(rate(k)-0.9) < math.Abs(rate(best)-0.9) {
				best = k
			}
		}
		ts := triesFor[n]
		t.Logf("%d letters: Gentle %d (%.0f%%), Fair %d (%.0f%%), Strong %d (%.0f%%)", n, ts[0], 100*rate(ts[0]),
			ts[1], 100*rate(ts[1]), ts[2], 100*rate(ts[2]))
		if ts[1] != best || ts[0] != best+2 || ts[2] != best-1 {
			t.Errorf("%d letters: the solver gives Fair %d (%.0f%%); triesFor holds %v", n, best, 100*rate(best), ts)
		}
	}
}

func TestPlay(t *testing.T) {
	g := start(t, `{"lang":"en","len":5,"level":2}`)
	g.Answer = "apple"
	if err := act(t, g, `{"guess":"appl"}`); err == nil || !strings.Contains(err.Error(), "five letters") {
		t.Fatalf("a short guess: %v", err)
	}
	if err := act(t, g, `{"guess":"house"}`); err != nil {
		t.Fatal(err)
	}
	v := viewOf(t, g)
	if len(v.Rows) != 1 || fmt.Sprint(v.Rows[0].Marks) != "[0 0 0 0 2]" || v.Keys["e"] != 2 || v.Keys["h"] != 0 {
		t.Fatalf("after house: %+v", v)
	}
	if v.Status != "6 tries left." || v.Answer != "" {
		t.Fatalf("status %q, answer %q", v.Status, v.Answer)
	}
	if err := act(t, g, `{"guess":"APPLE"}`); err != nil {
		t.Fatal(err)
	}
	if v := viewOf(t, g); !v.Won || !v.Over || v.Status != "Found with 2 guesses." || v.Answer != "apple" {
		t.Fatalf("won: %+v", v)
	}
	if err := act(t, g, `{"start":"free","lang":"en"}`); err == nil {
		t.Fatal("the old start action of the running game")
	}
	b, _ := g.Save()
	h, err := load(b)
	if err != nil || !viewOf(t, h).Won {
		t.Fatalf("reload: %v", err)
	}
}

// A guess must be a real word of the game's length: nonsense is refused in both languages and costs no row.
func TestOnlyRealWords(t *testing.T) {
	for _, c := range []struct {
		lang      string
		n         int
		yes       string
		no        []string
		otherLang string
	}{
		{"de", 4, "haus", []string{"qqqq", "abcd"}, "tree"},
		{"de", 5, "katze", []string{"qqqqq", "abcde"}, "night"},
		{"de", 6, "garten", []string{"qqqqqq", "abcdef"}, "flight"},
		{"en", 4, "tree", []string{"qqqq", "abcd"}, "käse"},
		{"en", 5, "night", []string{"qqqqq", "xyzzy"}, "äpfel"},
		{"en", 6, "garden", []string{"qqqqqq", "abcdef"}, "straße"},
	} {
		g := start(t, fmt.Sprintf(`{"lang":%q,"len":%d}`, c.lang, c.n))
		if c.yes == g.Answer {
			g.Answer = wrong(g, 0)
		}
		for _, w := range append(c.no, c.otherLang) {
			if err := act(t, g, `{"guess":"`+w+`"}`); err == nil {
				t.Errorf("%s %d: %q counts", c.lang, c.n, w)
			}
		}
		if len(g.Guesses) != 0 {
			t.Fatalf("%s %d: a refused word took a row", c.lang, c.n)
		}
		if err := act(t, g, `{"guess":"`+c.yes+`"}`); err != nil || len(g.Guesses) != 1 {
			t.Fatalf("%s %d: %q: %v", c.lang, c.n, c.yes, err)
		}
	}
}

// The word of the day: two tablets with the same date, language, length and version get the same word, whatever their
// random source; it changes with each of the three. The value for one date is fixed, so a change of the way it
// is chosen shows here. It can be played again: nothing locks and nothing counts days in a row.
func TestWordOfTheDay(t *testing.T) {
	defer func(f func() time.Time) { now = f }(now)
	now = at("2026-12-07")
	words := map[string]bool{}
	for _, lang := range []string{"de", "en"} {
		for n := minLen; n <= maxLen; n++ {
			a := start(t, fmt.Sprintf(`{"lang":%q,"len":%d,"today":true}`, lang, n))
			b, _ := newGame(json.RawMessage(fmt.Sprintf(`{"lang":%q,"len":%d,"level":3,"today":true}`, lang, n)), rand.New(rand.NewPCG(7, 9)))
			if a.Answer != b.(*state).Answer || a.Answer != Daily(lang, n, "2026-12-07") || !wordlists.Has(lang, a.Answer) {
				t.Fatalf("%s %d: %q and %q", lang, n, a.Answer, b.(*state).Answer)
			}
			words[a.Answer] = true
			if Daily(lang, n, "2026-12-08") == a.Answer && Daily(lang, n, "2026-12-09") == a.Answer {
				t.Fatalf("%s %d: the same word three days", lang, n)
			}
		}
	}
	if len(words) != 6 {
		t.Fatalf("the six words of one day: %v", words)
	}
	if d := Daily("en", 5, "2026-12-07"); d != "swamp" {
		t.Fatalf("the English word of 2026-12-07 is %q", d)
	}
	// Played and won, the word of the day starts again as new; the status names the day and nothing else.
	g := start(t, `{"lang":"en","len":5,"today":true}`)
	if err := act(t, g, `{"guess":"`+g.Answer+`"}`); err != nil || !viewOf(t, g).Won {
		t.Fatalf("won: %v", err)
	}
	again := start(t, `{"lang":"en","len":5,"today":true}`)
	v := viewOf(t, again)
	if v.Over || len(v.Rows) != 0 || again.Answer != g.Answer || !v.OnDay || v.Status != "Word of 7 December. 9 tries left." {
		t.Fatalf("again: %+v", v)
	}
	js, _ := json.Marshal(viewOf(t, g))
	for _, w := range []string{"in a row", "streak", "counts", "days"} {
		if strings.Contains(strings.ToLower(string(js)), w) {
			t.Fatalf("the view says %q: %s", w, js)
		}
	}
	now = at("2026-12-08")
	if viewOf(t, again).OnDay {
		t.Fatal("yesterday's word is today's")
	}
}

// Saves of the versions before (0.6.0: lang, answer, guesses; and the one before 0.7.0 with days and counts) still
// load: five letters, Strong, which has the six tries they had. The days and counts go at the next save.
func TestOldSavesLoad(t *testing.T) {
	for _, c := range []struct{ name, save string }{
		{"0.6.0", `{"lang":"en","answer":"apple","guesses":["qqqqq","zzzzz"]}`},
		{"master", `{"lang":"de","answer":"apfel","guesses":["tisch"],"day":"2026-12-07","days":[{"date":"2026-12-06","lang":"de","answer":"blume","guesses":["apfel","blume"]}],"counts":[1,0,1,0,0,0,0]}`},
	} {
		g, err := load([]byte(c.save))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		v := viewOf(t, g)
		if v.Len != 5 || v.Level != 3 || v.Tries != 6 || v.Over || len(v.Rows) == 0 {
			t.Fatalf("%s: %+v", c.name, v)
		}
		b, _ := g.Save()
		if strings.Contains(string(b), "days") || strings.Contains(string(b), "counts") {
			t.Fatalf("%s: the save keeps %s", c.name, b)
		}
		if _, err := load(b); err != nil {
			t.Fatalf("%s: the new save: %v", c.name, err)
		}
	}
	// A lost game of an older version stays lost: six guesses at Strong.
	lost := `{"lang":"en","answer":"apple","guesses":["house","house","house","house","house","house"]}`
	if g, err := load([]byte(lost)); err != nil || !viewOf(t, g).Over {
		t.Fatalf("an old lost game: %v", err)
	}
}

func TestHostileFiles(t *testing.T) {
	for k, b := range []string{
		`{"lang":"fr","answer":"apple","guesses":[]}`,
		`{"lang":"en","answer":"qqqqq","guesses":[]}`,
		`{"lang":"en","answer":"qqqqq","guesses":[],"day":"2026-12-07"}`,
		`{"lang":"en","answer":"apple","guesses":[],"day":"7.12.2026"}`,
		`{"lang":"en","len":4,"level":1,"answer":"apple","guesses":[]}`,
		`{"lang":"en","len":7,"level":1,"answer":"apple","guesses":[]}`,
		`{"lang":"en","len":5,"level":0,"answer":"apple","guesses":[]}`,
		`{"lang":"en","len":5,"level":4,"answer":"apple","guesses":[]}`,
		`{"lang":"en","len":0,"level":2,"answer":"apple","guesses":[]}`,
		`{"lang":"en","len":5,"level":3,"answer":"apple","guesses":["house","house","house","house","house","house","house"]}`,
		`{"lang":"en","len":5,"level":2,"answer":"apple","guesses":["apple","house"]}`,
		`{"lang":"en","len":5,"level":2,"answer":"apple","guesses":["tree"]}`,
		`{"lang":"en","len":5,"level":2,"answer":"apple","guesses":["h0use"]}`,
		`{"lang":"en","answer":"apple","guesses":[],"counts":[0,0,0,0,0,0,0,0]}`,
		`{"lang":"en","answer":"apple","guesses":[],"days":[` + strings.Repeat(`{},`, maxDays) + `{}]}`,
		`{"lang":"en","answer":"apple","guesses":[],"more":1}`,
	} {
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("hostile file %d loaded", k)
		}
	}
}

// No chart of guesses: the view holds no count of finished games, only the game on the screen.
func TestNoCountOfGuesses(t *testing.T) {
	g := start(t, `{"lang":"en","len":4}`)
	act(t, g, `{"guess":"`+g.Answer+`"}`)
	b, _ := json.Marshal(g.View())
	var v map[string]any
	json.Unmarshal(b, &v)
	for k := range v {
		if !slices.Contains([]string{"mode", "level", "lang", "len", "tries", "rows", "keys", "over", "won", "answer",
			"alpha", "status", "day", "onDay"}, k) {
			t.Errorf("the view holds %q", k)
		}
	}
	if v["mode"] != "tablet" || v["level"] != 1.0 {
		t.Fatalf("the records read %v at level %v", v["mode"], v["level"])
	}
}

// The rules page says the tries of each length and level, as triesFor holds them.
func TestRulesSayTheTries(t *testing.T) {
	b, err := os.ReadFile("rules.md")
	if err != nil {
		t.Fatal(err)
	}
	for n := minLen; n <= maxLen; n++ {
		ts := triesFor[n]
		l := fmt.Sprintf("- %s letters: %d tries at Gentle, %d at Fair, %d at Strong.", strings.ToUpper(lenWord[n][:1])+lenWord[n][1:], ts[0], ts[1], ts[2])
		if !strings.Contains(string(b), l) {
			t.Errorf("rules.md lacks %q", l)
		}
	}
}

// rules.md promises the same word of the day only to tablets with the same version of Games: the word comes from
// the word list, and a new list may move it.
func TestRulesNameTheVersionForTheWordOfTheDay(t *testing.T) {
	b, err := os.ReadFile("rules.md")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, line := range strings.Split(string(b), "\n") {
		if strings.Contains(line, "same word of the day") {
			found = true
			if !strings.Contains(line, "same version of Games") {
				t.Errorf("rules.md promises the word of the day without the version: %q", line)
			}
		}
	}
	if !found {
		t.Error("rules.md does not say which tablets get the same word of the day")
	}
}

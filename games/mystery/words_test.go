package mystery

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"

	"gamespaper/kit"
)

// deny: card words this game must not use. No card of this game may carry one.
var deny = []string{"candlestick", "dagger", "knife", "lead pipe", "pipe", "revolver", "rope", "wrench", "spanner",
	"kitchen", "ballroom", "conservatory", "dining room", "billiard room", "library", "lounge", "hall", "study",
	"cellar"}

// spoken: the old spoken form of an answer, "the X, in the Y, in the Z".
var (
	spoken      = regexp.MustCompile(`(?i)^the \w+, in the \w+, in the`)
	spokenInner = regexp.MustCompile(`(?i)\bthe [\w ]+, in the [\w ]+, in the\b`)
)

// TestWordsCards: no card name is a card word of the commercial game, and no answer is said in its spoken
// form: not by answerText, not in any line or status of a played game.
func TestWordsCards(t *testing.T) {
	for _, n := range names {
		for _, d := range deny {
			if regexp.MustCompile(`(?i)\b` + d + `\b`).MatchString(n) {
				t.Errorf("the card %q carries the word %q", n, d)
			}
		}
	}
	for i := range triples {
		tr := tripleOf(i)
		if s := answerText(tr[:]); spoken.MatchString(s) || strings.Contains(s, ", in the ") {
			t.Fatalf("the answer is said as a sentence: %q", s)
		}
	}
	if got := answerText([]int{cook, galley, barrel}); got != "Cook · Galley · Barrel" {
		t.Fatalf("answerText: %q", got)
	}
	// every line and status of played games: tablet and two tablets, wrong answers and the end included
	lines := 0
	for i, opts := range []string{tab4, tab3, linked4, linked3} {
		for seed := range 6 {
			g := newRandom(t, opts, uint64(10*i+seed))
			for step := 0; !g.over() && step < 300; step++ {
				p := g.d.turn
				if g.d.step == stepShow {
					e := g.Log[len(g.Log)-1]
					if err := g.show(e.To, g.heldOf(e)[0]); err != nil {
						t.Fatal(err)
					}
				} else if step%7 == 3 {
					// a wrong answer now and then, so the lines tell answers too
					w := []int{firsts[0], firsts[1], firsts[2]}
					if g.right(w) {
						w[0] = (w[0] + 1) % nWho
					}
					if err := g.guess(p, w); err != nil {
						t.Fatal(err)
					}
				} else {
					m := decide(g.knowFor(p), 2, kit.Rand(uint64(step), uint64(p)), nil)
					var err error
					if m.guess != nil {
						err = g.guess(p, m.guess)
					} else {
						err = g.ask(p, m.ask, m.to, m.lantern)
					}
					if err != nil {
						t.Fatal(err)
					}
				}
				for s := range g.Seats() {
					v := viewOf(t, g, s)
					for _, l := range append([]string{v.Status}, v.Lines...) {
						lines++
						if spoken.MatchString(l) || spokenInner.MatchString(l) {
							t.Fatalf("a line says an answer as a sentence: %q", l)
						}
					}
				}
			}
		}
	}
	t.Logf("%d lines read", lines)
}

func readDoc(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// section: the text of one "## " section of a page.
func section(page, name string) string {
	_, rest, ok := strings.Cut(page, "\n## "+name+"\n")
	if !ok {
		return ""
	}
	if i := strings.Index(rest, "\n## "); i >= 0 {
		rest = rest[:i]
	}
	return rest
}

var oldLevel = regexp.MustCompile(`(?i)\b(easy|middle|hard)\b`)

// TestWordsRules: the rules page says the levels as the screen does (Gentle, Fair, Strong), tells the marks of
// the sheet in Your turn, that a seat that is out has its card shown by the tablet, two lanterns for every
// seat (also in the first-game lines of the page), and that with two tablets the other seats are tablet seats
// at Gentle.
func TestWordsRules(t *testing.T) {
	r := readDoc(t, "rules.md")
	if m := oldLevel.FindString(r); m != "" {
		t.Errorf("rules.md says the level word %q; the screen says Gentle, Fair, Strong", m)
	}
	for _, w := range []string{"Gentle", "Fair", "Strong"} {
		if !strings.Contains(r, w) {
			t.Errorf("rules.md does not name the level %s", w)
		}
	}
	turn := section(r, "Your turn")
	for _, w := range []string{"disc", "cross", "question mark", "Grey", "bar"} {
		if !strings.Contains(turn, w) {
			t.Errorf("Your turn does not tell the mark %q", w)
		}
	}
	if !strings.Contains(section(r, "Setup"), "Each seat has two lanterns.") || strings.Contains(r, "has three") {
		t.Error("rules.md: two lanterns for every seat")
	}
	if !strings.Contains(section(r, "Setup"), "asks first") || !strings.Contains(section(r, "Setup"), "next seat starts") {
		t.Error("rules.md: Setup says who asks first and who starts the next game")
	}
	if strings.Contains(r, "neither if") {
		t.Error("rules.md: say plainly when nobody wins")
	}
	if !strings.Contains(section(r, "End of the game"), "the tablet shows its card") {
		t.Error("rules.md: the tablet shows the card of a seat that is out")
	}
	if !strings.Contains(section(r, "On this tablet"), "tablet seats at Gentle") {
		t.Error("rules.md: with two tablets the other seats are tablet seats at Gentle")
	}
	if !strings.Contains(readDoc(t, "Page.qml"), "Every seat has two lanterns") {
		t.Error("the first-game lines do not say two lanterns for every seat")
	}
	for _, opts := range []string{`{"level":1}`, `{"level":2}`, `{"level":3}`, `{"places":4,"level":2,"fill":true}`} {
		if s := HomeRules(json.RawMessage(opts)); oldLevel.MatchString(s) {
			t.Errorf("the invitation says %q", s)
		}
	}
}

// TestWordsDesign: the design page describes this game only (no comparison with another game), says the levels
// as the screen does, who asks first, and two lanterns for every seat.
func TestWordsDesign(t *testing.T) {
	d := readDoc(t, "../../docs/mystery-design.md")
	low := strings.ToLower(d)
	for _, w := range []string{"commercial", "of the box", "difference table", "accus", "suspect", "weapon", "crime"} {
		if strings.Contains(low, w) {
			t.Errorf("the design page says %q", w)
		}
	}
	for _, w := range deny {
		if regexp.MustCompile(`(?i)\b` + w + `\b`).MatchString(d) {
			t.Errorf("the design page says the card word %q", w)
		}
	}
	if m := oldLevel.FindString(d); m != "" {
		t.Errorf("the design page says the level word %q", m)
	}
	if strings.Contains(low, "drawn at random") && strings.Contains(low, "first seat is drawn") ||
		strings.Contains(low, "first seat drawn") {
		t.Error("the design page draws the first seat; the person asks first")
	}
	if !strings.Contains(d, "The person asks first") {
		t.Error("the design page does not say who asks first")
	}
	if strings.Contains(low, "has 3") || strings.Contains(low, "third lantern") || strings.Contains(low, "one more") {
		t.Error("the design page still gives a seat a third lantern")
	}
}

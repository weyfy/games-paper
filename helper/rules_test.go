package main

import (
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The rules of each game: games/<id>/rules.md, shown by the screen's rules reader (shell/RulesPage.qml).
// build.sh packs each file into application.qrc as games/<id>/Rules.qml.
// The format is fixed for every game (docs/development.md, "Rules"):
//   - line 1 "# <the title in the list>", then "## " sections in this order: Goal, Setup (may be left out),
//     Your turn, End of the game, On this tablet;
//   - plain paragraphs and "- " list lines only: no tables, links, bold, pictures or HTML;
//   - at most 20 words in a sentence, 120 to 300 words in all.
var (
	ruleSections   = []string{"Goal", "Setup", "Your turn", "End of the game", "On this tablet"}
	ruleSentenceAt = regexp.MustCompile(`[.!?]\s+`)
	// The words of the old set-up and of other apps that the screen never says (docs/play-together.md).
	ruleOldWords = regexp.MustCompile(`(?i)\b(host|hosts|hosted|join|joins|joined|link|links|linked|online|multiplayer|computer|bot|another device)\b|\bAI\b`)
	ruleMarkup   = regexp.MustCompile("\\*\\*|__|\\]\\(|<[a-zA-Z/!]|`|\\||^\\s*[>#*+]|^\\s*[0-9]+[.)]\\s|!\\[|\\t")
)

const (
	ruleMaxSentence = 20
	ruleMinWords    = 120
	ruleMaxWords    = 300
)

// ruleProblems returns what is wrong with one rules file; title is the game's title in the list.
func ruleProblems(text, title string) []string {
	var bad []string
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if len(lines) == 0 || lines[0] != "# "+title {
		bad = append(bad, "line 1 is not \"# "+title+"\"")
	}
	var secs []string
	words := 0
	for n, line := range lines[1:] {
		where := "line " + strconv.Itoa(n+2) + ": "
		switch {
		case strings.TrimSpace(line) == "":
			continue
		case strings.HasPrefix(line, "## "):
			secs = append(secs, strings.TrimSpace(line[3:]))
			continue
		case strings.HasPrefix(line, "- "):
			line = line[2:]
		}
		if len(secs) == 0 {
			bad = append(bad, where+"text before the first section")
		}
		if m := ruleOldWords.FindString(line); m != "" {
			bad = append(bad, where+"says \""+m+"\"; say two tablets, Show a code, Type a code, the tablet")
		}
		if ruleMarkup.MatchString(line) {
			bad = append(bad, where+"only plain paragraphs and \"- \" lists")
		}
		words += len(strings.Fields(line))
		for _, s := range ruleSentenceAt.Split(line, -1) {
			if k := len(strings.Fields(s)); k > ruleMaxSentence {
				bad = append(bad, where+"a sentence of "+strconv.Itoa(k)+" words: \""+s+"\"")
			}
		}
	}
	want := ruleSections
	if !slices.Contains(secs, "Setup") {
		want = slices.DeleteFunc(slices.Clone(ruleSections), func(s string) bool { return s == "Setup" })
	}
	if !slices.Equal(secs, want) {
		bad = append(bad, "sections "+strings.Join(secs, ", ")+"; want "+strings.Join(ruleSections, ", ")+" (Setup may be left out)")
	}
	if words < ruleMinWords || words > ruleMaxWords {
		bad = append(bad, strconv.Itoa(words)+" words; want "+strconv.Itoa(ruleMinWords)+" to "+strconv.Itoa(ruleMaxWords))
	}
	return bad
}

// Every game of games.list has its rules in the fixed format.
func TestEveryGameHasRules(t *testing.T) {
	qrc, err := os.ReadFile("../application.qrc")
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range registry() {
		if !strings.Contains(string(qrc), "<file alias=\"games/"+d.ID+"/Rules.qml\">") {
			t.Errorf("%s: the rules are not in application.qrc", d.ID)
		}
		data, err := os.ReadFile("../games/" + d.ID + "/rules.md")
		if err != nil {
			t.Errorf("%s: no rules.md: %v", d.ID, err)
			continue
		}
		for _, p := range ruleProblems(string(data), d.Title) {
			t.Errorf("%s/rules.md: %s", d.ID, p)
		}
		// A game on two tablets tells how to start one, in the words of the New sheet.
		if slices.Contains(d.Ways, "tablets") && !strings.Contains(string(data), "With a code") {
			t.Errorf("%s/rules.md: the game plays on two tablets, but On this tablet does not say New, Two tablets or With a code", d.ID)
		}
	}
}

// The check itself finds each kind of fault.
func TestRuleProblems(t *testing.T) {
	body := strings.Repeat("Tap a cell to fill it. ", 30)
	good := "# Game\n\n## Goal\n" + body + "\n\n## Your turn\n- Tap.\n\n## End of the game\nDone.\n\n## On this tablet\nUndo.\n"
	if p := ruleProblems(good, "Game"); len(p) != 0 {
		t.Fatalf("a good file: %v", p)
	}
	cases := map[string]string{
		"title":    strings.Replace(good, "# Game", "# Other", 1),
		"oldword":  strings.Replace(good, "Undo.", "Host a game, then join it.", 1),
		"section":  strings.Replace(good, "## End of the game", "## The end", 1),
		"order":    strings.Replace(strings.Replace(good, "## Goal", "## X", 1), "## Your turn", "## Goal", 1),
		"long":     strings.Replace(good, "Undo.", strings.Repeat("word ", 21)+".", 1),
		"short":    "# Game\n## Goal\nA.\n## Your turn\nB.\n## End of the game\nC.\n## On this tablet\nD.\n",
		"too many": strings.Replace(good, body, strings.Repeat(body, 2), 1),
		"bold":     strings.Replace(good, "- Tap.", "- **Tap**.", 1),
		"table":    strings.Replace(good, "- Tap.", "| a | b |", 1),
		"link":     strings.Replace(good, "- Tap.", "See [here](x).", 1),
		"html":     strings.Replace(good, "- Tap.", "<b>Tap</b>", 1),
	}
	for name, text := range cases {
		if len(ruleProblems(text, "Game")) == 0 {
			t.Errorf("%s: no problem found", name)
		}
	}
}

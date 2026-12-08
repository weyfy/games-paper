package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// Backspace on the rules page does nothing: it closed the rules before, and a reader who deletes a letter by
// habit lost the page. Escape and the Close button close them (tools/qmltest/tst_ruleskeys.qml presses the keys).
var rulesBackspace = regexp.MustCompile(`Key_Backspace[^\n]*closeRules|closeRules[^\n]*Key_Backspace`)

// rulesBackspaceCloses gives each line of a rules page source where Backspace closes the rules.
func rulesBackspaceCloses(src string) (out []string) {
	for _, l := range strings.Split(src, "\n") {
		if rulesBackspace.MatchString(l) {
			out = append(out, strings.TrimSpace(l))
		}
	}
	return out
}

func TestRulesBackspaceDoesNothing(t *testing.T) {
	b, err := os.ReadFile("../shell/RulesPage.qml")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	if l := rulesBackspaceCloses(src); len(l) > 0 {
		t.Errorf("shell/RulesPage.qml: Backspace closes the rules: %v", l)
	}
	if !strings.Contains(src, "e.key === Qt.Key_Escape) reader.app.closeRules()") {
		t.Error("shell/RulesPage.qml: Escape no longer closes the rules")
	}
	// The check sees the old line.
	old := `            else if (e.key === Qt.Key_Backspace || e.key === Qt.Key_Escape) reader.app.closeRules()`
	if len(rulesBackspaceCloses(old)) != 1 {
		t.Error("the check misses a Backspace that closes the rules")
	}
}

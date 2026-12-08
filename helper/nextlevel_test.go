package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// nextLevelKept: pages with an end card and a Level row that do not offer the next level, and why.
var nextLevelKept = map[string]string{
	"sudoku": "played alone: its level is the puzzle's, not a player's",
}

var (
	choiceElement = regexp.MustCompile(`(?:^|[^A-Za-z0-9_.])Choice\s*\{`)
	levelTitle    = regexp.MustCompile(`title:\s*"Level`)
	levelOptions  = regexp.MustCompile(`options:\s*\[\s*\[\s*1\s*,`)
	endCardStart  = regexp.MustCompile(`(?:^|[^A-Za-z0-9_.])EndCard\s*\{`)
)

// againText: the handler of the page's end card Again ("" without an end card of its own); with no end card, the
// page's own `function again()` (the dice frame calls it).
func againText(src string) string {
	if at := endCardStart.FindStringIndex(src); at != nil {
		card := block(src[at[1]-1:])
		i := strings.Index(card, "onAgain:")
		if i < 0 {
			return ""
		}
		rest := strings.TrimLeft(card[i+len("onAgain:"):], " ")
		if strings.HasPrefix(rest, "{") {
			return block(rest)
		}
		return strings.SplitN(rest, "\n", 2)[0]
	}
	if i := strings.Index(src, "function again()"); i >= 0 {
		return strings.SplitN(src[i:], "\n", 2)[0]
	}
	return ""
}

// hasLevelRow: the page's New sheet has a Level row of the values 1 to n (shell/Choice.qml tells Levels.top).
func hasLevelRow(src string) bool {
	for _, at := range choiceElement.FindAllStringIndex(src, -1) {
		b := block(src[at[1]-1:])
		if levelTitle.MatchString(b) && levelOptions.MatchString(b) {
			return true
		}
	}
	return false
}

// "Try level N?" sets app.nextLevel and calls the card's Again (shell/EndCard.qml); the level only reaches the game
// through app.newGame. So each game the helper offers a next level for (nextLevelGames) starts a new game in its
// Again, and each page with an end card and a Level row is in nextLevelGames or kept with a reason.
func TestNextLevelReachesTheGame(t *testing.T) {
	var games []string
	for g := range nextLevelGames {
		games = append(games, g)
	}
	sort.Strings(games)
	for _, g := range games {
		b, err := os.ReadFile(filepath.Join("..", "games", g, "Page.qml"))
		if err != nil {
			t.Fatal(err)
		}
		if a := againText(string(b)); !strings.Contains(a, "newGame(") {
			t.Errorf("games/%s/Page.qml: Again does not start a new game, so \"Try level N?\" has no effect: %q", g, a)
		}
	}
	pages, err := filepath.Glob("../games/*/Page.qml")
	if err != nil || len(pages) < 40 {
		t.Fatalf("found %d game pages (%v)", len(pages), err)
	}
	for _, p := range pages {
		g := filepath.Base(filepath.Dir(p))
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		src := string(b)
		if !endCardStart.MatchString(src) || !hasLevelRow(src) || nextLevelGames[g] {
			continue
		}
		if _, ok := nextLevelKept[g]; !ok {
			t.Errorf("games/%s/Page.qml has levels and an end card, but no \"Try level N?\": add it to nextLevelGames (records.go) or to nextLevelKept with a reason", g)
		}
	}
	for g := range nextLevelKept {
		if nextLevelGames[g] {
			t.Errorf("nextLevelKept: %s is in nextLevelGames too", g)
		}
	}
}

func TestNextLevelCheckSeesAnActAgain(t *testing.T) {
	src := "Item {\n    EndCard {\n        app: page.app\n        onAgain: page.app.act({ again: true })\n    }\n    Choice { title: \"Level\"; options: [[1, \"1\"], [2, \"2\"]] }\n}\n"
	if a := againText(src); a != "page.app.act({ again: true })" || !hasLevelRow(src) {
		t.Fatalf("again %q, level row %v", a, hasLevelRow(src))
	}
	src = strings.Replace(src, "onAgain: page.app.act({ again: true })", "onAgain: {\n            if (page.app.nextLevel > 0) page.app.newGame({ mode: \"tablet\" })\n            else page.app.act({ again: true })\n        }", 1)
	if a := againText(src); !strings.Contains(a, "newGame(") || !strings.HasSuffix(a, "}") {
		t.Fatalf("again %q", a)
	}
}

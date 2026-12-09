package crosstiles

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"gamespaper/kit"
)

// TestWhoBegins: seat 0 begins a first game; first 1 (the page's Again on one tablet) lets seat 1 begin; on two
// tablets each next game is begun by the seat that did not begin the last one.
func TestWhoBegins(t *testing.T) {
	for seed := uint64(1); seed <= 20; seed++ {
		for _, mode := range []string{"tablet", "same"} {
			g := mk(t, `{"mode":"`+mode+`","level":1,"lang":"en"}`, seed)
			if g.First != 0 || g.Turn != 0 {
				t.Fatalf("seed %d %s: seat %d begins a first game, want seat 0", seed, mode, g.First)
			}
			g = mk(t, `{"mode":"`+mode+`","level":1,"lang":"en","first":1}`, seed)
			if g.First != 1 || g.Turn != 1 {
				t.Fatalf("seed %d %s: first 1, but seat %d begins", seed, mode, g.First)
			}
		}
	}
	for _, bad := range []string{`{"mode":"tablet","level":1,"lang":"en","first":2}`, `{"mode":"tablet","level":1,"lang":"en","first":-1}`} {
		if _, err := newGame(json.RawMessage(bad), kit.Rand(1, 5)); err == nil {
			t.Fatalf("%s: a game starts", bad)
		}
	}
	g := mk(t, `{"mode":"tablet","level":1,"lang":"en"}`, 3)
	g.Mode = "linked"
	for i := 1; i <= 4; i++ {
		for s := 0; s < 2 && !g.Over; s++ {
			g.Idle = R.Passes - 1
			g.pass(g.Turn)
		}
		if !g.Over {
			t.Fatal("four turns without a tile do not end the game")
		}
		for s := 0; s < 2; s++ {
			if err := g.ActFor(s, json.RawMessage(`{"again":true}`)); err != nil {
				t.Fatal(err)
			}
		}
		if g.Over || g.First != i%2 || g.Turn != g.First {
			t.Fatalf("game %d on two tablets: seat %d begins (over %v), want seat %d", i+1, g.First, g.Over, i%2)
		}
	}
}

// TestEndReason: the view names why the game ended, for each of the three ends.
func TestEndReason(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":1,"lang":"en"}`, 5)
	if v := g.ViewFor(0).(view); v.Ended != "" {
		t.Fatalf("a running game ended: %q", v.Ended)
	}
	for i := 0; i < R.Passes; i++ {
		g.pass(g.Turn)
	}
	if v := g.ViewFor(0).(view); !g.Over || v.Ended != "idle" {
		t.Fatalf("four passes: over %v, ended %q, want idle", g.Over, v.Ended)
	}

	g = mk(t, `{"mode":"tablet","level":1,"lang":"en"}`, 6)
	g.Bag = []int{}
	g.pass(g.Turn) // the last turns begin
	for !g.Over {
		g.Idle = 0
		g.pass(g.Turn)
	}
	if v := g.ViewFor(0).(view); v.Ended != "last" {
		t.Fatalf("the last turns played: ended %q, want last", v.Ended)
	}

	for _, lang := range []string{"de", "en"} {
		sc := scenes(t, lang)
		if v := sc["over"].ViewFor(0).(view); v.Ended != "out" && v.Ended != "last" {
			t.Fatalf("%s over scene: ended %q", lang, v.Ended)
		}
		if v := sc["idle"].ViewFor(0).(view); v.Ended != "idle" {
			t.Fatalf("%s idle scene: ended %q", lang, v.Ended)
		}
	}
}

// TestRulesPage: the rules page says what the code does on the points a player asks about: who lays first, the
// draw, the five points before the double, ß laid as SS, the English spelling; and why a game ends.
func TestRulesPage(t *testing.T) {
	for _, want := range []string{
		"You lay first, or the first name with two on this tablet.", "After Again, the other player lays first.",
		"equal scores are a draw.", "five more, before any W2 doubles it.", "German has no tile for ß: lay SS.",
		"English words take American spelling.", "Four turns in a row without a tile also end it.",
		"When the bag is empty, each player has two more turns.",
		"A tile shows its points in the upper left. A blank shows a slanted letter.", "A blank stands for any letter and scores nothing.",
	} {
		if !strings.Contains(Rules, want) {
			t.Errorf("rules.md does not say %q", want)
		}
	}
	if slices.Contains(capitals("de"), "ß") || R.LastTurns != 2 || R.Passes != 4 || R.Plus != 5 {
		t.Fatal("the rule numbers or the German letters no longer match the rules page")
	}
	g := mk(t, `{"mode":"tablet","level":1,"lang":"en"}`, 7)
	g.Scores = [2]int{40, 40}
	g.Racks = [2][]int{{}, {}}
	g.finish()
	if g.Winner != -1 {
		t.Fatalf("equal scores: seat %d wins", g.Winner)
	}
}

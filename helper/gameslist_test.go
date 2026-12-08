package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// tools/qmltest/gameslist.js: the list of games as the helper sends it to the list page (sendList), for the page
// test tools/qmltest/tst_listblurbs.qml. Each game is saved, so each tile also carries the Saved pill. This test
// keeps the file in step with the games of this build; to write it again:
//
//	tools/go.sh env GAMES_WRITE_LIST=1 go test -count=1 -timeout 2m -run TestQmlGamesListCurrent ./helper/
func TestQmlGamesListCurrent(t *testing.T) {
	var b strings.Builder
	b.WriteString(".pragma library\n// Made by helper/gameslist_test.go from the games of this build: id, title, blurb, saved, ways.\nvar games = [\n")
	for _, d := range registry() {
		ways := d.Ways
		if ways == nil {
			ways = []string{}
		}
		j, err := json.Marshal(listItem{d.ID, d.Title, d.Blurb, true, ways})
		if err != nil {
			t.Fatal(err)
		}
		b.WriteString("    " + string(j) + ",\n")
	}
	b.WriteString("]\n")
	const path = "../tools/qmltest/gameslist.js"
	if os.Getenv("GAMES_WRITE_LIST") != "" {
		if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != b.String() {
		t.Errorf("%s is not the list of this build; write it again: GAMES_WRITE_LIST=1 (see this test)", path)
	}
}

package main

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"gamespaper/kit"
)

// One way to choose who plays (docs/play-together.md, section 7): every game that can link (a CheckView) opens
// its New sheet with shell/WhoSheet.qml and shows the room through shell/LinkCard.qml, directly or through the
// card table (shell/cards/CardTable.qml, with its gameId). No page keeps a set-up of its own for the room, the
// old parts are gone, and no screen says the words of the old set-up.
func TestEveryLinkedGameUsesTheOneWhoSheet(t *testing.T) {
	gameRef := regexp.MustCompile(`(?m)^\s*(app: page\.app; )?game: "(\w+)"|; game: "(\w+)"`)
	old := []string{"LinkSetup", "RoomNew", "RoomCard", "PairBand {", "startLinked", "id: addrSheet", "id: codeSheet"}
	words := regexp.MustCompile(`"[^"]*\b(Host|Join|host a|join a|Join a game|Host a game|Computer|computer|online|multiplayer)\b[^"]*"`)
	shell, err := os.ReadFile("../shell/cards/CardTable.qml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(shell), "WhoSheet {") || !strings.Contains(string(shell), "LinkCard {") {
		t.Error("shell/cards/CardTable.qml: its New sheet is not WhoSheet, or its link card not LinkCard")
	}
	linked := 0
	for _, d := range registry() {
		data, err := os.ReadFile("../games/" + d.ID + "/Page.qml")
		if err != nil {
			t.Fatal(err)
		}
		page := string(data)
		for _, o := range old {
			if strings.Contains(page, o) {
				t.Errorf("%s: Page.qml still uses %s; use shell/WhoSheet.qml and shell/LinkCard.qml", d.ID, o)
			}
		}
		for _, m := range words.FindAllString(page, -1) {
			t.Errorf("%s: Page.qml shows %s; say Show a code, Type a code, the tablet", d.ID, m)
		}
		if d.CheckView == nil {
			if strings.Contains(page, "WhoSheet {") || slices.Contains(d.Ways, kit.WayTablets) {
				t.Errorf("%s: a WhoSheet or the way Two tablets without a CheckView", d.ID)
			}
			continue
		}
		linked++
		card := strings.HasPrefix(strings.TrimSpace(stripHead(page)), "CardTable {")
		switch {
		case card:
			if !strings.Contains(page, `gameId: "`+d.ID+`"`) {
				t.Errorf("%s: the card table has no gameId %q: the New sheet would not know its ways", d.ID, d.ID)
			}
		case !strings.Contains(page, "WhoSheet {") || !strings.Contains(page, "LinkCard {"):
			t.Errorf("%s: a game that can link must use WhoSheet (the New sheet) and LinkCard (the room's card)", d.ID)
		default:
			ok := false
			for _, m := range gameRef.FindAllStringSubmatch(page, -1) {
				if m[2] == d.ID || m[3] == d.ID {
					ok = true
				}
			}
			if !ok {
				t.Errorf("%s: WhoSheet has no game: %q", d.ID, d.ID)
			}
			if regexp.MustCompile(`(?m)^    Sheet \{\n        id: newSheet`).MatchString(page) {
				t.Errorf("%s: a New sheet of its own besides WhoSheet", d.ID)
			}
		}
	}
	if linked < 20 {
		t.Errorf("only %d games can link: the test reads the wrong folder", linked)
	}
}

// A game with the way Two tablets goes through the lobby: the room seats exactly two tablets and counts the
// rounds of the evening (kit.Ender). A linked new game of each such game has two seats and an Outcome.
func TestTwoTabletWaysSeatTwoAndEnd(t *testing.T) {
	opts := map[string]string{
		"market": `{"mode":"linked","length":"short","players":[{"colour":0},{"colour":1},{"colour":2,"tablet":true,"level":1}]}`,
	}
	n := 0
	for _, d := range registry() {
		if !slices.Contains(d.Ways, kit.WayTablets) {
			continue
		}
		n++
		raw := opts[d.ID]
		if raw == "" {
			raw = `{"mode":"linked"}`
		}
		g, err := d.New(json.RawMessage(raw), kit.Rand(1, 2))
		if err != nil {
			t.Errorf("%s: linked new game: %v", d.ID, err)
			continue
		}
		sg, ok := g.(kit.Seated)
		if !ok || sg.Seats() != 2 {
			t.Errorf("%s: a linked game for the lobby must have two seats", d.ID)
		}
		if e, ok := g.(kit.Ender); !ok {
			t.Errorf("%s: no Outcome (kit.Ender): the lobby could not count the rounds", d.ID)
		} else if over, _ := e.Outcome(); over {
			t.Errorf("%s: a new game is over", d.ID)
		}
	}
	if n < 20 {
		t.Errorf("only %d games have the way Two tablets", n)
	}
}

// stripHead drops the imports and the comment lines over a page's root object.
func stripHead(page string) string {
	var out []string
	for _, l := range strings.Split(page, "\n") {
		s := strings.TrimSpace(l)
		if s == "" || strings.HasPrefix(s, "import ") || strings.HasPrefix(s, "//") {
			continue
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

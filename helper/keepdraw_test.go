package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The screen redraws only what changed (docs/refresh.md). A Repeater whose model is a list makes every item new
// whenever the list is made new (each view of the helper, each tap that sets a list), so the whole area draws
// again on the e-ink panel, changed or not. So a Repeater counts: `readonly property var items: <the list>;
// model: items.length`, and each item reads `readonly property var modelData: <id>.items[index]`.
// The check passes a model only when each value it can take is a count: a number, a length, arithmetic, a
// literal list, a ListModel (kept rows: a list whose length changes in play, docs/refresh.md), or a name of the
// same file that is an int or real property, or a readonly var that is one of these. Everything else fails, unless keepDrawKept names it ("file: model") with the reason. A stale entry
// fails too.
var keepDrawKept = map[string]string{
	// Numbers from the view: the check cannot see their type.
	"games/mill/Page.qml: page.land || !page.v ? 0 : page.v.hand[side.who - 1]":                  "a number: the pieces in hand",
	"games/mill/Page.qml: page.land && page.v ? page.v.hand[side.who - 1] : 0":                   "a number: the pieces in hand",
	"games/backgammon/Page.qml: page.players.length > parent.p ? page.players[parent.p].off : 0": "a number: the checkers borne off",
	"games/codebreaker/Page.qml: page.v ? page.v.tries : 10":                                     "a number: the rows of tries",
	"games/letters/Page.qml: page.v ? page.v.max : 8":                                            "a number: the letters of a word",
	"games/letterstwo/Page.qml: page.v ? page.v.max : 8":                                         "a number: the letters of a word",
	"games/torchdeck/Page.qml: page.v ? page.v.max : 0":                                          "a number: the most cards",
	"games/liarsdice/Page.qml: page.phase === \"play\" ? (page.v ? page.v.theirCount : 0) : 0":   "a number: the other side's dice",
	// Lists that are not the view and change only with a page or a setting, which redraws the area anyway.
	"shell/Choice.qml: c.options":                      "the options a page gives, a literal there",
	"shell/WhoPlays.qml: who.ways":                     "the ways of the list item, fixed per game",
	"shell/ColourTest.qml: Theme.swatches":             "a constant of the theme",
	"shell/DieFace.qml: d.pips[d.value] || []":         "a fixed table; a new value moves every pip, and Clean cleans the die",
	"shell/KeyPad.qml: k.rows":                         "the key rows, fixed per keypad",
	"shell/KeyPad.qml: modelData.split(\"\")":          "the keys of one fixed row",
	"shell/KeyRow.qml: kr.keys.split(\"\")":            "the keys of one fixed row",
	"shell/Keypad.qml: pad.keys.split(\"\")":           "the keys of one fixed row",
	"games/letters/Page.qml: modelData.split(\"\")":    "the keys of one fixed keyboard row",
	"games/letterstwo/Page.qml: modelData.split(\"\")": "the keys of one fixed keyboard row",
	"games/words/Page.qml: modelData.split(\"\")":      "the keys of one fixed keyboard row",
	"shell/ListPage.qml: page.shown.slice(field.at * field.perPage, (field.at + 1) * field.perPage)":   "one page of tiles; a page turn draws the page new",
	"shell/RuleBook.qml: page.entries.slice(field.at * field.perPage, (field.at + 1) * field.perPage)": "one page of rules; a page turn draws the page new",
	"shell/RulesPage.qml: reader.pages[reader.at] || []":                                               "one page of rules; a page turn draws the page new",
}

var (
	repeaterElement = regexp.MustCompile(`(?:^|[^A-Za-z0-9_.])Repeater\s*\{`)
	ownModel        = regexp.MustCompile(`(?m)(?:^|;)\s*model\s*:\s*([^;\n]*)`)
	qmlString       = regexp.MustCompile(`"[^"]*"`)
	aNumber         = regexp.MustCompile(`^\d+(?:\.\d+)?$`)
	aMathCall       = regexp.MustCompile(`^Math\.(?:min|max|floor|ceil|round)\(`)
	aName           = regexp.MustCompile(`^(?:([A-Za-z_]\w*)\.)?([A-Za-z_]\w*)$`) // name or id.name
)

func TestRepeatersKeepTheirItems(t *testing.T) {
	used := map[string]bool{}
	n := 0
	for _, root := range []string{"../shell", "../games"} {
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".qml") {
				return err
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			src := string(b)
			name := filepath.ToSlash(strings.TrimPrefix(p, "../"))
			for _, at := range repeaterElement.FindAllStringIndex(src, -1) {
				n++
				for _, m := range ownModel.FindAllStringSubmatch(ownText(block(src[at[1]-1:])), -1) {
					if bad := redrawsAll(m[1], src); bad != "" {
						key := name + ": " + bad
						if _, ok := keepDrawKept[key]; ok {
							used[key] = true
							continue
						}
						t.Errorf("%s: Repeater { model: %s } makes every item new whenever the list is new; count it or keep rows in a ListModel (docs/refresh.md)", name, bad)
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if n < 50 {
		t.Fatalf("read %d Repeaters: the walk missed the screen", n)
	}
	for key := range keepDrawKept {
		if !used[key] {
			t.Errorf("keepDrawKept: %q is no longer in the source; remove the entry", key)
		}
	}
}

// redrawsAll gives the model text when it is not a count, else "". src is the file, to look up a name.
func redrawsAll(model, src string) string {
	m := strings.TrimSpace(model)
	if isCount(qmlString.ReplaceAllString(m, `""`), src, 0) {
		return ""
	}
	return m
}

// isCount: each value the expression can take is a number, a length, arithmetic, a literal list, or a name of
// the file that is an int or real property, or a readonly var that is a count by the same rule.
func isCount(e, src string, depth int) bool {
	e = strings.TrimSpace(e)
	for len(e) > 1 && e[0] == '(' && closing(e, 0) == len(e)-1 {
		e = strings.TrimSpace(e[1 : len(e)-1])
	}
	if e == "" {
		return false
	}
	if vals := choices(e); len(vals) > 1 {
		for _, x := range vals {
			if !isCount(x, src, depth) {
				return false
			}
		}
		return true
	}
	switch {
	case aNumber.MatchString(e), strings.HasSuffix(e, ".length"), e[0] == '[', aMathCall.MatchString(e), arithmetic(e):
		return true
	case keptRows(e, src):
		return true
	}
	if n := aName.FindStringSubmatch(e); n != nil && depth < 4 && n[1] != "v" && n[1] != "view" {
		d := regexp.MustCompile(`(?m)(readonly\s+)?property\s+(\w+)\s+` + n[2] + `\s*:\s*([^;\n]*)`).FindStringSubmatch(src)
		switch {
		case d == nil:
			return false
		case d[2] == "int" || d[2] == "real":
			return true
		case d[2] == "var" && d[1] != "":
			return isCount(qmlString.ReplaceAllString(d[3], `""`), src, depth+1)
		}
	}
	return false
}

// keptRows: a ListModel, inline or by the id of one in the same file. Its rows are added and removed one at
// a time, so the items that stay are kept (docs/refresh.md, rule 1: kept rows).
func keptRows(e, src string) bool {
	if strings.HasPrefix(e, "ListModel") {
		return true
	}
	if !regexp.MustCompile(`^[A-Za-z_]\w*$`).MatchString(e) {
		return false
	}
	return regexp.MustCompile(`ListModel\s*\{\s*id\s*:\s*` + e + `\b`).MatchString(src)
}

// closing gives the index of the bracket that closes the one at i, or -1.
func closing(e string, i int) int {
	depth := 0
	for j := i; j < len(e); j++ {
		switch e[j] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
			if depth == 0 {
				return j
			}
		}
	}
	return -1
}

// choices splits an expression at its top level into the values it can take: the branches of `a ? b : c`
// (also chained) and both sides of `||` and `??`. A plain expression gives one value.
func choices(e string) []string {
	var parts []string
	var seps []string
	depth, last := 0, 0
	for i := 0; i < len(e); i++ {
		switch c := e[i]; c {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case '?', ':', '|':
			if depth != 0 {
				continue
			}
			sep := string(c)
			if c == '|' || (c == '?' && i+1 < len(e) && e[i+1] == '?') {
				if i+1 >= len(e) || e[i+1] != c {
					continue
				}
				sep = "||"
			} else if c == '?' && i+1 < len(e) && e[i+1] == '.' {
				continue // ?. reads a member
			}
			parts = append(parts, e[last:i])
			seps = append(seps, sep)
			i += len(sep) - 1
			last = i + 1
		}
	}
	parts = append(parts, e[last:])
	var vals []string
	for i, p := range parts {
		switch {
		case i == len(parts)-1:
			vals = append(vals, p)
		case seps[i] == "?": // a condition
		case seps[i] == ":" || seps[i] == "||":
			if i == 0 && seps[i] == ":" {
				continue
			}
			vals = append(vals, p)
		}
	}
	return vals
}

// arithmetic: a binary + - * / % at the top level gives a number.
func arithmetic(e string) bool {
	depth := 0
	for i := 1; i < len(e); i++ {
		switch e[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case '+', '-', '*', '/', '%':
			if depth == 0 {
				return true
			}
		}
	}
	return false
}

func TestKeepDrawCheckSeesLists(t *testing.T) {
	// The declarations of shell/solo/SoloTable.qml before E1 counted its piles, and a few of other pages.
	src := `
    readonly property var cards: pv ? (mode === "top" ? pv.cards.slice(-1) : mode === "stock" ? [] : pv.cards) : []
    readonly property var targetPlaces: !v ? [] : selFrom !== "" ? (v.targets[selFrom + ":" + selN] || [])
    property int n: v ? v.size : 9
    readonly property var stars: n === 9 ? [20, 24, 40, 56, 60] : [42, 48, 84, 120, 126]
    readonly property var kbRows: de ? rowsDe : rowsEn
    readonly property var rowsDe: ["qwertzuiop", "asdfghjkl", "yxcvbnm"]
    readonly property var rowsEn: ["qwertyuiop", "asdfghjkl", "zxcvbnm"]
    property var list: []
    model: ListModel { id: rows }
`
	for m, bad := range map[string]bool{
		"pile.cards":                       true,
		"t.targetPlaces":                   true,
		"ds.list":                          true,
		"page.v ? page.v.cards : []":       true,
		"page.v ? page.v.yards : []":       true,
		"page.players":                     true,
		"t.vv.melds || []":                 true,
		"page.v.max":                       true,
		"page.ok ? page.v.cards : 0":       true,
		"Theme.swatches":                   true,
		"items.length":                     false,
		"page.v ? page.v.cards.length : 0": false,
		"page.v && page.v.on ? 4 : 0":      false,
		"a ? (b ? 2 : 3) : c ? 4 : 5":      false,
		"64":                               false,
		`[["v", "Wall"]]`:                  false,
		"page.n * page.n":                  false,
		"Math.min(them.count, 12)":         false,
		"page.n":                           false,
		"page.stars":                       false,
		"page.kbRows":                      false,
		"(t.vv.raises || []).length":       false,
		"ListModel { id: rows }":           false,
		"rows":                             false,
		"columns":                          true,
	} {
		if (redrawsAll(m, src) != "") != bad {
			t.Errorf("redrawsAll(%q): want flagged %v", m, bad)
		}
	}
}

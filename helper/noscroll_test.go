package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The owner's rule: no screen scrolls by finger. A list or text that does not fit gets pages; a page turn is
// one tap and one redraw. So no part of the screen has a ScrollView, a scroll bar or a scroll indicator, and
// every Flickable, ListView, GridView, PathView, TableView or SwipeView says `interactive: false` itself.
// noScrollKept names each kept case ("file: element") and why; it is empty now. A stale entry fails too.
var noScrollKept = map[string]string{}

var (
	scrollElement = regexp.MustCompile(`(?:^|[^A-Za-z0-9_])(?:[A-Za-z_][A-Za-z0-9_]*\.)?(Flickable|ListView|GridView|PathView|TableView|SwipeView|ScrollView|ScrollBar|ScrollIndicator)\s*\{`)
	interactiveOn = regexp.MustCompile(`interactive\s*[:=]\s*(?:[^f\s]|f[^a])`)
)

func TestNoScrollByFinger(t *testing.T) {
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
			n++
			src := string(b)
			name := filepath.ToSlash(strings.TrimPrefix(p, "../"))
			for _, m := range interactiveOn.FindAllString(src, -1) {
				t.Errorf("%s: %q turns finger scrolling on", name, m)
			}
			for _, at := range scrollElement.FindAllStringSubmatchIndex(src, -1) {
				kind := src[at[2]:at[3]]
				key := name + ": " + kind
				if _, ok := noScrollKept[key]; ok {
					used[key] = true
					continue
				}
				switch kind {
				case "ScrollView", "ScrollBar", "ScrollIndicator":
					t.Errorf("%s: a %s; use pages (docs/development.md, No scrolling)", name, kind)
				default:
					if !strings.Contains(ownText(block(src[at[1]-1:])), "interactive: false") {
						t.Errorf("%s: a %s without interactive: false; a finger could scroll it", name, kind)
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if n < 20 {
		t.Fatalf("read %d QML files: the walk missed the screen", n)
	}
	for key := range noScrollKept {
		if !used[key] {
			t.Errorf("noScrollKept: %q is no longer in the source; remove the entry", key)
		}
	}
}

// ownText keeps the lines of a block at its own depth: the text of nested elements is left out.
func ownText(b string) string {
	var out strings.Builder
	depth := 0
	for _, c := range b {
		switch c {
		case '{':
			depth++
			continue
		case '}':
			depth--
			continue
		}
		if depth == 1 {
			out.WriteRune(c)
		}
	}
	return out.String()
}

func TestNoScrollCheckSeesScroll(t *testing.T) {
	src := "Item {\n    Controls.ScrollView { }\n    ListView { model: 3; Item { interactive: false } }\n    Flickable { interactive: false }\n}\n"
	var kinds []string
	for _, at := range scrollElement.FindAllStringSubmatchIndex(src, -1) {
		kind := src[at[2]:at[3]]
		if kind == "ScrollView" || !strings.Contains(ownText(block(src[at[1]-1:])), "interactive: false") {
			kinds = append(kinds, kind)
		}
	}
	if strings.Join(kinds, ",") != "ScrollView,ListView" {
		t.Fatalf("flagged %v, want ScrollView and the ListView (its interactive: false is a child's)", kinds)
	}
	if !interactiveOn.MatchString("list.interactive = true") || !interactiveOn.MatchString("interactive: page.free") ||
		interactiveOn.MatchString("interactive: false") {
		t.Fatal("interactiveOn: wrong match")
	}
}

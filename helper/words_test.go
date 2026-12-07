package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Words that never show, in the whole app and on the room's browser pages (docs/play-together.md, section 1):
// host, join, link, online, multiplayer, AI, computer, bot. The screen says "Two tablets", "With a code",
// "Show a code", "Type a code", "the tablet" and the other person's name. rules_test.go checks the rule book;
// this test checks every text a screen can show: the Go strings of the games and their parts (a status, a
// notice, an error), the QML pages and the browser pages. A string without a space is a key ("linked",
// "join"), not a text, and is let through.
var screenWords = regexp.MustCompile(`(?i)\b(host|hosts|hosted|join|joins|joined|link|links|linked|online|multiplayer|computer|computers|bot|bots)\b|\bAI\b`)

// sayable is a text a person may read: it holds a space and is not a format of the log.
func sayable(s string) bool { return strings.Contains(s, " ") }

func TestNoOldWordsOnScreen(t *testing.T) {
	bad := func(where, s string) {
		if sayable(s) && screenWords.MatchString(s) {
			t.Errorf("%s: %q says %q", where, s, screenWords.FindString(s))
		}
	}
	// Go: every string literal outside tests, struct tags and log calls.
	for _, dir := range []string{"../games", "../kit", "../link", "."} {
		err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") || strings.HasSuffix(p, "_gen.go") {
				return err
			}
			fs := token.NewFileSet()
			f, err := parser.ParseFile(fs, p, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(f, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.Field:
					return false // a struct tag is not a text, and field types hold none
				case *ast.CallExpr:
					if sel, ok := n.Fun.(*ast.SelectorExpr); ok && (strings.HasPrefix(sel.Sel.Name, "Print") || sel.Sel.Name == "Fatal" || sel.Sel.Name == "Fatalf") {
						return false // a log line goes to stderr, not to a screen
					}
				case *ast.BasicLit:
					if n.Kind == token.STRING {
						if s, err := strconv.Unquote(n.Value); err == nil {
							bad(fs.Position(n.Pos()).String(), s)
						}
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	// QML and the browser pages: every quoted text, and the text between HTML tags.
	quoted := regexp.MustCompile(`"((?:[^"\\\n]|\\.)*)"`)
	comment := regexp.MustCompile(`(?m)^\s*//.*$|\s//\s.*$|<!--[\s\S]*?-->`)
	between := regexp.MustCompile(`>([^<]+)<`)
	var files []string
	for _, g := range []string{"../shell/*.qml", "../shell/*/*.qml", "../games/*/*.qml", "../room/web/*.html", "../room/web/*.js", "../room/web/g/*.js"} {
		m, _ := filepath.Glob(g)
		files = append(files, m...)
	}
	if len(files) < 40 {
		t.Fatalf("only %d screen files found", len(files))
	}
	for _, p := range files {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		text := comment.ReplaceAllString(string(data), "")
		for _, m := range quoted.FindAllStringSubmatch(text, -1) {
			bad(p, m[1])
		}
		if strings.HasSuffix(p, ".html") {
			for _, m := range between.FindAllStringSubmatch(text, -1) {
				bad(p, strings.TrimSpace(m[1]))
			}
		}
	}
}

// The test itself: it finds an old word and lets a key through.
func TestScreenWordsCatch(t *testing.T) {
	for s, want := range map[string]bool{
		"Join a game": true, "Add computer players.": true, "This linked game did not start.": true,
		"linked": false, "join": false, "With a code": false, "Two tablets, then Show a code.": false,
		"Seats the room plays": false, "The AI moves.": true, "Said: hair": false,
	} {
		if got := sayable(s) && screenWords.MatchString(s); got != want {
			t.Errorf("%q: caught %v, want %v", s, got, want)
		}
	}
}

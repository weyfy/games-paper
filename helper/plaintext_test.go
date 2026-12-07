package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Text from the room (names, questions, end texts, notices) reaches the screen. Qt reads a Text with tags as
// rich text unless it is told otherwise, so every Text element says Text.PlainText (Label.qml for most, Btn.qml
// for buttons), and no part of the screen asks for rich, styled or Markdown text, or edits text with tags.
func TestEveryTextIsPlain(t *testing.T) {
	element := regexp.MustCompile(`(^|[^A-Za-z0-9_.])(Text|TextEdit|TextArea)\s*\{`)
	rich := regexp.MustCompile(`Text\.(RichText|StyledText|MarkdownText|AutoText)`)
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
			if m := rich.FindString(src); m != "" {
				t.Errorf("%s: %s", p, m)
			}
			for _, at := range element.FindAllStringSubmatchIndex(src, -1) {
				n++
				body := block(src[at[1]-1:])
				if !strings.Contains(body, "textFormat: Text.PlainText") {
					t.Errorf("%s: a %s without textFormat: Text.PlainText", p, src[at[4]:at[5]])
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if n < 2 {
		t.Fatalf("found %d Text elements: Label.qml and Btn.qml at least", n)
	}
}

// block gives the text from an opening brace to its matching closing brace.
func block(s string) string {
	depth := 0
	for i, c := range s {
		switch c {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[:i+1]
			}
		}
	}
	return s
}

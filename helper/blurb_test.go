package main

import (
	"testing"
	"unicode/utf8"
)

// maxBlurb: the list card shows three lines of the blurb beside the game's picture (shell/ListPage.qml,
// maximumLineCount 3) and cuts the rest; blurbs_test.go measures each blurb in the card's font. Before the
// pictures the card had two full-width lines: 80 characters fit (mill), 86 did not; the limit stays.
const maxBlurb = 80

func TestBlurbsFitTheCard(t *testing.T) {
	for _, def := range registry() {
		if n := utf8.RuneCountInString(def.Blurb); n > maxBlurb || n == 0 {
			t.Errorf("%s: blurb has %d characters, the card shows about %d: %q", def.ID, n, maxBlurb, def.Blurb)
		}
	}
}

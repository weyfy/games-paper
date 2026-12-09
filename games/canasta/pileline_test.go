package canasta

import (
	"strings"
	"testing"
)

// The line under the pile names what froze it: a wild card, a red three turned up at the start, or both.
func TestPileLineNamesCause(t *testing.T) {
	h0 := "4S 4H 5S 5H 6S 6H 7S 7H 8S 8H 9S 9H TS TH JS"
	h1 := "4D 4C 5D 5C 6D 6C 7D 7C 8D 8C 9D 9C TD TC JD"
	for _, c := range []struct{ up, want, not string }{
		{"3H KS", "Frozen by a red three: only two natural kings", "wild"},
		{"JK KS", "Frozen by a wild card: only two natural kings", "red three"},
		{"3H 2C KS", "Frozen by a wild card and a red three: only two natural kings", "\x00"},
	} {
		g := dealt(t, deck(t, h0, h1, c.up, ""))
		for seat := range 2 {
			line := viewOf(t, g, seat).PileLine
			if !strings.HasPrefix(line, c.want) || strings.Contains(line, c.not) {
				t.Errorf("start %s, seat %d: %q, want %q and no %q", c.up, seat, line, c.want, c.not)
			}
		}
	}
}

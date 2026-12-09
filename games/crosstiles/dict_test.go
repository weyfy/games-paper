package crosstiles

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"gamespaper/games/wordlists"
)

// The tree holds exactly the words of the list: each listed word is in it, and a walk over the tree gives the
// list back, in order.
func TestDictHoldsTheList(t *testing.T) {
	for _, lang := range []string{"de", "en"} {
		list := strings.Fields(wordlists.TileList(lang))
		d := dictFor(lang)
		if d.words != len(list) {
			t.Fatalf("%s: %d words in the tree, %d in the list", lang, d.words, len(list))
		}
		var got []string
		var walk func(n int, pre []uint8)
		walk = func(n int, pre []uint8) {
			if d.isEnd(n) {
				got = append(got, decode(lang, pre))
			}
			for c := d.kid[n]; c < d.kid[n+1]; c++ {
				walk(int(c), append(pre, d.letter[c]))
			}
		}
		walk(0, nil)
		if len(got) != len(list) {
			t.Fatalf("%s: the walk gives %d words", lang, len(got))
		}
		for i := range got {
			if got[i] != list[i] {
				t.Fatalf("%s: word %d: %q, the list has %q", lang, i, got[i], list[i])
			}
		}
	}
	for _, c := range []struct {
		lang, w string
		ok      bool
	}{
		{"de", "haus", true}, {"de", "strasse", true}, {"de", "straße", false}, {"de", "äpfel", true},
		{"de", "zu", true}, {"de", "qqq", false}, {"de", "h", false}, {"en", "house", true}, {"en", "qi", false},
		{"en", "ox", true}, {"en", "zoo", true}, {"en", "kg", false}, {"en", "äpfel", false}, {"en", "", false},
	} {
		if dictFor(c.lang).hasWord(c.w) != c.ok {
			t.Errorf("%s %q: want %v", c.lang, c.w, c.ok)
		}
	}
}

// The load of a list: its time and the memory the tree keeps (the limits: 2 s on the tablet, 64 MB more).
// Logged for the report; the test fails only far beyond the limits on this machine.
func TestDictLoad(t *testing.T) {
	for _, lang := range []string{"de", "en"} {
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		start := time.Now()
		d := build(lang, wordlists.TileList(lang))
		took := time.Since(start)
		runtime.GC()
		runtime.ReadMemStats(&b)
		t.Logf("%s: %d words, %d nodes, tree %d bytes, heap +%d bytes, built in %v", lang, d.words, len(d.letter),
			d.bytes(), int64(b.HeapAlloc)-int64(a.HeapAlloc), took)
		if took > 2*time.Second || d.bytes() > 32<<20 {
			t.Fatalf("%s: the load is too slow or too large", lang)
		}
		runtime.KeepAlive(d)
	}
}

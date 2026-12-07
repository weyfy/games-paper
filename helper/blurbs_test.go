package main

import (
	"encoding/binary"
	"os"
	"strings"
	"testing"
)

// Every blurb fits its card in the list, upright and in landscape (the desk's decision for the merge): three
// lines at most, no "…". The test measures with the app's own font (shell/fonts/Inter-Regular.ttf, Theme.small
// = 30 px at u = 1) and wraps at spaces as the card's Label does. The widths are those of shell/ListPage.qml:
// margins 40, gap 32 (24 only when that saves a page: wider tiles); inside the tile the text starts after the band (34), a gap (18), the picture (144) and a
// gap (22), and ends 32 before the right edge (the two-tablets sign stands beside the title only). Kerning is
// not counted, so 3 % of the width stays free.
const (
	blurbLeft  = 34 + 18 + 144 + 22
	blurbLines = 3
)

func TestBlurbsFitTheirCard(t *testing.T) {
	adv := fontAdvances(t, "../shell/fonts/Inter-Regular.ttf", 30)
	width := func(s string) float64 {
		w := 0.0
		for _, r := range s {
			w += adv(r)
		}
		return w
	}
	type screen struct {
		name    string
		w, cols int
	}
	for _, sc := range []screen{{"upright", 1620, 2}, {"landscape", 2160, 3}} {
		field := sc.w - 2*40
		tile := (field - (sc.cols-1)*32) / sc.cols
		for _, d := range registry() {
			room := float64(tile-blurbLeft-32) * 0.97
			lines, line := 1, ""
			for _, word := range strings.Fields(d.Blurb) {
				next := strings.TrimSpace(line + " " + word)
				if width(next) <= room {
					line = next
					continue
				}
				lines++
				line = word
				if width(word) > room {
					lines = 99
				}
			}
			if lines > blurbLines {
				t.Errorf("%s, %s: %q needs %d lines of %.0f px; the card shows %d", d.ID, sc.name, d.Blurb, lines, room, blurbLines)
			}
		}
	}
}

// fontAdvances reads the advance widths of a TrueType font (cmap format 4 and hmtx), scaled to px.
func fontAdvances(t *testing.T, path string, px float64) func(rune) float64 {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	u16 := func(o int) int { return int(binary.BigEndian.Uint16(b[o:])) }
	u32 := func(o int) int { return int(binary.BigEndian.Uint32(b[o:])) }
	tables := map[string]int{}
	for i := range u16(4) {
		rec := 12 + 16*i
		tables[string(b[rec:rec+4])] = u32(rec + 8)
	}
	for _, name := range []string{"cmap", "hmtx", "hhea", "head"} {
		if _, ok := tables[name]; !ok {
			t.Fatalf("%s: no %s table", path, name)
		}
	}
	unitsPerEm := float64(u16(tables["head"] + 18))
	nMetrics := u16(tables["hhea"] + 34)
	glyphAdv := func(g int) float64 {
		if g >= nMetrics {
			g = nMetrics - 1
		}
		return float64(u16(tables["hmtx"]+4*g)) * px / unitsPerEm
	}
	// The Unicode BMP subtable of format 4.
	cm := tables["cmap"]
	sub := -1
	for i := range u16(cm + 2) {
		rec := cm + 4 + 8*i
		if pid, eid := u16(rec), u16(rec+2); (pid == 3 && eid == 1) || pid == 0 {
			if o := cm + u32(rec+4); u16(o) == 4 {
				sub = o
				break
			}
		}
	}
	if sub < 0 {
		t.Fatalf("%s: no cmap format 4", path)
	}
	segs := u16(sub+6) / 2
	ends, starts := sub+14, sub+16+2*segs
	deltas, offs := starts+2*segs, starts+4*segs
	glyph := func(r rune) int {
		c := int(r)
		for i := range segs {
			if c > u16(ends+2*i) {
				continue
			}
			if c < u16(starts+2*i) {
				return 0
			}
			ro := u16(offs + 2*i)
			if ro == 0 {
				return (c + u16(deltas+2*i)) & 0xffff
			}
			g := u16(offs + 2*i + ro + 2*(c-u16(starts+2*i)))
			if g == 0 {
				return 0
			}
			return (g + u16(deltas+2*i)) & 0xffff
		}
		return 0
	}
	if glyph('a') == 0 || glyphAdv(glyph('m')) <= glyphAdv(glyph('i')) {
		t.Fatalf("%s: the font did not read right", path)
	}
	return func(r rune) float64 { return glyphAdv(glyph(r)) }
}

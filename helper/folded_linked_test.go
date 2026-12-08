package main

import (
	"encoding/json"
	"strings"
	"testing"

	"gamespaper/games/folded"
)

type foldView struct {
	Phase string `json:"phase"`
	Part  int    `json:"part"`
	Mine  struct {
		Strokes []json.RawMessage `json:"strokes"`
	} `json:"mine"`
	Strip struct {
		Strokes []struct {
			P []int `json:"p"`
		} `json:"strokes"`
	} `json:"strip"`
	Figures []json.RawMessage `json:"figures"`
	Link    penLink
}

// Two helpers draw both figures through a real room. Each part carries a mark line high up on the paper
// (x 7xx, y 1xx): no screen gets the other's mark before the end, only the join marks at the lower edge do
// cross the fold. At the end both screens hold both figures with every mark.
func TestTwoHelpersFolded(t *testing.T) {
	a, b := pairPen(t, folded.Def(), `{"mode":"linked"}`)
	tbs := []*penTablet{a, b}
	mark := func(seat, part int) string {
		return "[" + itoa(700+10*seat+part) + "," + itoa(100+part) + "," + itoa(710+10*seat+part) + "," + itoa(120+part)
	}
	for part := range 3 {
		for seat, tb := range tbs {
			var v foldView
			tb.wait("the part", &v, func() bool { return v.Phase == "draw" && v.Part == part })
			// A mark line high up, then a line from top to bottom that leaves a join mark.
			tb.act(`{"stroke":{"c":0,"w":0,"p":` + mark(seat, part) + `,730,140]}}`)
			tb.act(`{"stroke":{"c":1,"w":1,"p":[` + itoa(200+300*seat) + `,0,` + itoa(220+300*seat) + `,599]}}`)
		}
		for seat, tb := range tbs {
			for p := range part + 1 {
				if strings.Contains(tb.raw(), mark(1-seat, p)) {
					t.Fatalf("part %d: seat %d's screen holds the other's mark of part %d: %s", part, seat, p, tb.raw())
				}
			}
		}
		for _, tb := range tbs {
			tb.act(`{"fold":true}`)
		}
		if part < 2 {
			for seat, tb := range tbs {
				var v foldView
				tb.wait("the strip", &v, func() bool { return v.Part == part+1 && len(v.Strip.Strokes) > 0 })
				for _, s := range v.Strip.Strokes {
					for i := 1; i < len(s.P); i += 2 {
						if s.P[i] >= folded.Strip {
							t.Fatalf("seat %d: a strip point below the strip: %v", seat, s.P)
						}
					}
				}
				if strings.Contains(tb.raw(), mark(1-seat, part)) || len(v.Figures) > 0 {
					t.Fatalf("seat %d after the fold: the other's part shows: %s", seat, tb.raw())
				}
			}
		}
	}
	for _, tb := range tbs {
		var v foldView
		tb.wait("the end", &v, func() bool { return v.Phase == "end" && len(v.Figures) == 2 })
		for seat := range 2 {
			for p := range 3 {
				if !strings.Contains(tb.raw(), mark(seat, p)) {
					t.Fatalf("the end: the mark of seat %d part %d is missing: %s", seat, p, tb.raw())
				}
			}
		}
	}
}

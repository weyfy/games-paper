package folded

import (
	"encoding/json"

	"gamespaper/games/pen"
	"gamespaper/kit"
)

// view is what one seat sees. While the figures are drawn it holds the seat's own part of now and the strip of
// the part above it on the same sheet: the join marks, nothing more. Both whole figures come only at the end.
type view struct {
	Mode      string               `json:"mode"`  // "linked", or "none" on one tablet alone
	Part      int                  `json:"part"`  // 0 head, 1 body, 2 legs, 3 the end
	Phase     string               `json:"phase"` // "draw", "end"; "" on one tablet alone
	Name      string               `json:"name"`  // the part drawn now; "" at the end
	Sheet     int                  `json:"sheet"` // 1: my own figure (I drew its head), 2: the other's; 0 at the end
	Mine      pen.Drawing          `json:"mine"`  // my part of now
	Lines     int                  `json:"lines"`
	MaxLines  int                  `json:"maxLines"`
	Strip     pen.Drawing          `json:"strip"` // the join marks of the part above, W x Strip; empty for the head
	Done      bool                 `json:"done"`  // I folded my part and wait
	OtherDone bool                 `json:"otherDone"`
	Figures   [][Parts]pen.Drawing `json:"figures"` // at the end: my figure, then the other's; empty before
	Again     bool                 `json:"again"`
	TheyAgain bool                 `json:"theyAgain"`
	Games     int                  `json:"games"`
}

var stripLim = pen.Limits{W: W, H: Strip, MaxPieces: maxTotal, MaxTotal: 2 * maxTotal}

// Join gives the join marks of a part: its lines cut to the lowest Strip rows and moved up to rows 0..Strip-1.
// A line that crosses into the strip starts where it crosses. Nothing above the strip leaves the room.
// Each piece of the part gives at most as many pieces as it has points, each no longer than the piece.
// The part's revision stays in the room too: it counts how often the other drew or took back. The strip has 0.
func Join(d pen.Drawing) pen.Drawing {
	const top = H - Strip
	out := pen.Drawing{Rev: 0, Strokes: []pen.Stroke{}}
	for _, s := range d.Strokes {
		n := len(s.P) / 2
		if n == 1 {
			if s.P[1] >= top {
				out.Strokes = append(out.Strokes, pen.Stroke{C: s.C, W: s.W, P: []int{s.P[0], s.P[1] - top}})
			}
			continue
		}
		var run []int
		flush := func() {
			if len(run) > 0 {
				out.Strokes = append(out.Strokes, pen.Stroke{C: s.C, W: s.W, P: run})
				run = nil
			}
		}
		for i := 0; i+1 < n; i++ {
			x1, y1, x2, y2 := s.P[2*i], s.P[2*i+1], s.P[2*i+2], s.P[2*i+3]
			if y1 < top && y2 < top {
				flush()
				continue
			}
			ax, ay, bx, by := x1, y1, x2, y2
			if ay < top {
				ax, ay = x1+(x2-x1)*(top-y1)/(y2-y1), top
			}
			if by < top {
				bx, by = x1+(x2-x1)*(top-y1)/(y2-y1), top
			}
			if len(run) == 0 || run[len(run)-2] != ax || run[len(run)-1] != ay-top {
				flush()
				run = []int{ax, ay - top}
			}
			run = append(run, bx, by-top)
			if y2 < top {
				flush()
			}
		}
		flush()
	}
	return out
}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat > 1 {
		seat = 0
	}
	v := view{Mode: g.Mode, Part: g.Part, MaxLines: MaxLines, Figures: [][Parts]pen.Drawing{}, Games: g.Games,
		Mine: pen.Empty(0), Strip: pen.Empty(0)}
	if g.Mode != "linked" {
		v.Name, v.Sheet = PartNames[0], 1
		return v
	}
	v.Phase = "draw"
	v.Again, v.TheyAgain = g.Again[seat], g.Again[1-seat]
	if g.Part == partEnd {
		v.Phase = "end"
		for _, s := range []int{seat, 1 - seat} {
			var f [Parts]pen.Drawing
			for p := range Parts {
				f[p] = g.Sheets[s][p].Copy()
			}
			v.Figures = append(v.Figures, f)
		}
		return v
	}
	s := SheetOf(seat, g.Part)
	v.Name, v.Sheet = PartNames[g.Part], 1+(g.Part%2)
	v.Mine = g.Sheets[s][g.Part].Copy()
	v.Lines = v.Mine.Lines()
	if g.Part > 0 {
		// The pad draws anew when the revision changes; the strip changes only with the part, so the part number does.
		v.Strip = Join(g.Sheets[s][g.Part-1])
		v.Strip.Rev = g.Part
	}
	v.Done, v.OtherDone = g.Done[seat], g.Done[1-seat]
	return v
}

// CheckView checks a view from the game room before the screen draws it: strict shape, every number in range.
func CheckView(raw json.RawMessage) error {
	var v view
	if err := kit.Decode(raw, &v); err != nil {
		return err
	}
	play := v.Part >= 0 && v.Part < Parts
	bad := (v.Mode != "linked" && v.Mode != "none") || v.Part < 0 || v.Part > partEnd || v.MaxLines != MaxLines ||
		v.Games < 0 || v.Games > maxGames || pen.Check(v.Mine, lim) != nil || v.Mine.Lines() != v.Lines ||
		v.Lines > MaxLines || pen.Check(v.Strip, stripLim) != nil || (v.Done && v.OtherDone) || (v.Again && v.TheyAgain)
	if play {
		bad = bad || v.Name != PartNames[v.Part] || v.Sheet != 1+v.Part%2 || len(v.Figures) != 0 || v.Again ||
			v.TheyAgain || (v.Part == 0 && len(v.Strip.Strokes) > 0) || (v.Done && v.Lines == 0)
	} else {
		bad = bad || v.Name != "" || v.Sheet != 0 || len(v.Figures) != 2 || len(v.Mine.Strokes) > 0 ||
			len(v.Strip.Strokes) > 0 || v.Done || v.OtherDone
		for _, f := range v.Figures {
			for _, d := range f {
				bad = bad || pen.Check(d, lim) != nil || d.Lines() > MaxLines
			}
		}
	}
	switch {
	case v.Mode == "none":
		bad = bad || v.Phase != ""
	case play:
		bad = bad || v.Phase != "draw"
	default:
		bad = bad || v.Phase != "end"
	}
	if v.Mode == "none" {
		bad = bad || v.Part != 0 || v.Lines != 0 || v.Done || v.OtherDone || v.Games != 0
	}
	if bad {
		return kit.Errorf("bad view")
	}
	return nil
}

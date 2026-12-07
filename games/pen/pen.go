// Package pen holds pen strokes for the drawing games (drawguess, categories). It is not a game and has no
// line in games.list. A stroke is a short list of whole-number points on a fixed grid, one of four colours and
// one of two widths. A long line goes as several strokes ("pieces"): each later piece starts where the last
// one ended and is marked as joined, so one piece always fits in one action of the game room (link.MaxOpts).
//
// Every number is range-checked and every count is bounded: points per piece, pieces and points per drawing.
// The room keeps strokes in memory only; the screen draws only strokes that passed Check. Nothing here
// writes a file.
package pen

import "gamespaper/kit"

// Limits of one piece. MaxPoints points of at most 3 digits each give a piece of at most about 420 bytes
// as an action, under the room's 512 (link.MaxOpts). pen_test.go checks the worst case.
const (
	MaxPoints = 48 // points per piece
	Colours   = 4  // 0 ink, 1 red, 2 blue, 3 green (the screen draws all in ink with colour off)
	Widths    = 2  // 0 thin, 1 thick
	MaxGrid   = 1000
	MaxRev    = 1_000_000_000
)

// Stroke is one piece of a line: x0, y0, x1, y1, ... with 0 <= x < W and 0 <= y < H of the drawing.
type Stroke struct {
	C int   `json:"c"`           // colour
	W int   `json:"w"`           // width
	J bool  `json:"j,omitempty"` // joins the piece before: the same line goes on
	P []int `json:"p"`
}

// Limits of one drawing.
type Limits struct {
	W, H      int // the grid: points run 0..W-1 and 0..H-1
	MaxPieces int // pieces in the drawing
	MaxTotal  int // points in the drawing
}

// Drawing is the strokes of one picture or one answer box. Rev grows each time strokes go away (undo, clear),
// so a screen that drew the strokes one by one knows to draw everything again.
type Drawing struct {
	Rev     int      `json:"rev"`
	Strokes []Stroke `json:"strokes"`
}

// CheckStroke checks one piece against the limits.
func CheckStroke(s Stroke, l Limits) error {
	if s.C < 0 || s.C >= Colours || s.W < 0 || s.W >= Widths {
		return kit.Errorf("bad stroke")
	}
	if len(s.P) < 2 || len(s.P) > 2*MaxPoints || len(s.P)%2 != 0 {
		return kit.Errorf("bad stroke")
	}
	for i, v := range s.P {
		lim := l.W
		if i%2 == 1 {
			lim = l.H
		}
		if v < 0 || v >= lim {
			return kit.Errorf("bad stroke")
		}
	}
	return nil
}

// Check checks a whole drawing: from a save, or from the room before the screen draws it.
func Check(d Drawing, l Limits) error {
	if d.Rev < 0 || d.Rev > MaxRev || len(d.Strokes) > l.MaxPieces {
		return kit.Errorf("bad drawing")
	}
	total := 0
	for i, s := range d.Strokes {
		if err := CheckStroke(s, l); err != nil {
			return err
		}
		if i == 0 && s.J {
			return kit.Errorf("bad drawing")
		}
		total += len(s.P) / 2
	}
	if total > l.MaxTotal {
		return kit.Errorf("bad drawing")
	}
	return nil
}

// Valid tells whether the limits themselves are sane (a programming error otherwise).
func (l Limits) Valid() bool {
	return l.W > 0 && l.W <= MaxGrid && l.H > 0 && l.H <= MaxGrid && l.MaxPieces > 0 && l.MaxTotal > 0
}

// Points is the number of points in the drawing.
func (d *Drawing) Points() int {
	n := 0
	for _, s := range d.Strokes {
		n += len(s.P) / 2
	}
	return n
}

// Lines is the number of lines: pieces that do not join the piece before.
func (d *Drawing) Lines() int {
	n := 0
	for _, s := range d.Strokes {
		if !s.J {
			n++
		}
	}
	return n
}

// Add adds one piece. A joined piece needs a piece before it.
func (d *Drawing) Add(s Stroke, l Limits) error {
	if err := CheckStroke(s, l); err != nil {
		return err
	}
	if s.J && len(d.Strokes) == 0 {
		return kit.Errorf("bad stroke")
	}
	if len(d.Strokes) >= l.MaxPieces || d.Points()+len(s.P)/2 > l.MaxTotal {
		return kit.Errorf("the drawing is full")
	}
	s.P = append([]int(nil), s.P...)
	d.Strokes = append(d.Strokes, s)
	return nil
}

// Undo takes away the last line with all its pieces. It tells whether there was one.
func (d *Drawing) Undo() bool {
	k := len(d.Strokes)
	if k == 0 {
		return false
	}
	for k > 0 && d.Strokes[k-1].J {
		k--
	}
	if k > 0 {
		k--
	}
	d.Strokes = d.Strokes[:k]
	d.bump()
	return true
}

// Clear takes away every stroke.
func (d *Drawing) Clear() {
	d.Strokes = []Stroke{}
	d.bump()
}

func (d *Drawing) bump() {
	if d.Rev < MaxRev {
		d.Rev++
	} else {
		d.Rev = 0
	}
}

// Copy returns a drawing that shares nothing with d (for views).
func (d *Drawing) Copy() Drawing {
	out := Drawing{Rev: d.Rev, Strokes: make([]Stroke, len(d.Strokes))}
	for i, s := range d.Strokes {
		s.P = append([]int(nil), s.P...)
		out.Strokes[i] = s
	}
	return out
}

// Empty is a drawing without strokes, for views (strokes as [], not null).
func Empty(rev int) Drawing { return Drawing{Rev: rev, Strokes: []Stroke{}} }

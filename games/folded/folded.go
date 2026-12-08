// Package folded is Folded drawing for two tablets, the old parlour game of the folded paper figure. A figure
// has three parts: head, body and legs. Both players draw at the same time, each on an own sheet. When both
// have folded their part away, the sheets change hands. Of the part before, a player sees only the join marks:
// a thin strip at its lower edge. At the end both whole figures show on both tablets.
//
// The game runs in the game room (room/), which gives each seat its own view (view.go): while the figures are
// drawn, a view holds the seat's own part of now and the strip of the part above it, never more. On one tablet
// alone the game only waits for a linked game ("none" mode); the tablet does not draw.
package folded

import (
	_ "embed"
	"encoding/json"
	"math/rand/v2"

	"gamespaper/games/pen"
	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "folded", Title: "Folded drawing",
		Blurb: "Draw a head, a body and legs without seeing the rest. Two tablets.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablets}}
}

//go:embed rules.md
var Rules string

// Sizes and limits. A part is W x H; the strip is the lowest Strip rows of the part above.
const (
	Parts     = 3 // head, body, legs
	W         = 1000
	H         = 600
	Strip     = 60
	MaxLines  = 30   // lines in one part
	maxPieces = 300  // pieces in one part (a long line goes as several pieces)
	maxTotal  = 3000 // points in one part
	maxGames  = 1_000_000
	partEnd   = Parts // Part at the end: both figures are done
)

// PartNames: the part each sheet gets now.
var PartNames = [Parts]string{"head", "body", "legs"}

var lim = pen.Limits{W: W, H: H, MaxPieces: maxPieces, MaxTotal: maxTotal}

type state struct {
	Mode   string                `json:"mode"`   // "linked" in the room; "none" on one tablet alone
	Part   int                   `json:"part"`   // 0..2 while drawing, 3 at the end
	Sheets [2][Parts]pen.Drawing `json:"sheets"` // sheet s is the figure seat s began with a head
	Done   [2]bool               `json:"done"`   // the seat folded its part of now
	Again  [2]bool               `json:"again"`
	Games  int                   `json:"games"`
}

// SheetOf: the sheet a seat draws on in a part. Seat 0 draws the head of sheet 0, the body of sheet 1 and the
// legs of sheet 0; seat 1 the other way round. So each part after the head comes from the other player.
func SheetOf(seat, part int) int { return (seat + part) % 2 }

// drawer: the seat that draws part p of sheet s.
func drawer(s, p int) int { return (s + p) % 2 }

func newGame(raw json.RawMessage, _ *rand.Rand) (kit.Game, error) {
	o := struct {
		Mode string `json:"mode"`
	}{Mode: "none"}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if o.Mode != "linked" && o.Mode != "none" {
		return nil, kit.Errorf("bad settings")
	}
	g := &state{Mode: o.Mode}
	g.begin()
	return g, nil
}

// begin clears both sheets. Each of the six drawings gets its own revision, above all before it: a screen
// draws a drawing line by line while its revision stays (pen.Drawing.Rev), so two drawings must never share one.
// At the end the same pad shows the body of one figure, then of the other; with one revision and as many lines
// it would keep the first.
func (g *state) begin() {
	rev := g.nextRev()
	if rev+2*Parts > pen.MaxRev {
		rev = 0
	}
	for s := range 2 {
		for p := range Parts {
			g.Sheets[s][p] = pen.Empty(rev + s*Parts + p)
		}
	}
	g.Part, g.Done, g.Again = 0, [2]bool{}, [2]bool{}
}

func (g *state) nextRev() int {
	r := 0
	for s := range 2 {
		for p := range Parts {
			r = max(r, g.Sheets[s][p].Rev)
		}
	}
	if r+1 > pen.MaxRev {
		return 0
	}
	return r + 1
}

// fold: both parts of now are folded away; the sheets change hands, or the figures are done.
func (g *state) fold() {
	g.Done = [2]bool{}
	g.Part++
	if g.Part >= Parts {
		return
	}
	rev := g.nextRev()
	if rev+1 > pen.MaxRev {
		rev = 0
	}
	for s := range 2 {
		g.Sheets[s][g.Part].Rev = rev + s
	}
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	bad := (g.Mode != "linked" && g.Mode != "none") || g.Part < 0 || g.Part > partEnd || g.Games < 0 || g.Games > maxGames
	for s := range 2 {
		for p := range Parts {
			d := &g.Sheets[s][p]
			if d.Strokes == nil {
				d.Strokes = []pen.Stroke{}
			}
			bad = bad || pen.Check(*d, lim) != nil || d.Lines() > MaxLines ||
				(p > g.Part && len(d.Strokes) > 0) || // a part not begun is empty
				(p < g.Part && d.Lines() == 0) // a folded part has a line
		}
		bad = bad || (g.Done[s] && (g.Part == partEnd || g.Sheets[SheetOf(s, g.Part)][g.Part].Lines() == 0)) ||
			(g.Again[s] && g.Part != partEnd)
	}
	bad = bad || (g.Done[0] && g.Done[1]) || (g.Again[0] && g.Again[1]) ||
		(g.Mode == "none" && (g.Part != 0 || g.Done != [2]bool{} || g.Games != 0 || g.Sheets[0][0].Lines()+g.Sheets[1][0].Lines() > 0))
	if bad {
		return nil, kit.Errorf("bad save")
	}
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) Seats() int {
	if g.Mode == "linked" {
		return 2
	}
	return 1
}

// Outcome tells the room whether the figures are done (kit.Ender). Nobody wins: both draw both figures.
func (g *state) Outcome() (bool, int) { return g.Mode == "linked" && g.Part == partEnd, -1 }

func (g *state) Act(raw json.RawMessage) error { return g.ActFor(0, raw) }

func (g *state) ActFor(seat int, raw json.RawMessage) error {
	if seat < 0 || seat >= g.Seats() {
		return kit.Errorf("no such seat")
	}
	var a struct {
		Stroke *pen.Stroke `json:"stroke"`
		Undo   bool        `json:"undo"`
		Fold   bool        `json:"fold"`
		Back   bool        `json:"back"`
		Again  bool        `json:"again"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return kit.Errorf("unknown action")
	}
	count := 0
	for _, set := range []bool{a.Stroke != nil, a.Undo, a.Fold, a.Back, a.Again} {
		if set {
			count++
		}
	}
	if count != 1 {
		return kit.Errorf("unknown action")
	}
	if g.Mode != "linked" {
		return kit.Errorf("folded drawing needs two tablets: tap New")
	}
	if a.Again {
		if g.Part != partEnd {
			return kit.Errorf("the figures are not done")
		}
		if g.Again[seat] {
			return kit.Errorf("you asked already")
		}
		g.Again[seat] = true
		if g.Again[0] && g.Again[1] {
			g.Games = min(g.Games+1, maxGames)
			g.begin()
		}
		return nil
	}
	if g.Part == partEnd {
		return kit.Errorf("the figures are done")
	}
	d := &g.Sheets[SheetOf(seat, g.Part)][g.Part]
	if a.Back {
		if !g.Done[seat] {
			return kit.Errorf("your part is not folded")
		}
		g.Done[seat] = false
		return nil
	}
	if g.Done[seat] {
		return kit.Errorf("your part is folded: wait for the other player")
	}
	switch {
	case a.Stroke != nil:
		s := *a.Stroke
		if !s.J && d.Lines() >= MaxLines {
			return kit.Errorf("all 30 lines are drawn")
		}
		return d.Add(s, lim)
	case a.Undo:
		if !d.Undo() {
			return kit.Errorf("nothing to take back")
		}
		d.Rev = g.nextRev() // above all, so no other drawing has it
	case a.Fold:
		if d.Lines() == 0 {
			return kit.Errorf("draw at least one line first")
		}
		g.Done[seat] = true
		if g.Done[1-seat] {
			g.fold()
		}
	}
	return nil
}

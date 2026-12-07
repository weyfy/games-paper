package categories

import (
	"encoding/json"
	"strings"

	"gamespaper/games/pen"
	"gamespaper/kit"
)

// view is what one seat sees. The other seat's strokes and the tablet's answers come only once the writing
// is over (mark, done, end); before that the view holds only how many lines the other player drew.
type view struct {
	Mode        string             `json:"mode"`
	Level       int                `json:"level"`
	Rounds      int                `json:"rounds"`
	Round       int                `json:"round"`
	Phase       string             `json:"phase"` // write, mark, done, end
	Letter      string             `json:"letter"`
	Cats        []string           `json:"cats"`
	Mine        [Boxes]pen.Drawing `json:"mine"`
	Theirs      [Boxes]pen.Drawing `json:"theirs"` // empty while both write
	Tab         [Boxes]string      `json:"tab"`    // the tablet's answers, from mark on
	MyRight     [Boxes]bool        `json:"myRight"`
	TheirRight  [Boxes]bool        `json:"theirRight"`
	MyLines     int                `json:"myLines"`
	TheirLines  int                `json:"theirLines"`
	TabletStops int                `json:"tabletStops"` // against the tablet: it calls stop after this many of my lines
	Stopped     string             `json:"stopped"`     // "", "me" or "other"
	Grace       int                `json:"grace"`       // my lines left after the other's stop
	Done        bool               `json:"done"`        // my marks are in
	TheyDone    bool               `json:"theyDone"`
	Points      [2]int             `json:"points"` // this round: mine, theirs
	Score       [2]int             `json:"score"`  // the match: mine, theirs
	Result      string             `json:"result"` // at the end: win, loss or draw
}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat > 1 {
		seat = 0
	}
	o := 1 - seat
	v := view{Mode: g.Mode, Level: g.Level, Rounds: g.Rounds, Round: g.Round, Phase: g.Phase, Letter: g.Letter,
		Cats: []string{}, MyLines: g.Lines[seat], TheirLines: g.Lines[o], Done: g.Done[seat], TheyDone: g.Done[o],
		Points: [2]int{g.Points[seat], g.Points[o]}, Score: [2]int{g.Score[seat], g.Score[o]}}
	for _, c := range g.Cats {
		v.Cats = append(v.Cats, Cats[c].Name)
	}
	open := g.Phase != phWrite
	for b := range Boxes {
		v.Mine[b] = g.Box[seat][b].Copy()
		v.Theirs[b] = pen.Empty(0)
		if open {
			v.Theirs[b] = g.Box[o][b].Copy()
			v.MyRight[b], v.TheirRight[b] = g.Marks[seat][b], g.Marks[o][b]
			v.Tab[b] = g.Tab[b]
		}
	}
	if g.Mode == "tablet" {
		v.TabletStops = tabletStops[g.Level]
	}
	switch {
	case g.Stopped == seat:
		v.Stopped = "me"
	case g.Stopped >= 0:
		v.Stopped, v.Grace = "other", g.Grace
	}
	if g.Phase == phEnd {
		switch {
		case v.Score[0] > v.Score[1]:
			v.Result = "win"
		case v.Score[0] < v.Score[1]:
			v.Result = "loss"
		default:
			v.Result = "draw"
		}
	}
	return v
}

// CheckView checks a view from the game room before the screen draws it: strict shape, every number in range.
func CheckView(raw json.RawMessage) error {
	var v view
	if err := kit.Decode(raw, &v); err != nil {
		return err
	}
	bad := (v.Mode != "linked" && v.Mode != "tablet") || v.Level < 1 || v.Level > levels || v.Rounds < 1 ||
		v.Rounds > 10 || v.Round < 1 || v.Round > v.Rounds || len(v.Letter) != 1 || !strings.Contains(Letters, v.Letter) ||
		len(v.Cats) != Boxes || v.MyLines < 0 || v.MyLines > maxCount || v.TheirLines < 0 || v.TheirLines > maxCount ||
		v.TabletStops < 0 || v.TabletStops > tabletStops[1] || v.Grace < 0 || v.Grace > Grace
	for _, c := range v.Cats {
		bad = bad || len(c) < 1 || len(c) > 40
	}
	for s := range 2 {
		bad = bad || v.Points[s] < 0 || v.Points[s] > Boxes*Right || v.Score[s] < 0 || v.Score[s] > maxScore
	}
	for b := range Boxes {
		for _, d := range []pen.Drawing{v.Mine[b], v.Theirs[b]} {
			bad = bad || pen.Check(d, lim) != nil || d.Lines() > MaxLines
		}
		bad = bad || (v.Tab[b] != "" && !plain(v.Tab[b], maxWord))
	}
	switch v.Phase {
	case phWrite:
		for b := range Boxes {
			bad = bad || len(v.Theirs[b].Strokes) > 0 || v.Tab[b] != "" || v.MyRight[b] || v.TheirRight[b]
		}
	case phMark, phDone, phEnd:
	default:
		bad = true
	}
	switch v.Stopped {
	case "", "me", "other":
	default:
		bad = true
	}
	switch v.Result {
	case "", "win", "loss", "draw":
	default:
		bad = true
	}
	if bad {
		return kit.Errorf("bad view")
	}
	return nil
}

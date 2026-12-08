package dicesheets

import (
	"encoding/json"

	"gamespaper/kit"
)

// sheetView: one sheet with the pattern of each full line (-1 while open) and its total.
type sheetView struct {
	Cells [Cells]int `json:"cells"`
	Lines [8]int     `json:"lines"` // rows 0..3, then columns 0..3
	Total int        `json:"total"`
}

func sheetOf(s *[Cells]int) sheetView {
	v := sheetView{Cells: *s, Total: total(s)}
	for l := range 8 {
		v.Lines[l] = lineScore(s, l)
	}
	return v
}

// view is what one seat sees. The other sheet shows only at the end; before that only whether the other wrote.
type view struct {
	Mode      string     `json:"mode"` // "" alone, "tablet", "linked"
	Level     int        `json:"level"`
	Round     int        `json:"round"` // rounds written, 0..16
	Dice      [3]int     `json:"dice"`  // the roll of the round; zeros at the end
	In        bool       `json:"in"`    // I wrote this round
	OtherIn   bool       `json:"otherIn"`
	Over      bool       `json:"over"`
	Mine      sheetView  `json:"mine"`
	Theirs    sheetView  `json:"theirs"` // at the end; empty before
	Points    [kinds]int `json:"points"` // the points of each pattern
	Result    string     `json:"result"` // at the end with two sheets: win, loss or draw
	Wins      [2]int     `json:"wins"`   // mine, theirs
	Again     bool       `json:"again"`
	TheyAgain bool       `json:"theyAgain"`
}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat >= g.Seats() {
		seat = 0
	}
	v := view{Level: g.Level, Round: g.Round, Dice: g.Dice(), In: g.In[seat], Over: g.over(), Mine: sheetOf(&g.Sheet[seat]),
		Points: Points, Again: g.Again[seat]}
	v.Theirs.Lines = [8]int{-1, -1, -1, -1, -1, -1, -1, -1}
	if g.Mode == "alone" {
		return v
	}
	v.Mode = g.Mode
	o := 1 - seat
	v.OtherIn, v.TheyAgain, v.Wins = g.In[o], g.Again[o], [2]int{g.Wins[seat], g.Wins[o]}
	if v.Over {
		v.Theirs = sheetOf(&g.Sheet[o])
		switch w := g.winner(); w {
		case seat:
			v.Result = "win"
		case o:
			v.Result = "loss"
		default:
			v.Result = "draw"
		}
	}
	return v
}

// CheckView checks a view from the game room before the screen draws it.
func CheckView(raw json.RawMessage) error {
	var v view
	if err := kit.Decode(raw, &v); err != nil {
		return err
	}
	bad := (v.Mode != "" && v.Mode != "tablet" && v.Mode != "linked") || v.Level < 0 || v.Level > levels ||
		(v.Mode == "tablet") != (v.Level > 0) || v.Round < 0 || v.Round > Rounds || v.Over != (v.Round == Rounds) ||
		v.Points != Points || v.Wins[0] < 0 || v.Wins[1] < 0 || v.Wins[0] > maxWin || v.Wins[1] > maxWin ||
		(v.Mode == "" && (v.OtherIn || v.TheyAgain || v.Result != "" || v.Wins != [2]int{})) ||
		(v.Over && (v.In || v.OtherIn || v.Dice != [3]int{})) || (!v.Over && (v.Again || v.TheyAgain || v.Result != ""))
	for _, d := range v.Dice {
		bad = bad || (!v.Over && (d < 1 || d > 6))
	}
	switch v.Result {
	case "":
		bad = bad || (v.Over && v.Mode != "")
	case "win", "loss", "draw":
	default:
		bad = true
	}
	open := !v.Over || v.Mode == ""
	for i, s := range []sheetView{v.Mine, v.Theirs} {
		for _, n := range s.Cells {
			bad = bad || n < 0 || n > 6 || (i == 1 && open && n != 0)
		}
		for _, k := range s.Lines {
			bad = bad || k < -1 || k >= kinds
		}
		bad = bad || s.Total < 0 || s.Total > 8*Points[FourAlike]
	}
	if bad {
		return kit.Errorf("bad view")
	}
	return nil
}

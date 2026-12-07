package sudokurace

import (
	_ "embed"
	"encoding/json"
	"slices"
	"strconv"

	"gamespaper/kit"
)

// Rules is the text of rules.md, for the room's browser page.
//
//go:embed rules.md
var Rules string

// view is what one seat sees: the puzzle, its own grid and notes, and how many cells the other side has
// filled. The other grid never shows, not even after the race.
type view struct {
	Phase     string   `json:"phase"` // race, over
	Mode      string   `json:"mode"`
	Level     string   `json:"level"`
	Pace      int      `json:"pace"`
	Seat      int      `json:"seat"`
	Round     int      `json:"round"`
	Givens    []int8   `json:"givens"`
	Cells     []int8   `json:"cells"`    // my numbers
	Notes     []uint16 `json:"notes"`    // my notes
	Clash     []int    `json:"clash"`    // my cells whose number repeats in a row, column or box
	Complete  []int    `json:"complete"` // numbers I have placed nine times
	Wrong     []int    `json:"wrong"`    // after the race: my numbers that differ from the solution
	Mine      int      `json:"mine"`     // cells I have filled
	Theirs    int      `json:"theirs"`   // cells the other side has filled
	Empty     int      `json:"empty"`    // cells to fill
	Result    string   `json:"result"`   // win or loss after the race; "" while it runs
	Next      bool     `json:"next"`
	TheyNext  bool     `json:"theyNext"`
	MyWins    int      `json:"myWins"`
	TheirWins int      `json:"theirWins"`
	Status    string   `json:"status"`
}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat > 1 {
		seat = 0
	}
	o := 1 - seat
	v := view{Phase: "race", Mode: g.Mode, Level: g.Level, Pace: g.Pace, Seat: seat, Round: g.Round,
		Givens: slices.Clone(g.Givens[:]), Cells: slices.Clone(g.Cells[seat][:]), Notes: slices.Clone(g.Notes[seat][:]),
		Clash: []int{}, Complete: []int{}, Wrong: []int{}, Mine: g.filled(seat), Theirs: g.filled(o), Empty: g.empty(),
		Next: g.Next[seat], TheyNext: g.Next[o], MyWins: g.Wins[seat], TheirWins: g.Wins[o]}
	if g.Mode == "tablet" && g.Winner < 0 {
		// The tablet's last cell ends the race in settle; until then its count stays below the end.
		v.Theirs = min(v.Theirs, v.Empty-1)
	}
	var count [10]int
	for i := range 81 {
		x := g.value(seat, i)
		count[x]++
		if x == 0 {
			continue
		}
		for j := range 81 {
			if peers(i, j) && g.value(seat, j) == x {
				v.Clash = append(v.Clash, i)
				break
			}
		}
		if g.Winner >= 0 && g.Givens[i] == 0 && x != g.sol[i] {
			v.Wrong = append(v.Wrong, i)
		}
	}
	for n := 1; n <= 9; n++ {
		if count[n] >= 9 {
			v.Complete = append(v.Complete, n)
		}
	}
	if g.Winner >= 0 {
		v.Phase, v.Result = "over", "loss"
		if g.Winner == seat {
			v.Result = "win"
		}
	}
	v.Status = g.status(seat, v)
	return v
}

func (g *state) status(seat int, v view) string {
	they := "The other player"
	if g.Mode == "tablet" {
		they = "The tablet"
	}
	left := v.Empty - v.Mine
	switch {
	case v.Result == "win":
		return "You solved it first."
	case v.Result == "loss":
		return they + " solved it first."
	case left == 0:
		// A full grid without a repeat is the single solution, so a wrong full grid always shows a repeat.
		return "Your grid is full, but a number repeats. Find the marked cells."
	case left == 1:
		return "1 cell left."
	}
	return strconv.Itoa(left) + " cells left."
}

// CheckView reads a view from a game room strictly: the fields of view only, every count and number in range.
// The tablet's helper drops a view that fails, so the screen never draws a hostile shape.
func CheckView(b json.RawMessage) error {
	var v view
	if err := kit.Decode(b, &v); err != nil {
		return err
	}
	bad := kit.Errorf("bad view")
	_, lv := givens[v.Level]
	if (v.Phase != "race" && v.Phase != "over") || (v.Mode != "tablet" && v.Mode != "linked") || !lv ||
		v.Pace < 0 || v.Pace > levels || v.Seat < 0 || v.Seat > 1 ||
		len(v.Givens) != 81 || len(v.Cells) != 81 || len(v.Notes) != 81 ||
		len(v.Clash) > 81 || len(v.Wrong) > 81 || len(v.Complete) > 9 ||
		!slices.Contains([]string{"", "win", "loss"}, v.Result) || len(v.Status) > 300 {
		return bad
	}
	for _, n := range []int{v.Mine, v.Theirs, v.Empty} {
		if n < 0 || n > 81 {
			return bad
		}
	}
	for _, n := range []int{v.Round, v.MyWins, v.TheirWins} {
		if n < 0 || n > maxWin {
			return bad
		}
	}
	for i := range 81 {
		if v.Givens[i] < 0 || v.Givens[i] > 9 || v.Cells[i] < 0 || v.Cells[i] > 9 || v.Notes[i]&^0x3fe != 0 {
			return bad
		}
	}
	for _, i := range append(slices.Clone(v.Clash), v.Wrong...) {
		if i < 0 || i > 80 {
			return bad
		}
	}
	for _, n := range v.Complete {
		if n < 1 || n > 9 {
			return bad
		}
	}
	return nil
}

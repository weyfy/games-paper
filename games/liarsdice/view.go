package liarsdice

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

// bidView is one bid as a seat sees it.
type bidView struct {
	Q    int  `json:"q"`
	F    int  `json:"f"`
	Mine bool `json:"mine"`
}

// view is what one seat sees: its own dice, the number of the other dice, and the bids. The other dice show
// only after a call, as players lift their cups at the table.
type view struct {
	Phase      string    `json:"phase"` // play, round (a call ended the round), over (the match ended)
	Mode       string    `json:"mode"`
	Level      int       `json:"level"`
	Seat       int       `json:"seat"`
	MyTurn     bool      `json:"myTurn"`
	MyDice     []int     `json:"myDice"`  // sorted
	MyCount    int       `json:"myCount"` // dice I own now: after a call the loser owns one less than it rolled
	TheirCount int       `json:"theirCount"`
	Total      int       `json:"total"` // dice on the table
	Bids       []bidView `json:"bids"`  // this round, oldest first
	MinQ       []int     `json:"minQ"`  // per face 1..6: the smallest quantity I may bid now; 0 when none
	CanCall    bool      `json:"canCall"`
	Round      int       `json:"round"`
	Result     string    `json:"result"` // the round: win or loss; "" while it runs
	ICalled    bool      `json:"iCalled"`
	Actual     int       `json:"actual"`    // dice that show the called face, after the call
	TheirDice  []int     `json:"theirDice"` // only after the call
	Match      string    `json:"match"`     // the match: win or loss when over, else ""
	Next       bool      `json:"next"`
	TheyNext   bool      `json:"theyNext"`
	MyWins     int       `json:"myWins"`
	TheirWins  int       `json:"theirWins"`
	Status     string    `json:"status"`
}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat > 1 {
		seat = 0
	}
	o := 1 - seat
	v := view{Phase: "play", Mode: g.Mode, Level: g.Level, Seat: seat, MyDice: slices.Clone(g.Dice[seat]),
		MyCount: g.Count[seat], TheirCount: g.Count[o], Total: g.total(), Bids: []bidView{}, MinQ: make([]int, 6), Round: g.Round,
		TheirDice: []int{}, Next: g.Next[seat], TheyNext: g.Next[o], MyWins: g.Wins[seat], TheirWins: g.Wins[o]}
	slices.Sort(v.MyDice)
	for _, b := range g.Bids {
		v.Bids = append(v.Bids, bidView{Q: b.Q, F: b.F, Mine: b.By == seat})
	}
	if g.Res == nil && g.Turn == seat {
		v.MyTurn = true
		v.CanCall = len(g.Bids) > 0
		l := g.last()
		for f := 1; f <= 6; f++ {
			q := 1
			if l.Q > 0 {
				q = l.Q
				if f <= l.F {
					q++
				}
			}
			if q <= v.Total {
				v.MinQ[f-1] = q
			}
		}
	}
	if r := g.Res; r != nil {
		v.Phase = "round"
		v.Result = "win"
		if r.Loser == seat {
			v.Result = "loss"
		}
		v.ICalled, v.Actual = r.Caller == seat, r.Actual
		v.TheirDice = slices.Clone(g.Dice[o])
		slices.Sort(v.TheirDice)
		if g.over() {
			v.Phase, v.Match = "over", "loss"
			if g.Count[seat] > 0 {
				v.Match = "win"
			}
		}
	}
	v.Status = g.status(seat, v)
	return v
}

// sayBid: "3 dice show 5"; one die: "1 die shows 5".
func sayBid(q, f int) string {
	if q == 1 {
		return "1 die shows " + strconv.Itoa(f)
	}
	return strconv.Itoa(q) + " dice show " + strconv.Itoa(f)
}

func (g *state) status(seat int, v view) string {
	they := "They"
	if g.Mode == "tablet" {
		they = "The tablet"
	}
	l := g.last()
	if r := g.Res; r != nil {
		head := "You called. "
		if !v.ICalled {
			head = they + " called. "
		}
		if r.Actual >= l.Q {
			head += "The bid " + sayBid(l.Q, l.F) + " held: the table holds " + strconv.Itoa(r.Actual) + ". "
		} else {
			head += "The bid " + sayBid(l.Q, l.F) + " failed: the table holds " + strconv.Itoa(r.Actual) + ". "
		}
		if v.Result == "win" {
			if g.Mode == "tablet" {
				return head + "The tablet loses a die."
			}
			return head + "They lose a die."
		}
		return head + "You lose a die."
	}
	if !v.MyTurn {
		if g.Mode == "tablet" {
			return "The tablet thinks."
		}
		return "Their turn."
	}
	if l.Q == 0 {
		return "Your bid opens the round."
	}
	return they + " bid: " + sayBid(l.Q, l.F) + ". Bid higher or call it a lie."
}

// CheckView reads a view from a game room strictly: the fields of view only, every count and number in range.
// The tablet's helper drops a view that fails, so the screen never draws a hostile shape.
func CheckView(b json.RawMessage) error {
	var v view
	if err := kit.Decode(b, &v); err != nil {
		return err
	}
	bad := kit.Errorf("bad view")
	if !slices.Contains([]string{"play", "round", "over"}, v.Phase) || (v.Mode != "tablet" && v.Mode != "linked") ||
		v.Level < 1 || v.Level > levels || v.Seat < 0 || v.Seat > 1 ||
		len(v.MyDice) > Dice || len(v.TheirDice) > Dice || v.TheirCount < 0 || v.TheirCount > Dice || v.MyCount < 0 || v.MyCount > Dice ||
		v.Total < 0 || v.Total > maxDice || len(v.Bids) > maxBids || len(v.MinQ) != 6 ||
		!slices.Contains([]string{"", "win", "loss"}, v.Result) || !slices.Contains([]string{"", "win", "loss"}, v.Match) ||
		v.Actual < 0 || v.Actual > maxDice || len(v.Status) > 300 {
		return bad
	}
	for _, n := range []int{v.Round, v.MyWins, v.TheirWins} {
		if n < 0 || n > maxWin {
			return bad
		}
	}
	for _, d := range append(slices.Clone(v.MyDice), v.TheirDice...) {
		if d < 1 || d > 6 {
			return bad
		}
	}
	for _, x := range v.Bids {
		if x.Q < 1 || x.Q > maxDice || x.F < 1 || x.F > 6 {
			return bad
		}
	}
	for _, q := range v.MinQ {
		if q < 0 || q > maxDice {
			return bad
		}
	}
	return nil
}

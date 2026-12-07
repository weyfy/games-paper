package dominoes

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"slices"
	"strconv"

	"gamespaper/kit"
)

// Rules is the text of rules.md, for the room's browser page.
//
//go:embed rules.md
var Rules string

// handTile is one tile of my hand. L and R tell whether it fits the left or the right end now.
type handTile struct {
	T  string `json:"t"` // "a|b"
	ID int    `json:"id"`
	L  bool   `json:"l"`
	R  bool   `json:"r"`
}

// view is what one seat sees: its own hand, the open line, and only the counts of the other hand and the
// pile. The other hand shows at the end of a round, as players show their tiles at the table.
type view struct {
	Phase      string     `json:"phase"` // play, round (a round ended), over (the match ended)
	Mode       string     `json:"mode"`
	Level      int        `json:"level"`
	Target     int        `json:"target"`
	Seat       int        `json:"seat"`
	MyTurn     bool       `json:"myTurn"`
	Hand       []handTile `json:"hand"`
	Line       []string   `json:"line"`   // left to right, each "a|b" as drawn
	Anchor     int        `json:"anchor"` // the opening tile's place in the line, -1 while it is empty
	Last       int        `json:"last"`   // the newest tile's place in the line, -1
	LastMine   bool       `json:"lastMine"`
	Left       int        `json:"left"` // the open ends, -1 while the line is empty
	Right      int        `json:"right"`
	TheirTiles int        `json:"theirTiles"`
	Pile       int        `json:"pile"`
	CanDraw    bool       `json:"canDraw"`
	CanPass    bool       `json:"canPass"`
	Opener     string     `json:"opener"` // the opening tile while the line is empty, when it is mine
	MyScore    int        `json:"myScore"`
	TheirScore int        `json:"theirScore"`
	Round      int        `json:"round"`
	Result     string     `json:"result"` // the round: win, loss, draw; "" while it runs
	Points     int        `json:"points"`
	Blocked    bool       `json:"blocked"`
	TheirHand  []string   `json:"theirHand"` // only when the round has ended
	MyPips     int        `json:"myPips"`
	TheirPips  int        `json:"theirPips"` // only when the round has ended
	Match      string     `json:"match"`     // the match: win or loss when over, else ""
	Next       bool       `json:"next"`
	TheyNext   bool       `json:"theyNext"`
	MyWins     int        `json:"myWins"`
	TheirWins  int        `json:"theirWins"`
	Status     string     `json:"status"`
}

func tileLabel(t int) string { return label(tileA[t], tileB[t]) }

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat > 1 {
		seat = 0
	}
	o := 1 - seat
	v := view{Phase: "play", Mode: g.Mode, Level: g.Level, Target: g.Target, Seat: seat, Hand: []handTile{},
		Line: []string{}, Last: g.LastAt, LastMine: g.LastBy == seat, TheirTiles: len(g.Hands[o]), Pile: len(g.Pile),
		MyScore: g.Score[seat], TheirScore: g.Score[o], Round: g.Round, TheirHand: []string{},
		MyPips: handPips(g.Hands[seat]), Next: g.Next[seat], TheyNext: g.Next[o], MyWins: g.Wins[seat], TheirWins: g.Wins[o]}
	v.Left, v.Right = g.ends()
	v.Anchor = -1
	if len(g.Line) > 0 {
		v.Anchor = g.LeftN
	}
	for _, p := range g.Line {
		v.Line = append(v.Line, label(p.left(), p.right()))
	}
	ms := []move{}
	if g.Res == nil && g.Turn == seat {
		v.MyTurn = true
		ms = g.moves(seat)
		v.CanDraw = len(ms) == 0 && len(g.Pile) > 0
		v.CanPass = len(ms) == 0 && len(g.Pile) == 0
		if len(g.Line) == 0 {
			v.Opener = tileLabel(g.Opener)
		}
	}
	hand := slices.Clone(g.Hands[seat])
	slices.Sort(hand)
	for _, t := range hand {
		v.Hand = append(v.Hand, handTile{T: tileLabel(t), ID: t,
			L: slices.Contains(ms, move{t, 0}), R: slices.Contains(ms, move{t, 1})})
	}
	if r := g.Res; r != nil {
		v.Phase = "round"
		v.Points, v.Blocked = r.Points, r.Blocked
		switch r.Winner {
		case seat:
			v.Result = "win"
		case o:
			v.Result = "loss"
		default:
			v.Result = "draw"
		}
		for _, t := range g.Hands[o] {
			v.TheirHand = append(v.TheirHand, tileLabel(t))
		}
		v.TheirPips = handPips(g.Hands[o])
		if g.over() {
			v.Phase, v.Match = "over", "loss"
			if g.Score[seat] > g.Score[o] {
				v.Match = "win"
			}
		}
	}
	v.Status = g.status(seat, v)
	return v
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

func (g *state) status(seat int, v view) string {
	o := 1 - seat
	they := "They"
	if g.Mode == "tablet" {
		they = "The tablet"
	}
	switch v.Phase {
	case "round", "over":
		head := ""
		switch v.Result {
		case "win":
			head = "You win the round: " + plural(v.Points, "point", "points") + "."
		case "loss":
			head = they + " win the round: " + plural(v.Points, "point", "points") + "."
			if g.Mode == "tablet" {
				head = "The tablet wins the round: " + plural(v.Points, "point", "points") + "."
			}
		default:
			head = "Blocked with equal pips: no points."
		}
		if v.Blocked && v.Result != "draw" {
			head = "Blocked. " + head
		}
		return head
	}
	// News of the other seat's last turn.
	news := ""
	if g.Drew[o] > 0 {
		news = they + " drew " + plural(g.Drew[o], "tile", "tiles") + ". "
	}
	if g.Passed[o] {
		news += they + " passed. "
	} else if g.LastBy == o && v.Last >= 0 && v.MyTurn {
		news += they + " laid " + v.Line[v.Last] + ". "
	}
	if !v.MyTurn {
		if g.Drew[o] > 0 {
			return they + " drew " + plural(g.Drew[o], "tile", "tiles") + "."
		}
		if g.Mode == "tablet" {
			return "The tablet lays a tile."
		}
		return "Their turn."
	}
	switch {
	case v.Opener != "":
		return "You open the round with " + v.Opener + "."
	case v.CanDraw:
		return news + "No tile fits: draw from the pile."
	case v.CanPass:
		return news + "No tile fits and the pile is empty: pass."
	}
	return news + "Your turn: tap a tile."
}

var tileRe = regexp.MustCompile(`^[0-6]\|[0-6]$`)

// CheckView reads a view from a game room strictly: the fields of view only, every count and number in range.
// The tablet's helper drops a view that fails, so the screen never draws a hostile shape.
func CheckView(b json.RawMessage) error {
	var v view
	if err := kit.Decode(b, &v); err != nil {
		return err
	}
	bad := func() error { return kit.Errorf("bad view") }
	if !slices.Contains([]string{"play", "round", "over"}, v.Phase) || (v.Mode != "tablet" && v.Mode != "linked") ||
		v.Level < 1 || v.Level > levels || !targets[v.Target] || v.Seat < 0 || v.Seat > 1 ||
		len(v.Hand) > Tiles || len(v.Line) > Tiles || len(v.TheirHand) > Tiles ||
		v.Last < -1 || v.Last >= len(v.Line) || v.Anchor < -1 || v.Anchor >= len(v.Line) || (v.Anchor < 0) != (len(v.Line) == 0) || v.Left < -1 || v.Left > 6 || v.Right < -1 || v.Right > 6 ||
		v.TheirTiles < 0 || v.TheirTiles > Tiles || v.Pile < 0 || v.Pile > Tiles ||
		!slices.Contains([]string{"", "win", "loss", "draw"}, v.Result) || !slices.Contains([]string{"", "win", "loss"}, v.Match) ||
		v.Points < 0 || v.Points > 2*Tiles*6 || v.MyPips < 0 || v.MyPips > 2*Tiles*6 || v.TheirPips < 0 || v.TheirPips > 2*Tiles*6 ||
		len(v.Status) > 300 || (v.Opener != "" && !tileRe.MatchString(v.Opener)) {
		return bad()
	}
	for _, n := range []int{v.MyScore, v.TheirScore, v.Round, v.MyWins, v.TheirWins} {
		if n < 0 || n > maxWin {
			return bad()
		}
	}
	for _, h := range v.Hand {
		if h.ID < 0 || h.ID >= Tiles || h.T != tileLabel(h.ID) {
			return bad()
		}
	}
	for _, s := range append(slices.Clone(v.Line), v.TheirHand...) {
		if !tileRe.MatchString(s) {
			return bad()
		}
	}
	return nil
}

package crosstiles

import (
	"encoding/json"
	"errors"
	"slices"
	"unicode/utf8"

	"gamespaper/kit/cards"
)

// The view: what one seat sees. The board, the scores, the last moves and the number of tiles in the bag and on
// each rack are open; the own rack and the tiles put this turn only for the seat itself (on one tablet for two:
// for the seat on turn, and only once it tapped past the cover page). No view holds the other rack or the bag.

// checkView: the Check line: the words the tiles put this turn make and their points, or why they do not count.
type checkView struct {
	Words  []string `json:"words"`
	Points []int    `json:"points"`
	Many   int      `json:"many"`
	Cross  int      `json:"cross"`
	Total  int      `json:"total"`
	Why    string   `json:"why"` // "" when the move counts
}

type view struct {
	Mode      string     `json:"mode"`
	Level     int        `json:"level"`
	Seat      int        `json:"seat"` // the device's seat
	You       int        `json:"you"`  // whose eyes: the seat; on one tablet for two, the seat on turn
	Lang      string     `json:"lang"`
	Short     bool       `json:"short"`
	Letters   []string   `json:"letters"` // the alphabet, in capitals: a tile shows Letters[l]
	Values    []int      `json:"values"`  // points per letter
	Squares   []int      `json:"squares"` // bonus kind per square (rules.go)
	Board     []int      `json:"board"`   // 0, l+1, or -(l+1) for a blank
	Rack      []int      `json:"rack"`    // my tiles: letter numbers, -1 a blank; empty under the cover
	Pend      []pend     `json:"pend"`    // my tiles put this turn
	Check     *checkView `json:"check"`   // the Check line of my tiles put this turn; nil when none
	Racks     [2]int     `json:"racks"`   // tiles on each rack
	Bag       int        `json:"bag"`
	Turn      int        `json:"turn"`
	First     int        `json:"first"`
	MyTurn    bool       `json:"myTurn"`
	Cover     bool       `json:"cover"` // one tablet for two: hand over, then tap to show the rack
	Scores    [2]int     `json:"scores"`
	Turns     int        `json:"turns"`
	Final     int        `json:"final"` // turns left once the bag is empty; -1 while it holds tiles
	Idle      int        `json:"idle"`
	Lines     []line     `json:"lines"`
	SwapWhy   string     `json:"swapWhy"` // why no swap now ("" when one may)
	Rules     rulesView  `json:"rules"`
	Over      bool       `json:"over"`
	Won       int        `json:"won"`
	Result    string     `json:"result"` // for the seat: "", "win", "loss", "draw"
	Ended     string     `json:"ended"`  // why the game ended: "" while it runs, "out", "last" or "idle" (endReason)
	Left      [2]int     `json:"left"`
	Wins      [2]int     `json:"wins"`
	Again     bool       `json:"again"`
	TheyAgain bool       `json:"theyAgain"`
}

// rulesView: the numbers of the rule table the screen shows.
type rulesView struct {
	Rack      int    `json:"rack"`
	Many      [9]int `json:"many"`
	Cross     int    `json:"cross"`
	Plus      int    `json:"plus"`
	LastTurns int    `json:"lastTurns"`
	Passes    int    `json:"passes"`
	SwapMin   int    `json:"swapMin"`
	Tiles     int    `json:"tiles"` // tiles of this game, blanks included
}

func (g *state) rulesView() rulesView {
	return rulesView{Rack: R.Rack, Many: R.Many, Cross: R.Cross, Plus: R.Plus, LastTurns: R.LastTurns,
		Passes: R.Passes, SwapMin: R.SwapMin, Tiles: len(bagFor(g.Lang, g.Short))}
}

func (g *state) View() any { return g.ViewFor(0) }

// eyes: whose rack the view shows.
func (g *state) eyes(seat int) int {
	if g.Mode == cards.Same {
		return g.Turn
	}
	return seat
}

func capitals(lang string) []string {
	var out []string
	for _, r := range alphabets[lang] {
		out = append(out, upper(string(r)))
	}
	return out
}

func (g *state) ViewFor(seat int) any {
	me := g.eyes(seat)
	v := view{Mode: g.Mode, Level: g.Level, Seat: seat, You: me, Lang: g.Lang, Short: g.Short,
		Letters: capitals(g.Lang), Values: slices.Clone(g.vals()), Squares: squares[:], Board: slices.Clone(g.Board[:]),
		Rack: []int{}, Pend: []pend{}, Racks: [2]int{len(g.Racks[0]), len(g.Racks[1])}, Bag: len(g.Bag),
		Turn: g.Turn, First: g.First, MyTurn: !g.Over && me == g.Turn, Cover: g.Mode == cards.Same && g.Cover && !g.Over,
		Scores: g.Scores, Turns: g.Turns, Final: g.Final, Idle: g.Idle, Lines: slices.Clone(g.Lines),
		Rules: g.rulesView(), Over: g.Over, Won: g.Winner, Left: g.Left, Wins: g.Wins,
		Again: g.Match.Again[seat], TheyAgain: g.Match.Again[1-seat]}
	if g.Mode == cards.Same {
		v.Again, v.TheyAgain = g.Match.Again[0], g.Match.Again[0]
	}
	if !v.Cover {
		v.Rack = slices.Clone(g.Racks[me])
		v.Pend = slices.Clone(g.Pend[me])
		if len(g.Pend[me]) > 0 {
			r, why := g.judge(g.puts(me))
			c := &checkView{Words: []string{}, Points: []int{}, Why: why}
			if why == "" {
				for _, w := range r.Words {
					c.Words = append(c.Words, decode(g.Lang, w.Letters))
					c.Points = append(c.Points, w.Points)
				}
				c.Many, c.Cross, c.Total = r.Many, r.Cross, r.Total
			}
			v.Check = c
		}
	}
	if v.MyTurn {
		v.SwapWhy = g.whySwap(me, []int{0})
	} else {
		v.SwapWhy = "Wait for your turn."
	}
	if g.Over {
		v.Ended = g.endReason()
		switch {
		case g.Winner < 0:
			v.Result = "draw"
		case g.Mode == cards.Same:
			v.Result = "win"
		case g.Winner == seat:
			v.Result = "win"
		default:
			v.Result = "loss"
		}
	}
	return v
}

// ---- CheckView: a view from the game room ----

const maxText = 300

func okText(s string) bool { return len(s) <= maxText && utf8.ValidString(s) }

// okWord: a word of a view: letters of the alphabet, 2 to 13 of them.
func okWord(lang, w string) bool {
	ls, ok := encode(lang, w)
	return ok && len(ls) >= 2 && len(ls) <= 13
}

// CheckView checks one view that came from the game room, strictly.
func CheckView(raw json.RawMessage) error {
	var v view
	if err := cards.DecodeView(raw, &v); err != nil {
		return err
	}
	bad := errors.New("bad view")
	if v.Lang != "de" && v.Lang != "en" {
		return bad
	}
	g := &state{Lang: v.Lang, Short: v.Short}
	ok := v.Mode == cards.Linked && v.Level >= 1 && v.Level <= levels && v.Seat >= 0 && v.Seat <= 1 && v.You == v.Seat &&
		slices.Equal(v.Letters, capitals(v.Lang)) && slices.Equal(v.Values, tables[v.Lang].Values) &&
		slices.Equal(v.Squares, squares[:]) && len(v.Board) == N && len(v.Rack) <= R.Rack && len(v.Pend) <= len(v.Rack) &&
		v.Racks[0] >= 0 && v.Racks[0] <= R.Rack && v.Racks[1] >= 0 && v.Racks[1] <= R.Rack && v.Racks[v.Seat] == len(v.Rack) &&
		v.Bag >= 0 && v.Bag <= len(bagFor(v.Lang, v.Short)) && v.Turn >= 0 && v.Turn <= 1 && v.First >= 0 && v.First <= 1 &&
		!v.Cover && v.Turns >= 0 && v.Turns <= maxMoves && v.Final >= -1 && v.Final <= 2*R.LastTurns &&
		v.Idle >= 0 && v.Idle <= R.Passes && len(v.Lines) <= R.MaxLines && okText(v.SwapWhy) &&
		v.Rules == g.rulesView() && v.Won >= -1 && v.Won <= 1 &&
		(v.Result == "" || v.Result == "win" || v.Result == "loss" || v.Result == "draw") &&
		(v.Ended == "" || v.Ended == "out" || v.Ended == "last" || v.Ended == "idle") &&
		v.Wins[0] >= 0 && v.Wins[1] >= 0 && v.Wins[0] <= cards.MaxWins && v.Wins[1] <= cards.MaxWins &&
		v.Scores[0] >= -maxScore && v.Scores[0] <= maxScore && v.Scores[1] >= -maxScore && v.Scores[1] <= maxScore &&
		v.Left[0] >= 0 && v.Left[0] <= 10*R.Rack && v.Left[1] >= 0 && v.Left[1] <= 10*R.Rack
	if !ok {
		return bad
	}
	nl := len(alphabets[v.Lang])
	for _, x := range v.Board {
		if x < -nl || x > nl {
			return bad
		}
	}
	for _, t := range v.Rack {
		if t < blankTile || t >= nl {
			return bad
		}
	}
	for _, p := range v.Pend {
		if p.Tile < 0 || p.Tile >= len(v.Rack) || p.Sq < 0 || p.Sq >= N || p.L < 0 || p.L >= nl || v.Board[p.Sq] != 0 {
			return bad
		}
	}
	if c := v.Check; c != nil {
		if len(c.Words) != len(c.Points) || len(c.Words) > R.Rack+1 || !okText(c.Why) || c.Total < 0 || c.Total > maxScore {
			return bad
		}
		for _, w := range c.Words {
			if !okWord(v.Lang, w) {
				return bad
			}
		}
	}
	for _, l := range v.Lines {
		if !l.ok(v.Lang) {
			return bad
		}
	}
	return nil
}

// maxScore: a bound on any score (a hostile save or view): far above any real game.
const maxScore = 5000

package wordsteps

import (
	"encoding/json"
	"slices"
	"unicode/utf8"

	"gamespaper/kit"
)

// view is what one seat sees. On two tablets the other seat's words show only when both ended; before that
// only whether the other is still climbing.
type view struct {
	Mode      string   `json:"mode"` // "" alone, "linked" on two tablets
	Lang      string   `json:"lang"`
	Len       int      `json:"len"`
	Date      string   `json:"date"`
	Start     string   `json:"start"`
	Goal      string   `json:"goal"`
	Steps     []string `json:"steps"` // mine
	Done      bool     `json:"done"`
	Gave      bool     `json:"gave"`
	Ended     bool     `json:"ended"`     // my ladder is over
	Over      bool     `json:"over"`      // every ladder is over: counts and the shortest way show
	Short     int      `json:"short"`     // from over on
	Way       []string `json:"way"`       // one shortest way, from over on
	Other     string   `json:"other"`     // two tablets: "climbs", "done" or "gave"
	Theirs    []string `json:"theirs"`    // the other's words, from over on
	Result    string   `json:"result"`    // from over on: win, loss or draw
	Again     bool     `json:"again"`     // I asked for the next ladder
	TheyAgain bool     `json:"theyAgain"` // the other asked
	MaxSteps  int      `json:"maxSteps"`
}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat >= g.Seats() {
		seat = 0
	}
	me := g.Run[seat]
	v := view{Lang: g.Lang, Len: g.Len, Date: g.Date, Start: g.Start, Goal: g.Goal, Steps: slices.Clone(me.Steps),
		Done: me.Done, Gave: me.Gave, Ended: me.ended(), Over: g.over(), Way: []string{}, Theirs: []string{},
		Again: me.Again, MaxSteps: MaxSteps}
	if g.Mode == "linked" {
		v.Mode = "linked"
		o := g.Run[1-seat]
		v.Other = "climbs"
		if o.Done {
			v.Other = "done"
		} else if o.Gave {
			v.Other = "gave"
		}
		v.TheyAgain = o.Again
		if v.Over {
			v.Theirs = slices.Clone(o.Steps)
		}
	}
	if v.Over {
		v.Short, v.Way = g.Short, slices.Clone(g.Way)
		switch w := g.winner(); {
		case g.Mode != "linked" && me.Done, g.Mode == "linked" && w == seat:
			v.Result = "win"
		case g.Mode != "linked", w == 1-seat:
			v.Result = "loss"
		default:
			v.Result = "draw"
		}
	}
	return v
}

func okWord(lang string, n int, w string) bool {
	return utf8.RuneCountInString(w) == n && isStep(lang, n, w)
}

// CheckView checks a view from the game room before the screen draws it: strict shape, every word a word of
// the list, every count in range.
func CheckView(raw json.RawMessage) error {
	var v view
	if err := kit.Decode(raw, &v); err != nil {
		return err
	}
	bad := (v.Mode != "" && v.Mode != "linked") || (v.Lang != "de" && v.Lang != "en") || (v.Len != 4 && v.Len != 5) ||
		(v.Date != "" && !dateRx.MatchString(v.Date)) || len(v.Steps) > MaxSteps || len(v.Theirs) > MaxSteps ||
		len(v.Way) > maxSteps+1 || v.MaxSteps != MaxSteps || !isEnd(v.Lang, v.Len, v.Start) || !isEnd(v.Lang, v.Len, v.Goal) ||
		(v.Over && (v.Short < minSteps || v.Short > maxSteps || len(v.Way) != v.Short+1)) || (!v.Over && (v.Short != 0 || len(v.Way) > 0 || len(v.Theirs) > 0))
	switch v.Other {
	case "":
		bad = bad || v.Mode != ""
	case "climbs", "done", "gave":
		bad = bad || v.Mode != "linked"
	default:
		bad = true
	}
	switch v.Result {
	case "":
		bad = bad || v.Over
	case "win", "loss", "draw":
		bad = bad || !v.Over
	default:
		bad = true
	}
	for _, ws := range [][]string{v.Steps, v.Theirs, v.Way} {
		for _, w := range ws {
			bad = bad || !okWord(v.Lang, v.Len, w)
		}
	}
	if bad {
		return kit.Errorf("bad view")
	}
	return nil
}

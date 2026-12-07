package drawguess

import (
	"encoding/json"

	"gamespaper/games/pen"
	"gamespaper/kit"
)

// view is what one seat sees. The guesser's view holds the word only once the round is over.
type view struct {
	Mode       string      `json:"mode"`
	Own        bool        `json:"own"`
	Rounds     int         `json:"rounds"`
	Round      int         `json:"round"`
	Draw       bool        `json:"draw"`  // this seat draws this round
	Phase      string      `json:"phase"` // "" (no linked game), pick, draw, done, end
	Offer      []string    `json:"offer"` // the drawer's three words, in pick only
	Word       string      `json:"word"`  // the drawer's from draw on; the guesser's only from done on
	Letters    int         `json:"letters"`
	Pic        pen.Drawing `json:"pic"`
	Lines      int         `json:"lines"`
	MaxLines   int         `json:"maxLines"`
	Guesses    []string    `json:"guesses"` // the wrong guesses of this round
	MaxGuesses int         `json:"maxGuesses"`
	Hit        bool        `json:"hit"`
	Gave       string      `json:"gave"`   // "", "me" or "other": who gave up the round
	Score      [2]int      `json:"score"`  // mine, theirs
	Result     string      `json:"result"` // at the end: win, loss or draw
}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat > 1 {
		seat = 0
	}
	v := view{Mode: g.Mode, Own: g.Own, Rounds: g.Rounds, Round: g.Round, Phase: g.Phase, Offer: []string{},
		Pic: g.Pic.Copy(), Lines: g.Pic.Lines(), MaxLines: MaxLines, Guesses: append([]string{}, g.Guesses...),
		MaxGuesses: MaxGuesses, Hit: g.Hit, Score: [2]int{g.Score[seat], g.Score[1-seat]}}
	if g.Mode != "linked" {
		v.Phase, v.Score = "", [2]int{}
		return v
	}
	v.Draw = seat == g.Drawer
	switch g.Phase {
	case phPick:
		if v.Draw {
			v.Offer = append(v.Offer, g.Offer...)
		}
	case phDraw:
		v.Letters = len(g.Word)
		if v.Draw {
			v.Word = g.Word
		}
	case phDone, phEnd:
		v.Word, v.Letters = g.Word, len(g.Word)
	}
	if g.Gave >= 0 {
		v.Gave = "other"
		if g.Gave == seat {
			v.Gave = "me"
		}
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
	bad := (v.Mode != "linked" && v.Mode != "none") || v.Rounds < 2 || v.Rounds > 10 || v.Round < 0 ||
		v.Round > v.Rounds || v.Letters < 0 || v.Letters > maxWord || v.Lines < 0 || v.Lines > MaxLines ||
		v.MaxLines != MaxLines || v.MaxGuesses != MaxGuesses || len(v.Guesses) > MaxGuesses || len(v.Offer) > offers ||
		v.Score[0] < 0 || v.Score[1] < 0 || v.Score[0] > maxScore || v.Score[1] > maxScore ||
		(v.Word != "" && !plain(v.Word, maxWord)) || pen.Check(v.Pic, lim) != nil || v.Pic.Lines() != v.Lines
	switch v.Phase {
	case "", phPick, phDraw, phDone, phEnd:
	default:
		bad = true
	}
	switch v.Gave {
	case "", "me", "other":
	default:
		bad = true
	}
	switch v.Result {
	case "", "win", "loss", "draw":
	default:
		bad = true
	}
	for _, w := range append(append([]string{}, v.Guesses...), v.Offer...) {
		bad = bad || !plain(w, maxWord)
	}
	if bad {
		return kit.Errorf("bad view")
	}
	return nil
}

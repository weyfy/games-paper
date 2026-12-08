package codebreaker

import (
	"encoding/json"
	"strconv"
	"unicode/utf8"

	"gamespaper/kit"
)

// tryView is one try with its two counts.
type tryView struct {
	Guess string `json:"guess"`
	Exact int    `json:"exact"` // right colour in the right place
	Near  int    `json:"near"`  // right colour in the wrong place
}

// view is what one seat sees. A breaker's view holds the tries and answers only; the code shows once the
// round has ended.
type view struct {
	Mode      string    `json:"mode"`
	Level     int       `json:"level"`
	Role      string    `json:"role"`
	Phase     string    `json:"phase"` // make, wait (they hide), break, watch (they try), shown (a round ended), over
	Code      string    `json:"code"`  // my own code, or the code once the round ended; else ""
	Rows      []tryView `json:"rows"`
	Tries     int       `json:"tries"` // tries allowed
	Cracked   bool      `json:"cracked"`
	MyCode    bool      `json:"myCode"` // the round on screen: I hid the code
	Round     int       `json:"round"`
	Rounds    int       `json:"rounds"`
	Me        int       `json:"me"`
	They      int       `json:"they"`
	Result    string    `json:"result"`
	Again     bool      `json:"again"`
	TheyAgain bool      `json:"theyAgain"`
	Status    string    `json:"status"`
}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	other := 1 - seat
	sc := g.score()
	v := view{Mode: g.Mode, Level: g.Level, Role: g.Role, Tries: g.tries(), Rounds: g.Rounds, Me: sc[seat],
		They: sc[other], Rows: []tryView{}, Result: g.result(seat)}
	if g.Mode == "linked" {
		v.Again, v.TheyAgain = g.Again[seat], g.Again[other]
	}
	var r round
	ended := g.Now == nil
	if ended {
		r = g.Done[len(g.Done)-1]
		v.Round = len(g.Done)
	} else {
		r = *g.Now
		v.Round = len(g.Done) + 1
	}
	mine := r.Maker == seat
	v.MyCode, v.Cracked = mine, cracked(r)
	switch {
	case g.over():
		v.Phase = "over"
	case ended:
		v.Phase = "shown"
	case r.Code == "" && mine:
		v.Phase = "make"
	case r.Code == "":
		v.Phase = "wait"
	case mine:
		v.Phase = "watch"
	default:
		v.Phase = "break"
	}
	if ended || mine {
		v.Code = r.Code
	}
	for _, t := range r.Tries {
		e, n := answer(r.Code, t)
		v.Rows = append(v.Rows, tryView{t, e, n})
	}
	they := "They"
	if g.Mode == "tablet" {
		they = "The tablet"
	}
	left := v.Tries - len(v.Rows)
	switch v.Phase {
	case "make":
		v.Status = "Choose four pegs for them to find."
	case "wait":
		v.Status = "The other player hides a code. Wait a moment."
	case "break":
		v.Status = "Choose four pegs and tap Try. " + tries(left) + " left."
	case "watch":
		v.Status = they + " look for your code. " + tries(len(v.Rows)) + " so far."
		if g.Mode == "tablet" {
			v.Status = "The tablet looks for your code. " + tries(len(v.Rows)) + " so far."
		}
	case "shown", "over":
		switch {
		case v.Cracked && mine:
			v.Status = they + " found your code in " + inTries(len(v.Rows)) + "."
		case v.Cracked:
			v.Status = "You found the code in " + inTries(len(v.Rows)) + "."
		case mine:
			v.Status = they + " did not find your code."
		default:
			v.Status = "You did not find the code."
		}
		if g.Mode == "tablet" && v.Cracked && mine {
			v.Status = "The tablet found your code in " + inTries(len(v.Rows)) + "."
		}
	}
	return v
}

// tries says a number of tries in words that read well: "one try", "3 tries".
// inTries is the count inside a sentence: "in one try".
func inTries(n int) string {
	if n == 1 {
		return "one try"
	}
	return tries(n)
}

func tries(n int) string {
	switch n {
	case 0:
		return "No tries"
	case 1:
		return "One try"
	}
	return strconv.Itoa(n) + " tries"
}

// CheckView is the tablet's check of a view the game room sent (kit.Def.CheckView). The room may be hostile:
// the view must have the fixed shape, bounded sizes and only codes of four letters "A" to "F".
func CheckView(raw json.RawMessage) error {
	_, err := check(raw)
	return err
}

func check(raw json.RawMessage) (view, error) {
	var v view
	if err := kit.Decode(raw, &v); err != nil {
		return v, err
	}
	bad := kit.Errorf("bad view")
	if (v.Mode != "tablet" && v.Mode != "linked") || v.Level < 1 || v.Level > 3 {
		return v, bad
	}
	switch v.Role {
	case "", "break", "make":
	default:
		return v, bad
	}
	switch v.Phase {
	case "make", "wait", "break", "watch", "shown", "over":
	default:
		return v, bad
	}
	switch v.Result {
	case "", "win", "loss", "draw":
	default:
		return v, bad
	}
	if v.Rounds != 1 && v.Rounds != 2 && v.Rounds != 4 && v.Rounds != 6 || v.Round < 1 || v.Round > v.Rounds ||
		(v.Tries != maxTries && v.Tries != hardTry) || v.Rows == nil || len(v.Rows) > v.Tries ||
		v.Me < 0 || v.They < 0 || v.Me+v.They > v.Rounds*(maxTries+1) ||
		utf8.RuneCountInString(v.Status) > 200 || !utf8.ValidString(v.Status) {
		return v, bad
	}
	if v.Code != "" && !validCode(v.Code) {
		return v, bad
	}
	for _, t := range v.Rows {
		if !validCode(t.Guess) || t.Exact < 0 || t.Near < 0 || t.Exact+t.Near > pegs {
			return v, bad
		}
	}
	return v, nil
}

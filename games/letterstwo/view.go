package letterstwo

import (
	"encoding/json"
	"strings"
	"unicode/utf8"

	"gamespaper/games/wordlists"
	"gamespaper/kit"
)

// view is what one seat sees. A guesser's view holds the found letters only, never the word.
type view struct {
	Mode      string   `json:"mode"`
	Lang      string   `json:"lang"`
	Level     int      `json:"level"`
	Phase     string   `json:"phase"` // set, wait (they set), guess, watch (they guess), shown (a round ended), over
	Word      string   `json:"word"`  // my own word while they guess; the word for both once the round ended
	Slots     []string `json:"slots"` // a letter, or "" for one the guesser has not found
	Hidden    []bool   `json:"hidden"`
	Picked    []string `json:"picked"`
	Hits      []string `json:"hits"`
	Misses    int      `json:"misses"`
	Max       int      `json:"max"`
	Found     bool     `json:"found"` // the round on screen: the guesser found the word
	MySet     bool     `json:"mySet"` // the round on screen: I set the word
	Round     int      `json:"round"` // the round on screen, from 1
	Rounds    int      `json:"rounds"`
	Me        int      `json:"me"`
	They      int      `json:"they"`
	Result    string   `json:"result"` // win, loss or draw once the match is over
	Again     bool     `json:"again"`
	TheyAgain bool     `json:"theyAgain"`
	Alpha     string   `json:"alpha"`
	Status    string   `json:"status"`
}

func (g *state) View() any { return g.ViewFor(0) }

var count = [...]string{"No", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten"}

func (g *state) ViewFor(seat int) any {
	other := 1 - seat
	sc := g.score()
	v := view{Mode: g.Mode, Lang: g.Lang, Level: g.Level, Max: g.maxMisses(), Rounds: g.Rounds, Me: sc[seat],
		They: sc[other], Alpha: wordlists.Alphabet(g.Lang), Slots: []string{}, Hidden: []bool{}, Picked: []string{},
		Hits: []string{}}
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
	mine := r.Setter == seat
	v.MySet, v.Found, v.Misses = mine, found(r), misses(r)
	switch {
	case g.over():
		v.Phase = "over"
	case ended:
		v.Phase = "shown"
	case r.Word == "" && mine:
		v.Phase = "set"
	case r.Word == "":
		v.Phase = "wait"
	case mine:
		v.Phase = "watch"
	default:
		v.Phase = "guess"
	}
	open := ended || mine // the word may show
	if open {
		v.Word = r.Word
	}
	for _, c := range r.Picked {
		v.Picked = append(v.Picked, string(c))
		if strings.ContainsRune(r.Word, c) {
			v.Hits = append(v.Hits, string(c))
		}
	}
	for _, c := range r.Word {
		known := strings.ContainsRune(r.Picked, c)
		if known || open {
			v.Slots = append(v.Slots, string(c))
		} else {
			v.Slots = append(v.Slots, "")
		}
		v.Hidden = append(v.Hidden, !known)
	}
	if g.over() {
		switch {
		case v.Me > v.They:
			v.Result = "win"
		case v.Me < v.They:
			v.Result = "loss"
		default:
			v.Result = "draw"
		}
	}
	left := v.Max - v.Misses
	they, win := "They", " win"
	if g.Mode == "tablet" {
		they, win = "The tablet", " wins"
	}
	switch v.Phase {
	case "set":
		v.Status = "Type a word for them to find: 3 to 12 letters."
	case "wait":
		v.Status = "The other player types a word. Wait a moment."
	case "guess":
		v.Status = "Tap a letter. " + count[left] + " misses left."
		if left == 1 {
			v.Status = "Tap a letter. One miss left."
		}
	case "watch":
		v.Status = "They look for your word. " + count[v.Misses] + " misses so far."
		if v.Misses == 1 {
			v.Status = "They look for your word. One miss so far."
		}
	case "shown":
		if v.Found == mine {
			v.Status = they + win + " this round."
		} else {
			v.Status = "You win this round."
		}
	case "over":
		v.Status = "The match is over."
	}
	return v
}

// CheckView is the tablet's check of a view the game room sent (kit.Def.CheckView). The room may be hostile:
// the view must have the fixed shape, bounded sizes and only letters of its language.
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
	if (v.Mode != "tablet" && v.Mode != "linked") || (v.Lang != "de" && v.Lang != "en") || v.Level < 1 || v.Level > 3 {
		return v, bad
	}
	switch v.Phase {
	case "set", "wait", "guess", "watch", "shown", "over":
	default:
		return v, bad
	}
	switch v.Result {
	case "", "win", "loss", "draw":
	default:
		return v, bad
	}
	alpha := wordlists.Alphabet(v.Lang)
	letter := func(s string) bool { return utf8.RuneCountInString(s) == 1 && strings.Contains(alpha, s) }
	if v.Rounds != 2 && v.Rounds != 4 && v.Rounds != 6 || v.Round < 1 || v.Round > v.Rounds ||
		v.Me < 0 || v.They < 0 || v.Me+v.They > v.Rounds || v.Max < 1 || v.Max > 10 || v.Misses < 0 || v.Misses > v.Max ||
		len(v.Slots) > maxLen || len(v.Hidden) != len(v.Slots) || len(v.Picked) > maxPicked || len(v.Hits) > len(v.Picked) ||
		utf8.RuneCountInString(v.Word) > maxLen || len(v.Alpha) > 200 || utf8.RuneCountInString(v.Status) > 200 || !utf8.ValidString(v.Status) {
		return v, bad
	}
	if v.Word != "" && !wordlists.Valid(v.Lang, v.Word) {
		return v, bad
	}
	for _, s := range v.Slots {
		if s != "" && !letter(s) {
			return v, bad
		}
	}
	seen := map[string]bool{}
	for _, s := range v.Picked {
		if !letter(s) || seen[s] {
			return v, bad
		}
		seen[s] = true
	}
	for _, s := range v.Hits {
		if !seen[s] {
			return v, bad
		}
	}
	if v.Alpha != alpha {
		return v, bad
	}
	return v, nil
}

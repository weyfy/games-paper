// Package wordsteps is Word steps: the word ladder (Lewis Carroll's "Doublets", 1879). Change one letter a step
// from the start word to the goal word; every step must be a word. German or English, four or five letters.
// Alone the end shows your count and the count of the tablet's way. On two tablets both climb the same ladder at the
// same time; the fewer steps win, not the faster hand, and a seat sees the other's steps only when both ended.
package wordsteps

import (
	_ "embed"
	"encoding/json"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "wordsteps", Title: "Word steps",
		Blurb: "Change one letter a step, from the start word to the goal.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

//go:embed rules.md
var Rules string

// MaxSteps is the longest ladder a player may write: a seat can not fill the room with words.
const MaxSteps = 20

const dateFmt = "2006-01-02"

var dateRx = regexp.MustCompile(`^20[0-9]{2}-[01][0-9]-[0-3][0-9]$`)

// now is the tablet's clock; tests set it.
var now = time.Now

// run is one seat's ladder.
type run struct {
	Steps []string `json:"steps"` // the words after the start word
	Done  bool     `json:"done"`  // the last step is the goal
	Gave  bool     `json:"gave"`
	Again bool     `json:"again"` // asks for the next ladder (two tablets)
}

func (r run) ended() bool { return r.Done || r.Gave }

type state struct {
	Mode  string   `json:"mode"` // "alone" or "linked"
	Lang  string   `json:"lang"`
	Len   int      `json:"len"`
	Date  string   `json:"date"` // today's ladder: its date; "" for a free ladder
	Start string   `json:"start"`
	Goal  string   `json:"goal"`
	Short int      `json:"short"` // steps of the shortest way
	Way   []string `json:"way"`   // one shortest way, start and goal included
	Run   [2]run   `json:"run"`
	Games int      `json:"games"` // ladders played in this match
	rnd   *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Mode  string `json:"mode"`
		Lang  string `json:"lang"`
		Len   int    `json:"len"`
		Today bool   `json:"today"`
	}{Mode: "alone", Lang: "de", Len: 5}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if (o.Mode != "alone" && o.Mode != "linked") || (o.Lang != "de" && o.Lang != "en") || (o.Len != 4 && o.Len != 5) {
		return nil, kit.Errorf("bad settings")
	}
	g := &state{Mode: o.Mode, Lang: o.Lang, Len: o.Len, rnd: rnd}
	if err := g.begin(o.Today); err != nil {
		return nil, err
	}
	return g, nil
}

// begin sets up a new ladder: today's or a free one.
func (g *state) begin(today bool) error {
	k := g.rnd.Uint64()
	g.Date = ""
	if today {
		g.Date = now().Format(dateFmt)
		k = Daily(g.Lang, g.Len, g.Date)
	}
	l, ok := Pick(g.Lang, g.Len, k)
	if !ok {
		return kit.Errorf("no ladder found")
	}
	g.Start, g.Goal, g.Short, g.Way = l.Start, l.Goal, l.Short, l.Way
	g.Run = [2]run{{Steps: []string{}}, {Steps: []string{}}}
	return nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	bad := (g.Mode != "alone" && g.Mode != "linked") || (g.Lang != "de" && g.Lang != "en") || (g.Len != 4 && g.Len != 5) ||
		(g.Date != "" && !dateRx.MatchString(g.Date)) || g.Games < 0 || g.Games > 1_000_000 ||
		g.Short < minSteps || g.Short > maxSteps || g.Start == g.Goal ||
		!isEnd(g.Lang, g.Len, g.Start) || !isEnd(g.Lang, g.Len, g.Goal)
	for s := range g.Run {
		r := &g.Run[s]
		if r.Steps == nil {
			r.Steps = []string{}
		}
		bad = bad || len(r.Steps) > MaxSteps || (r.Done && r.Gave) || (s == 1 && g.Mode == "alone" && (len(r.Steps) > 0 || r.ended() || r.Again))
		last := g.Start
		for i, w := range r.Steps {
			if bad || !isStep(g.Lang, g.Len, w) || !oneApart(last, w) || w == g.Start ||
				slices.Contains(r.Steps[:i], w) || (w == g.Goal && i != len(r.Steps)-1) {
				bad = true
				break
			}
			last = w
		}
		bad = bad || r.Done != (last == g.Goal) || (r.Again && !g.over())
	}
	// The way is checked step by step; a search for the shortest way would cost too much on every load.
	bad = bad || len(g.Way) != g.Short+1 || g.Way[0] != g.Start || g.Way[len(g.Way)-1] != g.Goal
	for i := 1; !bad && i < len(g.Way); i++ {
		bad = !isStep(g.Lang, g.Len, g.Way[i]) || !oneApart(g.Way[i-1], g.Way[i])
	}
	if bad {
		return nil, kit.Errorf("bad save")
	}
	g.rnd = kit.Rand(uint64(g.Games), uint64(time.Now().UnixNano()))
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func (g *state) Seats() int {
	if g.Mode == "linked" {
		return 2
	}
	return 1
}

// over: every seat ended its ladder.
func (g *state) over() bool {
	for s := 0; s < g.Seats(); s++ {
		if !g.Run[s].ended() {
			return false
		}
	}
	return true
}

// count is a seat's steps for the result: a ladder given up counts as none.
func (g *state) winner() int {
	a, b := g.Run[0], g.Run[1]
	switch {
	case a.Done && b.Done:
		return kit.Lead(len(b.Steps), len(a.Steps)) // fewer steps lead
	case a.Done:
		return 0
	case b.Done:
		return 1
	}
	return -1
}

// Outcome tells the room whether the ladder is over and who won it (kit.Ender).
func (g *state) Outcome() (bool, int) {
	if g.Mode != "linked" || !g.over() {
		return false, -1
	}
	return true, g.winner()
}

func (g *state) Act(raw json.RawMessage) error { return g.ActFor(0, raw) }

func (g *state) ActFor(seat int, raw json.RawMessage) error {
	if seat < 0 || seat >= g.Seats() {
		return kit.Errorf("no such seat")
	}
	var a struct {
		Word   *string `json:"word"`
		Back   bool    `json:"back"`
		GiveUp bool    `json:"giveUp"`
		Again  bool    `json:"again"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return kit.Errorf("unknown action")
	}
	n := 0
	for _, set := range []bool{a.Word != nil, a.Back, a.GiveUp, a.Again} {
		if set {
			n++
		}
	}
	if n != 1 {
		return kit.Errorf("unknown action")
	}
	r := &g.Run[seat]
	if a.Again {
		if !g.over() {
			return kit.Errorf("the ladder is not over")
		}
		if r.Again {
			return kit.Errorf("you asked already")
		}
		r.Again = true
		if g.Mode == "linked" && !(g.Run[0].Again && g.Run[1].Again) {
			return nil
		}
		g.Games = min(g.Games+1, 1_000_000)
		return g.begin(false)
	}
	if r.ended() {
		return kit.Errorf("your ladder is over")
	}
	switch {
	case a.Back:
		if len(r.Steps) == 0 {
			return kit.Errorf("nothing to take back")
		}
		r.Steps = r.Steps[:len(r.Steps)-1]
	case a.GiveUp:
		r.Gave = true
	default:
		w := strings.ToLower(*a.Word)
		if utf8.RuneCountInString(w) != g.Len {
			return kit.Errorf("a word has %d letters", g.Len)
		}
		last := g.Start
		if len(r.Steps) > 0 {
			last = r.Steps[len(r.Steps)-1]
		}
		if !oneApart(last, w) {
			return kit.Errorf("change one letter")
		}
		if !isStep(g.Lang, g.Len, w) {
			return kit.Errorf("not in the word list")
		}
		if w == g.Start || slices.Contains(r.Steps, w) {
			return kit.Errorf("that word is on your ladder")
		}
		if len(r.Steps) >= MaxSteps {
			return kit.Errorf("twenty steps: take one back")
		}
		r.Steps = append(r.Steps, w)
		r.Done = w == g.Goal
	}
	return nil
}

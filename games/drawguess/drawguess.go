// Package drawguess is Draw and guess for two tablets: one player draws a word with the pen, the other sees
// each stroke arrive and guesses the word on the on-screen letters. Then the roles swap. The game runs in the
// game room (room/), which gives each seat its own view: the guesser's view never holds the word before the
// round ends. Against the tablet the game makes no sense (the tablet can not guess a drawing), so on one
// tablet alone the game only waits for a linked game ("none" mode).
package drawguess

import (
	_ "embed"
	"encoding/json"
	"math/rand/v2"
	"strings"
	"time"

	"gamespaper/games/pen"
	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "drawguess", Title: "Draw and guess",
		Blurb: "One draws a word with the pen, the other guesses it. Two tablets.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablets}}
}

//go:embed rules.md
var Rules string

//go:embed words.txt
var wordFile string

// Words is the built-in list: common nouns one can draw.
var Words = readWords(wordFile)

func readWords(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(l)
		if l != "" && !strings.HasPrefix(l, "#") && plain(l, maxWord) {
			out = append(out, l)
		}
	}
	return out
}

// Limits of a round and of a drawing.
const (
	Grid       = 1000 // the drawing is Grid x Grid
	MaxGuesses = 6
	MaxLines   = 40 // lines a drawer may draw in one round
	maxPieces  = 400
	maxTotal   = 4000
	minWord    = 2
	maxWord    = 16
	offers     = 3
	drawerWins = 3 // the drawer's points for a drawing that was guessed
	maxUsed    = 250
	maxScore   = 1_000_000
)

var lim = pen.Limits{W: Grid, H: Grid, MaxPieces: maxPieces, MaxTotal: maxTotal}

// Phases of a round.
const (
	phPick = "pick" // the drawer chooses or types a word
	phDraw = "draw" // the drawer draws, the guesser guesses
	phDone = "done" // the round is over: both see the word
	phEnd  = "end"  // the match is over
)

type state struct {
	Mode    string      `json:"mode"` // "linked" in the room; "none" on one tablet alone
	Own     bool        `json:"own"`  // house rule: the drawer types an own word
	Rounds  int         `json:"rounds"`
	Round   int         `json:"round"` // 1..Rounds
	First   int         `json:"first"` // the seat that draws in round 1
	Drawer  int         `json:"drawer"`
	Phase   string      `json:"phase"`
	Offer   []string    `json:"offer"`
	Word    string      `json:"word"`
	Pic     pen.Drawing `json:"pic"`
	Guesses []string    `json:"guesses"` // wrong guesses of this round
	Hit     bool        `json:"hit"`     // the round ended on the right word
	Gave    int         `json:"gave"`    // the seat that gave up, or -1
	Score   [2]int      `json:"score"`
	Used    []int       `json:"used"` // list words offered in this match and the ones before
	rnd     *rand.Rand
}

// plain: lowercase letters a to z only, 1 to max of them.
func plain(s string, max int) bool {
	if len(s) < 1 || len(s) > max {
		return false
	}
	for _, c := range s {
		if c < 'a' || c > 'z' {
			return false
		}
	}
	return true
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Mode   string `json:"mode"`
		Own    bool   `json:"own"`
		Rounds int    `json:"rounds"`
	}{Mode: "none", Rounds: 6}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Mode: o.Mode, Own: o.Own, Rounds: o.Rounds, rnd: rnd, Gave: -1, Used: []int{}}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	if g.Mode == "linked" {
		g.First = rnd.IntN(2)
		g.start(1)
	} else {
		g.Pic, g.Offer, g.Guesses = pen.Empty(0), []string{}, []string{}
	}
	return g, nil
}

func (g *state) checkSettings() error {
	if (g.Mode != "linked" && g.Mode != "none") || g.Rounds < 2 || g.Rounds > 10 || g.Rounds%2 != 0 {
		return kit.Errorf("bad settings")
	}
	return nil
}

// start begins round r: the drawer swaps every round.
func (g *state) start(r int) {
	g.Round = r
	g.Drawer = (g.First + r - 1) % 2
	g.Phase, g.Word, g.Hit, g.Gave = phPick, "", false, -1
	g.Guesses = []string{}
	g.Pic = pen.Drawing{Rev: g.Pic.Rev + 1, Strokes: []pen.Stroke{}}
	if g.Pic.Rev > pen.MaxRev {
		g.Pic.Rev = 0
	}
	g.Offer = []string{}
	if !g.Own {
		if len(g.Used) > maxUsed {
			g.Used = []int{}
		}
		for len(g.Offer) < offers {
			i := g.rnd.IntN(len(Words))
			used := false
			for _, u := range g.Used {
				used = used || u == i
			}
			if !used {
				g.Used = append(g.Used, i)
				g.Offer = append(g.Offer, Words[i])
			}
		}
	}
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	if g.Guesses == nil {
		g.Guesses = []string{}
	}
	if g.Offer == nil {
		g.Offer = []string{}
	}
	if g.Used == nil {
		g.Used = []int{}
	}
	if g.Pic.Strokes == nil {
		g.Pic.Strokes = []pen.Stroke{}
	}
	bad := g.First < 0 || g.First > 1 || g.Drawer < 0 || g.Drawer > 1 || g.Gave < -1 || g.Gave > 1 ||
		len(g.Guesses) > MaxGuesses || len(g.Offer) > offers || len(g.Used) > maxUsed+offers ||
		g.Score[0] < 0 || g.Score[1] < 0 || g.Score[0] > maxScore || g.Score[1] > maxScore ||
		(g.Word != "" && !plain(g.Word, maxWord)) || pen.Check(g.Pic, lim) != nil || g.Pic.Lines() > MaxLines
	for _, w := range append(append([]string{}, g.Guesses...), g.Offer...) {
		bad = bad || !plain(w, maxWord)
	}
	for _, u := range g.Used {
		bad = bad || u < 0 || u >= len(Words)
	}
	if g.Mode == "none" {
		bad = bad || g.Phase != "" || g.Round != 0
	} else {
		switch g.Phase {
		case phPick:
			bad = bad || g.Word != "" || len(g.Pic.Strokes) > 0
		case phDraw:
			bad = bad || len(g.Word) < minWord || len(g.Guesses) >= MaxGuesses // the last wrong guess ends the round
		case phDone:
			bad = bad || len(g.Word) < minWord
		case phEnd:
		default:
			bad = true
		}
		bad = bad || g.Round < 1 || g.Round > g.Rounds || g.Drawer != (g.First+g.Round-1)%2
	}
	if bad {
		return nil, kit.Errorf("bad save")
	}
	g.rnd = kit.Rand(uint64(len(g.Used)), uint64(time.Now().UnixNano()))
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// FirstSeat is the seat that draws in the first round (kit.Starter).
func (g *state) FirstSeat() int { return g.First }

// Outcome tells the room whether the match is over and who won it (kit.Ender).
func (g *state) Outcome() (bool, int) { return g.Phase == phEnd, kit.Lead(g.Score[0], g.Score[1]) }

func (g *state) Seats() int {
	if g.Mode == "linked" {
		return 2
	}
	return 1
}

func (g *state) Act(raw json.RawMessage) error { return g.ActFor(0, raw) }

func (g *state) ActFor(seat int, raw json.RawMessage) error {
	if seat < 0 || seat >= g.Seats() {
		return kit.Errorf("no such seat")
	}
	var a struct {
		Pick   *int        `json:"pick"`
		Word   *string     `json:"word"`
		Stroke *pen.Stroke `json:"stroke"`
		Undo   bool        `json:"undo"`
		Guess  *string     `json:"guess"`
		GiveUp bool        `json:"giveUp"`
		Next   bool        `json:"next"`
		Again  bool        `json:"again"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return kit.Errorf("unknown action")
	}
	count := 0
	for _, set := range []bool{a.Pick != nil, a.Word != nil, a.Stroke != nil, a.Undo, a.Guess != nil, a.GiveUp, a.Next, a.Again} {
		if set {
			count++
		}
	}
	if count != 1 {
		return kit.Errorf("unknown action")
	}
	if g.Mode != "linked" {
		return kit.Errorf("draw and guess needs two tablets: tap New")
	}
	drawer := seat == g.Drawer
	switch {
	case a.Pick != nil || a.Word != nil:
		if g.Phase != phPick {
			return kit.Errorf("the word is chosen")
		}
		if !drawer {
			return kit.Errorf("the other player chooses the word")
		}
		if a.Pick != nil {
			if g.Own || *a.Pick < 0 || *a.Pick >= len(g.Offer) {
				return kit.Errorf("no such word")
			}
			g.Word = g.Offer[*a.Pick]
		} else {
			w := strings.ToLower(*a.Word)
			if !g.Own {
				return kit.Errorf("choose one of the words")
			}
			if len(w) < minWord || !plain(w, maxWord) {
				return kit.Errorf("a word has 2 to 16 letters")
			}
			g.Word = w
		}
		g.Phase = phDraw
	case a.Stroke != nil || a.Undo:
		if g.Phase != phDraw {
			return kit.Errorf("no drawing now")
		}
		if !drawer {
			return kit.Errorf("the other player draws this round")
		}
		if a.Undo {
			if !g.Pic.Undo() {
				return kit.Errorf("nothing to take back")
			}
			return nil
		}
		s := *a.Stroke
		if !s.J && g.Pic.Lines() >= MaxLines {
			return kit.Errorf("all 40 lines are drawn")
		}
		return g.Pic.Add(s, lim)
	case a.Guess != nil:
		if g.Phase != phDraw {
			return kit.Errorf("no guessing now")
		}
		if drawer {
			return kit.Errorf("the other player guesses")
		}
		w := strings.ToLower(*a.Guess)
		if !plain(w, maxWord) {
			return kit.Errorf("type a word of letters")
		}
		if len(g.Pic.Strokes) == 0 {
			return kit.Errorf("wait for the first line")
		}
		if w == g.Word {
			g.Hit = true
			g.Score[seat] = min(maxScore, g.Score[seat]+MaxGuesses-len(g.Guesses))
			g.Score[g.Drawer] = min(maxScore, g.Score[g.Drawer]+drawerWins)
			g.Phase = phDone
			return nil
		}
		for _, x := range g.Guesses {
			if x == w {
				return kit.Errorf("you guessed that already")
			}
		}
		g.Guesses = append(g.Guesses, w)
		if len(g.Guesses) >= MaxGuesses {
			g.Phase = phDone
		}
	case a.GiveUp:
		if g.Phase != phDraw && g.Phase != phPick {
			return kit.Errorf("the round is over")
		}
		if g.Phase == phPick { // nothing drawn yet: a new set of words for the same drawer
			if !drawer || g.Own {
				return kit.Errorf("the other player chooses the word")
			}
			g.start(g.Round)
			return nil
		}
		g.Gave, g.Phase = seat, phDone
	case a.Next:
		if g.Phase != phDone {
			return kit.Errorf("the round is not over")
		}
		if g.Round >= g.Rounds {
			g.Phase = phEnd
		} else {
			g.start(g.Round + 1)
		}
	case a.Again:
		if g.Phase != phEnd {
			return kit.Errorf("the match is not over")
		}
		g.Score = [2]int{}
		g.First = 1 - g.First
		g.start(1)
	}
	return nil
}

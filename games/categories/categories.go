// Package categories is Categories: the room draws a letter, and each player handwrites a word with that
// letter in five boxes, one box per category. One player may stop the round; the other then has a few more
// pen lines. Then both tablets show both answers side by side, and each player marks the other's answers
// right or wrong: 10 points for a right answer. The handwriting stays pen strokes (games/pen): nothing reads
// it, the players judge it.
//
// Two ways to play. Linked, the game runs in the game room (room/), which gives each seat its own view: a
// seat never sees the other's strokes before the round is over. Against the tablet, the tablet writes typed
// answers from its lists (answers.txt) and calls stop after a number of the player's pen lines; the player
// marks their own handwriting, as the tablet can not read it. There is no game for two people on one tablet:
// both answers are secret until the round ends.
package categories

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
	return kit.Def{ID: "categories", Title: "Categories",
		Blurb: "Five words on one letter. Against the tablet or two tablets.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

//go:embed rules.md
var Rules string

//go:embed answers.txt
var answerFile string

// Category is one category with the tablet's answers.
type Category struct {
	Name    string
	Answers []string
}

// Cats is the pool of categories; a match uses Boxes of them.
var Cats = readCats(answerFile)

func readCats(s string) []Category {
	var out []Category
	for _, l := range strings.Split(s, "\n") {
		name, words, ok := strings.Cut(strings.TrimSpace(l), ":")
		if !ok || strings.HasPrefix(name, "#") {
			continue
		}
		c := Category{Name: strings.TrimSpace(name)}
		for _, w := range strings.Fields(words) {
			if plain(w, maxWord) {
				c.Answers = append(c.Answers, w)
			}
		}
		out = append(out, c)
	}
	return out
}

// Limits of a round and of an answer box.
const (
	Boxes    = 5
	BoxW     = 1000 // an answer box is BoxW x BoxH on the grid
	BoxH     = 200
	MaxLines = 40 // lines in one box
	Grace    = 15 // pen lines (and undos, clears) the other player still has after a stop
	Right    = 10 // points for a right answer
	// A box with at most this many lines starts as wrong when the judging begins: a stray line is no answer.
	// The judge can still tap it to right.
	strayLines = 2
	Letters    = "ABCDEFGHIJKLMNOPRSTW"
	maxPieces  = 100 // pieces in one box
	maxTotal   = 800 // points in one box
	maxWord    = 16
	maxScore   = 1_000_000
	maxCount   = 1_000_000 // lines a seat drew in a round (only a counter)
	levels     = 3
)

var lim = pen.Limits{W: BoxW, H: BoxH, MaxPieces: maxPieces, MaxTotal: maxTotal}

// The tablet at each level: how many boxes it fills (when its lists have a word) and after how many of the
// player's pen lines it calls stop.
var (
	tabletFills = [levels + 1]int{0, 3, 4, 5}
	tabletStops = [levels + 1]int{0, 90, 65, 45}
)

// Phases of a round.
const (
	phWrite = "write" // both write
	phMark  = "mark"  // both see both answers and mark the other's
	phDone  = "done"  // the round is scored
	phEnd   = "end"   // the match is over
)

type state struct {
	Mode    string                `json:"mode"`  // "tablet" or "linked"
	Level   int                   `json:"level"` // the tablet's level, 1..3
	Rounds  int                   `json:"rounds"`
	Round   int                   `json:"round"`   // 1..Rounds
	Cats    []int                 `json:"cats"`    // the match's categories, indexes into Cats
	Letter  string                `json:"letter"`  // this round's letter
	Used    string                `json:"used"`    // letters of this match so far
	Phase   string                `json:"phase"`   // write, mark, done, end
	Box     [2][Boxes]pen.Drawing `json:"box"`     // each seat's handwriting
	Lines   [2]int                `json:"lines"`   // pen lines each seat drew this round
	Stopped int                   `json:"stopped"` // the seat that stopped, 1 for the tablet; -1 none
	Grace   int                   `json:"grace"`   // lines the other seat still has after a stop
	Tab     [Boxes]string         `json:"tab"`     // the tablet's answers ("" for none)
	Marks   [2][Boxes]bool        `json:"marks"`   // Marks[s][b]: seat s's answer in box b is right
	Done    [2]bool               `json:"done"`    // the seat has finished marking
	Points  [2]int                `json:"points"`  // this round
	Score   [2]int                `json:"score"`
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
		Level  int    `json:"level"`
		Rounds int    `json:"rounds"`
	}{Mode: "tablet", Level: 2, Rounds: 3}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Mode: o.Mode, Level: o.Level, Rounds: o.Rounds, rnd: rnd}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	g.match()
	return g, nil
}

func (g *state) checkSettings() error {
	if (g.Mode != "tablet" && g.Mode != "linked") || g.Level < 1 || g.Level > levels || g.Rounds < 1 || g.Rounds > 10 {
		return kit.Errorf("bad settings")
	}
	return nil
}

// match starts a new match: new categories, no letters used, round 1.
func (g *state) match() {
	g.Cats = g.rnd.Perm(len(Cats))[:Boxes]
	g.Used, g.Score = "", [2]int{}
	g.start(1)
}

// start begins round r with a letter not used in this match.
func (g *state) start(r int) {
	g.Round, g.Phase = r, phWrite
	free := []byte{}
	for i := 0; i < len(Letters); i++ {
		if !strings.ContainsRune(g.Used, rune(Letters[i])) {
			free = append(free, Letters[i])
		}
	}
	if len(free) == 0 { // more rounds than letters can not happen (Rounds <= 10); start the list again
		g.Used, free = "", []byte(Letters)
	}
	g.Letter = string(free[g.rnd.IntN(len(free))])
	g.Used += g.Letter
	for s := range 2 {
		for b := range Boxes {
			rev := g.Box[s][b].Rev + 1
			if rev > pen.MaxRev {
				rev = 0
			}
			g.Box[s][b] = pen.Empty(rev)
		}
	}
	g.Lines, g.Stopped, g.Grace = [2]int{}, -1, 0
	g.Marks, g.Done, g.Points, g.Tab = [2][Boxes]bool{}, [2]bool{}, [2]int{}, [Boxes]string{}
	if g.Mode == "tablet" {
		g.tabletWrites()
	}
}

// tabletWrites chooses the tablet's answers at the start of a round: a word with the letter in as many boxes
// as its level fills, where its lists have one.
func (g *state) tabletWrites() {
	l := strings.ToLower(g.Letter)
	order := g.rnd.Perm(Boxes)
	filled := 0
	for _, b := range order {
		if filled >= tabletFills[g.Level] {
			break
		}
		var fit []string
		for _, w := range Cats[g.Cats[b]].Answers {
			if strings.HasPrefix(w, l) {
				fit = append(fit, w)
			}
		}
		if len(fit) > 0 {
			g.Tab[b] = fit[g.rnd.IntN(len(fit))]
			filled++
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
	bad := len(g.Cats) != Boxes || len(g.Letter) != 1 || !strings.Contains(Letters, g.Letter) ||
		len(g.Used) < 1 || len(g.Used) > len(Letters) || !strings.Contains(g.Used, g.Letter) ||
		g.Round < 1 || g.Round > g.Rounds || g.Stopped < -1 || g.Stopped > 1 || g.Grace < 0 || g.Grace > Grace
	seen := map[int]bool{}
	for _, c := range g.Cats {
		bad = bad || c < 0 || c >= len(Cats) || seen[c]
		seen[c] = true
	}
	for i := 0; i < len(g.Used); i++ {
		bad = bad || !strings.ContainsRune(Letters, rune(g.Used[i])) || strings.Count(g.Used, g.Used[i:i+1]) != 1
	}
	for s := range 2 {
		bad = bad || g.Lines[s] < 0 || g.Lines[s] > maxCount || g.Points[s] < 0 || g.Points[s] > Boxes*Right ||
			g.Score[s] < 0 || g.Score[s] > maxScore
		for b := range Boxes {
			if g.Box[s][b].Strokes == nil {
				g.Box[s][b].Strokes = []pen.Stroke{}
			}
			bad = bad || pen.Check(g.Box[s][b], lim) != nil || g.Box[s][b].Lines() > MaxLines
			bad = bad || (g.Marks[s][b] && len(g.Box[s][b].Strokes) == 0 && (s == 0 || g.Mode == "linked"))
		}
	}
	for b, w := range g.Tab {
		bad = bad || (w != "" && (g.Mode != "tablet" || !plain(w, maxWord) || !strings.HasPrefix(w, strings.ToLower(g.Letter)))) ||
			(g.Mode == "tablet" && g.Phase != phWrite && g.Marks[1][b] != (w != ""))
	}
	if g.Mode == "tablet" {
		for b := range Boxes {
			bad = bad || len(g.Box[1][b].Strokes) > 0
		}
		bad = bad || g.Lines[1] != 0 || g.Stopped == 0 && g.Phase == phWrite
	}
	switch g.Phase {
	case phWrite:
		bad = bad || g.Done != [2]bool{} || g.Points != [2]int{} || g.Marks != [2][Boxes]bool{} || (g.Stopped < 0 && g.Grace != 0)
	case phMark, phDone, phEnd:
	default:
		bad = true
	}
	if bad {
		return nil, kit.Errorf("bad save")
	}
	g.rnd = kit.Rand(uint64(len(g.Used)), uint64(time.Now().UnixNano()))
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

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
		Box    *int        `json:"box"`
		Stroke *pen.Stroke `json:"stroke"`
		Undo   bool        `json:"undo"`
		Clear  bool        `json:"clear"`
		Stop   bool        `json:"stop"`
		Judge  *int        `json:"mark"`
		Right  *bool       `json:"right"`
		Done   bool        `json:"done"`
		Next   bool        `json:"next"`
		Again  bool        `json:"again"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return kit.Errorf("unknown action")
	}
	count := 0
	for _, set := range []bool{a.Stroke != nil, a.Undo, a.Clear, a.Stop, a.Judge != nil, a.Done, a.Next, a.Again} {
		if set {
			count++
		}
	}
	inBox := a.Stroke != nil || a.Undo || a.Clear
	if count != 1 || inBox != (a.Box != nil) || (a.Judge != nil) != (a.Right != nil) {
		return kit.Errorf("unknown action")
	}
	switch {
	case inBox:
		return g.write(seat, *a.Box, a.Stroke, a.Undo)
	case a.Stop:
		return g.stop(seat)
	case a.Judge != nil:
		if g.Phase != phMark {
			return kit.Errorf("no marking now")
		}
		if g.Done[seat] {
			return kit.Errorf("your marks are in")
		}
		b := *a.Judge
		if b < 0 || b >= Boxes {
			return kit.Errorf("no such box")
		}
		whose := 1 - seat // linked: the other's answers; against the tablet: the player's own
		if g.Mode == "tablet" {
			whose = 0
		}
		if *a.Right && len(g.Box[whose][b].Strokes) == 0 {
			return kit.Errorf("an empty box is never right")
		}
		g.Marks[whose][b] = *a.Right
	case a.Done:
		if g.Phase != phMark {
			return kit.Errorf("no marking now")
		}
		g.Done[seat] = true
		if g.Mode == "tablet" || g.Done[1-seat] {
			g.score()
		}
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
		g.match()
	}
	return nil
}

// write takes a piece of a line, an undo or a clear in one box.
func (g *state) write(seat, b int, s *pen.Stroke, undo bool) error {
	if g.Phase != phWrite {
		return kit.Errorf("the round is over")
	}
	if b < 0 || b >= Boxes {
		return kit.Errorf("no such box")
	}
	if g.Stopped == seat {
		return kit.Errorf("you stopped the round")
	}
	d := &g.Box[seat][b]
	counts := s == nil || !s.J // a new line, an undo or a clear; the later pieces of a line are free
	if counts && g.Stopped >= 0 && g.Grace <= 0 {
		return kit.Errorf("no lines left: tap Done")
	}
	switch {
	case s != nil:
		if !s.J && d.Lines() >= MaxLines {
			return kit.Errorf("this box is full")
		}
		if s.J && (len(d.Strokes) == 0) {
			return kit.Errorf("bad stroke")
		}
		if err := d.Add(*s, lim); err != nil {
			return err
		}
	case undo:
		if !d.Undo() {
			return kit.Errorf("nothing to take back")
		}
	default:
		if len(d.Strokes) == 0 {
			return kit.Errorf("the box is empty")
		}
		d.Clear()
	}
	if !counts {
		return nil
	}
	if g.Lines[seat] < maxCount {
		g.Lines[seat]++
	}
	if g.Stopped >= 0 {
		g.Grace--
	} else if g.Mode == "tablet" && g.Lines[0] >= tabletStops[g.Level] {
		g.Stopped, g.Grace = 1, Grace // the tablet calls stop
	}
	return nil
}

// stop: the first stop starts the other's grace; a stop of the other player (Done) ends the writing.
func (g *state) stop(seat int) error {
	if g.Phase != phWrite {
		return kit.Errorf("the round is over")
	}
	switch {
	case g.Stopped == seat:
		return kit.Errorf("you stopped the round")
	case g.Stopped >= 0 || g.Mode == "tablet":
		g.mark()
	default:
		g.Stopped, g.Grace = seat, Grace
	}
	return nil
}

// mark ends the writing: every filled box starts as right; the players change what is wrong.
func (g *state) mark() {
	g.Phase, g.Grace = phMark, 0
	for s := range 2 {
		for b := range Boxes {
			g.Marks[s][b] = len(g.Box[s][b].Strokes) > strayLines // one or two lines start as wrong (O8)
		}
	}
	if g.Mode == "tablet" {
		for b := range Boxes {
			g.Marks[1][b] = g.Tab[b] != ""
		}
	}
}

func (g *state) score() {
	for s := range 2 {
		g.Points[s] = 0
		for b := range Boxes {
			if g.Marks[s][b] {
				g.Points[s] += Right
			}
		}
		g.Score[s] = min(maxScore, g.Score[s]+g.Points[s])
	}
	g.Phase = phDone
}

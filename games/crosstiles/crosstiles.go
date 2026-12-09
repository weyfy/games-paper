// Package crosstiles is Crossword tiles, an own word game with tiles for two. Each player holds a rack of eight
// letter tiles that the other does not see. In turn they lay words on a 13 by 13 board so that every row and
// column of two or more touching tiles reads a word of the game's word list (German or English). Letters score
// by how rare they are in that list; a letter square doubles a letter, a word square doubles a word, and a plus
// square adds five points to its word. Two own rules: a move of five or more tiles earns a bonus that grows
// steeply with each tile, and every word of a move beyond the first earns two points more. Once the bag is
// empty each player has two more turns; tiles left on a rack cost their points.
//
// Three ways to play: against the tablet (three levels), two people on one tablet (a cover page hides the rack
// between turns), or two tablets through the game room (kit.Seated), where each tablet sees only its own rack.
// rules.go holds the rule table and the board; tables.go the tiles; gen.go the search; ai.go the tablet seat.
package crosstiles

import (
	"encoding/json"
	"math/rand/v2"
	"slices"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "crosstiles", Title: "Crossword tiles",
		Blurb: "Lay words from your hidden rack on a board of 13 by 13, in German or English.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTwo, kit.WayTablets}}
}

const (
	levels   = 3
	maxMoves = 100_000
)

// pend is a tile a seat has put on the board this turn but not laid yet: the rack place it came from, its square
// and, for a blank, the letter it stands for. Only that seat's view shows it.
type pend struct {
	Tile int `json:"tile"`
	Sq   int `json:"sq"`
	L    int `json:"l"`
}

// line is one finished turn, for the list of the last moves.
type line struct {
	Seat   int      `json:"seat"`
	Kind   string   `json:"kind"` // "lay", "swap" or "pass"
	Words  []string `json:"words"`
	Points []int    `json:"points"` // per word
	Tiles  int      `json:"tiles"`  // tiles laid or swapped
	Many   int      `json:"many"`
	Cross  int      `json:"cross"`
	Total  int      `json:"total"`
	Sqs    []int    `json:"sqs"` // the squares of the laid tiles
}

type state struct {
	cards.Match
	Lang   string    `json:"lang"`
	Short  bool      `json:"short"`
	Board  board     `json:"board"`
	Racks  [2][]int  `json:"racks"` // letter numbers; blankTile for a blank
	Bag    []int     `json:"bag"`   // drawn from the end
	Pend   [2][]pend `json:"pend"`
	First  int       `json:"first"`
	Turn   int       `json:"turn"`
	Scores [2]int    `json:"scores"`
	Turns  int       `json:"turns"` // turns finished this game
	Idle   int       `json:"idle"`  // turns in a row without a tile laid
	Final  int       `json:"final"` // turns left once the bag is empty; -1 while it holds tiles
	Lines  []line    `json:"lines"`
	Left   [2]int    `json:"left"` // points of the tiles left on each rack at the end
	Over   bool      `json:"over"`
	Winner int       `json:"winner"` // -1: a draw, or not over
	Cover  bool      `json:"cover"`  // one tablet for two: the rack stays hidden until the player taps
	rnd    *rand.Rand
}

type options struct {
	cards.Options
	Lang  string `json:"lang"`
	Short bool   `json:"short"`
	First int    `json:"first"` // the seat that begins: 0, or 1 in a new game after one seat 0 began on this tablet
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{Options: cards.Defaults(), Lang: "de"}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if o.Lang != "de" && o.Lang != "en" || o.First < 0 || o.First > 1 {
		return nil, kit.Errorf("bad settings")
	}
	g := &state{Match: cards.Match{Mode: o.Mode, Level: o.Level}, Lang: o.Lang, Short: o.Short, First: o.First}
	if err := g.Check(levels, true); err != nil {
		return nil, err
	}
	g.rnd = g.Rand(rnd)
	g.start(false)
	return g, nil
}

// bagFor: all tiles of a game in the language, before the shuffle: a whole game has the table's counts and
// R.Blanks blanks; a short game half of each count (at least one) and R.ShortBlank blanks.
func bagFor(lang string, short bool) []int {
	t := tables[lang]
	var out []int
	for l, n := range t.Counts {
		if short {
			n = max(1, n/2)
		}
		for range n {
			out = append(out, l)
		}
	}
	b := R.Blanks
	if short {
		b = R.ShortBlank
	}
	for range b {
		out = append(out, blankTile)
	}
	return out
}

// start deals a new game: the bag shuffled, eight tiles each. First begins: seat 0 (the person against the tablet,
// the first name of two) in a first game; in each next game the seat that did not begin the last one (next here
// for two tablets; the page's Again passes first for a game on one tablet).
func (g *state) start(next bool) {
	dictFor(g.Lang) // the word list loads when a game in its language starts
	g.Board = board{}
	g.Bag = bagFor(g.Lang, g.Short)
	g.rnd.Shuffle(len(g.Bag), func(i, j int) { g.Bag[i], g.Bag[j] = g.Bag[j], g.Bag[i] })
	g.Racks = [2][]int{{}, {}}
	for s := 0; s < 2; s++ {
		g.draw(s)
	}
	g.Pend = [2][]pend{{}, {}}
	if next {
		g.First = 1 - g.First
	}
	g.Turn = g.First
	g.Scores, g.Left = [2]int{}, [2]int{}
	g.Turns, g.Idle, g.Final = 0, 0, -1
	g.Moves = 0 // actions of this game only: a count over a whole evening would pass the bound of a save
	g.Lines = []line{}
	g.Over, g.Winner = false, -1
	g.Cover = g.Mode == cards.Same
}

func (g *state) vals() []int { return tables[g.Lang].Values }

// draw fills seat s's rack from the bag.
func (g *state) draw(s int) {
	for len(g.Racks[s]) < R.Rack && len(g.Bag) > 0 {
		g.Racks[s] = append(g.Racks[s], g.Bag[len(g.Bag)-1])
		g.Bag = g.Bag[:len(g.Bag)-1]
	}
}

// puts: seat s's pending tiles as the rules see them.
func (g *state) puts(s int) []put {
	var ps []put
	for _, p := range g.Pend[s] {
		t := g.Racks[s][p.Tile]
		if t == blankTile {
			ps = append(ps, put{Sq: p.Sq, L: uint8(p.L), Blank: true})
		} else {
			ps = append(ps, put{Sq: p.Sq, L: uint8(t)})
		}
	}
	return ps
}

// judge: the result of laying ps now, or why the rules refuse it (the word list included).
func (g *state) judge(ps []put) (result, string) {
	r, err := words(&g.Board, ps, g.vals())
	if err != nil {
		return r, err.Error()
	}
	d := dictFor(g.Lang)
	for _, w := range r.Words {
		if !d.has(w.Letters) {
			return r, "\"" + upper(decode(g.Lang, w.Letters)) + "\" is not in the word list. The move does not count; try again."
		}
	}
	return r, ""
}

// lay applies seat s's move: the pending tiles join the board, the points count, the rack fills up.
func (g *state) lay(s int, r result) {
	ps := g.puts(s)
	ln := line{Seat: s, Kind: "lay", Tiles: len(ps), Many: r.Many, Cross: r.Cross, Total: r.Total, Words: []string{}, Points: []int{}}
	for _, p := range ps {
		g.Board[p.Sq] = p.cell()
		ln.Sqs = append(ln.Sqs, p.Sq)
	}
	for _, w := range r.Words {
		ln.Words = append(ln.Words, decode(g.Lang, w.Letters))
		ln.Points = append(ln.Points, w.Points)
	}
	used := []int{}
	for _, p := range g.Pend[s] {
		used = append(used, p.Tile)
	}
	slices.Sort(used)
	for i := len(used) - 1; i >= 0; i-- {
		g.Racks[s] = slices.Delete(g.Racks[s], used[i], used[i]+1)
	}
	g.Pend[s] = []pend{}
	g.Scores[s] += r.Total
	g.Idle = 0
	g.draw(s)
	g.endTurn(ln)
}

// swap puts the rack tiles at the places back after drawing as many new ones.
func (g *state) swap(s int, places []int) {
	g.clearPend(s)
	sorted := slices.Clone(places)
	slices.Sort(sorted)
	var out []int
	for i := len(sorted) - 1; i >= 0; i-- {
		out = append(out, g.Racks[s][sorted[i]])
		g.Racks[s] = slices.Delete(g.Racks[s], sorted[i], sorted[i]+1)
	}
	g.draw(s)
	g.Bag = append(g.Bag, out...)
	g.rnd.Shuffle(len(g.Bag), func(i, j int) { g.Bag[i], g.Bag[j] = g.Bag[j], g.Bag[i] })
	g.Idle++
	g.endTurn(line{Seat: s, Kind: "swap", Tiles: len(places), Words: []string{}, Points: []int{}})
}

func (g *state) pass(s int) {
	g.clearPend(s)
	g.Idle++
	g.endTurn(line{Seat: s, Kind: "pass", Words: []string{}, Points: []int{}})
}

func (g *state) clearPend(s int) { g.Pend[s] = []pend{} }

// endTurn notes the turn and passes it on, or ends the game: a rack empty with the bag empty, the last turns
// after the bag ran empty used up, or R.Passes turns in a row without a tile laid.
func (g *state) endTurn(ln line) {
	g.Lines = append(g.Lines, ln)
	if len(g.Lines) > R.MaxLines {
		g.Lines = g.Lines[len(g.Lines)-R.MaxLines:]
	}
	g.Turns++
	s := ln.Seat
	if g.Final > 0 {
		g.Final--
	}
	if g.Final < 0 && len(g.Bag) == 0 {
		g.Final = 2 * R.LastTurns
	}
	if len(g.Bag) == 0 && len(g.Racks[s]) == 0 || g.Final == 0 || g.Idle >= R.Passes {
		g.finish()
		return
	}
	g.Turn = 1 - s
	if g.Mode == cards.Same {
		g.Cover = true
	}
}

// finish: every tile left on a rack costs its points; the higher score wins, equal scores are a draw.
func (g *state) finish() {
	for s := 0; s < 2; s++ {
		g.Left[s] = rackPoints(g.vals(), g.Racks[s])
		g.Scores[s] -= g.Left[s]
		g.Pend[s] = []pend{}
	}
	g.Over = true
	g.Cover = false
	g.Winner = kit.Lead(g.Scores[0], g.Scores[1])
	if g.Winner >= 0 {
		g.Wins[g.Winner]++
	}
}

// endReason: why a game that is over ended: "out" (the bag and a rack are empty), "idle" (R.Passes turns in a
// row without a tile laid) or "last" (the last turns after the bag ran empty are played).
func (g *state) endReason() string {
	switch {
	case len(g.Bag) == 0 && (len(g.Racks[0]) == 0 || len(g.Racks[1]) == 0):
		return "out"
	case g.Idle >= R.Passes:
		return "idle"
	}
	return "last"
}

// Outcome tells the room whether the game is over and who won it (kit.Ender).
func (g *state) Outcome() (bool, int) { return g.Over, g.Winner }

// FirstSeat: the seat that lays the first word (kit.Starter).
func (g *state) FirstSeat() int { return g.First }

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// upper: a word in capitals, as the tiles show it.
func upper(w string) string {
	out := []rune{}
	for _, r := range w {
		switch {
		case r >= 'a' && r <= 'z':
			r -= 'a' - 'A'
		case r == 'ä':
			r = 'Ä'
		case r == 'ö':
			r = 'Ö'
		case r == 'ü':
			r = 'Ü'
		}
		out = append(out, r)
	}
	return string(out)
}

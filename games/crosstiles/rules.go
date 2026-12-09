package crosstiles

import _ "embed"

// Rules is the text of rules.md, for the room's browser page.
//
//go:embed rules.md
var Rules string

// Numbers is the rule table: every number of the game, in one place. The rule test (rules_test.go) reads it, and
// the balance runs (sim_test.go) tuned it with games of the tablet seat against itself.
type Numbers struct {
	Size       int    // squares on a side of the board
	Rack       int    // tiles on a full rack
	Blanks     int    // blanks of a whole game
	ShortBlank int    // blanks of a short game
	Letters    int    // letter tiles of a whole game (the blanks come on top)
	Many       [9]int // points more for a move of n tiles from the rack (index n)
	Cross      int    // points more for each word of a move beyond the first
	Plus       int    // points more for each word through a new tile on a plus square
	LastTurns  int    // turns each player still has once the bag is empty
	Passes     int    // turns in a row without a tile laid (passes and swaps of both) that end the game
	SwapMin    int    // tiles the bag must hold for a swap
	MaxLines   int    // turns in the list of the last moves
}

// R is the rule table as built.
var R = Numbers{
	Size: 13, Rack: 8, Blanks: 3, ShortBlank: 2, Letters: 81,
	Many:  [9]int{0, 0, 0, 0, 0, 3, 8, 15, 30},
	Cross: 2, Plus: 5, LastTurns: 2, Passes: 4, SwapMin: 8, MaxLines: 4,
}

// N is the number of squares.
const N = 13 * 13

// The centre: the first word covers it.
const centre = 6*13 + 6

// Kinds of squares.
const (
	plain   = 0
	letter2 = 1 // the letter laid here counts twice
	word2   = 2 // the words through a tile laid here count twice
	plus5   = 3 // the words through a tile laid here get R.Plus points more
)

// squares: the bonus pattern, the seeded draw of pattern.go (patternTable in tables.go).
var squares = patternTable

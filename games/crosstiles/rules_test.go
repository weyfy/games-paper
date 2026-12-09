package crosstiles

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"gamespaper/kit"
)

func init() { Pause = 0 }

// The rule table as built: each case starts from one known position, takes its steps and checks the result
// against the numbers of R and the letter values of the tables, so a change of R changes what the cases expect.

// mk: a new game from a fixed seed.
func mk(t testing.TB, opts string, seed uint64) *state {
	t.Helper()
	gg, err := newGame(json.RawMessage(opts), kit.Rand(seed, 5))
	if err != nil {
		t.Fatal(err)
	}
	return gg.(*state)
}

// tiles: letters as rack tiles; '?' is a blank.
func tiles(lang, s string) []int {
	var out []int
	for _, r := range s {
		if r == '?' {
			out = append(out, blankTile)
		} else {
			out = append(out, letterIndex(lang, r))
		}
	}
	return out
}

// at: the square of row r, column c.
func at(r, c int) int { return r*13 + c }

// lay writes a word on the board from square sq in direction dir (capital letters: blanks).
func layWord(g *state, sq, dir int, w string) {
	for _, r := range w {
		l := letterIndex(g.Lang, []rune(strings.ToLower(string(r)))[0])
		if strings.ToUpper(string(r)) == string(r) {
			g.Board[sq] = -(l + 1)
		} else {
			g.Board[sq] = l + 1
		}
		sq = inLine(sq, dir, 1)
	}
}

// fixture: English, against the tablet at level 2, seat 0 on turn and first; TONE across on row 6 from column 4
// (over the middle square); rack "stoneria" for seat 0 and "aeiouxyz" for seat 1; 30 tiles in the bag.
func fixture(t testing.TB, mode string) *state {
	g := mk(t, fmt.Sprintf(`{"mode":%q,"level":2,"lang":"en"}`, mode), 1)
	g.Board = board{}
	layWord(g, at(6, 4), 0, "tone")
	g.Racks = [2][]int{tiles("en", "stoneria"), tiles("en", "aeiouxyz")}
	g.Bag = tiles("en", strings.Repeat("abcdefghij", 3))
	g.Pend = [2][]pend{{}, {}}
	g.Turn, g.First = 0, 0
	g.Scores = [2]int{10, 20}
	g.Cover = false
	return g
}

func v(lang, w string) int {
	n := 0
	for _, r := range w {
		n += tables[lang].Values[letterIndex(lang, r)]
	}
	return n
}

func putA(tile, sq int) string { return fmt.Sprintf(`{"put":{"tile":%d,"sq":%d}}`, tile, sq) }
func putL(tile, sq int, l string) string {
	b, _ := json.Marshal(map[string]any{"put": map[string]any{"tile": tile, "sq": sq, "letter": l}})
	return string(b)
}

// putWord: the steps that put the rack tiles for the letters of w from sq on in direction dir (each letter takes
// the first free rack tile of that letter; '?'+letter puts a blank as that letter).
func putWord(g *state, s, sq, dir int, w string) []string {
	var out []string
	used := map[int]bool{}
	rs := []rune(w)
	for i := 0; i < len(rs); i++ {
		want, letter := letterIndex(g.Lang, rs[i]), ""
		if rs[i] == '?' {
			want, letter = blankTile, string(rs[i+1])
			i++
		}
		for j, t := range g.Racks[s] {
			if t == want && !used[j] {
				used[j] = true
				if letter != "" {
					out = append(out, putL(j, sq, letter))
				} else {
					out = append(out, putA(j, sq))
				}
				break
			}
		}
		sq = inLine(sq, dir, 1)
	}
	return out
}

type ruleCase struct {
	name  string
	mode  string // "tablet" (default), "linked" or "same"
	setup func(g *state)
	seat  int
	steps func(g *state) []string // all but the last must pass
	err   string                  // the last step's error ("" none)
	check func(t *testing.T, g *state)
}

func scoreIs(s, want int) func(t *testing.T, g *state) {
	return func(t *testing.T, g *state) {
		t.Helper()
		if g.Scores[s] != want {
			t.Fatalf("score of seat %d: %d, want %d", s, g.Scores[s], want)
		}
	}
}

func steps(xs ...string) func(*state) []string { return func(*state) []string { return xs } }

func emptyBoard(g *state) { g.Board = board{} }

var ruleCases = []ruleCase{
	// Putting tiles on squares.
	{name: "put a tile on a free square", steps: steps(putA(0, at(5, 4))), check: func(t *testing.T, g *state) {
		if len(g.Pend[0]) != 1 || g.Pend[0][0].Sq != at(5, 4) || g.Turn != 0 {
			t.Fatal(g.Pend[0])
		}
	}},
	{name: "a rack place past the rack", steps: steps(putA(8, at(5, 4))), err: "That tile is not on your rack."},
	{name: "a negative rack place", steps: steps(putA(-1, at(5, 4))), err: "That tile is not on your rack."},
	{name: "the same tile twice", steps: steps(putA(0, at(5, 4)), putA(0, at(5, 5))), err: "That tile is on the board already."},
	{name: "a square with a tile of the board", steps: steps(putA(0, at(6, 4))), err: "That square is taken."},
	{name: "a square with a tile put this turn", steps: steps(putA(0, at(5, 4)), putA(1, at(5, 4))), err: "That square is taken."},
	{name: "a square before the board", steps: steps(putA(0, -1)), err: "There is no such square."},
	{name: "a square past the board", steps: steps(putA(0, N)), err: "There is no such square."},
	{name: "a blank takes a letter", setup: func(g *state) { g.Racks[0][0] = blankTile }, steps: steps(putL(0, at(5, 4), "q")),
		check: func(t *testing.T, g *state) {
			if g.Pend[0][0].L != letterIndex("en", 'q') {
				t.Fatal(g.Pend[0])
			}
		}},
	{name: "a blank refuses a capital", setup: func(g *state) { g.Racks[0][0] = blankTile }, steps: steps(putL(0, at(5, 4), "Q")), err: "Choose a letter of the alphabet for the blank."},
	{name: "a blank refuses an umlaut in English", setup: func(g *state) { g.Racks[0][0] = blankTile }, steps: steps(putL(0, at(5, 4), "ä")), err: "Choose a letter of the alphabet for the blank."},
	{name: "a blank refuses no letter", setup: func(g *state) { g.Racks[0][0] = blankTile }, steps: steps(putL(0, at(5, 4), "")), err: "Choose a letter of the alphabet for the blank."},
	{name: "a blank refuses two letters", setup: func(g *state) { g.Racks[0][0] = blankTile }, steps: steps(putL(0, at(5, 4), "ab")), err: "Choose a letter of the alphabet for the blank."},
	{name: "a blank refuses a huge text", setup: func(g *state) { g.Racks[0][0] = blankTile }, steps: steps(putL(0, at(5, 4), strings.Repeat("e", 5000))), err: "Choose a letter of the alphabet for the blank."},
	{name: "a blank refuses a sign", setup: func(g *state) { g.Racks[0][0] = blankTile }, steps: steps(putL(0, at(5, 4), "!")), err: "Choose a letter of the alphabet for the blank."},
	{name: "a letter tile takes no letter", steps: steps(putL(0, at(5, 4), "e")), err: "Only a blank takes a letter."},
	// Taking tiles back.
	{name: "a tap on a tile put this turn takes it back", steps: steps(putA(0, at(5, 4)), putA(1, at(5, 5)), fmt.Sprintf(`{"back":%d}`, at(5, 4))),
		check: func(t *testing.T, g *state) {
			if len(g.Pend[0]) != 1 || g.Pend[0][0].Sq != at(5, 5) {
				t.Fatal(g.Pend[0])
			}
		}},
	{name: "no tile put on that square", steps: steps(`{"back":3}`), err: "No tile of yours waits on that square."},
	{name: "a tile of the board does not come back", steps: steps(`{"back":82}`), err: "No tile of yours waits on that square."},
	{name: "clear takes all tiles back", steps: steps(putA(0, at(5, 4)), putA(1, at(5, 5)), `{"clear":true}`),
		check: func(t *testing.T, g *state) {
			if len(g.Pend[0]) != 0 || len(g.Racks[0]) != R.Rack {
				t.Fatal(g.Pend[0])
			}
		}},
	// Laying: the checks of the rules.
	{name: "lay with no tile put", steps: steps(`{"lay":true}`), err: "Lay at least one tile."},
	{name: "tiles not in one line", steps: steps(putA(0, at(7, 4)), putA(1, at(8, 5)), `{"lay":true}`), err: "Lay all tiles in one row or one column."},
	{name: "a gap between the tiles", steps: steps(putA(0, at(7, 4)), putA(1, at(7, 6)), `{"lay":true}`), err: "Leave no gap between the tiles."},
	{name: "a move that touches nothing", steps: steps(putA(0, at(0, 4)), putA(1, at(0, 5)), `{"lay":true}`), err: "Lay the new tiles next to a tile on the board."},
	{name: "the first word misses the middle", setup: emptyBoard, steps: steps(putA(1, at(3, 3)), putA(2, at(3, 4)), `{"lay":true}`), err: "The first word covers the middle square."},
	{name: "one tile alone on the middle", setup: emptyBoard, steps: steps(putA(1, at(6, 6)), `{"lay":true}`), err: "A word has at least two letters."},
	{name: "a refused word: the tiles stay put, the turn stays, the line says why",
		steps: func(g *state) []string {
			return append(putWord(g, 0, at(5, 3), 0, "rs"), `{"lay":true}`)
		}, err: "is not in the word list. The move does not count; try again.",
		check: func(t *testing.T, g *state) {
			if g.Turn != 0 || len(g.Pend[0]) != 2 || g.Scores != [2]int{10, 20} || len(g.Racks[0]) != R.Rack || g.Moves != 2 ||
				g.Lines == nil && false {
				t.Fatalf("turn %d pend %v scores %v moves %d", g.Turn, g.Pend[0], g.Scores, g.Moves)
			}
			c := g.ViewFor(0).(view).Check
			if c == nil || !strings.Contains(c.Why, "not in the word list") {
				t.Fatalf("the Check line: %+v", c)
			}
		}},
	{name: "a refused word: the cross word is checked too", steps: func(g *state) []string {
		// "so" down at column 8 makes "tones" across and "so" down; "sr" makes the cross word fail.
		return append(putWord(g, 0, at(6, 8), 1, "sr"), `{"lay":true}`)
	}, err: `"SR" is not in the word list.`},
	{name: "a refused word: a cross word fails while the main word is in the list", steps: func(g *state) []string {
		// "at" across under TONE: "at" is a word, the cross word "tt" down column 4 is not.
		return append(putWord(g, 0, at(7, 3), 0, "at"), `{"lay":true}`)
	}, err: `"TT" is not in the word list.`},
	// Laying: the points.
	{name: "a word through the tiles on the board", steps: func(g *state) []string {
		return append(putWord(g, 0, at(6, 8), 0, "s"), `{"lay":true}`)
	}, check: scoreIs(0, 10+v("en", "tones"))},
	{name: "two words at once get the cross bonus", steps: func(g *state) []string {
		return append(putWord(g, 0, at(6, 8), 1, "so"), `{"lay":true}`)
	}, check: scoreIs(0, 10+v("en", "tones")+v("en", "so")+R.Cross)},
	{name: "a letter square counts the new letter twice", setup: func(g *state) {
		g.Board = board{}
		layWord(g, at(2, 4), 1, "o")
		g.Racks[0][7] = letterIndex("en", 'x')
	}, steps: func(g *state) []string { return append(putWord(g, 0, at(3, 4), 1, "x"), `{"lay":true}`) },
		check: scoreIs(0, 10+v("en", "o")+2*v("en", "x"))},
	{name: "a word square counts the word twice", setup: func(g *state) { g.Board = board{}; layWord(g, at(4, 0), 1, "a") },
		steps: func(g *state) []string { return append(putWord(g, 0, at(5, 0), 1, "t"), `{"lay":true}`) },
		check: scoreIs(0, 10+2*v("en", "at"))},
	{name: "a plus square adds its points to the word", setup: func(g *state) { g.Board = board{}; layWord(g, at(2, 1), 1, "a") },
		steps: func(g *state) []string { return append(putWord(g, 0, at(3, 1), 1, "t"), `{"lay":true}`) },
		check: scoreIs(0, 10+v("en", "at")+R.Plus)},
	{name: "the plus points count before a word square doubles", setup: func(g *state) { g.Board = board{}; layWord(g, at(1, 6), 0, "s") },
		steps: func(g *state) []string { return append(putWord(g, 0, at(1, 2), 0, "tone"), `{"lay":true}`) },
		check: scoreIs(0, 10+2*(v("en", "tones")+R.Plus)+R.Many[4])},
	{name: "a blank counts nothing", setup: func(g *state) { g.Board = board{}; g.Racks[0][5] = blankTile },
		steps: func(g *state) []string { return append(putWord(g, 0, at(6, 3), 0, "to?ne"), `{"lay":true}`) },
		check: scoreIs(0, 10+v("en", "toe"))},
	{name: "a blank on a letter square counts nothing", setup: func(g *state) {
		g.Board = board{}
		layWord(g, at(2, 4), 1, "o")
		g.Racks[0][7] = blankTile
	}, steps: func(g *state) []string { return append(putWord(g, 0, at(3, 4), 1, "?x"), `{"lay":true}`) },
		check: scoreIs(0, 10+v("en", "o"))},
	{name: "four tiles: no bonus", setup: emptyBoard,
		steps: func(g *state) []string { return append(putWord(g, 0, at(6, 3), 0, "tone"), `{"lay":true}`) },
		check: scoreIs(0, 10+v("en", "tone")+R.Many[4])},
	{name: "eight tiles: the whole rack bonus", setup: emptyBoard,
		steps: func(g *state) []string { return append(putWord(g, 0, at(6, 3), 0, "notaries"), `{"lay":true}`) },
		check: scoreIs(0, 10+v("en", "notaries")+R.Many[8])},
	{name: "six tiles", setup: func(g *state) { g.Board = board{}; g.Racks[0] = tiles("en", "seniorxz") },
		steps: func(g *state) []string { return append(putWord(g, 0, at(6, 3), 0, "senior"), `{"lay":true}`) },
		check: scoreIs(0, 10+v("en", "senior")+R.Many[6])},
	{name: "seven tiles", setup: func(g *state) { g.Board = board{}; g.Racks[0] = tiles("en", "senatorz") },
		steps: func(g *state) []string { return append(putWord(g, 0, at(6, 3), 0, "senator"), `{"lay":true}`) },
		check: scoreIs(0, 10+v("en", "senator")+R.Many[7])},
	{name: "after a lay: the rack fills up, the bag shrinks, the turn passes", steps: func(g *state) []string {
		return append(putWord(g, 0, at(6, 8), 0, "s"), `{"lay":true}`)
	}, check: func(t *testing.T, g *state) {
		if len(g.Racks[0]) != R.Rack || len(g.Bag) != 29 || g.Turn != 1 || g.Turns != 1 || g.Idle != 0 || len(g.Lines) != 1 ||
			g.Lines[0].Words[0] != "tones" || g.Lines[0].Total != v("en", "tones") {
			t.Fatalf("rack %d bag %d turn %d lines %+v", len(g.Racks[0]), len(g.Bag), g.Turn, g.Lines)
		}
	}},
	// Swapping and passing.
	{name: "a swap: new tiles, the same count, the turn passes", steps: steps(`{"swap":[0,1,2]}`), check: func(t *testing.T, g *state) {
		if len(g.Racks[0]) != R.Rack || len(g.Bag) != 30 || g.Turn != 1 || g.Idle != 1 || g.Lines[0].Kind != "swap" || g.Lines[0].Tiles != 3 {
			t.Fatalf("rack %d bag %d turn %d idle %d", len(g.Racks[0]), len(g.Bag), g.Turn, g.Idle)
		}
	}},
	{name: "a swap draws before the tiles go back", setup: func(g *state) { g.Bag = tiles("en", "zzzzzzzz") }, steps: steps(`{"swap":[0,1,2,3,4,5,6,7]}`),
		check: func(t *testing.T, g *state) {
			if !slices.Equal(g.Racks[0], tiles("en", "zzzzzzzz")) {
				t.Fatal(g.Racks[0])
			}
		}},
	{name: "a swap with too few tiles in the bag", setup: func(g *state) { g.Bag = g.Bag[:R.SwapMin-1] }, steps: steps(`{"swap":[0]}`), err: "A swap needs at least 8 tiles in the bag."},
	{name: "a swap of no tile", steps: steps(`{"swap":[]}`), err: "Choose the tiles to swap."},
	{name: "a swap of one tile twice", steps: steps(`{"swap":[1,1]}`), err: "Choose tiles of your rack, each once."},
	{name: "a swap of a tile not on the rack", steps: steps(`{"swap":[8]}`), err: "Choose tiles of your rack, each once."},
	{name: "a swap of more tiles than a rack holds", steps: steps(`{"swap":[0,1,2,3,4,5,6,7,0]}`), err: "Choose the tiles to swap."},
	{name: "a pass", steps: steps(`{"pass":true}`), check: func(t *testing.T, g *state) {
		if g.Turn != 1 || g.Idle != 1 || g.Lines[0].Kind != "pass" || g.Over {
			t.Fatal(g.Turn, g.Idle)
		}
	}},
	{name: "turns without a tile laid end the game", mode: "linked", seat: -1,
		steps: func(g *state) []string {
			return []string{`{"pass":true}`, `{"pass":true}`, `{"pass":true}`, `{"pass":true}`}
		},
		check: func(t *testing.T, g *state) {
			if !g.Over || g.Turns != R.Passes {
				t.Fatal(g.Over, g.Turns)
			}
		}},
	{name: "a lay starts the count of idle turns again", mode: "linked", seat: -1,
		setup: func(g *state) { g.Idle = R.Passes - 1; g.Turn = 1; g.Racks[1] = tiles("en", "sxyzaeio") },
		steps: func(g *state) []string { return append(putWord(g, 1, at(6, 8), 0, "s"), `{"lay":true}`) },
		check: func(t *testing.T, g *state) {
			if g.Over || g.Idle != 0 {
				t.Fatal(g.Over, g.Idle)
			}
		}},
	// Whose turn.
	{name: "a step in the other's turn", mode: "linked", seat: 1, steps: steps(putA(0, at(5, 4))), err: "Wait for your turn."},
	{name: "a lay in the other's turn", mode: "linked", seat: 1, steps: steps(`{"lay":true}`), err: "Wait for your turn."},
	{name: "a swap in the other's turn", mode: "linked", seat: 1, steps: steps(`{"swap":[0]}`), err: "Wait for your turn."},
	{name: "a shuffle in the other's turn", mode: "linked", seat: 1, steps: steps(`{"shuffle":true}`), check: func(t *testing.T, g *state) {
		a, b := slices.Clone(g.Racks[1]), tiles("en", "aeiouxyz")
		slices.Sort(a)
		slices.Sort(b)
		if !slices.Equal(a, b) {
			t.Fatal(g.Racks[1])
		}
	}},
	{name: "a shuffle keeps the tiles put on their squares", steps: steps(putA(0, at(6, 8)), putA(4, at(5, 4)), `{"shuffle":true}`),
		check: func(t *testing.T, g *state) {
			ps := g.puts(0)
			if len(ps) != 2 || ps[0].Sq != at(6, 8) || ps[0].L != uint8(letterIndex("en", 's')) || ps[1].L != uint8(letterIndex("en", 'e')) {
				t.Fatal(ps)
			}
		}},
	// The end.
	{name: "the bag runs empty: each player has its last turns", setup: func(g *state) { g.Bag = tiles("en", "a") },
		steps: func(g *state) []string { return append(putWord(g, 0, at(6, 8), 0, "s"), `{"lay":true}`) },
		check: func(t *testing.T, g *state) {
			if g.Final != 2*R.LastTurns || g.Over || len(g.Racks[0]) != R.Rack {
				t.Fatal(g.Final, g.Over)
			}
		}},
	{name: "the last turns used up end the game", mode: "linked", seat: -1, setup: func(g *state) { g.Bag = []int{}; g.Final = 2 * R.LastTurns },
		steps: steps(`{"pass":true}`, `{"pass":true}`, `{"pass":true}`, `{"pass":true}`),
		check: func(t *testing.T, g *state) {
			if !g.Over {
				t.Fatal("not over")
			}
		}},
	{name: "the rack laid out with the bag empty ends the game at once", setup: func(g *state) { g.Bag = []int{}; g.Final = 2; g.Racks[0] = tiles("en", "s") },
		steps: func(g *state) []string { return append(putWord(g, 0, at(6, 8), 0, "s"), `{"lay":true}`) },
		check: func(t *testing.T, g *state) {
			if !g.Over || g.Left[0] != 0 || g.Left[1] != v("en", "aeiouxyz") || g.Scores[1] != 20-v("en", "aeiouxyz") || g.Scores[0] != 10+v("en", "tones") {
				t.Fatal(g.Over, g.Left, g.Scores)
			}
		}},
	{name: "tiles left cost their points, a blank nothing", mode: "linked", seat: -1,
		setup: func(g *state) { g.Bag = []int{}; g.Final = 1; g.Racks[1] = tiles("en", "xa?") },
		steps: steps(`{"pass":true}`),
		check: func(t *testing.T, g *state) {
			if !g.Over || g.Left[1] != v("en", "xa") || g.Left[0] != v("en", "stoneria") {
				t.Fatal(g.Left)
			}
		}},
	{name: "the higher score wins", mode: "linked", seat: -1, setup: func(g *state) { g.Bag = []int{}; g.Final = 1; g.Racks = [2][]int{{}, {}}; g.Scores = [2]int{30, 29} },
		steps: steps(`{"pass":true}`), check: func(t *testing.T, g *state) {
			if !g.Over || g.Winner != 0 || g.Wins != [2]int{1, 0} {
				t.Fatal(g.Winner)
			}
		}},
	{name: "equal scores are a draw", mode: "linked", seat: -1, setup: func(g *state) { g.Bag = []int{}; g.Final = 1; g.Racks = [2][]int{{}, {}}; g.Scores = [2]int{30, 30} },
		steps: steps(`{"pass":true}`), check: func(t *testing.T, g *state) {
			if !g.Over || g.Winner != -1 || g.Wins != [2]int{0, 0} {
				t.Fatal(g.Winner)
			}
		}},
	{name: "no step after the end", setup: func(g *state) { g.Over = true }, steps: steps(`{"pass":true}`), err: "The game is over."},
	{name: "no new game before the end", steps: steps(`{"again":true}`), err: "The game is not over."},
	{name: "a new game after the end", setup: func(g *state) { g.Over = true }, steps: steps(`{"again":true}`), check: func(t *testing.T, g *state) {
		if g.Over || len(g.Bag) != R.Letters+R.Blanks-2*R.Rack || !g.Board.empty() {
			t.Fatal(g.Over, len(g.Bag))
		}
	}},
	// The count of actions is of one game: counted over an evening it would pass the bound of a save.
	{name: "a new game counts its actions from zero", setup: func(g *state) { g.Over, g.Moves = true, maxMoves }, steps: steps(`{"again":true}`), check: func(t *testing.T, g *state) {
		if g.Over || g.Moves != 0 {
			t.Fatal(g.Over, g.Moves)
		}
	}},
	// One tablet for two: the cover page.
	{name: "under the cover no tile moves", mode: "same", setup: func(g *state) { g.Cover = true }, steps: steps(putA(0, at(5, 4))), err: "Tap to show your tiles first."},
	{name: "under the cover no shuffle", mode: "same", setup: func(g *state) { g.Cover = true }, steps: steps(`{"shuffle":true}`), err: "Tap to show your tiles first."},
	{name: "a tap shows the rack", mode: "same", setup: func(g *state) { g.Cover = true }, steps: steps(`{"show":true}`, putA(0, at(5, 4))),
		check: func(t *testing.T, g *state) {
			if g.Cover || len(g.Pend[0]) != 1 {
				t.Fatal(g.Cover)
			}
		}},
	{name: "after a turn the cover comes back for the other", mode: "same", steps: steps(`{"pass":true}`), check: func(t *testing.T, g *state) {
		vw := g.ViewFor(0).(view)
		if !g.Cover || g.Turn != 1 || !vw.Cover || len(vw.Rack) != 0 || vw.You != 1 {
			t.Fatal(g.Cover, vw.Cover, vw.Rack)
		}
	}},
	{name: "no cover page with two tablets", mode: "linked", steps: steps(`{"show":true}`), err: "unknown action"},
	// The shape of a step.
	{name: "two steps in one", steps: steps(`{"pass":true,"lay":true}`), err: "unknown action"},
	{name: "no step", steps: steps(`{}`), err: "unknown action"},
	{name: "an unknown field", steps: steps(`{"cheat":true}`), err: "unknown action"},
	{name: "not an object", steps: steps(`[1,2]`), err: "unknown action"},
}

func TestRuleTable(t *testing.T) {
	if len(ruleCases) < 50 {
		t.Fatalf("%d cases", len(ruleCases))
	}
	for _, c := range ruleCases {
		t.Run(c.name, func(t *testing.T) {
			mode := c.mode
			if mode == "" {
				mode = "tablet"
			}
			g := fixture(t, mode)
			if c.setup != nil {
				c.setup(g)
			}
			xs := c.steps(g)
			var err error
			for i, x := range xs {
				seat := c.seat
				if seat < 0 {
					seat = g.Turn
				}
				before, _ := g.Save()
				err = g.ActFor(seat, json.RawMessage(x))
				if i < len(xs)-1 && err != nil {
					t.Fatalf("step %d %s: %v", i+1, x, err)
				}
				// A refused step changes nothing: the save is the same before and after it.
				if after, _ := g.Save(); err != nil && !bytes.Equal(before, after) {
					t.Fatalf("step %d %s: refused, yet the save changed", i+1, x)
				}
			}
			switch {
			case c.err == "" && err != nil:
				t.Fatalf("refused: %v", err)
			case c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)):
				t.Fatalf("error %v, want %q", err, c.err)
			}
			if c.check != nil {
				c.check(t, g)
			}
		})
	}
}

// A German game: ä, ö and ü are letters of their own, ß is no letter, and a blank takes an umlaut.
func TestGermanLetters(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":1,"lang":"de"}`, 3)
	g.Turn = 0
	g.Racks[0] = tiles("de", "?ölbaumx")
	if err := g.ActFor(0, json.RawMessage(putL(0, at(6, 5), "ä"))); err != nil {
		t.Fatal(err)
	}
	if err := g.ActFor(0, json.RawMessage(`{"clear":true}`)); err != nil {
		t.Fatal(err)
	}
	if err := g.ActFor(0, json.RawMessage(putL(0, at(6, 5), "ß"))); err == nil {
		t.Fatal("a blank took ß")
	}
	for i, x := range putWord(g, 0, at(6, 5), 0, "öl") {
		if err := g.ActFor(0, json.RawMessage(x)); err != nil {
			t.Fatal(i, err)
		}
	}
	if err := g.ActFor(0, json.RawMessage(`{"lay":true}`)); err != nil {
		t.Fatal(err)
	}
	if g.Lines[0].Words[0] != "öl" || g.Scores[0] != v("de", "öl") {
		t.Fatal(g.Lines[0], g.Scores)
	}
	vw := g.ViewFor(0).(view)
	if len(vw.Letters) != 29 || vw.Letters[27] != "Ö" {
		t.Fatal(vw.Letters)
	}
}

// The numbers as built: the board, the pattern, the bag.
func TestNumbers(t *testing.T) {
	count := map[int]int{}
	for _, k := range squares {
		count[k]++
	}
	if count[word2] != 8 || count[plus5] != 8 || count[letter2] != 20 || squares[centre] != plain || N != R.Size*R.Size {
		t.Fatal(count)
	}
	// The pattern turns by a quarter turn into itself.
	for r := 0; r < 13; r++ {
		for c := 0; c < 13; c++ {
			if squares[at(r, c)] != squares[at(c, 12-r)] {
				t.Fatalf("not a pinwheel at %d,%d", r, c)
			}
		}
	}
	for _, lang := range []string{"de", "en"} {
		whole, short := bagFor(lang, false), bagFor(lang, true)
		if len(whole) != R.Letters+R.Blanks || 10*len(short) < 4*len(whole) || 10*len(short) > 6*len(whole) {
			t.Fatalf("%s: %d tiles, short %d", lang, len(whole), len(short))
		}
		t.Logf("%s: %d tiles, short game %d", lang, len(whole), len(short))
	}
}

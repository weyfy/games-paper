package main

import (
	"fmt"
	"math/rand/v2"

	"gamespaper/games/crosstiles"
)

// crossTiles: the driver of Crossword tiles (games/crosstiles), pack G6c.
//
// Two people at one tablet in both languages and lengths, the tablet seat at the lowest and the highest level.
// The driver plays by the view, as a person does: under the cover it shows the rack; on its turn it takes a move
// the game's own search finds for its rack and puts its tiles one by one, then lays; now and then it takes a
// tile back, clears, shuffles, swaps or passes. Every list of candidates also holds steps the game must refuse: a
// tile not on the rack, a taken square, a square off the board, a blank's letter outside the alphabet.
func crossTiles(d map[string]driver) {
	d["crosstiles"] = driver{
		opts: []string{`{"mode":"same","level":1,"lang":"en","short":true}`, `{"mode":"same","level":1,"lang":"de","short":true}`,
			`{"mode":"same","level":1,"lang":"en"}`},
		tablet: []string{`{"mode":"tablet","level":1,"lang":"de","short":true}`, `{"mode":"tablet","level":3,"lang":"en"}`},
		keys:   []string{"put", "back", "clear", "lay", "swap", "pass", "shuffle", "show", "again"},
		max:    3000, over: overField, cands: crossTilesCands}
}

func crossTilesCands(v view, r *rand.Rand, step int) []string {
	bad := []string{`{"put":{"tile":9,"sq":0}}`, `{"put":{"tile":0,"sq":169}}`, `{"put":{"tile":0,"sq":-1}}`,
		`{"back":-1}`, `{"swap":[0,0]}`, `{"swap":[]}`, `{"put":{"tile":0,"sq":0,"letter":"ß"}}`, `{"lay":true,"pass":true}`}
	out := []string{bad[r.IntN(len(bad))]}
	if v["over"] == true {
		return append(out, `{"again":true}`)
	}
	board := ints(arr(v, "board"))
	for sq, x := range board {
		if x != 0 {
			out = append(out, fmt.Sprintf(`{"put":{"tile":0,"sq":%d}}`, sq)) // taken
			break
		}
	}
	if v["cover"] == true {
		return append(out, `{"show":true}`)
	}
	if v["myTurn"] != true {
		// A shuffle of the own rack goes also while the other seat thinks, and is no move: only on the own
		// turn, so an actor waiting for a slow other seat does not count shuffles as moves (TestNoMoveOutOfTurn).
		return out
	}
	rack := ints(arr(v, "rack"))
	var pend []crosstiles.Tile
	for _, x := range arr(v, "pend") {
		p := obj(x)
		pend = append(pend, crosstiles.Tile{Rack: num(p["tile"]), Sq: num(p["sq"]), L: num(p["l"])})
	}
	// Lays the game refuses: with nothing put, and now and then with a tile put outside the line of the others
	// (diagonal to the first). A refused Lay changes nothing (fuzz_test.go, play_test.go).
	if len(pend) == 0 {
		out = append(out, rare(r, 6, `{"lay":true}`)...)
	} else if c := obj(v["check"]); c != nil && c["why"] != "" {
		out = append(out, `{"lay":true}`)
	} else if r.IntN(15) == 0 {
		if q := diagonal(board, pend); q >= 0 {
			for t := range rack {
				if !hasTile(pend, t) && rack[t] != -1 {
					return append(out, fmt.Sprintf(`{"put":{"tile":%d,"sq":%d}}`, t, q))
				}
			}
		}
	}
	// Now and then a swap or a pass, a shuffle, a step back.
	if r.IntN(25) == 0 {
		out = append(out, `{"pass":true}`)
	}
	if r.IntN(12) == 0 && len(rack) > 0 {
		out = append(out, fmt.Sprintf(`{"swap":[%d]}`, r.IntN(len(rack))))
	}
	out = append(out, rare(r, 30, `{"shuffle":true}`)...)
	if len(pend) > 0 {
		out = append(out, rare(r, 15, fmt.Sprintf(`{"back":%d}`, pend[r.IntN(len(pend))].Sq))...)
		out = append(out, rare(r, 25, `{"clear":true}`)...)
		if c := obj(v["check"]); c != nil && c["why"] == "" && r.IntN(3) > 0 {
			// A move that counts: lay it, unless it may grow (two in three times a full match lays).
			if m := match(v, board, rack, pend); m != nil && len(m) == len(pend) {
				return append(out, `{"lay":true}`)
			}
		}
	}
	m := match(v, board, rack, pend)
	switch {
	case m == nil && len(pend) > 0:
		return append(out, `{"clear":true}`)
	case m == nil:
		// No move found: swap while the bag holds enough, else pass.
		if len(rack) > 0 && num(v["bag"]) >= 8 {
			return append(out, `{"swap":[0]}`)
		}
		return append(out, `{"pass":true}`)
	case len(m) == len(pend):
		return append(out, `{"lay":true}`)
	}
	for _, t := range m {
		if !hasSq(pend, t.Sq) {
			if rack[t.Rack] == -1 {
				letters := arr(v, "letters")
				out = append(out, fmt.Sprintf(`{"put":{"tile":%d,"sq":%d,"letter":%q}}`, t.Rack, t.Sq, lower(fmt.Sprint(letters[t.L]))))
				out = append(out, fmt.Sprintf(`{"put":{"tile":%d,"sq":%d}}`, t.Rack, t.Sq)) // no letter: refused
			} else {
				out = append(out, fmt.Sprintf(`{"put":{"tile":%d,"sq":%d}}`, t.Rack, t.Sq))
			}
			break
		}
	}
	return out
}

// match: a move of the rack that holds every tile put so far (the same rack place, square and letter); nil when
// there is none. The search is capped, so it stays quick; the moves are sorted by the search, so the choice
// is the same for the same view.
func match(v view, board, rack []int, pend []crosstiles.Tile) []crosstiles.Tile {
	lang, _ := v["lang"].(string)
	for _, m := range crosstiles.Moves(lang, board, rack, 20_000, 400) {
		ok := len(m) >= len(pend)
		for _, p := range pend {
			if !ok {
				break
			}
			ok = false
			for _, t := range m {
				if t == p {
					ok = true
				}
			}
		}
		if ok {
			return m
		}
	}
	return nil
}

func hasSq(ps []crosstiles.Tile, sq int) bool {
	for _, p := range ps {
		if p.Sq == sq {
			return true
		}
	}
	return false
}

func ints(xs []any) []int {
	out := make([]int, len(xs))
	for i, x := range xs {
		out[i] = num(x)
	}
	return out
}

func lower(s string) string {
	out := []rune{}
	for _, r := range s {
		switch {
		case r >= 'A' && r <= 'Z':
			r += 'a' - 'A'
		case r == 'Ä':
			r = 'ä'
		case r == 'Ö':
			r = 'ö'
		case r == 'Ü':
			r = 'ü'
		}
		out = append(out, r)
	}
	return string(out)
}

func hasTile(ps []crosstiles.Tile, t int) bool {
	for _, p := range ps {
		if p.Rack == t {
			return true
		}
	}
	return false
}

// diagonal: a free square diagonal to the first tile put, off its row and column; -1 when there is none.
func diagonal(board []int, pend []crosstiles.Tile) int {
	r, c := pend[0].Sq/13, pend[0].Sq%13
	for _, d := range [][2]int{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
		rr, cc := r+d[0], c+d[1]
		if rr < 0 || rr > 12 || cc < 0 || cc > 12 {
			continue
		}
		q := rr*13 + cc
		if board[q] == 0 && !hasSq(pend, q) {
			return q
		}
	}
	return -1
}

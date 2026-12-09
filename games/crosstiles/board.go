package crosstiles

import "errors"

// A board is N squares, row by row. A square holds 0 (empty), l+1 for a tile of letter l, or -(l+1) for a blank
// that stands for letter l.
type board [N]int

func (b *board) filled(sq int) bool { return b[sq] != 0 }

// letterAt: the letter on a filled square.
func (b *board) letterAt(sq int) uint8 {
	if b[sq] < 0 {
		return uint8(-b[sq] - 1)
	}
	return uint8(b[sq] - 1)
}

func (b *board) empty() bool {
	for _, x := range b {
		if x != 0 {
			return false
		}
	}
	return true
}

// put is one tile laid this turn: a square, a letter, and whether the tile is a blank.
type put struct {
	Sq    int
	L     uint8
	Blank bool
}

func (p put) cell() int {
	if p.Blank {
		return -int(p.L) - 1
	}
	return int(p.L) + 1
}

// word is one word a move makes, with its points.
type word struct {
	Letters []uint8
	Start   int // its first square
	Dir     int // 0: across, 1: down
	Points  int
	New     int // tiles of this move in it
}

// result is a move as the rules see it: its words and its points by source.
type result struct {
	Words  []word
	Base   int // the points of the words
	Many   int // the bonus for many tiles at once
	Cross  int // the bonus for more than one word
	Total  int
	Across bool // the move's line (a single tile: across when it makes a word across)
}

// step: the square distance of a direction.
var step = [2]int{1, 13}

func rowCol(sq int) (int, int) { return sq / 13, sq % 13 }

// inLine: square sq moved k steps in direction dir, or -1 off the board.
func inLine(sq, dir, k int) int {
	r, c := rowCol(sq)
	if dir == 0 {
		c += k
	} else {
		r += k
	}
	if r < 0 || r >= 13 || c < 0 || c >= 13 {
		return -1
	}
	return r*13 + c
}

// Why a move is refused, before the words are looked up.
var (
	errNone    = errors.New("Lay at least one tile.")
	errTaken   = errors.New("A square is taken.")
	errLine    = errors.New("Lay all tiles in one row or one column.")
	errGap     = errors.New("Leave no gap between the tiles.")
	errCentre  = errors.New("The first word covers the middle square.")
	errTouch   = errors.New("Lay the new tiles next to a tile on the board.")
	errOneWord = errors.New("A word has at least two letters.")
)

// words finds the words a set of new tiles makes on board b, without the word list: the tiles must lie in one
// line without a gap, cover the centre on an empty board and touch a tile otherwise. b is not changed.
func words(b *board, ps []put, vals []int) (result, error) {
	var r result
	err := wordsTo(&r, b, ps, vals)
	return r, err
}

// wordsTo is words into r, reusing r's slices (the search scores every move it finds without new memory).
func wordsTo(r *result, b *board, ps []put, vals []int) error {
	old := r.Words[:cap(r.Words)]
	*r = result{Words: old[:0]}
	if len(ps) == 0 {
		return errNone
	}
	var nb board = *b
	var seen [N]bool
	for _, p := range ps {
		if p.Sq < 0 || p.Sq >= N || b.filled(p.Sq) || seen[p.Sq] {
			return errTaken
		}
		seen[p.Sq] = true
		nb[p.Sq] = p.cell()
	}
	r0, c0 := rowCol(ps[0].Sq)
	sameRow, sameCol := true, true
	for _, p := range ps[1:] {
		rr, cc := rowCol(p.Sq)
		sameRow = sameRow && rr == r0
		sameCol = sameCol && cc == c0
	}
	if !sameRow && !sameCol {
		return errLine
	}
	// The main direction: the line of two or more tiles; for one tile, across if it has a neighbour across.
	dir := 0
	if len(ps) == 1 {
		if !nb.filled2(ps[0].Sq, 0) {
			dir = 1
		}
	} else if !sameRow {
		dir = 1
	}
	// No gap: every square from the first new tile to the last is filled.
	lo, hi := ps[0].Sq, ps[0].Sq
	for _, p := range ps {
		lo, hi = min(lo, p.Sq), max(hi, p.Sq)
	}
	for sq := lo; sq <= hi; sq += step[dir] {
		if !nb.filled(sq) {
			return errGap
		}
	}
	first := b.empty()
	if first {
		if !seen[centre] {
			return errCentre
		}
	} else {
		touch := false
		for _, p := range ps {
			for d := 0; d < 2 && !touch; d++ {
				for _, k := range []int{-1, 1} {
					if q := inLine(p.Sq, d, k); q >= 0 && b.filled(q) {
						touch = true
					}
				}
			}
		}
		if !touch {
			return errTouch
		}
	}
	r.Across = dir == 0
	add := func(sq, d int) {
		var buf []uint8
		if n := len(r.Words); n < len(old) {
			buf = old[n].Letters[:0]
		}
		w := nb.run(sq, d, &seen, vals, buf)
		if len(w.Letters) >= 2 {
			r.Words = append(r.Words, w)
		} else if n := len(r.Words); n < len(old) {
			old[n].Letters = w.Letters[:0] // keep the room for the next word
		}
	}
	add(ps[0].Sq, dir)
	for _, p := range ps {
		add(p.Sq, 1-dir)
	}
	if len(r.Words) == 0 {
		return errOneWord
	}
	for _, w := range r.Words {
		r.Base += w.Points
	}
	r.Many = R.Many[min(len(ps), len(R.Many)-1)]
	r.Cross = R.Cross * (len(r.Words) - 1)
	r.Total = r.Base + r.Many + r.Cross
	return nil
}

// filled2: whether square sq has a filled neighbour in direction dir.
func (b *board) filled2(sq, dir int) bool {
	for _, k := range []int{-1, 1} {
		if q := inLine(sq, dir, k); q >= 0 && b.filled(q) {
			return true
		}
	}
	return false
}

// run reads the word through sq in direction d on a board that holds the new tiles (fresh: their squares), and
// counts its points: letter values (a blank 0), a letter square doubles a new letter, a plus square adds R.Plus,
// and each new word square doubles the word. The letters go into buf (nil: new memory).
func (b *board) run(sq, d int, fresh *[N]bool, vals []int, buf []uint8) word {
	s := sq
	for {
		q := inLine(s, d, -1)
		if q < 0 || !b.filled(q) {
			break
		}
		s = q
	}
	w := word{Start: s, Dir: d, Letters: buf[:0]}
	mul, sum := 1, 0
	for q := s; q >= 0 && b.filled(q); q = inLine(q, d, 1) {
		l := b.letterAt(q)
		w.Letters = append(w.Letters, l)
		v := 0
		if b[q] > 0 {
			v = vals[l]
		}
		if fresh[q] {
			w.New++
			switch squares[q] {
			case letter2:
				v *= 2
			case word2:
				mul *= 2
			case plus5:
				sum += R.Plus
			}
		}
		sum += v
	}
	w.Points = sum * mul
	return w
}

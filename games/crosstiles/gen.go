package crosstiles

// The search for moves: for every line of the board and every anchor (an empty square beside a tile, or the
// centre on an empty board) it walks the word tree with the rack's letters, as a word may run through the anchor:
// a left part from the rack (or the tiles already left of the anchor), then the letters to the right. A square
// with tiles above or below lets only letters through that make a word with them (the cross set). Each call of
// the walk counts as a step; at the cap the search stops and keeps what it found (a cap by counts, not time).

// blankTile marks a blank in a rack.
const blankTile = -1

type search struct {
	d      *dict
	b      *board
	vals   []int
	count  [32]int // rack letters by letter
	blanks int
	cross  [2][N]uint32 // per direction of the move: letters an empty square takes (all bits: no tile across)
	anchor [N]bool
	steps  int
	cap    int
	path   []put
	dir    int
	found  func(ps []put)
}

const allLetters = ^uint32(0)

// newSearch prepares a search on board b for a rack (letter numbers, blankTile for a blank).
func newSearch(d *dict, b *board, vals []int, rack []int, cap int) *search {
	s := &search{d: d, b: b, vals: vals, cap: cap}
	for _, t := range rack {
		if t == blankTile {
			s.blanks++
		} else {
			s.count[t]++
		}
	}
	empty := b.empty()
	for sq := 0; sq < N; sq++ {
		if b.filled(sq) {
			continue
		}
		s.anchor[sq] = empty && sq == centre || !empty && (b.filled2(sq, 0) || b.filled2(sq, 1))
		for dir := 0; dir < 2; dir++ {
			s.cross[dir][sq] = s.crossSet(sq, 1-dir)
		}
	}
	return s
}

// crossSet: the letters that may stand on empty square sq so that the run through it in direction d is a word;
// all letters when no tile touches sq in direction d.
func (s *search) crossSet(sq, d int) uint32 {
	if !s.b.filled2(sq, d) {
		return allLetters
	}
	start := sq
	for {
		q := inLine(start, d, -1)
		if q < 0 || !s.b.filled(q) {
			break
		}
		start = q
	}
	n := 0
	for q := start; q != sq; q = inLine(q, d, 1) {
		if n = s.d.child(n, s.b.letterAt(q)); n < 0 {
			return 0
		}
	}
	var set uint32
	for c := s.d.kid[n]; c < s.d.kid[n+1]; c++ {
		m := int(c)
		ok := true
		for q := inLine(sq, d, 1); q >= 0 && s.b.filled(q); q = inLine(q, d, 1) {
			if m = s.d.child(m, s.b.letterAt(q)); m < 0 {
				ok = false
				break
			}
		}
		if ok && s.d.isEnd(m) {
			set |= 1 << s.d.letter[c]
		}
	}
	return set
}

// run walks every anchor in both directions; found gets each move (the slice is reused: copy it to keep it).
// It returns false when the cap stopped the search.
func (s *search) run(found func(ps []put)) bool {
	s.found = found
	for dir := 0; dir < 2; dir++ {
		s.dir = dir
		for sq := 0; sq < N; sq++ {
			if !s.anchor[sq] {
				continue
			}
			if s.steps > s.cap {
				return false
			}
			prev := inLine(sq, dir, -1)
			if prev >= 0 && s.b.filled(prev) {
				// The tiles left of the anchor are the left part.
				start := prev
				for {
					q := inLine(start, dir, -1)
					if q < 0 || !s.b.filled(q) {
						break
					}
					start = q
				}
				n := 0
				for q := start; q != sq && n >= 0; q = inLine(q, dir, 1) {
					n = s.d.child(n, s.b.letterAt(q))
				}
				if n >= 0 {
					s.right(n, sq, sq)
				}
				continue
			}
			// Free squares left of the anchor that are not anchors: room for a left part from the rack.
			limit := 0
			for q := prev; q >= 0 && !s.b.filled(q) && !s.anchor[q]; q = inLine(q, dir, -1) {
				limit++
			}
			s.left(0, sq, limit, 0)
		}
	}
	return s.steps <= s.cap
}

// left grows a left part of k letters from the rack (it will end just before the anchor), then walks right.
func (s *search) left(n, anchor, limit, k int) {
	s.steps++
	if s.steps > s.cap {
		return
	}
	// Place the k letters of the left part on their squares, then walk from the anchor.
	if k > 0 {
		base := len(s.path) - k
		for i := 0; i < k; i++ {
			s.path[base+i].Sq = inLine(anchor, s.dir, i-k)
		}
	}
	s.right(n, anchor, anchor)
	if k >= limit {
		return
	}
	for c := s.d.kid[n]; c < s.d.kid[n+1]; c++ {
		l := s.d.letter[c]
		if s.count[l] > 0 {
			s.count[l]--
			s.path = append(s.path, put{L: l})
			s.left(int(c), anchor, limit, k+1)
			s.path = s.path[:len(s.path)-1]
			s.count[l]++
		}
		if s.blanks > 0 {
			s.blanks--
			s.path = append(s.path, put{L: l, Blank: true})
			s.left(int(c), anchor, limit, k+1)
			s.path = s.path[:len(s.path)-1]
			s.blanks++
		}
	}
}

// right extends the word from square sq (node n holds the letters so far); a word that ends past the anchor
// with at least one new tile is a move.
func (s *search) right(n, sq, anchor int) {
	s.steps++
	if s.steps > s.cap {
		return
	}
	if sq < 0 || !s.b.filled(sq) {
		if s.d.isEnd(n) && len(s.path) > 0 && (sq < 0 || sq != anchor) && s.passed(sq, anchor) {
			s.found(s.path)
		}
		if sq < 0 {
			return
		}
		set := s.cross[s.dir][sq]
		next := inLine(sq, s.dir, 1)
		for c := s.d.kid[n]; c < s.d.kid[n+1]; c++ {
			l := s.d.letter[c]
			if set&(1<<l) == 0 {
				continue
			}
			if s.count[l] > 0 {
				s.count[l]--
				s.path = append(s.path, put{Sq: sq, L: l})
				s.right(int(c), next, anchor)
				s.path = s.path[:len(s.path)-1]
				s.count[l]++
			}
			if s.blanks > 0 {
				s.blanks--
				s.path = append(s.path, put{Sq: sq, L: l, Blank: true})
				s.right(int(c), next, anchor)
				s.path = s.path[:len(s.path)-1]
				s.blanks++
			}
		}
		return
	}
	if c := s.d.child(n, s.b.letterAt(sq)); c >= 0 {
		s.right(c, inLine(sq, s.dir, 1), anchor)
	}
}

// passed: the walk has left the anchor behind (sq is past it, or off the board after it).
func (s *search) passed(sq, anchor int) bool {
	if sq < 0 {
		return true
	}
	return sq > anchor
}

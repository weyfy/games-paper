// Package rules holds the laws of chess for the Games app: positions, legal moves, FEN, SAN and the end of a game.
// It is plain and checked with perft counts (rules_test.go); the engine (../blunder) only chooses moves.
package rules

import (
	"errors"
	"strconv"
	"strings"
)

// Pieces: positive white, negative black, 0 empty.
const (
	Empty  int8 = 0
	Pawn   int8 = 1
	Knight int8 = 2
	Bishop int8 = 3
	Rook   int8 = 4
	Queen  int8 = 5
	King   int8 = 6
)

// Castling rights.
const (
	WK uint8 = 1 << iota
	WQ
	BK
	BQ
)

// StartFEN is the normal start.
const StartFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

// Pos is one position. Squares: 0 = a1, 7 = h1, 56 = a8, 63 = h8.
type Pos struct {
	B      [64]int8
	White  bool // white to move
	Castle uint8
	EP     int8 // the square a pawn may take en passant, -1 none
	Half   int  // plies since the last capture or pawn move
	Full   int  // move number
}

// Move from one square to another; Promo is the piece type a pawn becomes, 0 otherwise.
type Move struct {
	From, To int8
	Promo    int8
}

func file(s int8) int8 { return s & 7 }
func rank(s int8) int8 { return s >> 3 }

// SquareName gives "e4" for a square.
func SquareName(s int8) string { return string(rune('a'+file(s))) + string(rune('1'+rank(s))) }

// ParseSquare reads "e4".
func ParseSquare(t string) (int8, bool) {
	if len(t) != 2 || t[0] < 'a' || t[0] > 'h' || t[1] < '1' || t[1] > '8' {
		return 0, false
	}
	return int8(t[1]-'1')*8 + int8(t[0]-'a'), true
}

// UCI gives "e2e4" or "e7e8q".
func (m Move) UCI() string {
	s := SquareName(m.From) + SquareName(m.To)
	if m.Promo != 0 {
		s += string("..nbrq"[m.Promo])
	}
	return s
}

const pieceLetters = ".PNBRQK"

// Letter gives the FEN letter of a piece: "P", "n", "" for empty.
func Letter(p int8) string {
	switch {
	case p > 0:
		return string(pieceLetters[p])
	case p < 0:
		return strings.ToLower(string(pieceLetters[-p]))
	}
	return ""
}

// ParseFEN reads a FEN and checks that the position can be played: one king each, no pawn on the first
// or last rank, the side not to move is not in check, castling rights and en passant square fit the board.
func ParseFEN(fen string) (Pos, error) {
	var p Pos
	f := strings.Fields(fen)
	if len(f) != 6 || len(fen) > 100 {
		return p, errors.New("FEN needs six fields")
	}
	ranks := strings.Split(f[0], "/")
	if len(ranks) != 8 {
		return p, errors.New("FEN needs eight ranks")
	}
	for i, row := range ranks {
		r := int8(7 - i)
		c := int8(0)
		for _, ch := range row {
			if ch >= '1' && ch <= '8' {
				c += int8(ch - '0')
				continue
			}
			lower := ch >= 'a' && ch <= 'z'
			up := ch
			if lower {
				up = ch - 32
			}
			k := strings.IndexRune(pieceLetters, up)
			if k <= 0 || c > 7 {
				return p, errors.New("bad FEN board")
			}
			v := int8(k)
			if lower {
				v = -v
			}
			p.B[r*8+c] = v
			c++
		}
		if c != 8 {
			return p, errors.New("bad FEN rank")
		}
	}
	switch f[1] {
	case "w":
		p.White = true
	case "b":
	default:
		return p, errors.New("bad side to move")
	}
	if f[2] != "-" {
		for _, ch := range f[2] {
			i := strings.IndexRune("KQkq", ch)
			if i < 0 || p.Castle&(1<<i) != 0 {
				return p, errors.New("bad castling field")
			}
			p.Castle |= 1 << i
		}
	}
	p.EP = -1
	if f[3] != "-" {
		s, ok := ParseSquare(f[3])
		if !ok {
			return p, errors.New("bad en passant square")
		}
		p.EP = s
	}
	var err1, err2 error
	p.Half, err1 = strconv.Atoi(f[4])
	p.Full, err2 = strconv.Atoi(f[5])
	if err1 != nil || err2 != nil || p.Half < 0 || p.Half > 200 || p.Full < 1 || p.Full > 9999 {
		return p, errors.New("bad move counters")
	}
	return p, p.check()
}

func (p *Pos) check() error {
	kings := [2]int{}
	for s, v := range p.B {
		if v == King {
			kings[0]++
		} else if v == -King {
			kings[1]++
		}
		if (v == Pawn || v == -Pawn) && (s < 8 || s >= 56) {
			return errors.New("a pawn on the first or last rank")
		}
	}
	if kings[0] != 1 || kings[1] != 1 {
		return errors.New("each side needs one king")
	}
	if p.Attacked(p.KingSq(!p.White), p.White) {
		return errors.New("the side not to move is in check")
	}
	need := map[uint8][2]int8{WK: {4, 7}, WQ: {4, 0}, BK: {60, 63}, BQ: {60, 56}}
	for right, sq := range need {
		if p.Castle&right == 0 {
			continue
		}
		k, r := King, Rook
		if right >= BK {
			k, r = -King, -Rook
		}
		if p.B[sq[0]] != k || p.B[sq[1]] != r {
			return errors.New("castling right without king and rook at home")
		}
	}
	if p.EP >= 0 {
		// The pawn that just moved two squares stands in front of the en passant square.
		if p.White && (rank(p.EP) != 5 || p.B[p.EP-8] != -Pawn || p.B[p.EP] != 0) ||
			!p.White && (rank(p.EP) != 2 || p.B[p.EP+8] != Pawn || p.B[p.EP] != 0) {
			return errors.New("en passant square does not fit")
		}
	}
	return nil
}

// FEN writes the position.
func (p *Pos) FEN() string {
	var b strings.Builder
	for r := int8(7); r >= 0; r-- {
		n := 0
		for c := int8(0); c < 8; c++ {
			v := p.B[r*8+c]
			if v == 0 {
				n++
				continue
			}
			if n > 0 {
				b.WriteByte(byte('0' + n))
				n = 0
			}
			b.WriteString(Letter(v))
		}
		if n > 0 {
			b.WriteByte(byte('0' + n))
		}
		if r > 0 {
			b.WriteByte('/')
		}
	}
	side := " b "
	if p.White {
		side = " w "
	}
	b.WriteString(side)
	c := ""
	for i, ch := range "KQkq" {
		if p.Castle&(1<<i) != 0 {
			c += string(ch)
		}
	}
	if c == "" {
		c = "-"
	}
	b.WriteString(c)
	ep := "-"
	if p.EP >= 0 {
		ep = SquareName(p.EP)
	}
	b.WriteString(" " + ep + " " + strconv.Itoa(p.Half) + " " + strconv.Itoa(p.Full))
	return b.String()
}

// KingSq finds the king of one side.
func (p *Pos) KingSq(white bool) int8 {
	k := King
	if !white {
		k = -King
	}
	for s := int8(0); s < 64; s++ {
		if p.B[s] == k {
			return s
		}
	}
	return -1
}

var (
	knightD = [8][2]int8{{1, 2}, {2, 1}, {2, -1}, {1, -2}, {-1, -2}, {-2, -1}, {-2, 1}, {-1, 2}}
	kingD   = [8][2]int8{{1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}, {0, -1}, {1, -1}}
	rookD   = [4][2]int8{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	bishopD = [4][2]int8{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}}
)

func step(s int8, d [2]int8) (int8, bool) {
	f, r := file(s)+d[0], rank(s)+d[1]
	if f < 0 || f > 7 || r < 0 || r > 7 {
		return 0, false
	}
	return r*8 + f, true
}

// Attacked tells whether side `byWhite` attacks square s.
func (p *Pos) Attacked(s int8, byWhite bool) bool {
	sign := int8(1)
	if !byWhite {
		sign = -1
	}
	// Pawns attack diagonally forward: look one rank back from s.
	for _, df := range [2]int8{-1, 1} {
		if t, ok := step(s, [2]int8{df, -sign}); ok && p.B[t] == sign*Pawn {
			return true
		}
	}
	for _, d := range knightD {
		if t, ok := step(s, d); ok && p.B[t] == sign*Knight {
			return true
		}
	}
	for _, d := range kingD {
		if t, ok := step(s, d); ok && p.B[t] == sign*King {
			return true
		}
	}
	for _, d := range rookD {
		for t, ok := step(s, d); ok; t, ok = step(t, d) {
			if v := p.B[t]; v != 0 {
				if v == sign*Rook || v == sign*Queen {
					return true
				}
				break
			}
		}
	}
	for _, d := range bishopD {
		for t, ok := step(s, d); ok; t, ok = step(t, d) {
			if v := p.B[t]; v != 0 {
				if v == sign*Bishop || v == sign*Queen {
					return true
				}
				break
			}
		}
	}
	return false
}

// InCheck tells whether the side to move is in check.
func (p *Pos) InCheck() bool { return p.Attacked(p.KingSq(p.White), !p.White) }

func (p *Pos) mine(v int8) bool   { return v != 0 && (v > 0) == p.White }
func (p *Pos) theirs(v int8) bool { return v != 0 && (v > 0) != p.White }

// pseudo lists moves without checking that the own king is safe afterwards.
func (p *Pos) pseudo(out []Move) []Move {
	sign := int8(1)
	if !p.White {
		sign = -1
	}
	for s := int8(0); s < 64; s++ {
		v := p.B[s]
		if !p.mine(v) {
			continue
		}
		switch v * sign {
		case Pawn:
			fwd := 8 * sign
			last := (sign == 1 && rank(s) == 6) || (sign == -1 && rank(s) == 1)
			add := func(to int8) {
				if last {
					for _, pr := range [4]int8{Queen, Rook, Bishop, Knight} {
						out = append(out, Move{s, to, pr})
					}
				} else {
					out = append(out, Move{s, to, 0})
				}
			}
			if t := s + fwd; p.B[t] == 0 {
				add(t)
				home := (sign == 1 && rank(s) == 1) || (sign == -1 && rank(s) == 6)
				if t2 := t + fwd; home && p.B[t2] == 0 {
					out = append(out, Move{s, t2, 0})
				}
			}
			for _, df := range [2]int8{-1, 1} {
				t, ok := step(s, [2]int8{df, sign})
				if !ok {
					continue
				}
				if p.theirs(p.B[t]) {
					add(t)
				} else if t == p.EP {
					out = append(out, Move{s, t, 0})
				}
			}
		case Knight, King:
			ds := knightD
			if v*sign == King {
				ds = kingD
			}
			for _, d := range ds {
				if t, ok := step(s, d); ok && !p.mine(p.B[t]) {
					out = append(out, Move{s, t, 0})
				}
			}
		default:
			var ds [][2]int8
			if a := v * sign; a == Rook || a == Queen {
				ds = append(ds, rookD[:]...)
			}
			if a := v * sign; a == Bishop || a == Queen {
				ds = append(ds, bishopD[:]...)
			}
			for _, d := range ds {
				for t, ok := step(s, d); ok; t, ok = step(t, d) {
					if p.mine(p.B[t]) {
						break
					}
					out = append(out, Move{s, t, 0})
					if p.B[t] != 0 {
						break
					}
				}
			}
		}
	}
	// Castling: king and rook at home (rights), squares between empty, king not in, through or into check.
	k, base := int8(4), int8(0)
	rights := [2]uint8{WK, WQ}
	if !p.White {
		base = 56
		rights = [2]uint8{BK, BQ}
	}
	k += base
	if p.Castle&rights[0] != 0 && p.B[base+5] == 0 && p.B[base+6] == 0 &&
		!p.Attacked(k, !p.White) && !p.Attacked(base+5, !p.White) && !p.Attacked(base+6, !p.White) {
		out = append(out, Move{k, base + 6, 0})
	}
	if p.Castle&rights[1] != 0 && p.B[base+3] == 0 && p.B[base+2] == 0 && p.B[base+1] == 0 &&
		!p.Attacked(k, !p.White) && !p.Attacked(base+3, !p.White) && !p.Attacked(base+2, !p.White) {
		out = append(out, Move{k, base + 2, 0})
	}
	return out
}

// Play returns the position after m. It does not check legality: use Legal first.
func (p Pos) Play(m Move) Pos {
	v := p.B[m.From]
	a := v
	if a < 0 {
		a = -a
	}
	sign := int8(1)
	if v < 0 {
		sign = -1
	}
	capture := p.B[m.To] != 0
	p.B[m.To] = v
	p.B[m.From] = 0
	if a == Pawn && m.To == p.EP {
		p.B[m.To-8*sign] = 0
		capture = true
	}
	if m.Promo != 0 {
		p.B[m.To] = sign * m.Promo
	}
	if a == King && (m.To-m.From == 2 || m.From-m.To == 2) {
		if m.To > m.From {
			p.B[m.To-1], p.B[m.To+1] = p.B[m.To+1], 0
		} else {
			p.B[m.To+1], p.B[m.To-2] = p.B[m.To-2], 0
		}
	}
	p.EP = -1
	if a == Pawn && (m.To-m.From == 16 || m.From-m.To == 16) {
		p.EP = (m.From + m.To) / 2
	}
	// Rights go when the king or a rook leaves home or a rook is taken at home.
	for _, s := range [2]int8{m.From, m.To} {
		switch s {
		case 4:
			p.Castle &^= WK | WQ
		case 60:
			p.Castle &^= BK | BQ
		case 0:
			p.Castle &^= WQ
		case 7:
			p.Castle &^= WK
		case 56:
			p.Castle &^= BQ
		case 63:
			p.Castle &^= BK
		}
	}
	if a == Pawn || capture {
		p.Half = 0
	} else {
		p.Half++
	}
	if !p.White {
		p.Full++
	}
	p.White = !p.White
	return p
}

// Legal lists every legal move.
func (p *Pos) Legal() []Move {
	var out []Move
	for _, m := range p.pseudo(make([]Move, 0, 64)) {
		q := p.Play(m)
		if !q.Attacked(q.KingSq(p.White), q.White) {
			out = append(out, m)
		}
	}
	return out
}

// Find returns the legal move written as UCI, if there is one.
func (p *Pos) Find(uci string) (Move, bool) {
	for _, m := range p.Legal() {
		if m.UCI() == uci {
			return m, true
		}
	}
	return Move{}, false
}

// SAN writes a legal move in standard algebraic notation (Nf3, exd5, O-O, e8=Q+, Qh4#).
func (p *Pos) SAN(m Move) string {
	v := p.B[m.From]
	a := v
	if a < 0 {
		a = -a
	}
	var s string
	switch {
	case a == King && m.To-m.From == 2:
		s = "O-O"
	case a == King && m.From-m.To == 2:
		s = "O-O-O"
	case a == Pawn:
		if file(m.From) != file(m.To) {
			s = SquareName(m.From)[:1] + "x"
		}
		s += SquareName(m.To)
		if m.Promo != 0 {
			s += "=" + string(pieceLetters[m.Promo])
		}
	default:
		s = string(pieceLetters[a])
		sameFile, sameRank, other := false, false, false
		for _, o := range p.Legal() {
			if o.To == m.To && o.From != m.From && p.B[o.From] == v {
				other = true
				sameFile = sameFile || file(o.From) == file(m.From)
				sameRank = sameRank || rank(o.From) == rank(m.From)
			}
		}
		if other {
			switch {
			case !sameFile:
				s += SquareName(m.From)[:1]
			case !sameRank:
				s += SquareName(m.From)[1:]
			default:
				s += SquareName(m.From)
			}
		}
		if p.B[m.To] != 0 {
			s += "x"
		}
		s += SquareName(m.To)
	}
	q := p.Play(m)
	if q.InCheck() {
		if len(q.Legal()) == 0 {
			s += "#"
		} else {
			s += "+"
		}
	}
	return s
}

// Key identifies a position for the repetition rule: board, side, rights and a usable en passant square.
func (p *Pos) Key() string {
	q := *p
	if q.EP >= 0 {
		usable := false
		for _, m := range q.Legal() {
			if m.To == q.EP && (q.B[m.From] == Pawn || q.B[m.From] == -Pawn) {
				usable = true
			}
		}
		if !usable {
			q.EP = -1
		}
	}
	q.Half, q.Full = 0, 1
	return q.FEN()
}

// Insufficient tells whether neither side can mate: K v K, K+minor v K, K+B v K+B with bishops on one colour.
func (p *Pos) Insufficient() bool {
	var minors []int8
	var bishopColours []int8
	for s, v := range p.B {
		a := v
		if a < 0 {
			a = -a
		}
		switch a {
		case Empty, King:
		case Knight:
			minors = append(minors, v)
		case Bishop:
			minors = append(minors, v)
			bishopColours = append(bishopColours, (file(int8(s))+rank(int8(s)))&1)
		default:
			return false
		}
	}
	if len(minors) <= 1 {
		return true
	}
	if len(minors) == len(bishopColours) {
		for _, c := range bishopColours {
			if c != bishopColours[0] {
				return false
			}
		}
		return true
	}
	return false
}

package solo

import "errors"

// Suit of a face: 0 spades, 1 hearts, 2 diamonds, 3 clubs.
func Suit(f int) int { return f / 13 }

// Rank of a face: 1 ace ... 13 king.
func Rank(f int) int { return f%13 + 1 }

// Red: hearts and diamonds.
func Red(f int) bool { s := f / 13; return s == 1 || s == 2 }

// NewTable makes n empty piles (each with an empty list, so that a save writes [] and not null).
func NewTable(n int) Table {
	t := Table{P: make([]Pile, n)}
	for i := range t.P {
		t.P[i].C = []int{}
	}
	return t
}

// Names makes piles named prefix0, prefix1, ... of one role.
func Names(prefix string, n int, r Role) []PileDef {
	out := make([]PileDef, n)
	for i := range out {
		out[i] = PileDef{Name: prefix + itoa(i), Role: r}
	}
	return out
}

func itoa(i int) string {
	if i < 10 {
		return string(rune('0' + i))
	}
	return itoa(i/10) + string(rune('0'+i%10))
}

// CheckFound tests a foundation that is built up in one suit from the ace: faces of k, all face up.
func CheckFound(k Kind, p Pile, suit int) error {
	if p.D != 0 {
		return errors.New("a foundation card lies face down")
	}
	for i, c := range p.C {
		f := k.Face(c)
		if Rank(f) != i+1 || (suit >= 0 && Suit(f) != suit) {
			return errors.New("a foundation out of order")
		}
	}
	return nil
}

// Down counts the face-down cards of piles from..to-1.
func Down(t *Table, from, to int) int {
	n := 0
	for i := from; i < to; i++ {
		n += t.P[i].D
	}
	return n
}

// Count counts the cards of piles from..to-1.
func Count(t *Table, from, to int) int {
	n := 0
	for i := from; i < to; i++ {
		n += len(t.P[i].C)
	}
	return n
}

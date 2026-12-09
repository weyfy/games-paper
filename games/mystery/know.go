package mystery

import (
	"math/bits"
	"slices"
)

// know is what one place knows: its hand, the open cards, the public log with only the cards shown to it,
// and the public state of play. A tablet seat decides from this alone; the sheet fills itself from it.
type know struct {
	P, H, Me int
	Hand     []int
	Open     []int
	Log      []event // Shown: the card if this place saw it, -1 none, -2 a card shown that it did not see; only wrong final answers
	Lanterns [maxPlaces]int
	Brig     [maxPlaces]int
	Wrong    [maxPlaces]int
	Turns    int
}

// knowFor copies what place p knows.
func (g *state) knowFor(p int) know {
	k := know{P: g.Places, H: handSize(g.Places), Me: p, Hand: slices.Clone(g.Hands[p]), Open: slices.Clone(g.Open),
		Lanterns: g.d.lanterns, Brig: g.d.brig, Wrong: g.d.wrong, Turns: g.d.turns}
	k.Log = make([]event, 0, len(g.Log))
	for _, e := range g.Log {
		if !e.question() && g.right(e.Guess) {
			continue // the right answer ends the game: every final answer in the log of a place is a wrong one
		}
		e.Ask, e.Guess = slices.Clone(e.Ask), slices.Clone(e.Guess)
		if e.Shown >= 0 && e.By != p && e.To != p {
			e.Shown = -2
		}
		k.Log = append(k.Log, e)
	}
	return k
}

func (k *know) out(p int) bool { return k.Wrong[p] >= outAfter }

// lastChance: this turn is the place's last one before the tide.
func (k *know) lastChance() bool { return k.Turns+k.P >= tide*k.P }

// poss holds, for each card, where it may be: bit p for place p, ansBit for the answer; 0 for an open card.
type poss [nCards]uint8

func (k *know) places() uint8 { return uint8(1)<<k.P - 1 }

// start: the masks from the hand, the open cards and the cards shown to this place.
func (k *know) start() poss {
	var m poss
	for c := range nCards {
		m[c] = (k.places() | ansBit) &^ (1 << k.Me)
	}
	for _, c := range k.Hand {
		m[c] = 1 << k.Me
	}
	for _, c := range k.Open {
		m[c] = 0
	}
	for _, e := range k.Log {
		if e.question() && e.Shown >= 0 {
			m[e.Shown] = 1 << e.To
		}
	}
	return m
}

// deduce draws every sure conclusion that follows by plain rules, step by step, until none is new:
// a seat holds exactly H cards, the answer holds one card of each kind, each count is right, and a wrong
// final answer is not the answer. full false keeps only the simplest rules: counts of none and of all.
// ok is false when the facts contradict each other (a save that lies, or a forgetful seat's own mistake).
func (k *know) deduce(m poss, full bool) (poss, bool) {
	for {
		before := m
		for _, e := range k.Log {
			if !e.question() {
				continue
			}
			bit := uint8(1) << e.To
			yes, maybe := 0, 0
			for _, c := range e.Ask {
				switch {
				case m[c] == bit:
					yes++
				case m[c]&bit != 0:
					maybe++
				}
			}
			switch {
			case e.Count == 0 || (full && yes == e.Count):
				for _, c := range e.Ask {
					if m[c] != bit {
						m[c] &^= bit
					}
				}
			case e.Count == len(e.Ask) || (full && yes+maybe == e.Count):
				for _, c := range e.Ask {
					if m[c]&bit != 0 {
						m[c] = bit
					}
				}
			}
		}
		if full {
			for p := range k.P {
				bit := uint8(1) << p
				sure, may := 0, 0
				for c := range nCards {
					if m[c] == bit {
						sure++
					} else if m[c]&bit != 0 {
						may++
					}
				}
				switch {
				case sure == k.H:
					for c := range nCards {
						if m[c] != bit {
							m[c] &^= bit
						}
					}
				case sure+may == k.H:
					for c := range nCards {
						if m[c]&bit != 0 {
							m[c] = bit
						}
					}
				}
			}
			for _, e := range k.Log {
				if e.question() {
					continue
				}
				sure, open := 0, -1
				for _, c := range e.Guess {
					if m[c] == ansBit {
						sure++
					} else {
						open = c
					}
				}
				if sure == kinds-1 {
					m[open] &^= ansBit
				}
			}
		}
		for kd := range kinds {
			sure, may, last := 0, 0, -1
			for c := firsts[kd]; c < firsts[kd+1]; c++ {
				if m[c] == ansBit {
					sure++
				} else if m[c]&ansBit != 0 {
					may++
					last = c
				}
			}
			switch {
			case sure > 1 || sure+may == 0:
				return m, false
			case sure == 1:
				for c := firsts[kd]; c < firsts[kd+1]; c++ {
					if m[c] != ansBit {
						m[c] &^= ansBit
					}
				}
			case may == 1:
				m[last] = ansBit
			}
		}
		for c := range nCards {
			if m[c] == 0 && !slices.Contains(k.Open, c) {
				return m, false
			}
		}
		if m == before {
			return m, true
		}
	}
}

// sure: the place of a card when only one is left (maxPlaces for the answer), else -1.
func sure(x uint8) int {
	if x == 0 || bits.OnesCount8(x) != 1 {
		return -1
	}
	return bits.TrailingZeros8(x)
}

// candidates: the answers that the masks still allow, without the wrong final answers.
func (k *know) candidates(m poss) [][3]int {
	var by [kinds][]int
	for c := range nCards {
		if m[c]&ansBit != 0 {
			by[kindOf(c)] = append(by[kindOf(c)], c)
		}
	}
	out := [][3]int{}
	for _, a := range by[0] {
		for _, b := range by[1] {
			for _, c := range by[2] {
				t := [3]int{a, b, c}
				if !k.ruledOut(t) {
					out = append(out, t)
				}
			}
		}
	}
	return out
}

func (k *know) ruledOut(t [3]int) bool {
	for _, e := range k.Log {
		if !e.question() && slices.Equal(e.Guess, t[:]) {
			return true
		}
	}
	return false
}

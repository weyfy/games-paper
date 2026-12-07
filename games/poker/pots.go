package poker

import "slices"

// Pot is one pot of a hand: the chips, the seats that may win it, and after the showdown its winners.
type Pot struct {
	Amount  int   `json:"amount"`
	Seats   []int `json:"seats"`
	Winners []int `json:"winners,omitempty"`
}

// layer splits what each seat put in this hand into the main pot and side pots. A seat that folded pays
// in but wins nothing. Each level of a live seat's total starts a new pot: a seat all in for less plays
// only for the pots up to its level. The caller has already returned an uncalled bet.
func layer(put []int, live []bool) []Pot {
	var levels []int
	for i, p := range put {
		if live[i] && p > 0 && !slices.Contains(levels, p) {
			levels = append(levels, p)
		}
	}
	slices.Sort(levels)
	var pots []Pot
	prev := 0
	for _, l := range levels {
		pot := Pot{}
		for i, p := range put {
			pot.Amount += min(p, l) - min(p, prev)
			if live[i] && p >= l {
				pot.Seats = append(pot.Seats, i)
			}
		}
		pots = append(pots, pot)
		prev = l
	}
	// Chips of a folded seat above the highest live level (it cannot happen after an uncalled bet came
	// back, but no chip may vanish): they go to the last pot.
	extra := 0
	for _, p := range put {
		extra += max(p-prev, 0)
	}
	if extra > 0 && len(pots) == 0 {
		pot := Pot{}
		for i := range put {
			if live[i] {
				pot.Seats = append(pot.Seats, i)
			}
		}
		pots = append(pots, pot)
	}
	if extra > 0 {
		pots[len(pots)-1].Amount += extra
	}
	return pots
}

// award gives each pot to its best eligible hands and returns the chips won per seat. Equal hands split
// the pot; the odd chips go one each to the winners in turn from the first seat left of the button.
// scores of seats that hold no hand do not matter: a pot with one seat goes to it unseen.
func award(pots []Pot, scores []Score, button int) []int {
	n := len(scores)
	won := make([]int, n)
	for k := range pots {
		p := &pots[k]
		var best Score
		for _, s := range p.Seats {
			best = max(best, scores[s])
		}
		p.Winners = nil
		for d := 1; d <= n; d++ {
			s := (button + d) % n
			if slices.Contains(p.Seats, s) && (len(p.Seats) == 1 || scores[s] == best) {
				p.Winners = append(p.Winners, s)
			}
		}
		if len(p.Winners) == 0 {
			continue
		}
		share, odd := p.Amount/len(p.Winners), p.Amount%len(p.Winners)
		for i, s := range p.Winners {
			won[s] += share
			if i < odd {
				won[s]++
			}
		}
		slices.Sort(p.Winners)
	}
	return won
}

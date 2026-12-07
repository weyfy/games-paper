package poker

import (
	"math/rand/v2"

	"gamespaper/kit/cards"
)

// decide picks a computer player's move. It takes the player's own view and nothing else: the same cards
// and numbers a person in that seat sees, never the deck or another hand. No learning, no file, no network.
//
//   - Level 1 plays loose: it calls a lot, raises now and then with nothing, and folds late.
//   - Level 2 weighs its chance to win (a few hundred random deals of the unseen cards) against the price.
//   - Level 3 deals a thousand, counts its outs on the flop and the turn, keeps to the pot odds, raises its
//     draws now and then and bluffs a little when the others check.
func decide(v view, level int, rnd *rand.Rand) action {
	if !v.MyTurn {
		return action{Check: true}
	}
	me := v.Seats[v.Seat]
	opp, pot := 0, 0
	for i, s := range v.Seats {
		if i != v.Seat && s.Hidden > 0 {
			opp++
		}
		pot += s.Bet
	}
	for _, p := range v.Pots {
		pot += p.Amount
	}
	sims := [...]int{0, 150, 400, 1000}[level]
	eq := equity(me.Cards, v.Board, max(opp, 1), sims, rnd)
	call := float64(v.ToCall)
	odds := call / float64(pot+v.ToCall) // the share of the pot after the call that the call pays
	stack := float64(me.Chips + me.Bet)
	big := call > 0.4*stack // the call costs a large part of the chips
	fair := 1 / float64(max(opp, 1)+1)
	r := rnd.Float64()

	switch level {
	case 1:
		switch {
		case eq > fair+0.3 || r < 0.08:
			return raiseOr(v, call > 0, "half", "min", "pot")
		case v.CanCheck:
			return action{Check: true}
		case eq > odds-0.15 || (!big && r < 0.5):
			return action{Call: true}
		}
		return action{Fold: true}
	case 2:
		switch {
		case eq > fair+0.35 && r < 0.7:
			return raiseOr(v, call > 0, "pot", "half", "min")
		case eq > fair+0.2 && r < 0.5:
			return raiseOr(v, call > 0, "half", "min", "pot")
		case v.CanCheck:
			return action{Check: true}
		case eq >= odds && (!big || eq > fair+0.1):
			return action{Call: true}
		}
		return action{Fold: true}
	}
	// Level 3.
	outs := 0
	if len(v.Board) == 3 || len(v.Board) == 4 {
		outs = countOuts(me.Cards, v.Board)
	}
	// With cards to come, outs times two per card is a second guess at the chance; the larger counts.
	if outs > 0 {
		left := float64(5 - len(v.Board))
		eq = max(eq, min(0.9, float64(outs)*0.02*left*0.9))
	}
	switch {
	case eq > fair+0.4:
		return raiseOr(v, call > 0, "pot", "half", "min")
	case eq > fair+0.22 && r < 0.6:
		return raiseOr(v, call > 0, "half", "min", "pot")
	case outs >= 8 && r < 0.3 && !big:
		return raiseOr(v, call > 0, "half", "min") // a draw: raise now and then
	case v.CanCheck && len(v.Board) >= 4 && opp <= 2 && r < 0.12:
		return raiseOr(v, false, "half", "min") // a small bluff when checked to
	case v.CanCheck:
		return action{Check: true}
	case eq >= odds+0.02 && (!big || eq > fair+0.15):
		return action{Call: true}
	}
	return action{Fold: true}
}

// raiseOr makes the first raise of the kinds that the view offers; else a call (or check).
func raiseOr(v view, facing bool, kinds ...string) action {
	for _, k := range kinds {
		for _, r := range v.Raises {
			if r.Kind == k {
				return action{Raise: k}
			}
		}
	}
	if v.CanCheck {
		return action{Check: true}
	}
	if facing && v.CanCall {
		return action{Call: true}
	}
	if v.CanCall {
		return action{Call: true}
	}
	return action{Fold: true}
}

// unseen lists the cards that the player does not see.
func unseen(hole, board []cards.Card) []cards.Card {
	out := make([]cards.Card, 0, cards.Size)
	for _, c := range cards.Deck52() {
		if !cards.Has(hole, c) && !cards.Has(board, c) {
			out = append(out, c)
		}
	}
	return out
}

// equity is the share of the pot the hand wins against opp random hands, from sims random deals of the
// unseen cards (ties share).
func equity(hole, board []cards.Card, opp, sims int, rnd *rand.Rand) float64 {
	if len(hole) != 2 || sims <= 0 {
		return 0
	}
	deck := unseen(hole, board)
	need := 2*opp + 5 - len(board)
	if need > len(deck) {
		return 0
	}
	mine := make([]cards.Card, 0, 7)
	theirs := make([]cards.Card, 0, 7)
	full := make([]cards.Card, 0, 5)
	won := 0.0
	for k := 0; k < sims; k++ {
		for i := 0; i < need; i++ { // a partial shuffle: the first need cards are a random draw
			j := i + rnd.IntN(len(deck)-i)
			deck[i], deck[j] = deck[j], deck[i]
		}
		full = append(append(full[:0], board...), deck[2*opp:need]...)
		my := Evaluate(append(append(mine[:0], hole...), full...))
		best, ties := true, 0
		for o := 0; o < opp && best; o++ {
			s := Evaluate(append(append(theirs[:0], deck[2*o:2*o+2]...), full...))
			switch {
			case s > my:
				best = false
			case s == my:
				ties++
			}
		}
		if best {
			won += 1 / float64(ties+1)
		}
	}
	return won / float64(sims)
}

// countOuts counts the unseen cards that lift the hand to a better kind (two pair or more) that the board
// alone would not give.
func countOuts(hole, board []cards.Card) int {
	now := Evaluate(append(append([]cards.Card{}, hole...), board...)).Category()
	n := 0
	for _, c := range unseen(hole, board) {
		after := Evaluate(append(append(append([]cards.Card{}, hole...), board...), c)).Category()
		if after <= now || after < TwoPair {
			continue
		}
		b := append(append([]cards.Card{}, board...), c)
		if len(b) >= 5 && Evaluate(b).Category() >= after {
			continue
		}
		n++
	}
	return n
}

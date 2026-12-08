package cribbage

import (
	"math/rand/v2"

	"gamespaper/kit/cards"
)

// The tablet's work is capped by a count of hand counts, not by the clock: at level 3 the crib choice counts
// each of the 15 ways to keep four with each of the 46 starters, and the crib with cribSamples dealt guesses.
const (
	cribSamples = 40
	maxCounts   = 15*46 + 15*cribSamples // the most hand counts of one crib choice
)

// chooseCrib picks the two cards a hand of six gives to the crib. It reads only the own six cards.
// Level 1 keeps the four that count most alone; level 2 the four that count most on average over every
// starter, with the two given counted for the own crib or against the other's; level 3 also deals the crib
// out: the two given with two unknown cards and a starter, cribSamples times. work, if set, counts hand counts.
func chooseCrib(hand []cards.Card, myCrib bool, level int, rnd *rand.Rand, work *int) [2]cards.Card {
	unseen := []cards.Card{}
	for _, c := range cards.Deck52() {
		if !cards.Has(hand, c) {
			unseen = append(unseen, c)
		}
	}
	best, bestVal := [2]cards.Card{}, -1e9
	for i := 0; i < len(hand); i++ {
		for j := i + 1; j < len(hand); j++ {
			keep := make([]cards.Card, 0, kept)
			for k, c := range hand {
				if k != i && k != j {
					keep = append(keep, c)
				}
			}
			give := [2]cards.Card{hand[i], hand[j]}
			v := 0.0
			switch level {
			case 1:
				v = float64(alone(keep))
			default:
				for _, st := range unseen {
					v += float64(total(countHand(keep, st, false)))
					tick(work)
				}
				v /= float64(len(unseen))
				crib := float64(alone(give[:])) + 0.5*float64(fives(give[:]))
				if level == 3 {
					crib = guessCrib(give, unseen, rnd, work)
				}
				if myCrib {
					v += crib
				} else {
					v -= crib
				}
			}
			v += rnd.Float64() * 0.01 // ties at random
			if v > bestVal {
				best, bestVal = give, v
			}
		}
	}
	return best
}

func tick(work *int) {
	if work != nil {
		*work++
	}
}

// alone: the points of cards without a starter: fifteens, pairs, runs of the cards themselves.
func alone(cs []cards.Card) int {
	n := 0
	for m := 1; m < 1<<len(cs); m++ {
		s, k := 0, 0
		var pick []cards.Card
		for i, c := range cs {
			if m&(1<<i) != 0 {
				s += value(c)
				k++
				pick = append(pick, c)
			}
		}
		if s == 15 {
			n += 2
		}
		if k == 2 && pick[0].Rank() == pick[1].Rank() {
			n += 2
		}
		if k >= 3 && k == len(cs) && isRun(pick) {
			n += k
		}
	}
	return n
}

func fives(cs []cards.Card) int {
	n := 0
	for _, c := range cs {
		if c.Rank() == 5 {
			n++
		}
	}
	return n
}

// guessCrib: the average count of a crib with the two given cards, two unknown cards and a starter.
func guessCrib(give [2]cards.Card, unseen []cards.Card, rnd *rand.Rand, work *int) float64 {
	sum := 0
	for range cribSamples {
		a := rnd.IntN(len(unseen))
		b := rnd.IntN(len(unseen) - 1)
		if b >= a {
			b++
		}
		st := rnd.IntN(len(unseen))
		for st == a || st == b {
			st = rnd.IntN(len(unseen))
		}
		crib := []cards.Card{give[0], give[1], unseen[a], unseen[b]}
		sum += total(countHand(crib, unseen[st], true))
		tick(work)
	}
	return float64(sum) / cribSamples
}

// choosePlay picks the tablet's card in the play. It reads its own hand, the pile, the count and the open
// cards (seen: the own hand, the cards played, the starter); never the other hand. The hand holds a card that
// fits under 31. Level 1 plays a fitting card at random; level 2 takes the most points now and does not leave
// 5 or 21 (an easy 15 or 31 for the other); level 3 also weighs the other's best answer over the unseen cards.
func choosePlay(hand, pile []cards.Card, count int, seen []cards.Card, level int, rnd *rand.Rand, work *int) cards.Card {
	var fit []cards.Card
	for _, c := range hand {
		if count+value(c) <= 31 {
			fit = append(fit, c)
		}
	}
	if len(fit) == 0 {
		return hand[0] // not called: the play gives the turn only to a seat that can play
	}
	if level == 1 {
		return fit[rnd.IntN(len(fit))]
	}
	// The unseen cards by rank, for level 3: what the other may hold.
	var unseen [cards.King + 1]int
	left := 0
	for _, c := range cards.Deck52() {
		if !cards.Has(seen, c) {
			unseen[c.Rank()]++
			left++
		}
	}
	best, bestVal := fit[0], -1e9
	for _, c := range fit {
		p := append(append([]cards.Card{}, pile...), c)
		n := count + value(c)
		v := float64(total(pegPoints(p, n)))
		tick(work)
		if n == 5 || n == 21 {
			v -= 1.5
		}
		if level == 3 && left > 0 && n < 31 {
			// The other's answer: the points of each rank it may play, weighed by the unseen cards of it.
			ans := 0.0
			for r := cards.Ace; r <= cards.King; r++ {
				if unseen[r] == 0 || n+min(r, 10) > 31 {
					continue
				}
				q := append(append([]cards.Card{}, p...), cards.Of(r, 0))
				ans += float64(unseen[r]) * float64(total(pegPoints(q, n+min(r, 10))))
				tick(work)
			}
			v -= 0.9 * ans / float64(left)
		}
		v += rnd.Float64() * 0.01
		if v > bestVal {
			best, bestVal = c, v
		}
	}
	return best
}

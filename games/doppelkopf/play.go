package doppelkopf

import (
	"sort"

	"gamespaper/kit/cards"
)

// The kinds of game: the trump row the play follows. The normal game, the wedding, poverty and the silent
// wedding use the normal row, as the diamond solo does.
const (
	kindNormal    = "normal"
	kindDiamonds  = "diamonds"
	kindHearts    = "hearts"
	kindSpades    = "spades"
	kindClubs     = "clubs"
	kindQueens    = "queens"
	kindJacks     = "jacks"
	kindFleshless = "fleshless"
)

// soloKinds: the solos a player may name, in the order of the screen.
var soloKinds = []string{kindDiamonds, kindHearts, kindSpades, kindClubs, kindQueens, kindJacks, kindFleshless}

func isSoloKind(k string) bool {
	for _, x := range soloKinds {
		if x == k {
			return true
		}
	}
	return false
}

func validKind(k string) bool { return k == kindNormal || isSoloKind(k) }

// Cards by name.
var (
	tenHearts   = cards.Of(10, cards.Hearts)
	queenClubs  = cards.Of(cards.Queen, cards.Clubs)
	jackClubs   = cards.Of(cards.Jack, cards.Clubs)
	aceDiamonds = cards.Of(cards.Ace, cards.Diamonds)
)

// pack: the cards of one copy of the pack: A 10 K Q J 9 of each suit, without the nines by the home rule.
func pack(noNines bool) []cards.Card {
	if noNines {
		return cards.Deck(cards.Ace, 10, cards.Jack, cards.Queen, cards.King)
	}
	return cards.Deck24()
}

// fullPack: both copies, 48 cards (40 without the nines).
func fullPack(noNines bool) []cards.Card {
	p := pack(noNines)
	return append(append([]cards.Card{}, p...), p...)
}

// worth: the card points of one card: ace 11, ten 10, king 4, queen 3, jack 2, nine none; 240 in the pack.
func worth(c cards.Card) int {
	switch c.Rank() {
	case cards.Ace:
		return 11
	case 10:
		return 10
	case cards.King:
		return 4
	case cards.Queen:
		return 3
	case cards.Jack:
		return 2
	}
	return 0
}

func points(cs []cards.Card) int {
	n := 0
	for _, c := range cs {
		n += worth(c)
	}
	return n
}

// trumpSuit: the suit whose cards join the trumps in a game of kind; -1 when none does.
func trumpSuit(kind string) int {
	switch kind {
	case kindNormal, kindDiamonds:
		return cards.Diamonds
	case kindHearts:
		return cards.Hearts
	case kindSpades:
		return cards.Spades
	case kindClubs:
		return cards.Clubs
	}
	return -1
}

// isTrump: in the normal row and the suit solos the ten of hearts, the queens, the jacks and the trump suit;
// in the queen solo the queens, in the jack solo the jacks; in the fleshless solo nothing.
func isTrump(kind string, c cards.Card) bool {
	switch kind {
	case kindQueens:
		return c.Rank() == cards.Queen
	case kindJacks:
		return c.Rank() == cards.Jack
	case kindFleshless:
		return false
	}
	return c == tenHearts || c.Rank() == cards.Queen || c.Rank() == cards.Jack || c.Suit() == trumpSuit(kind)
}

const trumpGroup = 4

// group: the group a card follows: trump, else its suit.
func group(kind string, c cards.Card) int {
	if isTrump(kind, c) {
		return trumpGroup
	}
	return c.Suit()
}

// suitOrder: clubs above spades above hearts above diamonds, for the queens and jacks among the trumps.
var suitOrder = [4]int{cards.Spades: 2, cards.Hearts: 1, cards.Diamonds: 0, cards.Clubs: 3}

// strength: the order within a group, higher wins. Trumps: ten of hearts, the queens, the jacks (clubs, spades,
// hearts, diamonds), then the trump suit's ace, ten, king, nine. Side cards: ace, ten, king, queen, jack, nine.
func strength(kind string, c cards.Card) int {
	plain := [...]int{0, 6, 0, 0, 0, 0, 0, 0, 0, 1, 5, 2, 3, 4}[c.Rank()]
	if !isTrump(kind, c) {
		return plain
	}
	switch {
	case c == tenHearts:
		return 100
	case c.Rank() == cards.Queen:
		return 90 + suitOrder[c.Suit()]
	case c.Rank() == cards.Jack:
		return 80 + suitOrder[c.Suit()]
	}
	return 60 + plain
}

// beats: card c, played after w, takes the trick from it. Of two equal cards the first played wins; by the home
// rule "second" the second ten of hearts beats the first where the ten of hearts is a trump.
func beats(kind string, second bool, c, w cards.Card) bool {
	gc, gw := group(kind, c), group(kind, w)
	switch {
	case gc == trumpGroup && gw != trumpGroup:
		return true
	case gc != gw:
		return false
	case second && c == tenHearts && w == tenHearts && gc == trumpGroup:
		return true
	}
	return strength(kind, c) > strength(kind, w)
}

// best: the index in trick of the card that takes it so far.
func best(kind string, second bool, trick []cards.Card) int {
	b := 0
	for i := 1; i < len(trick); i++ {
		if beats(kind, second, trick[i], trick[b]) {
			b = i
		}
	}
	return b
}

// taker: the place that takes a full trick led by lead.
func taker(kind string, second bool, lead int, trick []cards.Card) int {
	return (lead + best(kind, second, trick)) % places
}

// legal: the cards of hand that may go on trick: the group led if the hand holds one, else any card. Two copies
// of a card both come back.
func legal(kind string, hand, trick []cards.Card) []cards.Card {
	return legalInto(nil, kind, hand, trick)
}

func legalInto(buf []cards.Card, kind string, hand, trick []cards.Card) []cards.Card {
	out := buf[:0]
	if len(trick) > 0 {
		g := group(kind, trick[0])
		for _, c := range hand {
			if group(kind, c) == g {
				out = append(out, c)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return append(out, hand...)
}

// distinct: the cards of cs without the second copies, in their order.
func distinct(cs []cards.Card) []cards.Card {
	out := cs[:0:0]
	for _, c := range cs {
		if !cards.Has(out, c) {
			out = append(out, c)
		}
	}
	return out
}

// trumps: how many trumps of kind hand holds.
func trumps(kind string, hand []cards.Card) int {
	n := 0
	for _, c := range hand {
		if isTrump(kind, c) {
			n++
		}
	}
	return n
}

// sortHand: a hand in the screen's order for a game of kind: the trumps first, high at the left; then clubs,
// hearts, spades and diamonds, so black and red take turns; high first within each. The two copies of a card
// sit side by side.
func sortHand(kind string, hand []cards.Card) []cards.Card {
	out := append([]cards.Card{}, hand...)
	suitPlace := [4]int{cards.Clubs: 0, cards.Hearts: 1, cards.Spades: 2, cards.Diamonds: 3}
	key := func(c cards.Card) int {
		if isTrump(kind, c) {
			return -strength(kind, c)
		}
		return 100*(suitPlace[c.Suit()]+1) + 50 - strength(kind, c)
	}
	sort.SliceStable(out, func(i, j int) bool { return key(out[i]) < key(out[j]) })
	return out
}

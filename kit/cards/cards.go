// Package cards is the card kit of the card games: one playing card, decks of 52, 36, 32 and 24 cards, the
// shuffle, the deal, hands and piles, and a strict encoding.
//
// A card is a number 0..51: suit*13 + rank-1, as in Patience. Ranks run 1 (ace) to 13 (king); suits are 0
// spades, 1 hearts, 2 diamonds, 3 clubs. On the wire and in a save a card is a string of two letters, rank
// then suit: "AS", "TH" (ten of hearts), "7D", "KC". A view of one seat that names a card does so only in
// this form, so a test can search the encoded view for a hidden card (Leaks).
//
// A linked game deals in the game room. Its shuffle uses Secure: a ChaCha8 stream seeded from crypto/rand,
// so no seat can foresee the other seat's hand from its own cards.
package cards

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"errors"
	mrand "math/rand/v2"
	"sort"
)

// Card is one playing card, 0..51.
type Card uint8

// Size is the number of cards of the full deck.
const Size = 52

// Ranks and suits.
const (
	Ace   = 1
	Jack  = 11
	Queen = 12
	King  = 13

	Spades   = 0
	Hearts   = 1
	Diamonds = 2
	Clubs    = 3
)

const (
	rankLetters = "A23456789TJQK"
	suitLetters = "SHDC"
)

// Of makes the card of rank 1..13 and suit 0..3.
func Of(rank, suit int) Card { return Card(suit*13 + rank - 1) }

func (c Card) Rank() int   { return int(c)%13 + 1 }
func (c Card) Suit() int   { return int(c) / 13 }
func (c Card) Valid() bool { return c < Size }

// String is the two letters of the card ("QH"), or "??" for a value out of range.
func (c Card) String() string {
	if !c.Valid() {
		return "??"
	}
	return string([]byte{rankLetters[c.Rank()-1], suitLetters[c.Suit()]})
}

// Parse reads two letters, as String writes them.
func Parse(s string) (Card, error) {
	if len(s) != 2 {
		return 0, errors.New("a card has two letters")
	}
	r := bytes.IndexByte([]byte(rankLetters), s[0])
	u := bytes.IndexByte([]byte(suitLetters), s[1])
	if r < 0 || u < 0 {
		return 0, errors.New("no such card")
	}
	return Of(r+1, u), nil
}

func (c Card) MarshalJSON() ([]byte, error) {
	if !c.Valid() {
		return nil, errors.New("no such card")
	}
	return []byte{'"', rankLetters[c.Rank()-1], suitLetters[c.Suit()], '"'}, nil
}

// UnmarshalJSON takes exactly a quoted pair of letters; anything else is an error.
func (c *Card) UnmarshalJSON(b []byte) error {
	if len(b) != 4 || b[0] != '"' || b[3] != '"' {
		return errors.New("a card is a string of two letters")
	}
	x, err := Parse(string(b[1:3]))
	if err != nil {
		return err
	}
	*c = x
	return nil
}

// Deck returns one card of each given rank in each suit, in suit order. No ranks means all thirteen.
func Deck(ranks ...int) []Card {
	if len(ranks) == 0 {
		ranks = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13}
	}
	out := make([]Card, 0, 4*len(ranks))
	for s := range 4 {
		for _, r := range ranks {
			out = append(out, Of(r, s))
		}
	}
	return out
}

// The decks of the games.
func Deck52() []Card { return Deck() }
func Deck36() []Card { return Deck(Ace, 6, 7, 8, 9, 10, Jack, Queen, King) } // Durak
func Deck32() []Card { return Deck(Ace, 7, 8, 9, 10, Jack, Queen, King) }
func Deck24() []Card { return Deck(Ace, 9, 10, Jack, Queen, King) } // Sixty-six

// Secure returns a random source for a deal in the game room: ChaCha8, seeded from crypto/rand.
func Secure() *mrand.Rand {
	var seed [32]byte
	if _, err := rand.Read(seed[:]); err != nil {
		panic("cards: no system randomness: " + err.Error())
	}
	return mrand.New(mrand.NewChaCha8(seed))
}

// Seed returns two numbers from crypto/rand, to reseed a tablet game's source after a load.
func Seed() (uint64, uint64) {
	var b [16]byte
	rand.Read(b[:])
	return binary.LittleEndian.Uint64(b[:8]), binary.LittleEndian.Uint64(b[8:])
}

// Shuffle mixes cards in place (Fisher-Yates).
func Shuffle(cs []Card, rnd *mrand.Rand) {
	rnd.Shuffle(len(cs), func(i, j int) { cs[i], cs[j] = cs[j], cs[i] })
}

// Draw takes up to n cards from the top of a stock (its end) and returns them.
func Draw(stock *[]Card, n int) []Card {
	s := *stock
	n = min(max(n, 0), len(s))
	out := append([]Card{}, s[len(s)-n:]...)
	*stock = s[:len(s)-n]
	return out
}

// Index is the place of c in cs, or -1.
func Index(cs []Card, c Card) int {
	for i, x := range cs {
		if x == c {
			return i
		}
	}
	return -1
}

func Has(cs []Card, c Card) bool { return Index(cs, c) >= 0 }

// Remove takes c out of the slice, keeping the order; false when c is not there.
func Remove(cs *[]Card, c Card) bool {
	i := Index(*cs, c)
	if i < 0 {
		return false
	}
	*cs = append((*cs)[:i:i], (*cs)[i+1:]...)
	return true
}

// RemoveAll takes every card of take out of cs; false (and no change) unless all are there.
func RemoveAll(cs *[]Card, take []Card) bool {
	rest := append([]Card{}, *cs...)
	for _, c := range take {
		if !Remove(&rest, c) {
			return false
		}
	}
	*cs = rest
	return true
}

// Count of cards of rank r in cs.
func CountRank(cs []Card, r int) int {
	n := 0
	for _, c := range cs {
		if c.Rank() == r {
			n++
		}
	}
	return n
}

// CountSuit of cards of suit s in cs.
func CountSuit(cs []Card, s int) int {
	n := 0
	for _, c := range cs {
		if c.Suit() == s {
			n++
		}
	}
	return n
}

// Sorted returns a copy of a hand in the order of the screen: by suit (spades, hearts, clubs, diamonds, so
// the colours alternate), then by rank, where high tells the rank order of the game (nil: ace low).
func Sorted(cs []Card, high func(Card) int) []Card {
	out := append([]Card{}, cs...)
	suitOrder := [4]int{0, 1, 3, 2}
	if high == nil {
		high = func(c Card) int { return c.Rank() }
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Suit() != b.Suit() {
			return suitOrder[a.Suit()] < suitOrder[b.Suit()]
		}
		return high(a) < high(b)
	})
	return out
}

// Check tests that every card of the piles is in deck and that no card is in two places. With whole set,
// the piles must hold the deck exactly. A save is hostile: Load of every card game calls this.
func Check(deck []Card, whole bool, piles ...[]Card) error {
	var in, seen [Size]bool
	for _, c := range deck {
		if c.Valid() {
			in[c] = true
		}
	}
	n := 0
	for _, p := range piles {
		if len(p) > Size {
			return errors.New("too many cards")
		}
		for _, c := range p {
			if !c.Valid() || !in[c] {
				return errors.New("a card that is not in this deck")
			}
			if seen[c] {
				return errors.New("a card is in two places")
			}
			seen[c] = true
			n++
		}
	}
	if whole && n != len(deck) {
		return errors.New("cards are missing")
	}
	return nil
}

// CheckList tests a list of cards from a view or an action: at most max cards, each valid, none twice.
func CheckList(cs []Card, max int) error {
	if len(cs) > max {
		return errors.New("too many cards")
	}
	var seen [Size]bool
	for _, c := range cs {
		if !c.Valid() || seen[c] {
			return errors.New("bad card list")
		}
		seen[c] = true
	}
	return nil
}

// Leaks returns the cards of hidden that an encoded view names: as a JSON string of two letters, or in
// words (Name). The secrecy test of each card game calls it for each seat at every step.
func Leaks(view []byte, hidden []Card) []Card {
	var out []Card
	for _, c := range hidden {
		b, _ := c.MarshalJSON()
		if bytes.Contains(view, b) || bytes.Contains(view, []byte(Name(c))) {
			out = append(out, c)
		}
	}
	return out
}

var (
	rankNames = [...]string{"", "ace", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten",
		"jack", "queen", "king"}
	suitNames = [4]string{"spades", "hearts", "diamonds", "clubs"}
)

// Name is a card in words, for a status line: "queen of hearts".
func Name(c Card) string {
	if !c.Valid() {
		return "?"
	}
	return rankNames[c.Rank()] + " of " + suitNames[c.Suit()]
}

// RankName is a rank in words ("queen"); SuitName a suit ("hearts").
func RankName(r int) string {
	if r < 1 || r > King {
		return "?"
	}
	return rankNames[r]
}

func SuitName(s int) string {
	if s < 0 || s > 3 {
		return "?"
	}
	return suitNames[s]
}

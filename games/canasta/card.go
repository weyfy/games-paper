package canasta

import (
	"errors"
	"sort"
	"strconv"

	"gamespaper/kit/cards"
)

// card is one card of the Canasta pack: 0..51 a playing card as in kit/cards (suit*13 + rank-1), 52 a joker.
// On the wire and in a save a card is two letters as in kit/cards ("KS", "TH"); a joker is "JK" (K is no
// suit letter, so it is never a playing card). The pack holds each playing card twice and four jokers.
type card uint8

const (
	joker    card = 52
	faces         = 53  // the different faces: 52 playing cards and the joker
	packSize      = 108 // two packs of 52 and four jokers
	jokers        = 4
	copies        = 2 // each playing card is in the pack twice
)

func (c card) valid() bool   { return c <= joker }
func (c card) isJoker() bool { return c == joker }

// rank is 1 (ace) to 13 (king) for a playing card, 0 for a joker.
func (c card) rank() int {
	if c.isJoker() {
		return 0
	}
	return cards.Card(c).Rank()
}

func (c card) suit() int {
	if c.isJoker() {
		return -1
	}
	return cards.Card(c).Suit()
}

func (c card) wild() bool  { return c.isJoker() || c.rank() == 2 }
func (c card) three() bool { return c.rank() == 3 }
func (c card) red3() bool {
	return c.three() && (c.suit() == cards.Hearts || c.suit() == cards.Diamonds)
}
func (c card) black3() bool { return c.three() && !c.red3() }

// natural: a card that may stand in a meld of its own rank, four to ace.
func (c card) natural() bool { return !c.wild() && !c.three() }

// Kinds: one place in a hand for each. 2 the twos, 3 the (black) threes, 4..13 four to king, 14 the ace,
// 15 the joker. A natural meld is of a kind 4..14; the black threes meld as kind 3 when a player goes out.
const (
	kTwo   = 2
	kThree = 3
	kAce   = 14
	kJoker = 15
)

// kindLetters names the kinds 2..15 in actions: "2".."9", "T", "J", "Q", "K", "A", "X" (the joker).
const kindLetters = "23456789TJQKAX"

func (c card) kind() int {
	switch r := c.rank(); {
	case c.isJoker():
		return kJoker
	case r == cards.Ace:
		return kAce
	default:
		return r
	}
}

func kindName(k int) string {
	if k < kTwo || k > kJoker {
		return "?"
	}
	return string(kindLetters[k-kTwo])
}

func parseKind(s string) (int, bool) {
	if len(s) != 1 {
		return 0, false
	}
	for i := range len(kindLetters) {
		if kindLetters[i] == s[0] {
			return i + kTwo, true
		}
	}
	return 0, false
}

// kindWords names a kind in a line: "kings", "fours", "twos", "black threes", "jokers".
func kindWords(k int, n int) string {
	one := map[int]string{kTwo: "two", kThree: "black three", 4: "four", 5: "five", 6: "six", 7: "seven", 8: "eight",
		9: "nine", 10: "ten", 11: "jack", 12: "queen", 13: "king", kAce: "ace", kJoker: "joker"}[k]
	if n == 1 {
		return one
	}
	if k == 6 {
		return "sixes"
	}
	return one + "s"
}

// cardWords names n cards of kind k in the line of the last move: "an eight", "a black three", "two jokers".
func cardWords(k, n int) string {
	if n == 1 {
		w := kindWords(k, 1)
		if w[0] == 'a' || w[0] == 'e' { // ace, eight
			return "an " + w
		}
		return "a " + w
	}
	return numberWords(n) + " " + kindWords(k, n)
}

func numberWords(n int) string {
	names := []string{"no", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve"}
	if n >= 0 && n < len(names) {
		return names[n]
	}
	return strconv.Itoa(n)
}

// value: joker 50; ace and two 20; king to eight 10; seven to four 5; a black three 5. A red three never
// counts as a card (it is a bonus).
func (c card) value() int {
	switch r := c.rank(); {
	case c.isJoker():
		return 50
	case r == cards.Ace || r == 2:
		return 20
	case r >= 8:
		return 10
	case r >= 4:
		return 5
	case c.black3():
		return 5
	}
	return 0
}

func worth(cs []card) int {
	n := 0
	for _, c := range cs {
		n += c.value()
	}
	return n
}

func (c card) String() string {
	if c.isJoker() {
		return "JK"
	}
	return cards.Card(c).String()
}

func (c card) MarshalJSON() ([]byte, error) {
	if !c.valid() {
		return nil, errors.New("no such card")
	}
	return []byte(`"` + c.String() + `"`), nil
}

// UnmarshalJSON takes exactly a quoted pair of letters.
func (c *card) UnmarshalJSON(b []byte) error {
	if len(b) != 4 || b[0] != '"' || b[3] != '"' {
		return errors.New("a card is a string of two letters")
	}
	if string(b[1:3]) == "JK" {
		*c = joker
		return nil
	}
	x, err := cards.Parse(string(b[1:3]))
	if err != nil {
		return err
	}
	*c = card(x)
	return nil
}

// pack: the 108 cards in order.
func pack() []card {
	out := make([]card, 0, packSize)
	for range copies {
		for c := range card(52) {
			out = append(out, c)
		}
	}
	for range jokers {
		out = append(out, joker)
	}
	return out
}

func shuffle(cs []card, rnd interface{ Shuffle(int, func(int, int)) }) {
	rnd.Shuffle(len(cs), func(i, j int) { cs[i], cs[j] = cs[j], cs[i] })
}

// tally counts each face in the piles.
func tally(piles ...[]card) [faces]int {
	var n [faces]int
	for _, p := range piles {
		for _, c := range p {
			if c.valid() {
				n[c]++
			}
		}
	}
	return n
}

// checkPack: every card valid, and the piles together hold the pack exactly once.
func checkPack(piles ...[]card) error {
	total := 0
	for _, p := range piles {
		for _, c := range p {
			if !c.valid() {
				return errors.New("no such card")
			}
		}
		total += len(p)
	}
	if total != packSize {
		return errors.New("the cards do not make up the pack")
	}
	n := tally(piles...)
	for c := range card(faces) {
		want := copies
		if c == joker {
			want = jokers
		}
		if n[c] != want {
			return errors.New("the cards do not make up the pack")
		}
	}
	return nil
}

// hasAll: cs holds every card of take, a copy for each.
func hasAll(cs, take []card) bool {
	n := tally(cs)
	for _, c := range take {
		if !c.valid() || n[c] == 0 {
			return false
		}
		n[c]--
	}
	return true
}

func remove(cs *[]card, c card) bool {
	for i, x := range *cs {
		if x == c {
			*cs = append((*cs)[:i], (*cs)[i+1:]...)
			return true
		}
	}
	return false
}

// countKind: the cards of kind k in cs.
func countKind(cs []card, k int) int {
	n := 0
	for _, c := range cs {
		if c.kind() == k {
			n++
		}
	}
	return n
}

// takeKind removes n cards of kind k from cs (the first in hand order) and returns them; nil when cs holds
// fewer.
func takeKind(cs *[]card, k, n int) []card {
	if n <= 0 {
		return []card{}
	}
	if countKind(*cs, k) < n {
		return nil
	}
	out := []card{}
	rest := (*cs)[:0:0]
	for _, c := range *cs {
		if len(out) < n && c.kind() == k {
			out = append(out, c)
			continue
		}
		rest = append(rest, c)
	}
	*cs = rest
	return out
}

// sortHand: by kind (twos and threes first, the jokers last, as the screen shows them), then by face.
func sortHand(cs []card) {
	sort.SliceStable(cs, func(i, j int) bool {
		a, b := cs[i], cs[j]
		if a.kind() != b.kind() {
			return a.kind() < b.kind()
		}
		return a < b
	})
}

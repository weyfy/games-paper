package canasta

import (
	"strings"

	"gamespaper/kit"
)

// meld: cards of one kind on a side's table, with the wild cards that join them. A side has one meld of each
// kind 4..14; kind 3 is the meld of black threes, laid only by a player who goes out.
type meld struct {
	K     int    `json:"k"`
	Cards []card `json:"cards"`
}

func (m meld) wilds() int {
	n := 0
	for _, c := range m.Cards {
		if c.wild() {
			n++
		}
	}
	return n
}

func (m meld) naturals() int { return len(m.Cards) - m.wilds() }
func (m meld) canasta() bool { return len(m.Cards) >= 7 }

// pure: a canasta without a wild card (natural); with one it is mixed.
func (m meld) pure() bool { return m.canasta() && m.wilds() == 0 }

func canastas(ms []meld) int {
	n := 0
	for _, m := range ms {
		if m.canasta() {
			n++
		}
	}
	return n
}

func findMeld(ms []meld, k int) int {
	for i, m := range ms {
		if m.K == k {
			return i
		}
	}
	return -1
}

func copyMelds(ms []meld) []meld {
	out := make([]meld, len(ms))
	for i, m := range ms {
		out[i] = meld{K: m.K, Cards: append([]card{}, m.Cards...)}
	}
	return out
}

func meldCards(ms []meld) []card {
	out := []card{}
	for _, m := range ms {
		out = append(out, m.Cards...)
	}
	return out
}

// checkMeld: the rules of one meld as it lies. Natural kinds: three cards or more, two natural cards or more,
// three wild cards at most. Black threes: three or four, no wild card.
func checkMeld(m meld) error {
	if m.K == kThree {
		for _, c := range m.Cards {
			if !c.black3() {
				return kit.Errorf("a meld of black threes holds black threes only")
			}
		}
		if len(m.Cards) < 3 || len(m.Cards) > 4 {
			return kit.Errorf("a meld needs three cards")
		}
		return nil
	}
	if m.K < 4 || m.K > kAce {
		return kit.Errorf("no meld of that kind")
	}
	for _, c := range m.Cards {
		if !c.wild() && c.kind() != m.K {
			return kit.Errorf("a meld holds one rank")
		}
	}
	switch {
	case m.naturals() < 2:
		return kit.Errorf("a meld needs two natural cards")
	case m.wilds() > 3:
		return kit.Errorf("at most three wild cards in a meld")
	case len(m.Cards) < 3:
		return kit.Errorf("a meld needs three cards")
	}
	return nil
}

// group: one part of an action that lays cards: K the meld's kind ("K", "7", "3" for black threes), N the
// natural cards of that kind from the hand, Two and Joker the wild cards from the hand that join it. The cards
// join the side's meld of that kind, or start one.
type group struct {
	K     string `json:"k"`
	N     int    `json:"n,omitempty"`
	Two   int    `json:"two,omitempty"`
	Joker int    `json:"joker,omitempty"`
}

func (gr group) size() int { return gr.N + gr.Two + gr.Joker }

// maxGroups: more groups than kinds is a hostile action.
const maxGroups = 12

// spot: what the rules of one turn read. The engine fills it from the state, the tablet from what its seat
// knows; it holds nothing the player may not see.
type spot struct {
	Hand   []card
	Melds  []meld // the player's side
	Top    card   // the pile's top card, when Pile > 0
	Pile   int    // cards in the pile
	Red    int    // red threes in the pile (turned up at the start)
	Frozen bool   // a wild card or a red three in the pile: frozen for both
	Need   int    // the first-meld minimum of the side
	Took   bool   // this turn began by taking the pile
}

func (s spot) down() bool { return len(s.Melds) > 0 }

// layOut: after an action that laid cards, the hand left (counting the pile a take brings in) and the side's
// canastas: a player who keeps no card or one card must be going out, with two canastas.
func layOut(left int, ms []meld) error {
	if left <= 1 && canastas(ms) < 2 {
		return kit.Errorf("going out needs two canastas: keep a card to discard")
	}
	return nil
}

// lay: the groups laid from hand onto the side's melds; top, when not nil, joins the group of its kind (or
// the meld of its kind when no group names it). It returns the hand and melds after, and the value laid
// (top included).
func lay(hand []card, ms []meld, gs []group, top *card) ([]card, []meld, int, error) {
	if len(gs) > maxGroups {
		return nil, nil, 0, kit.Errorf("too many melds")
	}
	h := append([]card{}, hand...)
	out := copyMelds(ms)
	value, seen, threes := 0, map[int]bool{}, false
	for _, gr := range gs {
		k, ok := parseKind(gr.K)
		if !ok || k < kThree || k > kAce {
			return nil, nil, 0, kit.Errorf("no meld of that kind")
		}
		if seen[k] {
			return nil, nil, 0, kit.Errorf("one meld of each rank: name %s once", kindWords(k, 2))
		}
		seen[k] = true
		if gr.N < 0 || gr.Two < 0 || gr.Joker < 0 || gr.size() > packSize {
			return nil, nil, 0, kit.Errorf("bad meld")
		}
		withTop := top != nil && top.kind() == k
		if gr.size() == 0 && !withTop {
			return nil, nil, 0, kit.Errorf("a meld needs cards")
		}
		if k == kThree {
			if gr.Two+gr.Joker > 0 {
				return nil, nil, 0, kit.Errorf("no wild card in a meld of black threes")
			}
			threes = true
		}
		var cs []card
		for _, part := range [][2]int{{k, gr.N}, {kTwo, gr.Two}, {kJoker, gr.Joker}} {
			got := takeKind(&h, part[0], part[1])
			if got == nil {
				return nil, nil, 0, kit.Errorf("not in your hand: %d %s", part[1], kindWords(part[0], part[1]))
			}
			cs = append(cs, got...)
		}
		if withTop {
			cs = append(cs, *top)
		}
		value += worth(cs)
		i := findMeld(out, k)
		if i < 0 {
			out = append(out, meld{K: k, Cards: []card{}})
			i = len(out) - 1
		}
		out[i].Cards = append(out[i].Cards, cs...)
		if err := checkMeld(out[i]); err != nil {
			return nil, nil, 0, err
		}
	}
	if top != nil && !seen[top.kind()] {
		i := findMeld(out, top.kind())
		if i < 0 {
			return nil, nil, 0, kit.Errorf("the top card goes into a meld: pick cards of its rank")
		}
		out[i].Cards = append(out[i].Cards, *top)
		value += top.value()
		if err := checkMeld(out[i]); err != nil {
			return nil, nil, 0, err
		}
	}
	if threes && findMeld(ms, kThree) >= 0 {
		return nil, nil, 0, kit.Errorf("one meld of each rank: name black threes once")
	}
	sortMelds(out)
	return h, out, value, nil
}

func sortMelds(ms []meld) {
	for i := 1; i < len(ms); i++ {
		for j := i; j > 0 && ms[j].K < ms[j-1].K; j-- {
			ms[j], ms[j-1] = ms[j-1], ms[j]
		}
	}
	for _, m := range ms {
		sortHand(m.Cards)
	}
}

// hasThrees: an action that lays black threes.
func hasThrees(gs []group) bool {
	for _, gr := range gs {
		if gr.K == "3" {
			return true
		}
	}
	return false
}

// checkLay: the player lays gs after drawing. The first meld of a side meets its minimum, except when the
// player goes out concealed after drawing from the stock; black threes only when going out; the hand after
// keeps two cards unless the player goes out.
func checkLay(s spot, gs []group) ([]card, []meld, error) {
	if len(gs) == 0 {
		return nil, nil, kit.Errorf("pick cards to meld")
	}
	h, ms, value, err := lay(s.Hand, s.Melds, gs, nil)
	if err != nil {
		return nil, nil, err
	}
	out := len(h) <= 1 && canastas(ms) >= 2
	if !s.down() && value < s.Need && !(out && !s.Took) {
		return nil, nil, kit.Errorf("first meld: %d points or more; these are %d", s.Need, value)
	}
	if hasThrees(gs) && !out {
		return nil, nil, kit.Errorf("black threes meld only when you go out")
	}
	if err := layOut(len(h), ms); err != nil {
		return nil, nil, err
	}
	return h, ms, nil
}

// pileBlock: why no one may take the pile now, or "".
func pileBlock(s spot) string {
	switch {
	case s.Pile == 0:
		return "the pile is empty"
	case s.Top.wild():
		return "a wild card on top: no one may take the pile"
	case s.Top.black3():
		return "a black three on top blocks the pile this turn"
	}
	return ""
}

// frozenFor: the pile is frozen for this side: a wild card or a red three in it, or the side has no meld.
func frozenFor(s spot) bool { return s.Frozen || !s.down() }

// checkTake: the player takes the pile, laying gs with its top card. The top joins a meld at once: frozen,
// with two natural cards of its rank from the hand; else with two natural cards, or one natural and one wild,
// or on the side's meld of its rank. A first meld meets the minimum with the top card counted. It returns the
// hand and melds after the meld, before the rest of the pile comes in.
func checkTake(s spot, gs []group) ([]card, []meld, error) {
	if why := pileBlock(s); why != "" {
		return nil, nil, kit.Errorf("%s", why)
	}
	k := s.Top.kind()
	var with *group
	for i := range gs {
		if pk, ok := parseKind(gs[i].K); ok && pk == k {
			with = &gs[i]
		}
	}
	nat, wild := 0, 0
	if with != nil {
		nat, wild = with.N, with.Two+with.Joker
	}
	has := findMeld(s.Melds, k) >= 0
	switch {
	case frozenFor(s) && nat < 2:
		return nil, nil, kit.Errorf("the pile is frozen for you: take it with two natural %s", kindWords(k, 2))
	case !has && nat < 2 && !(nat == 1 && wild >= 1):
		return nil, nil, kit.Errorf("to take the pile, meld its top: two natural %s, or one and a wild card", kindWords(k, 2))
	}
	if hasThrees(gs) {
		return nil, nil, kit.Errorf("black threes meld only when you go out")
	}
	top := s.Top
	h, ms, value, err := lay(s.Hand, s.Melds, gs, &top)
	if err != nil {
		return nil, nil, err
	}
	if !s.down() && value < s.Need {
		return nil, nil, kit.Errorf("first meld: %d points or more; these are %d with the top card", s.Need, value)
	}
	if err := layOut(len(h)+s.Pile-1-s.Red, ms); err != nil {
		return nil, nil, err
	}
	return h, ms, nil
}

// need: the first-meld minimum by the side's score before the hand.
func need(score int) int {
	switch {
	case score < 0:
		return 15
	case score < 1500:
		return 50
	case score < 3000:
		return 90
	}
	return 120
}

// meldWords: the cards an action laid, in words for the line of the last move: "melded three kings, two
// sevens with a two" for new melds, "added an eight to the eights" for cards that join a meld already down. A
// long list gives way to the count of cards, so a note stays within the length a view may carry.
func meldWords(before, after []meld) string {
	var made, added []string
	cards, melds := 0, 0
	for _, m := range after {
		var old []card
		i := findMeld(before, m.K)
		if i >= 0 {
			old = before[i].Cards
		}
		nat := countKind(m.Cards, m.K) - countKind(old, m.K)
		two := countKind(m.Cards, kTwo) - countKind(old, kTwo)
		jk := countKind(m.Cards, kJoker) - countKind(old, kJoker)
		if nat+two+jk <= 0 {
			continue
		}
		cards, melds = cards+nat+two+jk, melds+1
		var w string
		if nat > 0 {
			w = cardWords(m.K, nat)
		}
		var wild []string
		if two > 0 {
			wild = append(wild, cardWords(kTwo, two))
		}
		if jk > 0 {
			wild = append(wild, cardWords(kJoker, jk))
		}
		switch {
		case w == "":
			w = strings.Join(wild, " and ")
		case len(wild) > 0:
			w += " with " + strings.Join(wild, " and ")
		}
		if i < 0 {
			made = append(made, w)
		} else {
			added = append(added, w+" to the "+kindWords(m.K, 2))
		}
	}
	var out []string
	if len(made) > 0 {
		out = append(out, "melded "+strings.Join(made, ", "))
	}
	if len(added) > 0 {
		out = append(out, "added "+strings.Join(added, ", "))
	}
	s := strings.Join(out, "; ")
	if len(s) > maxMeldWords {
		s = "melded " + plural(cards, "card") + " on " + plural(melds, "meld")
	}
	return s
}

// The line of the last move: a view carries at most cards.MaxText bytes of it. One action's words stay under
// maxMeldWords; a turn's line within maxNote, else the middle of the turn and, if need be, the end of its first
// part give way (addNote).
const (
	maxMeldWords = 100
	maxNote      = 270
)

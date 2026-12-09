package skat

import (
	"slices"
	"strconv"
	"strings"

	"gamespaper/kit/cards"
)

// The kinds of game a declarer names. A suit game names its trump suit; grand has only the jacks as trumps;
// null has no trumps and the declarer must take no trick.
const (
	kindDiamonds = "diamonds"
	kindHearts   = "hearts"
	kindSpades   = "spades"
	kindClubs    = "clubs"
	kindGrand    = "grand"
	kindNull     = "null"
)

var kinds = []string{kindClubs, kindSpades, kindHearts, kindDiamonds, kindGrand, kindNull}

// suitOf: the suit of the cards kit for a suit game's kind, -1 for grand and null.
func suitOf(kind string) int {
	switch kind {
	case kindClubs:
		return cards.Clubs
	case kindSpades:
		return cards.Spades
	case kindHearts:
		return cards.Hearts
	case kindDiamonds:
		return cards.Diamonds
	}
	return -1
}

// base: the base value of a kind (null has fixed values instead, nullValue).
func base(kind string) int {
	switch kind {
	case kindDiamonds:
		return 9
	case kindHearts:
		return 10
	case kindSpades:
		return 11
	case kindClubs:
		return 12
	case kindGrand:
		return 24
	}
	return 0
}

// game is the declaration: the kind and the extras. In a suit game or grand, ouvert means an open hand game
// with schwarz announced; schwarz announced means schneider announced too (normal fixes those).
type game struct {
	Kind      string `json:"kind"`
	Hand      bool   `json:"hand"`      // played without the Skat
	Schneider bool   `json:"schneider"` // announced (hand only)
	Schwarz   bool   `json:"schwarz"`   // announced (hand only)
	Ouvert    bool   `json:"ouvert"`    // the declarer's hand lies open
}

// normal: a declaration with the implied extras filled in.
func (d game) normal() game {
	if d.Kind != kindNull {
		if d.Ouvert {
			d.Hand, d.Schwarz = true, true
		}
		if d.Schwarz {
			d.Schneider = true
		}
	} else {
		d.Schneider, d.Schwarz = false, false
	}
	return d
}

// allowed: the declaration may be made; picked tells that the declarer took the Skat up. After the pickup no
// hand game and no announcement; announcements only in hand games; null takes no announcement.
func (d game) allowed(picked bool) bool {
	if suitOf(d.Kind) < 0 && d.Kind != kindGrand && d.Kind != kindNull {
		return false
	}
	if d.Kind == kindNull {
		return !d.Schneider && !d.Schwarz && !(picked && d.Hand)
	}
	n := d.normal()
	if picked && n.Hand {
		return false
	}
	return n.Hand || !n.Schneider
}

// nullValue: the fixed values of the four null games.
func nullValue(hand, ouvert bool) int {
	switch {
	case hand && ouvert:
		return 59
	case ouvert:
		return 46
	case hand:
		return 35
	}
	return 23
}

// jacks in the order of their rank: clubs, spades, hearts, diamonds.
var jackOrder = [4]int{cards.Clubs, cards.Spades, cards.Hearts, cards.Diamonds}

// faceOrder: the order of a suit's cards in a trump game, high first.
var faceOrder = []int{cards.Ace, 10, cards.King, cards.Queen, 9, 8, 7}

// matadorLine: the trumps of a kind from the top, the sequence matadors are counted on.
func matadorLine(kind string) []cards.Card {
	out := []cards.Card{}
	for _, s := range jackOrder {
		out = append(out, cards.Of(cards.Jack, s))
	}
	if s := suitOf(kind); s >= 0 {
		for _, r := range faceOrder {
			out = append(out, cards.Of(r, s))
		}
	}
	return out
}

// matadors: the count of the declarer's twelve cards (hand and Skat) for a kind: with (true) the top trumps
// held in a row, or without (false) the top trumps missing in a row. 0 for null.
func matadors(kind string, twelve []cards.Card) (int, bool) {
	if kind == kindNull {
		return 0, false
	}
	line := matadorLine(kind)
	with := cards.Has(twelve, line[0])
	n := 0
	for _, c := range line {
		if cards.Has(twelve, c) != with {
			break
		}
		n++
	}
	return n, with
}

// outcome: how a played game ended, for the count.
type outcome struct {
	DeclPts   int  // the declarer's card points with the Skat (the put-away cards or the hand game's Skat)
	DeclTook  bool // the declarer took a trick
	DefTook   bool // the defenders took a trick
	Overbid   bool // the value fell short of the bid (filled by value)
	Won       bool
	Schneider bool // a side has 30 or less
	Schwarz   bool // a side took no trick
}

// tally: the parts of a game's value in the order's way of counting it, for the count line.
type tally struct {
	Matadors int      // the count of matadors
	With     bool     // with or without
	Stages   []string // the names of the stages counted, "game", "hand", ...
	Mult     int      // matadors plus stages
	Base     int      // the base value (or the null value)
	Value    int      // the game's value; for an overbid game the lost value
	Won      bool
	Overbid  bool
	Score    int // the list score before Kontra, Re and Bock: +value or -2 value
}

// value: the result and value of a played game. twelve is the declarer's hand at the deal with the Skat.
// A suit game or grand needs 61 card points and every announced stage; null needs no trick. A game whose
// value falls short of the bid is lost at the smallest multiple of its base that reaches the bid (3.6.1, 3.6.3).
// A lost game counts double on the list.
func value(d game, bid int, twelve []cards.Card, o outcome) tally {
	m, with := matadors(d.Kind, twelve)
	return valueOf(d, bid, m, with, o)
}

// valueOf: value from the count of matadors (a row of the list keeps the count, not the cards).
func valueOf(d game, bid, m int, with bool, o outcome) tally {
	d = d.normal()
	t := tally{}
	if d.Kind == kindNull {
		t.Base = nullValue(d.Hand, d.Ouvert)
		t.Mult = 1
		t.Value = t.Base
		t.Won = !o.DeclTook
		t.Stages = []string{"null"}
		if d.Hand {
			t.Stages = append(t.Stages, "hand")
		}
		if d.Ouvert {
			t.Stages = append(t.Stages, "ouvert")
		}
		if t.Value < bid { // refused at the declaration; a hostile save could hold it
			t.Won, t.Overbid = false, true
		}
		return t.scored()
	}
	t.Base = base(d.Kind)
	t.Matadors, t.With = m, with
	schneider := o.DeclPts >= 90 || o.DeclPts <= 30
	schwarz := !o.DeclTook || !o.DefTook
	t.Stages = []string{"game"}
	add := func(on bool, name string) {
		if on {
			t.Stages = append(t.Stages, name)
		}
	}
	add(d.Hand, "hand")
	add(schneider || d.Schneider, "schneider")
	add(d.Schneider, "schneider announced")
	add(schwarz || d.Schwarz, "schwarz")
	add(d.Schwarz, "schwarz announced")
	add(d.Ouvert, "ouvert")
	t.Mult = t.Matadors + len(t.Stages)
	t.Value = t.Mult * t.Base
	t.Won = o.DeclPts >= 61 && (!d.Schneider || o.DeclPts >= 90) && (!d.Schwarz || !o.DefTook)
	if t.Value < bid {
		t.Won, t.Overbid = false, true
		t.Value = (bid + t.Base - 1) / t.Base * t.Base
	}
	return t.scored()
}

func (t tally) scored() tally {
	t.Score = t.Value
	if !t.Won {
		t.Score = -2 * t.Value
	}
	return t
}

// line: the count in words, "with 2, game 3, hand 4, times clubs 12 = 48".
func (t tally) line(kind string) string {
	if kind == kindNull {
		s := strings.Join(t.Stages, " ")
		return strings.ToUpper(s[:1]) + s[1:] + " = " + strconv.Itoa(t.Base)
	}
	w := "with "
	if !t.With {
		w = "without "
	}
	parts := []string{w + strconv.Itoa(t.Matadors)}
	n := t.Matadors
	for _, s := range t.Stages {
		n++
		parts = append(parts, s+" "+strconv.Itoa(n))
	}
	s := strings.Join(parts, ", ") + ", times " + kind + " " + strconv.Itoa(t.Base) + " = " + strconv.Itoa(t.Mult*t.Base)
	if t.Overbid {
		s += "; short of the bid, lost at " + strconv.Itoa(t.Value)
	}
	return s
}

// maxBid: the highest game value of all; the bids run from 18 to it.
const maxBid = 264

// bids: every game value from 18 to 264, the values one may bid, in order. A suit game counts 2 to 18 times its
// base (1 to 11 matadors, 1 to 7 stages), grand 2 to 11 times, and null has its four values.
var bids = func() []int {
	set := map[int]bool{23: true, 35: true, 46: true, 59: true}
	for _, k := range []string{kindDiamonds, kindHearts, kindSpades, kindClubs} {
		for m := 2; m <= 18; m++ {
			set[m*base(k)] = true
		}
	}
	for m := 2; m <= 11; m++ {
		set[m*24] = true
	}
	out := []int{}
	for v := range set {
		out = append(out, v)
	}
	slices.Sort(out)
	return out
}()

// isBid: v is a game value one may bid.
func isBid(v int) bool { _, ok := slices.BinarySearch(bids, v); return ok }

// nextBids: the next n values above v.
func nextBids(v, n int) []int {
	out := []int{}
	for _, b := range bids {
		if b > v && len(out) < n {
			out = append(out, b)
		}
	}
	return out
}

// The points of the tournament list (the switch "tour"): a won game adds 50, a lost one takes 50;
// at a table of three each defender gets 40 when the declarer loses.
const (
	tourWin  = 50
	tourLoss = 40
)

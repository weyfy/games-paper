package spite

import (
	"math/rand/v2"

	"gamespaper/kit/cards"
)

// The tablet's player. It reads only its own seat's view: its hand, the open stock tops, all side piles and the
// builds. It never knows the next stock card, the draw pile or the other hand.
//
// Each level searches the cards of this turn (depth first, capped by a count of positions): a card from the
// stock ends the search there (the next one is hidden), so does an empty hand (the new cards are hidden). A
// position counts the stock cards played most, then side pile cards, then hand cards; kings cost, as they are
// worth more later. Level 1 looks at nothing else and lays its highest card on a pile at random. Level 2 keeps
// the builds away from the other's stock top and chooses where a card goes aside. Level 3 also reads the other's
// side piles (all open): a build from which they could climb to their stock top counts as open for them.

// caps: the positions a search may visit, per move. Measured: see spite_test.go, TestThinkTime.
var caps = [levels + 1]int{0, 300, 3000, 30000}

type pos struct {
	hand  []cards.Card
	stock cards.Card
	has   bool // the stock's top is still there (once played, the next is hidden)
	sides [nSides][]cards.Card
	need  [nBuilds]int
}

type tally struct {
	stock, side, hand, kings int
	refill                   bool // the hand ran empty: five new cards come
}

// move: from the hand (face), the stock, or side pile i, to build b; or the discard of a hand card.
type move struct {
	src  int // 0 hand, 1 stock, 2 side
	card cards.Card
	side int
	to   int
}

type search struct {
	level      int
	nodes, max int
	theirTop   int // rank of the other's stock top; 0 none
	theirSides [nSides][]cards.Card
	myRank     int // rank of my stock top at the root
}

// choose gives the tablet's next action. nodes, when not nil, gets the count of positions searched.
func choose(v view, level int, rnd *rand.Rand, nodes *int) action {
	p := pos{hand: append([]cards.Card{}, v.Mine...)}
	if c, err := cards.Parse(v.MyStock); err == nil && v.MyStock != "" {
		p.stock, p.has = c, true
	}
	for i := range nSides {
		p.sides[i] = v.MySides[i]
	}
	for b := range nBuilds {
		p.need[b] = v.Builds[b].Need
	}
	s := &search{level: level, max: caps[level], theirSides: v.TheirSides}
	if c, err := cards.Parse(v.TheirStock); err == nil && v.TheirStock != "" && c.Rank() != cards.King {
		s.theirTop = c.Rank()
	}
	if p.has && p.stock.Rank() != cards.King {
		s.myRank = p.stock.Rank()
	}
	_, m, stop := s.root(p)
	if nodes != nil {
		*nodes = s.nodes
	}
	if stop {
		c, i := s.discard(p, rnd)
		return action{Hand: &c, Discard: &i}
	}
	return m.action()
}

func (m move) action() action {
	to := m.to
	switch m.src {
	case 0:
		c := m.card
		return action{Hand: &c, To: &to}
	case 1:
		return action{Stock: true, To: &to}
	}
	i := m.side
	return action{Side: &i, To: &to}
}

// moves lists the plays of a position: each source card on each build it fits. Builds that need the same rank
// are one choice, and so are two hand cards of one face.
func (p *pos) moves() []move {
	var out []move
	try := func(m move, c cards.Card) {
		seen := [full + 2]bool{}
		for b := range nBuilds {
			n := p.need[b]
			if seen[n] || !fits(c, n) {
				continue
			}
			seen[n] = true
			m.to = b
			out = append(out, m)
		}
	}
	if p.has {
		try(move{src: 1, card: p.stock}, p.stock)
	}
	for i, s := range p.sides {
		if len(s) > 0 {
			try(move{src: 2, side: i, card: s[len(s)-1]}, s[len(s)-1])
		}
	}
	var faces [cards.Size]bool
	for _, c := range p.hand {
		if faces[c] {
			continue
		}
		faces[c] = true
		try(move{src: 0, card: c}, c)
	}
	return out
}

// apply makes a play on a copy of the position.
func (p pos) apply(m move, t tally) (pos, tally) {
	switch m.src {
	case 0:
		h := make([]cards.Card, 0, len(p.hand))
		done := false
		for _, c := range p.hand {
			if c == m.card && !done {
				done = true
				continue
			}
			h = append(h, c)
		}
		p.hand = h
		t.hand++
		t.refill = len(h) == 0
	case 1:
		p.has = false
		t.stock++
	default:
		p.sides[m.side] = p.sides[m.side][:len(p.sides[m.side])-1]
		t.side++
	}
	if m.card.Rank() == cards.King {
		t.kings++
	}
	p.need[m.to]++
	if p.need[m.to] > full {
		p.need[m.to] = 1
	}
	return p, t
}

// root: the best first play, or stop (lay a card aside now). A hand that is empty cannot stop.
func (s *search) root(p pos) (float64, move, bool) {
	s.nodes = 1
	best, stop := -1e18, true
	if len(p.hand) > 0 {
		best = s.value(p, tally{})
	}
	var bm move
	for _, m := range p.moves() {
		if s.nodes >= s.max && (len(p.hand) > 0 || !stop) {
			break
		}
		q, t := p.apply(m, tally{})
		v := s.dfs(q, t)
		if v > best || stop && len(p.hand) == 0 {
			best, bm, stop = v, m, false
		}
	}
	return best, bm, stop
}

// dfs: the best value reachable from a position, stopping at any point; capped by s.max positions.
func (s *search) dfs(p pos, t tally) float64 {
	s.nodes++
	best := s.value(p, t)
	if t.stock > 0 || t.refill || s.nodes >= s.max {
		return best
	}
	for _, m := range p.moves() {
		if s.nodes >= s.max {
			break
		}
		q, u := p.apply(m, t)
		if v := s.dfs(q, u); v > best {
			best = v
		}
	}
	return best
}

// value of a position where the turn may stop.
func (s *search) value(p pos, t tally) float64 {
	v := 1000*float64(t.stock) + 4*float64(t.side) + 2*float64(t.hand) - 12*float64(t.kings)
	if t.refill {
		v += 10
	}
	if s.theirTop > 0 && s.level >= 2 {
		for b := range nBuilds {
			switch d := s.theirTop - s.reach(p.need[b]); {
			case d == 0:
				v -= 60
			case s.level >= 3 && (d == 1 || d == 2):
				v -= 8 / float64(d)
			}
		}
	}
	if s.level >= 3 && s.myRank > 0 && t.stock == 0 {
		best := 0.0
		for b := range nBuilds {
			if d := s.myRank - p.need[b]; d >= 1 && d <= 3 {
				best = max(best, 6/float64(d))
			}
		}
		v += best
	}
	if len(p.hand) > 0 && !t.refill {
		_, _, d := s.bestDiscard(p)
		v += d
	}
	return v
}

// discardScore: how good it is to lay hand card c on a side pile. Kings stay in the hand; high cards go first;
// a pile that runs down (a 7 on an 8) or holds the same rank stays easy to play from.
func discardScore(c cards.Card, pile []cards.Card) float64 {
	if c.Rank() == cards.King {
		return -50
	}
	v := 0.6 * float64(c.Rank())
	if len(pile) == 0 {
		return v + 4
	}
	switch t := pile[len(pile)-1].Rank(); {
	case t == c.Rank()+1:
		v += 8
	case t == c.Rank():
		v += 5
	case t == cards.King:
		v -= 10
	case t < c.Rank():
		v -= 4 + float64(c.Rank()-t)/2 // it buries a card the builds need sooner
	default:
		v -= 2
	}
	return v
}

func (s *search) bestDiscard(p pos) (cards.Card, int, float64) {
	best, bc, bi := -1e18, cards.Card(0), 0
	for _, c := range p.hand {
		for i := range nSides {
			if v := discardScore(c, p.sides[i]); v > best {
				best, bc, bi = v, c, i
			}
		}
	}
	return bc, bi, best / 4 // weighed small against a card played
}

// discard: the card laid aside to end the turn. Level 1 lays its highest card on a pile at random.
func (s *search) discard(p pos, rnd *rand.Rand) (cards.Card, int) {
	if s.level <= 1 {
		hi := p.hand[0]
		for _, c := range p.hand {
			if c.Rank() != cards.King && (hi.Rank() == cards.King || c.Rank() > hi.Rank()) {
				hi = c
			}
		}
		return hi, rnd.IntN(nSides)
	}
	c, i, _ := s.bestDiscard(p)
	return c, i
}

// reach: the rank a build that needs n would need after the other plays from its side piles at level 3 (each
// pile from the top down, kings not counted), stopping below its stock top. Below level 3 it is n.
func (s *search) reach(n int) int {
	if s.level < 3 {
		return n
	}
	var at [nSides]int
	for i := range nSides {
		at[i] = len(s.theirSides[i])
	}
	for n < s.theirTop {
		found := false
		for i := range nSides {
			if at[i] > 0 && s.theirSides[i][at[i]-1].Rank() == n {
				at[i]--
				found = true
				break
			}
		}
		if !found {
			break
		}
		n++
	}
	return n
}

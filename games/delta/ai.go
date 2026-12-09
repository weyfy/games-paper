package delta

import (
	"context"
	"math"
	"math/rand/v2"
	"slices"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// The tablet seat. It decides on a blind copy of the game (blind): the faces of face-down tiles and the order of
// the stack are gone, so a choice never rests on them. Each tile face, each order lies in the open, face down or
// on the stack; which ones are still hidden is open knowledge, but not where they lie.
//
// The other player's goods: everything that changes them happens in the open (a season's payout follows from
// the open tiles; market steps, builds, orders and offers show), so a player with a good memory knows them.
// Strong remembers them; Gentle and Fair know only the count and guess an even spread.
//
// Levels (the screen's names): 1 Gentle looks one step ahead and often picks a weaker step; 2 Fair looks one
// step ahead and always picks the best; 3 Strong looks two steps ahead, minds the other player's gain and
// remembers the other's goods.

// Pause is the tablet's wait before its step shows, so a person sees each step come.
var Pause = 700 * time.Millisecond

// Work caps: the values one choice may compute. A choice that reaches the cap takes the best found so far.
const (
	maxEvals  = 6000
	maxActs   = 24 // steps of the tablet in one turn; then it ends the turn
	evalDecay = 0.85
)

// plan: the weights of the value of a position. The plans of the balance test lean on one way to points.
type plan struct {
	Name  string
	Build float64 // points of huts and halls
	Ord   float64 // points of orders
	Shell float64 // shells
	Inc   float64 // goods to come from the seasons
	Good  float64 // a good in hand
	Sell  float64 // eagerness to sell: added to the shell value of a good sold this turn
}

var (
	planEven   = plan{Name: "even", Build: 1, Ord: 1, Shell: 1.4, Inc: 1, Good: 0.42}
	planHuts   = plan{Name: "huts", Build: 1.4, Ord: 0.8, Shell: 1.2, Inc: 1.3, Good: 0.42}
	planOrders = plan{Name: "orders", Build: 0.9, Ord: 1.3, Shell: 1.3, Inc: 1, Good: 0.45}
	planMarket = plan{Name: "market", Build: 0.9, Ord: 0.9, Shell: 1.7, Inc: 0.9, Good: 0.38}
)

// player: how a tablet seat decides.
type player struct {
	Depth    int     // 1 or 2 steps ahead
	Noise    float64 // a random amount added to each step's value (Gentle)
	Rival    float64 // how much the other player's value counts against its own
	Memory   bool    // knows the other player's goods
	Plan     plan
	EndEarly float64 // chance to end a turn before its best steps are done
}

func levelPlayer(l int) player {
	switch l {
	case 1:
		return player{Depth: 1, Noise: 2, Plan: planEven, EndEarly: 0.4}
	case 2:
		return player{Depth: 1, Plan: planEven}
	}
	return player{Depth: 2, Plan: planEven, Rival: 0.3, Memory: true}
}

// blind: a copy of g for seat s with only what s may know. A face-down tile has no face, unless its mirror tile
// is turned up (the deal is a mirror image, so its face is that one); the stack holds the hidden orders in number
// order; without memory, the other's goods are an even spread of their count.
func (g *state) blind(s int, memory bool) *state {
	c := g.clone()
	c.Events, c.Last = nil, nil
	for t := range c.Tiles {
		if !c.Tiles[t].Open {
			c.Tiles[t].land = land{Good: -1}
			if u := mirror(t); u != t && g.Tiles[u].Open {
				c.Tiles[t].land = g.Tiles[u].land
			}
		}
	}
	slices.Sort(c.Stack)
	if !memory {
		o := 1 - s
		n := 0
		for _, k := range c.Goods[o] {
			n += k
		}
		c.Goods[o] = [4]int{}
		for i := 0; i < n; i++ {
			c.Goods[o][i%4]++
		}
	}
	c.rnd = nil
	return c
}

func (g *state) clone() *state {
	c := *g
	c.Boats = slices.Clone(g.Boats)
	c.Open = slices.Clone(g.Open)
	c.Stack = slices.Clone(g.Stack)
	c.Done = [2][]int{slices.Clone(g.Done[0]), slices.Clone(g.Done[1])}
	c.Events = slices.Clone(g.Events)
	c.Last = slices.Clone(g.Last)
	if g.Offer != nil {
		o := *g.Offer
		c.Offer = &o
	}
	return &c
}

// mind is one choice in progress: the counted work and the random source.
type mind struct {
	p     player
	s     int
	evals int
	rnd   *rand.Rand
}

// goodValue: what one good in hand is worth now, in points.
func (m *mind) goodValue(g *state) float64 {
	if g.Round >= g.rounds() && !g.Over && g.Second {
		return m.p.Plan.Good * 0.4 // the last turn of the game: only sales, feasts and orders remain
	}
	if g.Over {
		return 0
	}
	if g.Round >= g.rounds() {
		return m.p.Plan.Good * 0.6
	}
	return m.p.Plan.Good
}

// value: how good g is for seat s, in points to come.
func (m *mind) value(g *state, s int) float64 {
	m.evals++
	pl := m.p.Plan
	sc := g.score(s)
	v := float64(sc.Huts+sc.Halls)*pl.Build + float64(sc.Orders)*pl.Ord + float64(sc.Feasts)
	if g.Over {
		return v + float64(sc.Shells)
	}
	v += float64(g.Shells[s]) / float64(R.ShellPoint) * pl.Shell
	gv := m.goodValue(g)
	for k := 0; k < 4; k++ {
		v += float64(g.Goods[s][k]) * gv
	}
	// Goods to come: each season left pays the huts and boats as they stand. A tile in a flood's way without a
	// hut is no loss: the value counts only what is built.
	f := 1.0
	for r := g.Round + 1; r <= g.rounds(); r++ {
		got, _ := g.payout(s, season(r))
		n := 0
		for _, x := range got {
			n += x
		}
		v += float64(n) * pl.Good * pl.Inc * f
		f *= evalDecay
	}
	// Room to grow: empty dry tiles within reach, and face-down tiles a boat may open (each holds a good).
	if g.rounds()-g.Round >= 2 {
		room, hidden := 0, 0
		for t := range g.Tiles {
			x := g.Tiles[t]
			if !x.Open && g.touches(s, t) {
				hidden++
			}
			if x.Open && !x.Wet && x.Owner < 0 && g.reach(s, t) {
				room++
			}
		}
		v += 0.12*float64(min(room, 3)) + 0.2*float64(min(hidden, 2))
	}
	// Orders under way: the nearest open order counts a part of its points.
	best := 0.0
	for _, o := range g.Open {
		need, have := 0, 0
		for k, n := range orders[o].Need {
			need += n
			have += min(n, g.Goods[s][k])
		}
		if need > 0 {
			fr := float64(have) / float64(need)
			best = math.Max(best, fr*fr*float64(orders[o].Points)*0.3*pl.Ord)
		}
	}
	return v + best
}

// touches: a boat of seat s could reach face-down tile t: a channel around t touches its land or boats.
func (g *state) touches(s, t int) bool {
	for _, e := range edgeOf[t] {
		a, b := edges[e][0], edges[e][1]
		if g.mine(s, a) || g.mine(s, b) {
			return true
		}
		for _, f := range slices.Concat(edgeOf[a], edgeOf[b]) {
			if g.Boats[f] == s {
				return true
			}
		}
	}
	return false
}

// score of a position for the seat that decides: its own value less a part of the other's.
func (m *mind) judge(g *state) float64 {
	v := m.value(g, m.s)
	if m.p.Rival > 0 {
		v -= m.p.Rival * m.value(g, 1-m.s)
	}
	return v
}

// moves: the steps seat s may take now on g (an offer only from offers).
func (g *state) moves(s int) []action {
	var out []action
	if g.Over || g.Turn != s || g.Offer != nil {
		return out
	}
	for t := 0; t < N; t++ {
		if g.whyHut(s, t) == "" {
			out = append(out, action{Hut: ptr(t)})
		}
		if g.whyHall(s, t) == "" {
			out = append(out, action{Hall: ptr(t)})
		}
	}
	for e := range edges {
		if g.whyBoat(s, e) == "" {
			out = append(out, action{Boat: ptr(e)})
		}
	}
	for _, o := range g.Open {
		if g.whyDeliver(s, o) == "" {
			out = append(out, action{Deliver: ptr(o)})
		}
	}
	if g.whyFeast(s) == "" {
		out = append(out, action{Feast: true})
	}
	for k := 0; k < 4; k++ {
		if g.whySell(s, k) == "" {
			out = append(out, action{Sell: ptr(k)})
		}
		if g.whyBuy(s, k) == "" {
			out = append(out, action{Buy: ptr(k)})
		}
	}
	return out
}

func ptr(n int) *int { return &n }

// try: g after seat s takes a; nil when it is refused.
func (g *state) try(s int, a action) *state {
	c := g.clone()
	c.Events = nil
	if c.step(s, a) != nil {
		return nil
	}
	return c
}

// best: the best step for seat m.s on g, and its judged value; ok false when ending the turn is best.
func (m *mind) best(g *state, depth int) (action, float64, bool) {
	stay := m.judge(g)
	var bestA action
	bestV, found := stay+0.02, false
	for _, a := range g.moves(m.s) {
		if m.evals >= maxEvals {
			break
		}
		c := g.try(m.s, a)
		if c == nil {
			continue
		}
		v := m.judge(c)
		if depth > 1 && m.evals < maxEvals {
			if _, v2, ok := m.best(c, depth-1); ok && v2 > v {
				v = v2
			}
		}
		if m.p.Noise > 0 {
			v += m.rnd.Float64() * m.p.Noise
		}
		if v > bestV {
			bestA, bestV, found = a, v, true
		}
	}
	return bestA, bestV, found
}

// choose: the tablet's next step as seat s: a step of its turn, an offer, or the end of the turn.
func (g *state) choose(s int, p player) action {
	a, _ := g.decide(s, p)
	return a
}

// decide: choose, and the values it computed (the work, capped by maxEvals).
func (g *state) decide(s int, p player) (action, int) {
	done := g.actsThisTurn(s)
	if done >= maxActs {
		return action{End: true}, 0
	}
	b := g.blind(s, p.Memory)
	m := &mind{p: p, s: s, rnd: kit.Rand(uint64(g.Moves)*7919+uint64(g.Round), uint64(s)+1)}
	if a, _, ok := m.best(b, p.Depth); ok && !(p.EndEarly > 0 && done > 0 && m.rnd.Float64() < p.EndEarly) {
		return a, m.evals
	}
	if o, ok := m.wish(b); ok {
		return o, m.evals
	}
	return action{End: true}, m.evals
}

// actsThisTurn: the steps seat s took in this turn.
func (g *state) actsThisTurn(s int) int {
	n := 0
	for _, e := range g.Events {
		if e.At == g.Turns && e.Seat == s && e.Kind != evPay {
			n++
		}
	}
	return n
}

// wish: an offer the tablet makes: one good it has two or more of, for one good it lacks for a hut, a hall or
// an order that is worth more than the goods it gives. Only fair offers: the market values what it gives at
// least as high as what it asks, less one shell. One offer a turn; none from Gentle.
func (m *mind) wish(g *state) (action, bool) {
	if m.p.Depth < 1 || m.p.Noise > 0 || g.Made > 0 || g.Round >= g.rounds() {
		return action{}, false
	}
	s := m.s
	base := m.judge(g)
	var best action
	bestGain := 0.6
	for give := 0; give < 4; give++ {
		if g.Goods[s][give] < 2 {
			continue
		}
		for want := 0; want < 4; want++ {
			if want == give {
				continue
			}
			var gv, wv [4]int
			gv[give], wv[want] = 1, 1
			if !fairOffer(g, gv, wv) || g.count(1-s)+1 > maxGoods {
				continue // the other could not take it: it may hold all its goods of that kind (only the count shows)
			}
			c := g.clone()
			c.Goods[s][give]--
			c.Goods[s][want]++
			_, v, ok := m.best(c, 1)
			if !ok {
				v = m.judge(c)
			}
			if v-base > bestGain && g.whyOffer(s, gv, wv) == "" {
				best, bestGain = action{Give: &gv, Want: &wv}, v-base
			}
		}
	}
	return best, bestGain > 0.6 && best.Give != nil
}

// count: the goods seat s holds in all, which every seat sees.
func (g *state) count(s int) int {
	n := 0
	for _, k := range g.Goods[s] {
		n += k
	}
	return n
}

// fairOffer: the market values the goods given at least as high as the goods asked, less one shell.
func fairOffer(g *state, give, want [4]int) bool {
	gv, wv := 0, 0
	for k := 0; k < 4; k++ {
		gv += give[k] * g.Prices[k]
		wv += want[k] * g.Prices[k]
	}
	return gv >= wv-1
}

// answerOffer: whether the tablet as seat s takes the open offer: it must gain, gain at least about as much as
// the giver, and never hand the other player the game.
func (g *state) answerOffer(s int, p player) bool {
	o := g.Offer
	if o == nil || o.From == s {
		return false
	}
	if g.whyAccept(s) != "" {
		return false
	}
	b := g.blind(s, p.Memory)
	m := &mind{p: p, s: s}
	after := b.clone()
	after.Offer = nil
	for k := 0; k < 4; k++ {
		after.Goods[s][k] += o.Give[k] - o.Want[k]
		after.Goods[o.From][k] = max(0, after.Goods[o.From][k]+o.Want[k]-o.Give[k])
	}
	b.Offer = nil
	mine := m.value(after, s) - m.value(b, s)
	theirs := m.value(after, o.From) - m.value(b, o.From)
	if mine <= 0.05 || theirs > mine+0.5 {
		return false
	}
	return !givesGame(after, s, o.From, p.Memory)
}

// givesGame: near the end (the last two seasons), while the tablet leads, a trade after which the other player
// could pass the tablet in one turn with its goods. Without memory the tablet assumes the other holds whatever
// goods its count allows, so it refuses more trades late; it never hands over the game.
func givesGame(after *state, s, o int, memory bool) bool {
	if after.rounds()-after.Round > 1 {
		return false
	}
	gap := after.score(s).Total - after.score(o).Total
	return gap >= 0 && reachNow(after, o, memory) >= gap+1
}

// reachNow: the most points seat o could add in one turn with its goods: open orders, a feast, a hall.
func reachNow(g *state, o int, memory bool) int {
	goods := g.Goods[o]
	count := 0
	for _, n := range goods {
		count += n
	}
	can := func(need [4]int) bool {
		if memory {
			for k := range need {
				if need[k] > goods[k] {
					return false
				}
			}
			return true
		}
		n := 0
		for _, x := range need {
			n += x
		}
		return n <= count
	}
	best := 0
	for _, x := range g.Open {
		if can(orders[x].Need) {
			best = max(best, orders[x].Points)
		}
	}
	if can(R.FeastCost) {
		best = max(best, R.FeastPoints)
	}
	if g.huts(o) > 0 && can(R.HallCost) {
		best = max(best, R.HallPoints-R.HutPoints)
	}
	return best
}

// Think: the tablet's step, against the tablet (kit.Thinker). The choice is made on a copy, outside the lock.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != cards.Tablet || g.Over {
		return nil
	}
	const me = 1
	p := levelPlayer(g.Level)
	var decide func() action
	switch {
	case g.Offer != nil && g.Offer.From != me:
		c := g.clone()
		decide = func() action {
			if c.answerOffer(me, p) {
				return action{Accept: true}
			}
			return action{Refuse: true}
		}
	case g.Offer == nil && g.Turn == me:
		c := g.clone()
		decide = func() action { return c.choose(me, p) }
	default:
		return nil
	}
	n := g.Moves
	return func(ctx context.Context) func() {
		start := time.Now()
		a := decide()
		if !cards.Wait(ctx, Pause-time.Since(start)) {
			return nil
		}
		return func() {
			if g.Moves != n || g.Over {
				return
			}
			if g.step(me, a) == nil {
				g.Moves++
			} else {
				// A step the rules refuse never comes from choose (a test plays it); if one did, the turn ends.
				if g.Turn == me && g.Offer == nil {
					g.step(me, action{End: true})
					g.Moves++
				}
			}
		}
	}
}

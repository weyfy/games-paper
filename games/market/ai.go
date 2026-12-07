package market

import (
	"context"

	"gamespaper/kit/table"
)

// The tablet decides at once, by value. It waits one pause before its own roll, so people can follow; it
// bids and answers trades without a pause.

// style holds what makes a level.
type style struct {
	buyKeep   int     // coins kept after a buy
	bidShare  float64 // the most it bids, as a share of its value of the plot
	bidKeep   int     // coins kept after a bid
	buildKeep int     // coins kept after a building step
	repayKeep int     // coins kept after repaying a loan
	sets      bool    // values plots by the sets they bring near or block
	danger    bool    // keeps a reserve for the rents ahead
	loans     bool    // takes loans on lone plots to build
	offers    bool    // offers trades that complete a set
	skip      int     // per cent of free plots it lets go to auction at random
}

var styles = [table.Levels + 1]style{
	{},
	{buyKeep: 120, bidShare: 0.85, bidKeep: 120, buildKeep: 350, repayKeep: 450, skip: 15},
	{buyKeep: 120, bidShare: 0.85, bidKeep: 120, buildKeep: 250, repayKeep: 350, sets: true, offers: true, skip: 12},
	{buyKeep: 40, bidShare: 1, bidKeep: 40, buildKeep: 60, repayKeep: 200, sets: true, danger: true, loans: true, offers: true},
}

// Think plays the seat the game waits for when the tablet holds it.
func (g *state) Think() func(ctx context.Context) func() {
	s := g.due()
	if s < 0 || !g.Ps[s].Tablet || g.personRolls() {
		return nil
	}
	n := g.Moves
	wait := g.Phase == phRoll && g.Offer == nil
	return func(ctx context.Context) func() {
		if wait && !table.Wait(ctx) {
			return nil
		}
		return func() {
			if g.Moves == n {
				g.play()
			}
		}
	}
}

// personRolls: at one tablet with real dice, a person taps the dice of a tablet seat.
func (g *state) personRolls() bool {
	return g.Mode == modeHere && g.Dice == table.DiceReal && g.Phase == phRoll && g.Offer == nil && g.Auction == nil
}

// play does tablet steps until a person must choose, the game ends, or a new turn begins.
func (g *state) play() {
	start := g.Turn
	for range 2000 {
		s := g.due()
		if s < 0 || !g.Ps[s].Tablet || g.Phase == phRoll && g.Offer == nil && (g.Turn != start || g.personRolls()) {
			return
		}
		g.step(s)
		g.Moves++
	}
}

// step is one choice of tablet seat s.
func (g *state) step(s int) {
	st := styles[g.Ps[s].Level]
	switch {
	case g.Auction != nil:
		g.bid(s, g.bidFor(s))
	case g.Offer != nil:
		if g.Offer.To == s && g.accepts(s, *g.Offer) {
			o := *g.Offer
			g.Offer = nil
			g.trade(o)
		} else {
			g.Offer = nil
			g.say(table.Name(s) + " says no.")
		}
	case g.Phase == phRoll:
		g.manage(s, st)
		g.roll(table.Roll(g.rnd), table.Roll(g.rnd))
	case g.Phase == phBuy:
		i := g.To
		p := price(i)
		keep := st.buyKeep
		if st.danger {
			keep = max(keep, g.danger(s)/2)
		}
		if st.sets && g.value(s, i) >= p*3/2 {
			keep /= 2
		}
		if g.Ps[s].Coins-p >= keep && g.rnd.IntN(100) >= st.skip {
			g.buy()
		} else {
			g.pass()
		}
	case g.Phase == phAfter:
		g.manage(s, st)
		if st.offers && g.Offers == 0 {
			if o, ok := g.proposal(s); ok {
				g.Offers++
				g.Offer = &o
				g.say(table.Name(s) + " offers " + table.Name(o.To) + " a trade.")
				return
			}
		}
		g.end()
	}
}

// bidFor is the bid of seat s in the auction: the high bid plus 10 while that stays within its limit, else 0.
func (g *state) bidFor(s int) int {
	a := g.Auction
	st := styles[g.Ps[s].Level]
	limit := int(float64(g.value(s, a.Place)) * st.bidShare)
	keep := st.bidKeep
	if st.danger {
		keep = max(keep, g.danger(s)/2)
	}
	limit = min(limit, g.Ps[s].Coins-keep)
	if next := a.Bid + bidStep[0]; next <= limit {
		return next
	}
	return 0
}

// value is what plot i is worth to seat s: its price, more when it brings s near a whole set or keeps one
// from another seat.
func (g *state) value(s, i int) int {
	v := price(i)
	st := styles[g.Ps[s].Level]
	if !st.sets {
		return v
	}
	if ring[i].Kind == light {
		other := lights[0]
		if i == lights[0] {
			other = lights[1]
		}
		if g.Owner[other] == s {
			v += 80
		}
		return v
	}
	k := ring[i].Good
	mine, others, by := 0, 0, -1
	for _, j := range setOf[k] {
		if j == i {
			continue
		}
		switch o := g.Owner[j]; {
		case o == s:
			mine++
		case o >= 0:
			if by >= 0 && by != o {
				by = -2
			} else if by != -2 {
				by = o
			}
			others++
		}
	}
	bonus := g.setBonus(k)
	switch {
	case others == 0 && mine == 2:
		v += bonus
	case others == 0 && mine == 1:
		v += bonus / 3
	case others == 2 && by >= 0:
		v += bonus / 2 // keeps the set from that seat
	}
	return v
}

// roundsLeft counts the rounds still to play (a long game counts as 40 more).
func (g *state) roundsLeft() int {
	return min(40, g.seasons()*roundsPer-g.Round)
}

// setBonus is what a whole set of good k is worth above its price: its rent over the rounds left.
func (g *state) setBonus(k int) int {
	f := min(1.5, float64(g.roundsLeft())/16)
	return int(f * float64(3*goods[k].Price))
}

// danger is the worst rent seat s may meet in its next roll, mixed with the rent it may expect.
func (g *state) danger(s int) int {
	pos := g.Ps[s].Pos
	worst, exp := 0, 0.0
	for d := 2; d <= 12; d++ {
		i := (pos + d) % Places
		if o := g.Owner[i]; o >= 0 && o != s {
			r := g.rent(i)
			worst = max(worst, r)
			exp += float64(r) * float64(6-abs(d-7)) / 36
		}
	}
	return max(80, (worst+int(exp))/2)
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// manage repays loans and builds, as the level allows.
func (g *state) manage(s int, st style) {
	keep := st.buildKeep
	if st.danger {
		keep = max(keep, g.danger(s))
	}
	// Repay loans when there is room, dearest set plots first.
	for _, i := range byPrice {
		if g.Owner[i] == s && g.Loan[i] && g.Ps[s].Coins-repayOf(i) >= max(st.repayKeep, keep) {
			g.doRepay(s, i)
		}
	}
	for range 3 * Goods {
		k := g.bestBuild(s)
		if k < 0 {
			return
		}
		cost := 3 * goods[k].Build
		if g.Ps[s].Coins-cost < keep && st.loans {
			g.loanFor(s, cost+keep-g.Ps[s].Coins)
		}
		if g.Ps[s].Coins-cost < keep || g.canBuild(s, k) != nil {
			return
		}
		g.doBuild(s, k)
	}
}

// bestBuild is the set of seat s with the best rent gain for its cost, or -1.
func (g *state) bestBuild(s int) int {
	best, bk := 0.0, -1
	for k := range Goods {
		if g.whole(k) != s || g.setLoaned(k) || g.Steps[k] >= Steps {
			continue
		}
		gd := goods[k]
		now := gd.Rent[g.Steps[k]]
		if g.Steps[k] == 0 {
			now *= 2
		}
		gain := float64(gd.Rent[g.Steps[k]+1]-now) / float64(gd.Build)
		if gain > best {
			best, bk = gain, k
		}
	}
	return bk
}

// loanFor takes loans on lone plots (no set near) of seat s until it has need more coins, if they suffice.
func (g *state) loanFor(s, need int) {
	sum := 0
	var take []int
	for _, i := range byPrice {
		if g.Owner[i] != s || g.Loan[i] || g.near(s, i) {
			continue
		}
		take = append(take, i)
		sum += loanOf(i)
		if sum >= need {
			break
		}
	}
	if sum < need {
		return
	}
	for _, i := range take {
		g.doLoan(s, i)
	}
}

// near: plot i is a lighthouse of a pair or a quay of a set seat s holds two or three of.
func (g *state) near(s, i int) bool {
	if ring[i].Kind == light {
		return g.Owner[lights[0]] == s && g.Owner[lights[1]] == s
	}
	n := 0
	for _, j := range setOf[ring[i].Good] {
		if g.Owner[j] == s {
			n++
		}
	}
	return n >= 2
}

// ---- trades ----

// score is how strong seat s stands: its worth and the rent power of its sets for the rounds left.
func (g *state) score(s int) int {
	if !g.inPlay(s) {
		return 0
	}
	sc := g.worth(s)
	for k := range Goods {
		own, free := 0, 0
		for _, j := range setOf[k] {
			switch g.Owner[j] {
			case s:
				own++
			case -1:
				free++
			}
		}
		switch {
		case own == 3:
			sc += g.setBonus(k)
		case own == 2 && free == 1:
			sc += g.setBonus(k) / 3
		}
	}
	if g.Owner[lights[0]] == s && g.Owner[lights[1]] == s {
		sc += 100
	}
	return sc
}

// tradeGain is how far trade o moves the standing of seat s against the other seat of the trade, p. In a game
// of three or four seats, p's gain counts 60 % unless p comes out as the strongest seat besides s: two seats
// behind may help each other, but no seat climbs to the top on the tablet's trades.
func (g *state) tradeGain(s int, o offer) int {
	p := o.From
	if p == s {
		p = o.To
	}
	h := g.clone()
	h.trade(o)
	ds, dp := h.score(s)-g.score(s), h.score(p)-g.score(p)
	if g.playing() > 2 && dp > 0 {
		top := true
		for q := range g.Ps {
			if q != s && q != p && h.inPlay(q) && h.score(q) >= h.score(p) {
				top = false
			}
		}
		if !top {
			return ds - dp*3/5
		}
	}
	return ds - dp
}

// margin is the clear gain a tablet seat asks of a trade: 20 and a twentieth of what moves.
func margin(o offer) int {
	moved := abs(o.Coins)
	for _, i := range o.Give {
		moved += price(i)
	}
	for _, i := range o.Get {
		moved += price(i)
	}
	return 20 + moved/20
}

// accepts: tablet seat s says yes to offer o only with a clear gain, and when it keeps coins to pay rent.
// Every level uses this rule.
func (g *state) accepts(s int, o offer) bool {
	if g.checkOffer(o) != nil || o.To != s {
		return false
	}
	return g.tradeGain(s, o) >= margin(o) && g.keeps(s, o)
}

// keeps: after trade o, seat s still has coins for rent, unless the trade pays it.
func (g *state) keeps(s int, o offer) bool {
	pays := o.Coins > 0 && o.From == s || o.Coins < 0 && o.To == s
	return !pays || g.Ps[s].Coins-abs(o.Coins) >= styles[g.Ps[s].Level].bidKeep+40
}

// clone copies what scoring a trade needs.
func (g *state) clone() *state {
	h := *g
	h.Ps = append([]seat(nil), g.Ps...)
	h.Owner = append([]int(nil), g.Owner...)
	h.Loan = append([]bool(nil), g.Loan...)
	h.Steps = append([]int(nil), g.Steps...)
	h.Log = nil
	h.Offer, h.Auction = nil, nil
	return &h
}

// proposal is a trade tablet seat s offers: the missing quay of a set it holds two of, for coins one way and
// at most one of its own plots. To a person it offers the most generous trade it still wants; to a tablet
// seat the best trade for itself that the other also takes. Once per seat and season.
func (g *state) proposal(s int) (offer, bool) {
	season := g.Round / roundsPer
	var best offer
	bestScore := -1 << 30
	for k := range Goods {
		mine, miss := 0, -1
		for _, j := range setOf[k] {
			if g.Owner[j] == s {
				mine++
			} else {
				miss = j
			}
		}
		if mine != 2 || miss < 0 || g.Owner[miss] < 0 || g.setLoaned(k) {
			continue
		}
		p := g.Owner[miss]
		if g.Asked[s*4+p] >= season*roundsPer {
			continue
		}
		gives := [][]int{{}}
		for _, i := range byPrice {
			if g.Owner[i] == s && !g.near(s, i) {
				gives = append(gives, []int{i})
			}
		}
		lo, hi := -min(g.Ps[p].Coins, 3*price(miss)), min(g.Ps[s].Coins, 4*price(miss))
		for _, give := range gives {
			for c := lo / 10 * 10; c <= hi; c += 10 {
				o := offer{From: s, To: p, Give: give, Get: []int{miss}, Coins: c}
				if g.checkOffer(o) != nil || g.tradeGain(s, o) < margin(o) || !g.keeps(s, o) {
					continue
				}
				sc := 0
				if g.Ps[p].Tablet {
					if !g.accepts(p, o) {
						continue
					}
					sc = g.tradeGain(s, o)
				} else {
					sc = -g.tradeGain(s, o) // the most generous
				}
				if sc > bestScore {
					best, bestScore = o, sc
				}
			}
		}
	}
	if bestScore == -1<<30 {
		return offer{}, false
	}
	g.Asked[s*4+best.To] = g.Round
	return best, true
}

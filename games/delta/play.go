package delta

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// action is one step of a player. Exactly one field names the step.
type action struct {
	Hut     *int    `json:"hut"`     // build a hut on this tile
	Hall    *int    `json:"hall"`    // make the own hut on this tile a hall
	Boat    *int    `json:"boat"`    // put a boat on this channel
	Feast   bool    `json:"feast"`   // hold a feast
	Sell    *int    `json:"sell"`    // sell one of this good to the market
	Buy     *int    `json:"buy"`     // buy one of this good from the market
	Give    *[4]int `json:"give"`    // offer these goods ...
	Want    *[4]int `json:"want"`    // ... for these goods of the other player
	Back    bool    `json:"back"`    // take the own open offer back
	Accept  bool    `json:"accept"`  // take the offer made to me
	Refuse  bool    `json:"refuse"`  // refuse it
	Deliver *int    `json:"deliver"` // deliver this open order (its number)
	End     bool    `json:"end"`     // end the turn
	Again   bool    `json:"again"`   // a new game, once this one is over
}

// errors the screen shows as a notice.
var (
	errWait   = errors.New("Wait for your turn.")
	errAnswer = errors.New("Wait for the answer, or take your offer back.")
	errOver   = errors.New("The game is over.")
	errAction = errors.New("unknown action")
)

func (g *state) Act(raw json.RawMessage) error { return g.ActFor(0, raw) }

// actor: the seat a step of device seat acts for: on one tablet for two, the seat whose step it is (the one on
// turn, or the one an open offer waits for); else the device's own seat.
func (g *state) actor(seat int, a action) int {
	if g.Mode != cards.Same {
		return seat
	}
	if g.Offer != nil && (a.Accept || a.Refuse) {
		return 1 - g.Offer.From
	}
	return g.Turn
}

func (g *state) ActFor(seat int, raw json.RawMessage) error {
	if err := g.Seat(seat); err != nil {
		return err
	}
	var a action
	if err := kit.Decode(raw, &a); err != nil {
		return errAction
	}
	if !cards.One(a.Hut != nil, a.Hall != nil, a.Boat != nil, a.Feast, a.Sell != nil, a.Buy != nil,
		a.Give != nil || a.Want != nil, a.Back, a.Accept, a.Refuse, a.Deliver != nil, a.End, a.Again) {
		return errAction
	}
	if a.Again {
		if !g.Over {
			return kit.Errorf("The game is not over.")
		}
		if g.WantAgain(seat) {
			g.start()
		}
		return nil
	}
	if g.Over {
		return errOver
	}
	s := g.actor(seat, a)
	if err := g.step(s, a); err != nil {
		return err
	}
	g.Moves++
	return nil
}

// step applies one step of seat s, or says why it can not be done.
func (g *state) step(s int, a action) error {
	if a.Accept || a.Refuse {
		return g.answer(s, a.Accept)
	}
	if s != g.Turn {
		if g.Offer != nil && g.Offer.From == g.Turn {
			return kit.Errorf("Answer the offer, or wait for your turn.")
		}
		return errWait
	}
	if a.Back {
		if g.Offer == nil {
			return kit.Errorf("You have no open offer.")
		}
		g.Offer = nil
		g.note(event{Seat: s, Kind: evBack, Tile: -1, Good: -1})
		return nil
	}
	if a.End {
		g.note(event{Seat: s, Kind: evEnd, Tile: -1, Good: -1})
		g.endTurn()
		return nil
	}
	if g.Offer != nil {
		return errAnswer
	}
	switch {
	case a.Hut != nil:
		return g.build(s, *a.Hut, g.whyHut(s, *a.Hut), func(t int) {
			g.pay(s, R.HutCost)
			g.Tiles[t].Owner = s
			g.note(event{Seat: s, Kind: evHut, Tile: t, Good: -1})
		})
	case a.Hall != nil:
		return g.build(s, *a.Hall, g.whyHall(s, *a.Hall), func(t int) {
			g.pay(s, R.HallCost)
			g.Tiles[t].Hall = true
			g.note(event{Seat: s, Kind: evHall, Tile: t, Good: -1})
		})
	case a.Boat != nil:
		return g.build(s, *a.Boat, g.whyBoat(s, *a.Boat), func(e int) { g.placeBoat(s, e) })
	case a.Feast:
		if why := g.whyFeast(s); why != "" {
			return errors.New(why)
		}
		g.pay(s, R.FeastCost)
		g.Feasted[s]++
		g.Feasts++
		g.note(event{Seat: s, Kind: evFeast, Tile: -1, Good: -1})
		return nil
	case a.Sell != nil:
		return g.sell(s, *a.Sell)
	case a.Buy != nil:
		return g.buy(s, *a.Buy)
	case a.Give != nil || a.Want != nil:
		if a.Give == nil || a.Want == nil {
			return errAction
		}
		return g.offer(s, *a.Give, *a.Want)
	case a.Deliver != nil:
		return g.deliver(s, *a.Deliver)
	}
	return errAction
}

func (g *state) build(s, at int, why string, do func(int)) error {
	if why != "" {
		return errors.New(why)
	}
	do(at)
	return nil
}

// pay takes a cost from seat s's goods.
func (g *state) pay(s int, cost [4]int) {
	for k := range cost {
		g.Goods[s][k] -= cost[k]
		g.Out[k] += cost[k]
	}
}

// short: what of cost seat s lacks, as a sentence, or "".
func (g *state) short(s int, cost [4]int) string {
	missing := [4]int{}
	any := false
	for k := range cost {
		if d := cost[k] - g.Goods[s][k]; d > 0 {
			missing[k], any = d, true
		}
	}
	if !any {
		return ""
	}
	return "You need " + goodsText(missing) + " more."
}

// goodsText: "2 reed, 1 fish".
func goodsText(n [4]int) string {
	out := ""
	for k := range n {
		if n[k] > 0 {
			if out != "" {
				out += ", "
			}
			out += strconv.Itoa(n[k]) + " " + goodNames[k]
		}
	}
	if out == "" {
		return "nothing"
	}
	return out
}

// mine: seat s has a hut or hall on tile t.
func (g *state) mine(s, t int) bool { return g.Tiles[t].Owner == s }

// reach: seat s may build on tile t: a tile beside its hut or hall, or one that its boat touches.
func (g *state) reach(s, t int) bool {
	for _, u := range near[t] {
		if g.mine(s, u) {
			return true
		}
	}
	for _, e := range edgeOf[t] {
		if g.Boats[e] == s {
			return true
		}
	}
	return false
}

func (g *state) huts(s int) int {
	n := 0
	for _, t := range g.Tiles {
		if t.Owner == s {
			n++
		}
	}
	return n
}

func (g *state) boats(s int) int {
	n := 0
	for _, o := range g.Boats {
		if o == s {
			n++
		}
	}
	return n
}

// whyHut: why seat s can not build a hut on tile t now, or "".
func (g *state) whyHut(s, t int) string {
	switch {
	case t < 0 || t >= N:
		return "No such tile."
	case !g.Tiles[t].Open:
		return "This tile is still face down. A boat beside it opens it."
	case g.Tiles[t].Wet:
		return "The water covers this tile."
	case g.Tiles[t].Owner >= 0:
		return "This tile has a hut already."
	case !g.reach(s, t):
		return "Build next to your hut, or where your boat touches."
	case g.huts(s) >= R.MaxHuts:
		return "You have all your huts."
	}
	return g.short(s, R.HutCost)
}

func (g *state) whyHall(s, t int) string {
	switch {
	case t < 0 || t >= N:
		return "No such tile."
	case g.Tiles[t].Owner != s:
		return "A hall goes on your own hut."
	case g.Tiles[t].Hall:
		return "This hut is a hall already."
	}
	return g.short(s, R.HallCost)
}

// whyBoat: why seat s can not put a boat on channel e, or "".
func (g *state) whyBoat(s, e int) string {
	if e < 0 || e >= len(edges) {
		return "No such channel."
	}
	a, b := edges[e][0], edges[e][1]
	touch := g.mine(s, a) || g.mine(s, b)
	for _, f := range append(slices.Clone(edgeOf[a]), edgeOf[b]...) {
		touch = touch || f != e && g.Boats[f] == s
	}
	switch {
	case g.Boats[e] >= 0:
		return "A boat lies here already."
	case g.Tiles[a].Wet && g.Tiles[b].Wet:
		return "Open water: a boat needs land on one side."
	case !touch:
		return "A boat starts at your hut or at your other boat."
	case g.boats(s) >= R.MaxBoats:
		return "You have all your boats."
	}
	return g.short(s, R.BoatCost)
}

// placeBoat puts the boat; a face-down tile it touches turns up, and its finder takes one of its good.
func (g *state) placeBoat(s, e int) {
	g.pay(s, R.BoatCost)
	g.Boats[e] = s
	g.note(event{Seat: s, Kind: evBoat, Tile: e, Good: -1})
	for _, t := range edges[e] {
		if !g.Tiles[t].Open {
			g.Tiles[t].Open = true
			if g.Tiles[t].Good < 0 { // a blind copy of the tablet seat: the face is not known
				continue
			}
			k := g.Tiles[t].Good
			n := g.gain(s, k, R.FindPay)
			g.In[k] += n
			g.note(event{Seat: s, Kind: evFind, Tile: t, Good: k, N: n})
		}
	}
}

func (g *state) whyFeast(s int) string {
	if g.Feasts >= R.MaxFeasts {
		return "One feast a turn."
	}
	return g.short(s, R.FeastCost)
}

func okGood(k int) bool { return k >= 0 && k < 4 }

// buyPrice: what one good of kind k costs now.
func (g *state) buyPrice(k int) int { return g.Prices[k] + R.Spread }

func (g *state) whySell(s, k int) string {
	switch {
	case !okGood(k):
		return "No such good."
	case g.Steps >= R.Steps:
		return "The market takes " + strconv.Itoa(R.Steps) + " steps a turn."
	case g.Goods[s][k] < 1:
		return "You have no " + goodNames[k] + "."
	}
	return ""
}

func (g *state) whyBuy(s, k int) string {
	switch {
	case !okGood(k):
		return "No such good."
	case g.Steps >= R.Steps:
		return "The market takes " + strconv.Itoa(R.Steps) + " steps a turn."
	case g.Shells[s] < g.buyPrice(k):
		return "You need " + strconv.Itoa(g.buyPrice(k)) + " shells."
	case g.Goods[s][k] >= maxGoods:
		return "You have all the " + goodNames[k] + " you can hold."
	}
	return ""
}

// sell: one good to the market for its price; the price falls a step.
func (g *state) sell(s, k int) error {
	if why := g.whySell(s, k); why != "" {
		return errors.New(why)
	}
	p := g.Prices[k]
	g.Goods[s][k]--
	g.Out[k]++
	g.Shells[s] += p
	g.SIn += p
	g.Steps++
	g.Moved[k] = 0
	if g.Prices[k] > R.PriceMin {
		g.Prices[k]--
		g.Moved[k] = -1
	}
	g.note(event{Seat: s, Kind: evSell, Tile: -1, Good: k, N: p})
	return nil
}

// buy: one good from the market for its price and the spread; the price rises a step.
func (g *state) buy(s, k int) error {
	if why := g.whyBuy(s, k); why != "" {
		return errors.New(why)
	}
	p := g.buyPrice(k)
	g.In[k] += g.gain(s, k, 1) // whyBuy refused a full hand
	g.Shells[s] -= p
	g.SOut += p
	g.Steps++
	g.Moved[k] = 0
	if g.Prices[k] < R.PriceMax {
		g.Prices[k]++
		g.Moved[k] = 1
	}
	g.note(event{Seat: s, Kind: evBuy, Tile: -1, Good: k, N: p})
	return nil
}

// whyOffer: why seat s can not offer give for want, or "".
func (g *state) whyOffer(s int, give, want [4]int) string {
	ng, nw := 0, 0
	for k := range give {
		if give[k] < 0 || want[k] < 0 || give[k] > R.OfferMax || want[k] > R.OfferMax {
			return "Offer 1 to " + strconv.Itoa(R.OfferMax) + " goods for 1 to " + strconv.Itoa(R.OfferMax) + "."
		}
		if give[k] > 0 && want[k] > 0 {
			return "Do not offer a good for the same good."
		}
		ng += give[k]
		nw += want[k]
	}
	switch {
	case ng < 1 || nw < 1 || ng > R.OfferMax || nw > R.OfferMax:
		return "Offer 1 to " + strconv.Itoa(R.OfferMax) + " goods for 1 to " + strconv.Itoa(R.OfferMax) + "."
	case g.Made >= R.Offers:
		return strconv.Itoa(R.Offers) + " offers a turn."
	}
	for k := range give {
		if give[k] > g.Goods[s][k] {
			return "You do not have " + goodsText(give) + "."
		}
	}
	for k := range want {
		if g.Goods[s][k]+want[k] > maxGoods {
			return "You can not hold more than " + strconv.Itoa(maxGoods) + " " + goodNames[k] + "."
		}
	}
	// The other's side only where its goods lie open (one tablet for two): on two tablets and against the tablet
	// the maker does not see them, so the other refuses such an offer when it comes (whyAccept).
	if o := 1 - s; g.Mode == cards.Same {
		if k := g.overCap(o, give); k >= 0 {
			return "The other player can not hold more than " + strconv.Itoa(maxGoods) + " " + goodNames[k] + "."
		}
	}
	return ""
}

// overCap: the first good that seat s would hold more than maxGoods of with add on top, or -1.
func (g *state) overCap(s int, add [4]int) int {
	for k := range add {
		if g.Goods[s][k]+add[k] > maxGoods {
			return k
		}
	}
	return -1
}

// whyAccept: why seat s can not take the open offer of the other seat, or "": it lacks the goods asked, or it
// would hold more than maxGoods of a good it gets.
func (g *state) whyAccept(s int) string {
	o := g.Offer
	if o == nil || o.From == s {
		return "No offer waits for your answer."
	}
	for k := range o.Want {
		if o.Want[k] > g.Goods[s][k] {
			return "You do not have " + goodsText(o.Want) + "."
		}
	}
	if k := g.overCap(s, o.Give); k >= 0 {
		return "You can not hold more than " + strconv.Itoa(maxGoods) + " " + goodNames[k] + "."
	}
	return ""
}

func (g *state) offer(s int, give, want [4]int) error {
	if why := g.whyOffer(s, give, want); why != "" {
		return errors.New(why)
	}
	g.Offer = &offer{From: s, Give: give, Want: want}
	g.Made++
	g.note(event{Seat: s, Kind: evOffer, Tile: -1, Good: -1, Goods: give, Back: want})
	return nil
}

// answer: seat s takes or refuses the open offer of the other seat.
func (g *state) answer(s int, yes bool) error {
	if g.Offer == nil || g.Offer.From == s {
		return kit.Errorf("No offer waits for your answer.")
	}
	o := *g.Offer
	if yes {
		if why := g.whyAccept(s); why != "" {
			return errors.New(why)
		}
		for k := range o.Want { // a good moves one way only (whyOffer), so no hand passes the cap on the way
			g.Goods[s][k] -= o.Want[k]
			g.Goods[o.From][k] -= o.Give[k]
			g.gain(s, k, o.Give[k])
			g.gain(o.From, k, o.Want[k])
		}
	}
	g.Offer = nil
	kind := evRefuse
	if yes {
		kind = evAccept
	}
	g.note(event{Seat: s, Kind: kind, Tile: -1, Good: -1, Goods: o.Give, Back: o.Want})
	return nil
}

// whyDeliver: why seat s can not deliver open order o (an order number), or "".
func (g *state) whyDeliver(s, o int) string {
	if !slices.Contains(g.Open, o) {
		return "This order is not open."
	}
	return g.short(s, orders[o].Need)
}

func (g *state) deliver(s, o int) error {
	if why := g.whyDeliver(s, o); why != "" {
		return errors.New(why)
	}
	g.pay(s, orders[o].Need)
	g.Done[s] = append(g.Done[s], o)
	i := slices.Index(g.Open, o)
	g.Open = slices.Delete(g.Open, i, i+1)
	if n := len(g.Stack); n > 0 {
		g.Open = slices.Insert(g.Open, i, g.Stack[n-1])
		g.Stack = g.Stack[:n-1]
	}
	g.note(event{Seat: s, Kind: evDeliver, Tile: o, Good: -1, N: orders[o].Points})
	return nil
}

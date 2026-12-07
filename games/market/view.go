package market

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"gamespaper/kit"
)

// The view: everything is open. Each seat's view names that seat (you) and holds the choices only that seat
// may make now (can). At one tablet, the choices are those of the person the game waits for.

type viewSeat struct {
	Colour int  `json:"colour"`
	Tablet bool `json:"tablet"`
	Level  int  `json:"level"`
	Coins  int  `json:"coins"`
	Pos    int  `json:"pos"`
	Out    bool `json:"out"`
	Worth  int  `json:"worth"`
	Plots  int  `json:"plots"`
}

type viewPlace struct {
	Kind   string `json:"kind"`
	Good   int    `json:"good"`
	Name   string `json:"name"`
	Price  int    `json:"price"`
	Rents  []int  `json:"rents"` // quay: alone, whole set, stall, warehouse, trading house; light: one, both
	Build  int    `json:"build"` // a quay: the build price per quay and step
	Loan   int    `json:"loan"`  // what a loan pays
	Repay  int    `json:"repay"` // what repaying it takes
	Owner  int    `json:"owner"`
	Loaned bool   `json:"loaned"`
	Rent   int    `json:"rent"` // the rent now
}

type viewCan struct {
	Roll     bool  `json:"roll"`
	Buy      bool  `json:"buy"`  // a free plot: buy it (coins enough)
	Pass     bool  `json:"pass"` // a free plot: send it to auction
	Bid      []int `json:"bid"`  // the bids open now (+10, +50, +100 within coins); pass is always open in an auction
	Build    []int `json:"build"`
	Sell     []int `json:"sell"`
	Loan     []int `json:"loan"`
	Repay    []int `json:"repay"`
	Offer    bool  `json:"offer"`
	Answer   bool  `json:"answer"`
	Counter  bool  `json:"counter"`
	Withdraw bool  `json:"withdraw"`
	End      bool  `json:"end"`
	Seat     int   `json:"seat"` // whose choices these are, or -1
}

type view struct {
	Mode       string      `json:"mode"`
	Dice       string      `json:"dice"`
	Length     string      `json:"length"`
	You        int         `json:"you"` // the device's seat in a linked game; -1 at one tablet
	Turn       int         `json:"turn"`
	Due        int         `json:"due"`
	Phase      string      `json:"phase"`
	Season     int         `json:"season"`  // 1, 2, …
	Seasons    int         `json:"seasons"` // the last season
	SeasonName string      `json:"seasonName"`
	RoundIn    int         `json:"roundIn"`    // the round within the season, 1..4
	RoundsLeft int         `json:"roundsLeft"` // rounds still to play, this one included
	Long       bool        `json:"long"`
	Seats      []viewSeat  `json:"seats"`
	Places     []viewPlace `json:"places"`
	Steps      []int       `json:"steps"`
	Roll       []int       `json:"roll"`
	From       int         `json:"from"`
	To         int         `json:"to"`
	Event      int         `json:"event"`
	EventName  string      `json:"eventName"`
	EventText  string      `json:"eventText"`
	Auction    *auction    `json:"auction"`
	Offer      *offer      `json:"offer"`
	Can        viewCan     `json:"can"`
	Log        []string    `json:"log"`
	Pay        int         `json:"pay"`
	Over       bool        `json:"over"`
	Won        int         `json:"won"`
	Tie        bool        `json:"tie"`
	Rank       []int       `json:"rank"`
}

// View is the view at one tablet.
func (g *state) View() any { return g.ViewFor(-1) }

// ViewFor is what device seat dev sees; -1 at one tablet.
func (g *state) ViewFor(dev int) any {
	if g.Mode != modeLinked {
		dev = -1
	}
	v := view{Mode: g.Mode, Dice: g.Dice, Length: g.Length, You: dev, Turn: g.Turn, Due: g.due(), Phase: g.Phase,
		Seasons: g.seasons(), Long: lengths[g.Length] == 0, Steps: slices.Clone(g.Steps), Roll: slices.Clone(g.Roll),
		From: g.From, To: g.To, Event: g.Event, Log: slices.Clone(g.Log), Pay: seasonPay,
		Over: g.Phase == phOver, Won: g.Won, Tie: g.Tie, Rank: []int{}}
	r := min(g.Round, g.seasons()*roundsPer-1)
	v.Season = r/roundsPer + 1
	v.SeasonName = seasonNames[(v.Season-1)%4]
	v.RoundIn = r%roundsPer + 1
	v.RoundsLeft = g.seasons()*roundsPer - r
	if v.Over {
		v.Rank = g.rank()
		v.RoundsLeft = 0
	}
	if g.Event >= 0 {
		v.EventName, v.EventText = events[g.Event].Name, events[g.Event].Text
	}
	for i, s := range g.Ps {
		plots := 0
		for j := range Places {
			if g.Owner[j] == i {
				plots++
			}
		}
		v.Seats = append(v.Seats, viewSeat{Colour: s.Colour, Tablet: s.Tablet, Level: s.Level, Coins: s.Coins, Pos: s.Pos,
			Out: s.Out, Worth: g.worth(i), Plots: plots})
	}
	for i, p := range ring {
		vp := viewPlace{Kind: p.Kind, Good: p.Good, Name: p.Name, Price: price(i), Rents: []int{}, Owner: g.Owner[i],
			Loaned: g.Loan[i], Rent: g.rent(i)}
		switch p.Kind {
		case quay:
			gd := goods[p.Good]
			vp.Rents = []int{gd.Rent[0], 2 * gd.Rent[0], gd.Rent[1], gd.Rent[2], gd.Rent[3]}
			vp.Build = gd.Build
		case light:
			vp.Rents = []int{lightRent1, lightRent2}
		}
		if forSale(i) {
			vp.Loan, vp.Repay = loanOf(i), repayOf(i)
		}
		v.Places = append(v.Places, vp)
	}
	if a := g.Auction; a != nil {
		c := *a
		c.In = slices.Clone(a.In)
		v.Auction = &c
	}
	if o := g.Offer; o != nil {
		c := *o
		c.Give, c.Get = append([]int{}, o.Give...), append([]int{}, o.Get...)
		v.Offer = &c
	}
	v.Can = g.choices(dev)
	return v
}

// choices are the choices of the seat the game waits for, when this screen may make them.
func (g *state) choices(dev int) viewCan {
	c := viewCan{Seat: -1, Bid: []int{}, Build: []int{}, Sell: []int{}, Loan: []int{}, Repay: []int{}}
	if g.Phase == phOver {
		return c
	}
	mine := func(s int) bool {
		if dev >= 0 {
			return s == dev
		}
		return !g.Ps[s].Tablet
	}
	if o := g.Offer; o != nil && mine(o.From) {
		c.Withdraw = true
	}
	s := g.due()
	if !mine(s) && !(dev < 0 && g.personRolls()) {
		return c
	}
	c.Seat = s
	own := s == g.Turn && g.Offer == nil && g.Auction == nil
	free := own && (g.Phase == phRoll || g.Phase == phAfter)
	switch {
	case g.Auction != nil:
		for _, d := range bidStep {
			if n := g.Auction.Bid + d; n <= g.Ps[s].Coins {
				c.Bid = append(c.Bid, n)
			}
		}
		return c
	case g.Offer != nil:
		c.Answer = true
		c.Counter = !g.Offer.Counter
		return c
	case g.Ps[s].Tablet:
		c.Roll = true // a person taps the real dice for the tablet
		return c
	}
	c.Roll = own && g.Phase == phRoll
	c.End = own && g.Phase == phAfter
	if own && g.Phase == phBuy {
		c.Buy = g.Ps[s].Coins >= price(g.To)
		c.Pass = true
	}
	if free || own && g.Phase == phBuy {
		for k := range Goods {
			if free && g.canBuild(s, k) == nil {
				c.Build = append(c.Build, k)
			}
			if g.canSell(s, k) == nil {
				c.Sell = append(c.Sell, k)
			}
		}
		for i := range Places {
			if g.canLoan(s, i) == nil {
				c.Loan = append(c.Loan, i)
			}
			if free && g.canRepay(s, i) == nil {
				c.Repay = append(c.Repay, i)
			}
		}
	}
	c.Offer = free && g.Offers < maxOffers && g.playing() > 1
	return c
}

// CheckView checks a view that came over the network (a game room) before the screen gets it: the right
// fields, 28 places with known kinds and owners, 2 to 4 seats, bounded numbers, short texts. A room that sends
// anything else is broken or not a game room; the page must never loop over its numbers.
func CheckView(raw json.RawMessage) error {
	var v view
	if err := kit.Decode(raw, &v); err != nil {
		return errors.New("not a Harbour market view")
	}
	bad := errors.New("a Harbour market view out of range")
	n := len(v.Seats)
	seat := func(s int, none bool) bool { return s >= 0 && s < n || none && s == -1 }
	coins := func(c int) bool { return c >= 0 && c <= maxCoins }
	plotList := func(xs []int, max int) bool {
		if xs == nil || len(xs) > max {
			return false
		}
		for _, x := range xs {
			if x < 0 || x >= Places {
				return false
			}
		}
		return true
	}
	_, okLen := lengths[v.Length]
	switch {
	case v.Mode != modeHere && v.Mode != modeLinked, v.Dice != "real" && v.Dice != "tablet", !okLen,
		n < rules.Min || n > rules.Max, !seat(v.You, true), v.Mode == modeHere && v.You != -1,
		!seat(v.Turn, false), !seat(v.Due, true),
		!slices.Contains([]string{phRoll, phBuy, phAuction, phAfter, phOver}, v.Phase),
		v.Season < 1 || v.Season > longCap, v.Seasons < 1 || v.Seasons > longCap, v.Season > v.Seasons,
		!slices.Contains(seasonNames[:], v.SeasonName), v.RoundIn < 1 || v.RoundIn > roundsPer,
		v.RoundsLeft < 0 || v.RoundsLeft > longCap*roundsPer,
		len(v.Places) != Places, len(v.Steps) != Goods, len(v.Roll) != 2,
		v.From < -1 || v.From >= Places, v.To < -1 || v.To >= Places, v.Event < -1 || v.Event >= len(events),
		len(v.EventName) > 60, len(v.EventText) > 200, v.Log == nil || len(v.Log) > maxLog,
		v.Pay < 0 || v.Pay > 10000, !seat(v.Won, true), v.Over != (v.Won >= 0), v.Over != (v.Phase == phOver),
		v.Rank == nil || len(v.Rank) != 0 && len(v.Rank) != n:
		return bad
	}
	for _, s := range v.Seats {
		if s.Colour < 0 || s.Colour >= 6 || s.Level < 0 || s.Level > 3 || s.Tablet != (s.Level > 0) ||
			!coins(s.Coins) || s.Pos < 0 || s.Pos >= Places || s.Worth < 0 || s.Worth > 2*maxCoins ||
			s.Plots < 0 || s.Plots > Places {
			return bad
		}
	}
	kinds := []string{office, quay, light, pier, sea}
	for _, p := range v.Places {
		if !slices.Contains(kinds, p.Kind) || p.Good < -1 || p.Good >= Goods || (p.Kind == quay) != (p.Good >= 0) ||
			len(p.Name) == 0 || len(p.Name) > 40 || !coins(p.Price) || !seat(p.Owner, true) ||
			p.Rents == nil || len(p.Rents) > 5 || !coins(p.Build) || !coins(p.Loan) || !coins(p.Repay) || !coins(p.Rent) {
			return bad
		}
		for _, r := range p.Rents {
			if !coins(r) {
				return bad
			}
		}
	}
	for _, st := range v.Steps {
		if st < 0 || st > Steps {
			return bad
		}
	}
	for _, d := range v.Roll {
		if d < 0 || d > 6 {
			return bad
		}
	}
	for _, l := range v.Log {
		if len(l) > 200 || strings.ContainsAny(l, "\x00") {
			return bad
		}
	}
	for _, r := range v.Rank {
		if !seat(r, false) {
			return bad
		}
	}
	if a := v.Auction; a != nil {
		if a.Place < 0 || a.Place >= Places || !coins(a.Bid) || !seat(a.High, true) || !seat(a.Next, false) || len(a.In) != n {
			return bad
		}
	}
	if o := v.Offer; o != nil {
		if !seat(o.From, false) || !seat(o.To, false) || !plotList(o.Give, maxTradeLen) || !plotList(o.Get, maxTradeLen) ||
			o.Coins < -maxCoins || o.Coins > maxCoins {
			return bad
		}
	}
	c := v.Can
	if !seat(c.Seat, true) || c.Bid == nil || len(c.Bid) > bidSteps || !plotList(c.Loan, Places) || !plotList(c.Repay, Places) ||
		c.Build == nil || len(c.Build) > Goods || c.Sell == nil || len(c.Sell) > Goods {
		return bad
	}
	for _, b := range c.Bid {
		if !coins(b) {
			return bad
		}
	}
	for _, k := range append(append([]int{}, c.Build...), c.Sell...) {
		if k < 0 || k >= Goods {
			return bad
		}
	}
	return nil
}

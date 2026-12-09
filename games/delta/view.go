package delta

import (
	"encoding/json"
	"errors"
	"slices"
	"unicode/utf8"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// The view: what one seat sees. A face-down tile shows no good and no seasons; the order stack shows only its
// count. On two tablets and against the tablet the other player's goods show only as a count, and so does its
// share of a season's payout; on one tablet for two both are open.

type tileView struct {
	Good    int    `json:"good"`    // -1: face down
	Seasons int    `json:"seasons"` // bit set of the seasons it pays; 0: face down
	Open    bool   `json:"open"`
	Wet     bool   `json:"wet"`
	Owner   int    `json:"owner"`
	Hall    bool   `json:"hall"`
	Warn    bool   `json:"warn"` // the next flood covers it unless a hut comes first (shown the season before)
	Row     int    `json:"row"`
	X2      int    `json:"x2"`
	Hut     string `json:"hut"` // why the seat can not build a hut here now; "" when it can
	HallWhy string `json:"hallWhy"`
}

type playerView struct {
	Goods  *[4]int `json:"goods"` // nil: hidden
	Count  int     `json:"count"` // goods in all
	Shells int     `json:"shells"`
	Huts   int     `json:"huts"`
	Halls  int     `json:"halls"`
	Boats  int     `json:"boats"`
	Orders int     `json:"orders"` // orders delivered
	Feasts int     `json:"feasts"`
	Score  score   `json:"score"`
	Tablet bool    `json:"tablet"`
	Level  int     `json:"level"`
}

type orderView struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Need   [4]int `json:"need"`
	Points int    `json:"points"`
	Why    string `json:"why"` // why the seat can not deliver it now; "" when it can
}

type offerView struct {
	From int    `json:"from"`
	Give [4]int `json:"give"`
	Want [4]int `json:"want"`
	Why  string `json:"why"` // for the seat it waits on: why it can not take it; "" when it can
}

type eventView struct {
	event
	Count int    `json:"count"` // goods of a hidden payout
	Name  string `json:"name"`  // the order of a delivery
}

// costView: the numbers of the rule table the screen shows (costs, points, the turn's limits).
type costView struct {
	Hut         [4]int `json:"hut"`
	Hall        [4]int `json:"hall"`
	Boat        [4]int `json:"boat"`
	Feast       [4]int `json:"feast"`
	HutPoints   int    `json:"hutPoints"`
	HallPoints  int    `json:"hallPoints"`
	FeastPoints int    `json:"feastPoints"`
	ShellPoint  int    `json:"shellPoint"`
	HutPay      int    `json:"hutPay"`
	HallPay     int    `json:"hallPay"`
	Steps       int    `json:"steps"`
	Offers      int    `json:"offers"`
	OfferMax    int    `json:"offerMax"`
	Help        int    `json:"help"`
	FloodSize   int    `json:"floodSize"`
}

func costs() costView {
	return costView{Hut: R.HutCost, Hall: R.HallCost, Boat: R.BoatCost, Feast: R.FeastCost, HutPoints: R.HutPoints,
		HallPoints: R.HallPoints, FeastPoints: R.FeastPoints, ShellPoint: R.ShellPoint, HutPay: R.HutPay,
		HallPay: R.HallPay, Steps: R.Steps, Offers: R.Offers, OfferMax: R.OfferMax, Help: R.Help, FloodSize: R.FloodSize}
}

type view struct {
	Mode      string       `json:"mode"`
	Level     int          `json:"level"`
	Seat      int          `json:"seat"` // the device's seat
	You       int          `json:"you"`  // whose eyes: the seat; on one tablet for two, the seat whose step it is
	Short     bool         `json:"short"`
	Round     int          `json:"round"`
	Rounds    int          `json:"rounds"`
	Season    int          `json:"season"`
	FloodIn   int          `json:"floodIn"` // seasons to the next flood, 0: this season, -1: none to come
	First     int          `json:"first"`
	Turn      int          `json:"turn"`
	Second    bool         `json:"second"`
	MyTurn    bool         `json:"myTurn"`
	Tiles     []tileView   `json:"tiles"`
	Edges     [][2]int     `json:"edges"`
	Boats     []int        `json:"boats"`
	BoatWhy   []string     `json:"boatWhy"`
	Players   []playerView `json:"players"`
	Prices    [4]int       `json:"prices"`
	Buy       [4]int       `json:"buy"`
	Moved     [4]int       `json:"moved"`
	Costs     costView     `json:"costs"`
	Steps     int          `json:"steps"`  // market steps left this turn
	Offers    int          `json:"offers"` // offers left this turn
	Feast     string       `json:"feast"`  // why no feast now; "" when one can be held
	Orders    []orderView  `json:"orders"`
	Stack     int          `json:"stack"`
	Offer     *offerView   `json:"offer"`
	Last      []eventView  `json:"last"`
	Events    []eventView  `json:"events"`
	Over      bool         `json:"over"`
	Won       int          `json:"won"`    // the winner's seat, -1: a draw or not over
	Result    string       `json:"result"` // for the seat: "", "win", "loss", "draw"
	Wins      [2]int       `json:"wins"`
	Again     bool         `json:"again"`
	TheyAgain bool         `json:"theyAgain"`
}

func (g *state) View() any { return g.ViewFor(0) }

// eyes: whose goods and choices the view shows.
func (g *state) eyes(seat int) int {
	if g.Mode != cards.Same {
		return seat
	}
	if g.Offer != nil && !g.Over {
		return 1 - g.Offer.From
	}
	return g.Turn
}

// open: whether seat sees the goods of seat s.
func (g *state) open(seat, s int) bool { return g.Mode == cards.Same || s == seat }

func (g *state) ViewFor(seat int) any {
	me := g.eyes(seat)
	v := view{Mode: g.Mode, Level: g.Level, Seat: seat, You: me, Short: g.Short, Round: g.Round, Rounds: g.rounds(),
		Season: season(g.Round), FloodIn: g.floodIn(), First: g.First, Turn: g.Turn, Second: g.Second,
		Edges: edges, Boats: slices.Clone(g.Boats), Prices: g.Prices, Moved: g.Moved, Costs: costs(), Stack: len(g.Stack),
		Over: g.Over, Won: g.Winner, Wins: g.Wins, Again: g.Match.Again[seat], TheyAgain: g.Match.Again[1-seat]}
	if g.Mode == cards.Same {
		v.Again, v.TheyAgain = g.Match.Again[0], g.Match.Again[0]
	}
	acting := !g.Over && me == g.Turn && g.Offer == nil
	v.MyTurn = !g.Over && me == g.Turn
	wait := "Wait for your turn."
	if g.Over {
		wait = "The game is over."
	} else if me == g.Turn && g.Offer != nil {
		wait = "Wait for the answer, or take your offer back."
	}
	why := func(w string) string {
		if !acting {
			return wait
		}
		return w
	}
	var warn []int
	if f := g.floodIn(); f >= 0 && f <= R.Warn && f > 0 {
		warn = g.floodTiles()
	}
	for t, x := range g.Tiles {
		tv := tileView{Good: -1, Open: x.Open, Wet: x.Wet, Owner: x.Owner, Hall: x.Hall, Row: spots[t].Row, X2: spots[t].X2,
			Warn: slices.Contains(warn, t), Hut: why(g.whyHut(me, t)), HallWhy: why(g.whyHall(me, t))}
		if x.Open {
			tv.Good, tv.Seasons = x.Good, x.Seasons
		}
		v.Tiles = append(v.Tiles, tv)
	}
	for e := range edges {
		v.BoatWhy = append(v.BoatWhy, why(g.whyBoat(me, e)))
	}
	for k := range v.Buy {
		v.Buy[k] = g.buyPrice(k)
	}
	v.Steps, v.Offers = R.Steps-g.Steps, R.Offers-g.Made
	v.Feast = why(g.whyFeast(me))
	for s := 0; s < 2; s++ {
		p := playerView{Shells: g.Shells[s], Boats: g.boats(s), Orders: len(g.Done[s]), Feasts: g.Feasted[s],
			Score: g.score(s), Tablet: g.Mode == cards.Tablet && s == 1}
		if p.Tablet {
			p.Level = g.Level
		}
		for _, t := range g.Tiles {
			if t.Owner == s && t.Hall {
				p.Halls++
			} else if t.Owner == s {
				p.Huts++
			}
		}
		for _, n := range g.Goods[s] {
			p.Count += n
		}
		if g.open(seat, s) {
			goods := g.Goods[s]
			p.Goods = &goods
		}
		v.Players = append(v.Players, p)
	}
	for _, o := range g.Open {
		v.Orders = append(v.Orders, orderView{ID: o, Name: orders[o].Name, Need: orders[o].Need, Points: orders[o].Points,
			Why: why(g.whyDeliver(me, o))})
	}
	if o := g.Offer; o != nil {
		ov := &offerView{From: o.From, Give: o.Give, Want: o.Want}
		if me != o.From {
			if ov.Why = g.short(me, o.Want); ov.Why == "" {
				ov.Why = g.whyAccept(me)
			}
		}
		v.Offer = ov
	}
	hide := func(es []event) []eventView {
		out := []eventView{}
		for _, e := range es {
			ev := eventView{event: e}
			if e.Kind == evDeliver && e.Tile >= 0 && e.Tile < len(orders) {
				ev.Name = orders[e.Tile].Name
			}
			if e.Kind == evPay {
				for _, n := range e.Goods {
					ev.Count += n
				}
				if e.Seat >= 0 && !g.open(seat, e.Seat) {
					ev.Goods, ev.N = [4]int{}, 0
				}
			}
			out = append(out, ev)
		}
		return out
	}
	v.Last, v.Events = hide(g.Last), hide(g.Events)
	if g.Over {
		switch {
		case g.Winner < 0:
			v.Result = "draw"
		case g.Mode == cards.Same:
			v.Result = "win" // one tablet for two: someone won; the card names who
		case g.Winner == seat:
			v.Result = "win"
		default:
			v.Result = "loss"
		}
	}
	return v
}

// ---- CheckView: a view from the game room ----

const maxText = 200

func okText(s string) bool { return len(s) <= maxText && utf8.ValidString(s) }

// CheckView checks one view that came from the game room, strictly.
func CheckView(raw json.RawMessage) error {
	var v view
	if err := kit.Decode(raw, &v); err != nil {
		return err
	}
	bad := errors.New("bad view")
	ok := v.Mode == cards.Linked && v.Level >= 1 && v.Level <= levels && v.Seat >= 0 && v.Seat <= 1 && v.You == v.Seat &&
		(v.Rounds == R.Rounds && !v.Short || v.Rounds == R.Short && v.Short) && v.Round >= 1 && v.Round <= v.Rounds &&
		v.Season == season(v.Round) && v.FloodIn >= -1 && v.FloodIn < R.Every && v.First >= 0 && v.First <= 1 &&
		v.Turn >= 0 && v.Turn <= 1 && len(v.Tiles) == N && len(v.Edges) == len(edges) && len(v.Boats) == len(edges) &&
		len(v.BoatWhy) == len(edges) && len(v.Players) == 2 && v.Steps >= 0 && v.Steps <= R.Steps &&
		v.Offers >= 0 && v.Offers <= R.Offers && okText(v.Feast) && len(v.Orders) <= R.OpenOrders &&
		v.Stack >= 0 && v.Stack <= len(orders) && len(v.Last) <= maxLast && len(v.Events) <= maxEvents &&
		v.Won >= -1 && v.Won <= 1 && (v.Result == "" || v.Result == "win" || v.Result == "loss" || v.Result == "draw") &&
		v.Wins[0] >= 0 && v.Wins[1] >= 0 && v.Wins[0] <= cards.MaxWins && v.Wins[1] <= cards.MaxWins && v.Costs == costs()
	if !ok {
		return bad
	}
	for e, x := range v.Edges {
		if x != edges[e] || v.Boats[e] < -1 || v.Boats[e] > 1 || !okText(v.BoatWhy[e]) {
			return bad
		}
	}
	for t, x := range v.Tiles {
		down := x.Good == -1 && x.Seasons == 0 && !x.Open
		up := x.Good >= 0 && x.Good <= 3 && slices.Contains(pairs, x.Seasons) && x.Open
		if !down && !up || x.Owner < -1 || x.Owner > 1 || x.Row != spots[t].Row || x.X2 != spots[t].X2 ||
			!okText(x.Hut) || !okText(x.HallWhy) {
			return bad
		}
	}
	for _, p := range v.Players {
		if p.Count < 0 || p.Count > 4*maxGoods || p.Shells < 0 || p.Shells > maxShell || p.Huts < 0 || p.Huts > N ||
			p.Halls < 0 || p.Halls > N || p.Boats < 0 || p.Boats > len(edges) || p.Orders < 0 || p.Orders > len(orders) ||
			p.Feasts < 0 || p.Feasts > R.Rounds || p.Tablet || p.Level != 0 || p.Score.Total < 0 || p.Score.Total > 9999 {
			return bad
		}
		if p.Goods != nil {
			for _, n := range p.Goods {
				if n < 0 || n > maxGoods {
					return bad
				}
			}
		}
	}
	if v.Players[v.Seat].Goods == nil || v.Players[1-v.Seat].Goods != nil {
		return bad
	}
	for _, o := range v.Orders {
		if o.ID < 0 || o.ID >= len(orders) || o.Name != orders[o.ID].Name || o.Need != orders[o.ID].Need ||
			o.Points != orders[o.ID].Points || !okText(o.Why) {
			return bad
		}
	}
	if o := v.Offer; o != nil {
		if o.From < 0 || o.From > 1 || !okText(o.Why) {
			return bad
		}
		for k := 0; k < 4; k++ {
			if o.Give[k] < 0 || o.Give[k] > R.OfferMax || o.Want[k] < 0 || o.Want[k] > R.OfferMax {
				return bad
			}
		}
	}
	for _, e := range slices.Concat(v.Last, v.Events) {
		if !e.ok(1<<30) || e.Count < 0 || e.Count > 4*maxGoods {
			return bad
		}
		if e.Kind == evDeliver && (e.Tile < 0 || e.Tile >= len(orders) || e.Name != orders[e.Tile].Name) ||
			e.Kind != evDeliver && e.Name != "" {
			return bad
		}
	}
	return nil
}

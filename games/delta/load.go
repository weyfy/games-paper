package delta

import (
	"bytes"
	"encoding/json"
	"slices"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// load rebuilds a game from a save. The bytes come from a file: every number and every length is checked, and
// the goods must add up to what came in and went out.
func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.Check(levels, true); err != nil {
		return nil, err
	}
	if err := g.valid(); err != nil {
		return nil, err
	}
	g.rnd = cards.Reseed()
	return g, nil
}

var errSave = kit.Errorf("bad save")

// tiles: the board of a game, tile by tile. A save holds exactly N tiles: a longer or shorter list is refused,
// not cut or filled up, and a tile with a field it does not know is refused as the rest of a save is.
type tiles [N]tile

func (b *tiles) UnmarshalJSON(data []byte) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	var ts []tile
	if err := d.Decode(&ts); err != nil {
		return err
	}
	if len(ts) != N {
		return errSave
	}
	copy(b[:], ts)
	return nil
}

// valid checks a state from outside.
func (g *state) valid() error {
	bad := func(ok bool) bool { return !ok }
	if g.Prices == [4]int{} {
		return errSave
	}
	last := g.rounds()
	if bad(g.Round >= 1 && g.Round <= last && g.First >= 0 && g.First <= 1 && g.Turn >= 0 && g.Turn <= 1) ||
		bad(g.Moves >= 0 && g.Moves <= maxMoves && g.Turns >= 1 && g.Turns <= 2*last) {
		return errSave
	}
	// The seat on turn fits the round: the round's first seat, or the other in the second turn.
	if g.Round == 1 && g.Starter != g.First || g.Starter < 0 || g.Starter > 1 ||
		g.Second == (g.Turn == g.Starter) || g.Turns != 2*(g.Round-1)+1+b2i(g.Second) {
		return errSave
	}
	// Tiles: a mirrored deal (sameFaces; a save of a deal before the mirror is refused here); open rows open;
	// owners only on dry open tiles.
	var b [N]land
	for t, x := range g.Tiles {
		b[t] = x.land
	}
	if !sameFaces(b) {
		return errSave
	}
	for t, x := range g.Tiles {
		if spots[t].Row < R.OpenRows && !x.Open || x.Wet && !x.Open || x.Owner < -1 || x.Owner > 1 ||
			x.Owner >= 0 && (x.Wet || !x.Open) || x.Hall && x.Owner < 0 {
			return errSave
		}
	}
	for s := 0; s < 2; s++ {
		for _, t := range starts[s] {
			if g.Tiles[t].Owner != s { // a start hut stays: the water never covers a hut, nothing removes one
				return errSave
			}
		}
		if g.huts(s) > R.MaxHuts {
			return errSave
		}
	}
	if len(g.Boats) != len(edges) {
		return errSave
	}
	for e, o := range g.Boats {
		if o < -1 || o > 1 {
			return errSave
		}
		if o >= 0 && (!g.Tiles[edges[e][0]].Open || !g.Tiles[edges[e][1]].Open) {
			return errSave // a boat opens both its tiles
		}
	}
	for s := 0; s < 2; s++ {
		if g.boats(s) > R.MaxBoats {
			return errSave
		}
	}
	// Goods, shells and prices in range.
	for s := 0; s < 2; s++ {
		for k := 0; k < 4; k++ {
			if g.Goods[s][k] < 0 || g.Goods[s][k] > maxGoods {
				return errSave
			}
		}
		if g.Shells[s] < 0 || g.Shells[s] > maxShell || g.Feasted[s] < 0 || g.Feasted[s] > last*R.MaxFeasts {
			return errSave
		}
	}
	for k := 0; k < 4; k++ {
		if g.Prices[k] < R.PriceMin || g.Prices[k] > R.PriceMax || g.Moved[k] < -1 || g.Moved[k] > 1 {
			return errSave
		}
		if g.In[k] < 0 || g.Out[k] < 0 || g.In[k] > maxMoves || g.Out[k] > maxMoves {
			return errSave
		}
		if g.Goods[0][k]+g.Goods[1][k] != 2*R.StartGoods[k]+g.In[k]-g.Out[k] {
			return errSave // goods that came from nowhere, or went nowhere
		}
	}
	if g.SIn < 0 || g.SOut < 0 || g.SIn > maxMoves || g.SOut > maxMoves ||
		g.Shells[0]+g.Shells[1] != 2*R.StartShells+R.SecondShells+g.SIn-g.SOut {
		return errSave
	}
	// The counts of this turn.
	if g.Steps < 0 || g.Steps > R.Steps || g.Made < 0 || g.Made > R.Offers || g.Feasts < 0 || g.Feasts > R.MaxFeasts {
		return errSave
	}
	// Orders: every order once, in the open row, the stack, or a seat's delivered pile.
	all := slices.Concat(g.Open, g.Stack, g.Done[0], g.Done[1])
	if len(all) != len(orders) || len(g.Open) > R.OpenOrders || len(g.Stack) > 0 && len(g.Open) != R.OpenOrders {
		return errSave
	}
	slices.Sort(all)
	for i, o := range all {
		if o != i {
			return errSave
		}
	}
	// An open offer belongs to a turn: made by the seat on turn, of goods it holds, within the limits.
	if o := g.Offer; o != nil {
		if g.Over || o.From != g.Turn || g.Made < 1 {
			return errSave
		}
		save := g.Made
		g.Made = 0
		why := g.whyOffer(o.From, o.Give, o.Want)
		g.Made = save
		if why != "" {
			return errSave
		}
	}
	if len(g.Events) > maxEvents || len(g.Last) > maxLast {
		return errSave
	}
	for _, e := range slices.Concat(g.Events, g.Last) {
		if !e.ok(g.Turns) {
			return errSave
		}
	}
	// The end: over only after the last round's second turn; a winner only then.
	if g.Winner < -1 || g.Winner > 1 || !g.Over && g.Winner != -1 || g.Over && (g.Round != last || !g.Second || g.Winner != g.winner()) {
		return errSave
	}
	return nil
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

var kinds = []string{evPay, evHut, evHall, evBoat, evFind, evFeast, evSell, evBuy, evOffer, evAccept, evRefuse,
	evBack, evLapse, evDeliver, evFlood, evEnd, evHelp}

// ok: an event of a save is one the game could have written.
func (e event) ok(turns int) bool {
	if !slices.Contains(kinds, e.Kind) || e.Seat < -1 || e.Seat > 1 || e.Good < -1 || e.Good > 3 ||
		e.Tile < -1 || e.Tile >= max(N, len(edges), len(orders)) || e.N < 0 || e.N > 99 || e.At < 0 || e.At > turns {
		return false
	}
	for k := 0; k < 4; k++ {
		if e.Goods[k] < 0 || e.Goods[k] > maxGoods || e.Back[k] < 0 || e.Back[k] > maxGoods {
			return false
		}
	}
	return true
}

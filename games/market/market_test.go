package market

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/table"
	"gamespaper/link"
)

var _ kit.Seated = (*state)(nil)
var _ kit.Thinker = (*state)(nil)

func mk(t *testing.T, opts string, seed uint64) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(seed, 3))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

// Two people at one tablet with real dice.
const twoPeople = `{"players":[{"colour":0},{"colour":1}]}`

func act(t *testing.T, g *state, dev int, a string) {
	t.Helper()
	if err := g.ActFor(dev, json.RawMessage(a)); err != nil {
		t.Fatalf("%s: %v", a, err)
	}
	if err := g.checkState(); err != nil {
		t.Fatalf("after %s: %v", a, err)
	}
}

func refuse(t *testing.T, g *state, dev int, a string) {
	t.Helper()
	before, _ := g.Save()
	if err := g.ActFor(dev, json.RawMessage(a)); err == nil {
		t.Fatalf("%s was taken", a)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("a refused %s changed the game", a)
	}
}

func viewOf(g *state, dev int) view { return g.ViewFor(dev).(view) }

func viewJSON(g *state, dev int) json.RawMessage {
	b, _ := json.Marshal(g.ViewFor(dev))
	return b
}

func TestNewGameSettings(t *testing.T) {
	for _, o := range []string{
		`[1]`, `{"x":1}`, `{"mode":"two"}`, `{"length":"endless"}`, `{"dice":"loaded"}`,
		`{"players":[{"colour":0}]}`,
		`{"players":[{"colour":0},{"colour":1},{"colour":2},{"colour":3},{"colour":4}]}`,
		`{"players":[{"colour":0},{"colour":0}]}`,
		`{"players":[{"colour":0},{"colour":1,"tablet":true,"level":4}]}`,
		`{"mode":"linked","players":[{"colour":0},{"colour":1,"tablet":true,"level":2}]}`,
		`{"mode":"linked","players":[{"colour":0},{"colour":1},{"colour":2}]}`,
	} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("%s was accepted", o)
		}
	}
	g := mk(t, `{}`, 1)
	if len(g.Ps) != 2 || g.Ps[0].Tablet || !g.Ps[1].Tablet || g.Dice != table.DiceReal || g.Length != "normal" {
		t.Fatalf("the default game: %+v", g)
	}
	if g.Ps[0].Coins != startCoins || g.Ps[1].Coins != startCoins+laterBonus {
		t.Fatalf("start coins %d and %d", g.Ps[0].Coins, g.Ps[1].Coins)
	}
	l := mk(t, `{"mode":"linked","dice":"real","players":[{"colour":0},{"colour":1},{"colour":2,"tablet":true,"level":3}]}`, 1)
	if l.Dice != table.DiceTablet || l.Seats() != 2 || g.Seats() != 1 {
		t.Fatal("a linked game rolls on the tablet and has two device seats")
	}
}

// Buying, rent, the auction and the end of a turn, with real dice.
func TestBuyRentAndAuction(t *testing.T) {
	g := mk(t, twoPeople, 1)
	refuse(t, g, 0, `{"roll":[]}`)    // real dice: the person taps them
	refuse(t, g, 0, `{"roll":[0,3]}`) // no such die
	refuse(t, g, 0, `{"roll":[1,7]}`) // no such die
	refuse(t, g, 0, `{"end":true}`)   // roll first
	refuse(t, g, 0, `{"buy":true}`)   // nothing to buy
	refuse(t, g, 0, `{"build":0}`)    // no whole set
	refuse(t, g, 0, `{"loan":2}`)     // not its plot
	refuse(t, g, 0, `{"roll":[1,1],"end":true}`)
	refuse(t, g, 0, `{"bid":10}`)
	refuse(t, g, 0, `{"answer":"yes"}`)
	act(t, g, 0, `{"roll":[1,1]}`) // to Fish quay 2
	if g.Phase != phBuy || g.To != 2 || g.From != 0 {
		t.Fatalf("phase %s, from %d to %d", g.Phase, g.From, g.To)
	}
	v := viewOf(g, -1)
	if !v.Can.Buy || !v.Can.Pass || v.Can.Roll || v.Can.End || v.Can.Seat != 0 {
		t.Fatalf("choices on a free plot: %+v", v.Can)
	}
	act(t, g, 0, `{"buy":true}`)
	if g.Owner[2] != 0 || g.Ps[0].Coins != startCoins-60 || g.Phase != phAfter {
		t.Fatal("the buy did not happen")
	}
	act(t, g, 0, `{"end":true}`)
	if g.Turn != 1 || g.Phase != phRoll {
		t.Fatal("the turn did not pass")
	}
	act(t, g, 0, `{"roll":[1,1]}`) // seat 1 lands on seat 0's quay
	if g.Ps[1].Coins != startCoins+laterBonus-4 || g.Ps[0].Coins != startCoins-60+4 {
		t.Fatalf("rent: %d and %d", g.Ps[0].Coins, g.Ps[1].Coins)
	}
	act(t, g, 0, `{"end":true}`)
	act(t, g, 0, `{"roll":[1,1]}`) // seat 0 to Fish quay 3
	act(t, g, 0, `{"buy":false}`)
	if g.Phase != phAuction || g.Auction.Next != 1 {
		t.Fatalf("no auction: %+v", g.Auction)
	}
	refuse(t, g, 0, `{"bid":5}`)    // below the step
	refuse(t, g, 0, `{"bid":5000}`) // more than its coins
	act(t, g, 0, `{"bid":10}`)      // seat 1
	act(t, g, 0, `{"bid":60}`)      // seat 0
	act(t, g, 0, `{"bid":0}`)       // seat 1 passes
	if g.Owner[4] != 0 || g.Auction != nil || g.Phase != phAfter || g.Ps[0].Coins != startCoins-60+4-60 {
		t.Fatalf("the auction did not end right: owner %d, coins %d", g.Owner[4], g.Ps[0].Coins)
	}
	// Seat 0 holds fish quays 2 and 4; quay 1 is free. A plot nobody bids on stays free.
	act(t, g, 0, `{"end":true}`)
	act(t, g, 0, `{"roll":[2,3]}`) // seat 1 from 2 to 7, the West pier: the ferry to the East pier
	if g.Ps[1].Pos != 21 || g.Phase != phAfter {
		t.Fatalf("the ferry: at %d, phase %s", g.Ps[1].Pos, g.Phase)
	}
}

// Building needs a whole set without loans; selling gives half back; loans stop rent.
func TestBuildLoanAndRepay(t *testing.T) {
	g := mk(t, twoPeople, 2)
	for _, i := range setOf[0] {
		g.Owner[i] = 0
	}
	g.Phase = phAfter
	g.Roll = []int{1, 1}
	act(t, g, 0, `{"loan":1}`)
	if !g.Loan[1] || g.Ps[0].Coins != startCoins+30 || g.rent(1) != 0 {
		t.Fatal("the loan")
	}
	refuse(t, g, 0, `{"build":0}`) // a loan stands on the set
	refuse(t, g, 0, `{"loan":1}`)  // twice
	act(t, g, 0, `{"repay":1}`)
	if g.Loan[1] || g.Ps[0].Coins != startCoins+30-33 {
		t.Fatalf("the repay: %d", g.Ps[0].Coins)
	}
	if g.rent(1) != 2*goods[0].Rent[0] {
		t.Fatal("a whole set pays twice")
	}
	for st := 1; st <= Steps; st++ {
		act(t, g, 0, `{"build":0}`)
		if g.rent(1) != goods[0].Rent[st] {
			t.Fatalf("step %d rent %d", st, g.rent(1))
		}
	}
	refuse(t, g, 0, `{"build":0}`) // trading houses stand
	refuse(t, g, 0, `{"loan":2}`)  // buildings on the set
	c := g.Ps[0].Coins
	act(t, g, 0, `{"sell":0}`)
	if g.Steps[0] != 2 || g.Ps[0].Coins != c+3*goods[0].Build/2 {
		t.Fatal("the sale")
	}
	refuse(t, g, 1, `{"sell":0}`) // one tablet: device seat 1 does not exist
}

// A seat that cannot pay sells and loans first, then goes broke; the game ends with one seat left.
func TestRaiseAndBroke(t *testing.T) {
	g := mk(t, twoPeople, 3)
	for _, i := range setOf[5] {
		g.Owner[i] = 1
	}
	g.Steps[5] = 3
	g.Owner[1] = 0
	g.Ps[0].Coins = 10
	g.Ps[0].Pos = 22
	act(t, g, 0, `{"roll":[1,1]}`) // to Spice quay 1: rent 640
	if g.Phase != phOver || !g.Ps[0].Out || g.Won != 1 || g.Owner[1] != 1 || !g.Loan[1] {
		t.Fatalf("broke: phase %s, out %v, won %d, owner %d", g.Phase, g.Ps[0].Out, g.Won, g.Owner[1])
	}
	refuse(t, g, 0, `{"end":true}`)
	if err := CheckView(viewJSON(g, -1)); err != nil {
		t.Fatal(err)
	}
	h := mk(t, twoPeople, 3)
	for _, i := range setOf[5] {
		h.Owner[i] = 1
	}
	h.Steps[5] = 1
	h.Owner[1], h.Owner[2], h.Owner[4] = 0, 0, 0
	h.Steps[0] = 1
	h.Ps[0].Coins = 10
	h.Ps[0].Pos = 22
	act(t, h, 0, `{"roll":[1,1]}`) // rent 100: the stalls are sold, then loans
	if h.Ps[0].Out || h.Steps[0] != 0 || h.Phase != phAfter {
		t.Fatalf("raise: out %v steps %d", h.Ps[0].Out, h.Steps[0])
	}
}

// Seasons pay every seat; the short game ends after six seasons with the richest seat winning.
func TestSeasonsAndTheEnd(t *testing.T) {
	g := mk(t, `{"length":"short","dice":"tablet","players":[{"colour":0},{"colour":1}]}`, 4)
	v := viewOf(g, -1)
	if v.Season != 1 || v.Seasons != 6 || v.RoundsLeft != 24 || v.SeasonName != "spring" || v.Long {
		t.Fatalf("the first view: %+v", v)
	}
	for k := 0; g.Phase != phOver; k++ {
		if k > 2000 {
			t.Fatal("no end")
		}
		v := viewOf(g, -1)
		switch {
		case v.Can.Roll:
			act(t, g, 0, `{"roll":[]}`)
		case v.Can.Pass:
			act(t, g, 0, `{"buy":false}`)
		case g.Auction != nil:
			act(t, g, 0, `{"bid":0}`)
		case v.Can.End:
			act(t, g, 0, `{"end":true}`)
		default:
			t.Fatalf("stuck: %+v", v.Can)
		}
	}
	if g.Round != 24 {
		t.Fatalf("the game ended in round %d", g.Round)
	}
	r := g.rank()
	if g.Won != r[0] || g.worth(r[0]) < g.worth(r[1]) {
		t.Fatal("the richest seat wins")
	}
	v = viewOf(g, -1)
	if !v.Over || v.RoundsLeft != 0 || len(v.Rank) != 2 {
		t.Fatalf("the end view: %+v", v)
	}
}

// Trades: an offer, a counter offer, yes; a trade of a set with buildings is refused.
func TestTradeOfferCounterAnswer(t *testing.T) {
	g := mk(t, twoPeople, 5)
	g.Owner[1], g.Owner[5] = 0, 1
	g.Phase, g.Roll = phAfter, []int{1, 1}
	refuse(t, g, 0, `{"offer":{"to":0,"give":[1],"get":[],"coins":0}}`)   // to itself
	refuse(t, g, 0, `{"offer":{"to":1,"give":[5],"get":[],"coins":0}}`)   // not its plot
	refuse(t, g, 0, `{"offer":{"to":1,"give":[],"get":[],"coins":50}}`)   // coins alone
	refuse(t, g, 0, `{"offer":{"to":1,"give":[1,1],"get":[],"coins":0}}`) // twice
	refuse(t, g, 0, `{"offer":{"to":1,"give":[1],"get":[],"coins":5000}}`)
	refuse(t, g, 0, `{"offer":{"to":1,"give":[1],"get":[99],"coins":0}}`)
	act(t, g, 0, `{"offer":{"to":1,"give":[1],"get":[5],"coins":10}}`)
	if g.due() != 1 {
		t.Fatal("the answer is seat 1's")
	}
	refuse(t, g, 0, `{"end":true}`)
	refuse(t, g, 0, `{"answer":"maybe"}`)
	act(t, g, 0, `{"counter":{"to":0,"give":[5],"get":[1],"coins":40}}`)
	if !g.Offer.Counter || g.due() != 0 {
		t.Fatal("the counter offer goes back")
	}
	refuse(t, g, 0, `{"counter":{"to":1,"give":[1],"get":[5],"coins":0}}`) // no counter to a counter
	act(t, g, 0, `{"answer":"yes"}`)
	if g.Owner[1] != 1 || g.Owner[5] != 0 || g.Ps[1].Coins != startCoins+laterBonus-40 || g.Ps[0].Coins != startCoins+40 {
		t.Fatalf("the trade: %v %v %d %d", g.Owner[1], g.Owner[5], g.Ps[0].Coins, g.Ps[1].Coins)
	}
	act(t, g, 0, `{"offer":{"to":1,"give":[5],"get":[],"coins":-10}}`)
	act(t, g, 0, `{"withdraw":true}`)
	if g.Offer != nil {
		t.Fatal("withdraw")
	}
	for range maxOffers - 2 {
		act(t, g, 0, `{"offer":{"to":1,"give":[5],"get":[],"coins":0}}`)
		act(t, g, 0, `{"answer":"no"}`)
	}
	refuse(t, g, 0, `{"offer":{"to":1,"give":[5],"get":[],"coins":0}}`) // too many in one turn
	h := mk(t, twoPeople, 5)
	for _, i := range setOf[0] {
		h.Owner[i] = 0
	}
	h.Steps[0] = 1
	h.Phase, h.Roll = phAfter, []int{1, 1}
	refuse(t, h, 0, `{"offer":{"to":1,"give":[1],"get":[],"coins":0}}`)
}

// The tablet waits before its roll, then plays its whole turn; people's actions for it are refused.
func TestAgainstTheTablet(t *testing.T) {
	old := table.Pause
	table.Pause = 0
	defer func() { table.Pause = old }()
	g := mk(t, `{"dice":"tablet","players":[{"colour":0},{"colour":1,"tablet":true,"level":3}]}`, 6)
	if g.Think() != nil {
		t.Fatal("the tablet thinks on the person's turn")
	}
	act(t, g, 0, `{"roll":[]}`)
	for g.Turn == 0 {
		v := viewOf(g, -1)
		switch {
		case v.Can.Buy:
			act(t, g, 0, `{"buy":true}`)
		case v.Can.Pass:
			act(t, g, 0, `{"buy":false}`)
		case g.Auction != nil:
			act(t, g, 0, `{"bid":0}`)
		default:
			act(t, g, 0, `{"end":true}`)
		}
	}
	refuse(t, g, 0, `{"roll":[]}`)
	job := g.Think()
	if job == nil {
		t.Fatal("no tablet move")
	}
	if apply := job(t.Context()); apply != nil {
		apply()
	}
	if g.Turn != 0 && g.Phase != phOver && g.due() != 0 {
		t.Fatalf("the tablet did not finish its turn: turn %d phase %s", g.Turn, g.Phase)
	}
	// Real dice: a person taps the dice for the tablet seat; Think waits for that.
	r := mk(t, `{"players":[{"colour":0},{"colour":1,"tablet":true,"level":1}]}`, 6)
	r.Turn = 1
	if r.Think() != nil || !viewOf(r, -1).Can.Roll {
		t.Fatal("real dice of a tablet seat are the person's to tap")
	}
	act(t, r, 0, `{"roll":[3,4]}`)
}

// In a linked game each device sees every place and coin, but only its own choices; it cannot act for the
// other seat.
func TestLinkedViewsShowOwnChoicesOnly(t *testing.T) {
	g := mk(t, `{"mode":"linked","players":[{"colour":0},{"colour":1}]}`, 7)
	v0, v1 := viewOf(g, 0), viewOf(g, 1)
	if v0.You != 0 || v1.You != 1 || !v0.Can.Roll || v1.Can.Roll || v1.Can.Seat != -1 || v0.Can.Seat != 0 {
		t.Fatalf("the first views: %+v / %+v", v0.Can, v1.Can)
	}
	if len(v1.Places) != Places || len(v1.Seats) != 2 || v1.Seats[0].Coins != startCoins {
		t.Fatal("nothing is hidden")
	}
	refuse(t, g, 1, `{"roll":[]}`)
	refuse(t, g, 2, `{"roll":[]}`)
	refuse(t, g, -1, `{"roll":[]}`)
	g.Owner[1], g.Owner[5] = 0, 1
	g.Phase, g.Roll = phAfter, []int{1, 1}
	act(t, g, 0, `{"offer":{"to":1,"give":[1],"get":[5],"coins":0}}`)
	v0, v1 = viewOf(g, 0), viewOf(g, 1)
	if !v1.Can.Answer || !v1.Can.Counter || v1.Can.Withdraw || v0.Can.Answer || !v0.Can.Withdraw || v0.Can.End {
		t.Fatalf("the offer views: %+v / %+v", v0.Can, v1.Can)
	}
	refuse(t, g, 0, `{"answer":"yes"}`)
	refuse(t, g, 1, `{"withdraw":true}`)
	act(t, g, 1, `{"answer":"no"}`)
	act(t, g, 0, `{"end":true}`)
	if !viewOf(g, 1).Can.Roll || viewOf(g, 0).Can.Roll {
		t.Fatal("the turn moved to device 1")
	}
}

// randomMove makes one move the view of dev offers, as a person might.
func randomMove(g *state, dev int, rnd *rand.Rand) string {
	v := viewOf(g, dev)
	c := v.Can
	var opts []string
	if c.Roll {
		if g.Dice == table.DiceTablet {
			opts = append(opts, `{"roll":[]}`)
		} else {
			opts = append(opts, fmt.Sprintf(`{"roll":[%d,%d]}`, rnd.IntN(6)+1, rnd.IntN(6)+1))
		}
	}
	if c.Buy {
		opts = append(opts, `{"buy":true}`, `{"buy":true}`)
	}
	if c.Pass {
		opts = append(opts, `{"buy":false}`)
	}
	if g.Auction != nil && c.Seat >= 0 {
		opts = append(opts, `{"bid":0}`)
		for _, b := range c.Bid {
			opts = append(opts, fmt.Sprintf(`{"bid":%d}`, b))
		}
	}
	for _, k := range c.Build {
		opts = append(opts, fmt.Sprintf(`{"build":%d}`, k))
	}
	if len(c.Sell) > 0 && rnd.IntN(4) == 0 {
		opts = append(opts, fmt.Sprintf(`{"sell":%d}`, c.Sell[0]))
	}
	if len(c.Loan) > 0 && rnd.IntN(4) == 0 {
		opts = append(opts, fmt.Sprintf(`{"loan":%d}`, c.Loan[rnd.IntN(len(c.Loan))]))
	}
	for _, i := range c.Repay {
		opts = append(opts, fmt.Sprintf(`{"repay":%d}`, i))
	}
	if c.Answer {
		opts = append(opts, `{"answer":"yes"}`, `{"answer":"no"}`)
		if o := g.Offer; c.Counter {
			co := offer{From: o.To, To: o.From, Give: o.Get, Get: o.Give, Coins: -o.Coins + 10}
			if g.checkOffer(co) == nil {
				opts = append(opts, fmt.Sprintf(`{"counter":{"to":%d,"give":%s,"get":%s,"coins":%d}}`, co.To,
					ints(co.Give), ints(co.Get), co.Coins))
			}
		}
	}
	if c.Withdraw && rnd.IntN(2) == 0 {
		opts = append(opts, `{"withdraw":true}`)
	}
	if c.Offer && rnd.IntN(3) == 0 {
		s := c.Seat
		for p := range g.Ps {
			if p == s || !g.inPlay(p) {
				continue
			}
			for i := range Places {
				if g.Owner[i] == p && g.checkOffer(offer{From: s, To: p, Give: []int{}, Get: []int{i}, Coins: price(i)}) == nil {
					opts = append(opts, fmt.Sprintf(`{"offer":{"to":%d,"give":[],"get":[%d],"coins":%d}}`, p, i, price(i)))
					break
				}
			}
		}
	}
	if c.End {
		opts = append(opts, `{"end":true}`, `{"end":true}`)
	}
	if len(opts) == 0 {
		return ""
	}
	return opts[rnd.IntN(len(opts))]
}

func ints(xs []int) string { b, _ := json.Marshal(xs); return string(b) }

// play runs a game with random people and the tablet seats until its end, calling check after each move.
func playOut(t *testing.T, g *state, seed uint64, check func()) {
	t.Helper()
	rnd := kit.Rand(seed, 11)
	for k := 0; g.Phase != phOver; k++ {
		if k > 20000 {
			t.Fatalf("seed %d: no end", seed)
		}
		if job := g.Think(); job != nil {
			if apply := job(t.Context()); apply != nil {
				apply()
			}
			if err := g.checkState(); err != nil {
				t.Fatal(err)
			}
			check()
			continue
		}
		moved := false
		for dev := range max(1, g.Seats()) {
			dev := dev
			if g.Seats() == 1 {
				dev = 0
			}
			view := dev
			if g.Seats() == 1 {
				view = -1
			}
			a := randomMove(g, view, rnd)
			if a == "" {
				continue
			}
			if err := g.ActFor(dev, json.RawMessage(a)); err != nil {
				t.Fatalf("seed %d: the view offered %s, refused: %v", seed, a, err)
			}
			if err := g.checkState(); err != nil {
				t.Fatalf("seed %d after %s: %v", seed, a, err)
			}
			moved = true
			check()
			break
		}
		if !moved {
			t.Fatalf("seed %d: no screen can move: %+v", seed, viewOf(g, -1).Can)
		}
	}
	check()
}

// Every view of real games passes the check, at one tablet and linked, for each device and in every phase;
// every choice a view offers is taken.
func TestRealViewsPassTheCheck(t *testing.T) {
	old := table.Pause
	table.Pause = 0
	defer func() { table.Pause = old }()
	phases := map[string]bool{}
	for seed := uint64(1); seed <= 12; seed++ {
		opts := []string{
			`{"length":"short","players":[{"colour":0},{"colour":1},{"colour":2,"tablet":true,"level":2}]}`,
			`{"length":"short","dice":"tablet","players":[{"colour":3},{"colour":1,"tablet":true,"level":3},{"colour":2},{"colour":5,"tablet":true,"level":1}]}`,
			`{"mode":"linked","length":"short","players":[{"colour":0},{"colour":1}]}`,
			`{"mode":"linked","length":"short","players":[{"colour":0},{"colour":1},{"colour":4,"tablet":true,"level":3}]}`,
		}[seed%4]
		g := mk(t, opts, seed)
		devs := []int{-1}
		if g.Mode == modeLinked {
			devs = []int{0, 1}
		}
		playOut(t, g, seed, func() {
			t.Helper()
			phases[g.Phase] = true
			if g.Offer != nil {
				phases["offer"] = true
			}
			for _, d := range devs {
				if err := CheckView(viewJSON(g, d)); err != nil {
					t.Fatalf("seed %d device %d: %v\n%s", seed, d, err, viewJSON(g, d))
				}
			}
		})
	}
	for _, p := range []string{phRoll, phBuy, phAuction, phAfter, phOver, "offer"} {
		if !phases[p] {
			t.Errorf("no view checked in %s", p)
		}
	}
}

// Views of the wrong shape are refused.
func TestBadViewsFailTheCheck(t *testing.T) {
	g := mk(t, twoPeople, 1)
	g.Owner[1], g.Owner[5] = 0, 1
	g.Phase, g.Roll = phAfter, []int{1, 1}
	act(t, g, 0, `{"offer":{"to":1,"give":[1],"get":[5],"coins":0}}`)
	good := viewJSON(g, -1)
	if err := CheckView(good); err != nil {
		t.Fatal(err)
	}
	with := func(key, val string) json.RawMessage {
		var m map[string]json.RawMessage
		json.Unmarshal(good, &m)
		if val == "" {
			delete(m, key)
		} else {
			m[key] = json.RawMessage(val)
		}
		b, _ := json.Marshal(m)
		return b
	}
	s := string(good)
	place := `{"kind":"sea","good":-1,"name":"x","price":0,"rents":[],"build":0,"loan":0,"repay":0,"owner":-1,"loaned":false,"rent":0}`
	for name, v := range map[string]json.RawMessage{
		"not json":      json.RawMessage(`[`),
		"extra field":   with("x", `1`),
		"no seats":      with("seats", ""),
		"one seat":      with("seats", `[{"colour":0,"tablet":false,"level":0,"coins":1,"pos":0,"out":false,"worth":1,"plots":0}]`),
		"27 places":     with("places", `[`+strings.TrimSuffix(strings.Repeat(place+",", 27), ",")+`]`),
		"bad mode":      with("mode", `"x"`),
		"turn 9":        with("turn", `9`),
		"due 7":         with("due", `7`),
		"phase":         with("phase", `"nowhere"`),
		"season 0":      with("season", `0`),
		"seasons 1e9":   with("seasons", `1000000000`),
		"roll 3 dice":   with("roll", `[1,2,3]`),
		"die 9":         with("roll", `[9,1]`),
		"to 28":         with("to", `28`),
		"event 99":      with("event", `99`),
		"long text":     with("eventText", `"`+strings.Repeat("a", 300)+`"`),
		"null log":      with("log", `null`),
		"long log":      with("log", `["a","a","a","a","a","a","a"]`),
		"won 5":         with("won", `5`),
		"over, no win":  with("over", `true`),
		"steps 4":       with("steps", `[4,0,0,0,0,0]`),
		"5 steps":       with("steps", `[0,0,0,0,0]`),
		"offer from 7":  with("offer", `{"from":7,"to":1,"give":[1],"get":[],"coins":0,"counter":false}`),
		"offer plot 99": with("offer", `{"from":0,"to":1,"give":[99],"get":[],"coins":0,"counter":false}`),
		"offer null":    with("offer", `{"from":0,"to":1,"give":null,"get":[],"coins":0,"counter":false}`),
		"auction 99":    with("auction", `{"place":99,"bid":0,"high":-1,"next":0,"in":[true,true]}`),
		"auction in 1":  with("auction", `{"place":1,"bid":0,"high":-1,"next":0,"in":[true]}`),
		"can seat 4":    with("can", strings.Replace(string(mustField(good, "can")), `"seat":1`, `"seat":4`, 1)),
		"can bid 4":     with("can", strings.Replace(string(mustField(good, "can")), `"bid":[]`, `"bid":[1,2,3,4]`, 1)),
		"can build 6":   with("can", strings.Replace(string(mustField(good, "can")), `"build":[]`, `"build":[6]`, 1)),
		"can loan -1":   with("can", strings.Replace(string(mustField(good, "can")), `"loan":[]`, `"loan":[-1]`, 1)),
		"you at 1 tab":  with("you", `0`),
		"coins -1":      json.RawMessage(strings.Replace(s, `"coins":1000`, `"coins":-1`, 1)),
		"coins huge":    json.RawMessage(strings.Replace(s, `"coins":1000`, `"coins":100000000`, 1)),
		"place kind":    json.RawMessage(strings.Replace(s, `"kind":"office"`, `"kind":"nowhere"`, 1)),
		"quay no good":  json.RawMessage(strings.Replace(s, `"kind":"quay","good":0`, `"kind":"quay","good":-1`, 1)),
		"good 6":        json.RawMessage(strings.Replace(s, `"kind":"quay","good":0`, `"kind":"quay","good":6`, 1)),
		"owner 4":       json.RawMessage(strings.Replace(s, `"owner":0`, `"owner":4`, 1)),
		"colour 9":      json.RawMessage(strings.Replace(s, `"colour":0`, `"colour":9`, 1)),
		"pos 28":        json.RawMessage(strings.Replace(s, `"pos":0`, `"pos":28`, 1)),
		"rents 6":       json.RawMessage(strings.Replace(s, `"rents":[4,8,30,90,220]`, `"rents":[4,8,30,90,220,1]`, 1)),
	} {
		if string(v) == s {
			t.Fatalf("%s: the case did not change the view", name)
		}
		if err := CheckView(v); err == nil {
			t.Errorf("%s: passed the check", name)
		}
	}
}

func mustField(raw json.RawMessage, key string) json.RawMessage {
	var m map[string]json.RawMessage
	json.Unmarshal(raw, &m)
	return m[key]
}

// Broken or hostile saves do not load.
func TestHostileSaves(t *testing.T) {
	g := mk(t, twoPeople, 9)
	g.Owner[1], g.Owner[5] = 0, 1
	g.Phase, g.Roll = phAfter, []int{1, 1}
	act(t, g, 0, `{"offer":{"to":1,"give":[1],"get":[5],"coins":0}}`)
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatal(err)
	}
	s := string(good)
	rep := func(old, new string) string {
		t.Helper()
		if !strings.Contains(s, old) {
			t.Fatalf("the save has no %s", old)
		}
		return strings.Replace(s, old, new, 1)
	}
	bad := []string{
		``, `[]`, `{"mode":"x"}`, s + `{}`,
		rep(`"mode":"here"`, `"mode":"here","extra":1`),
		rep(`"mode":"here"`, `"mode":"linked"`), // real dice
		rep(`"length":"normal"`, `"length":"x"`),
		rep(`"coins":1000`, `"coins":-5`),
		rep(`"coins":1000`, `"coins":10000000`),
		rep(`"pos":0`, `"pos":28`),
		rep(`"owner":[-1,0,`, `"owner":[0,0,`),  // the office is not for sale
		rep(`"owner":[-1,0,`, `"owner":[-1,7,`), // no such seat
		rep(`"loan":[false,`, `"loan":[true,`),
		rep(`"steps":[0,`, `"steps":[1,`), // buildings without a whole set
		rep(`"steps":[0,`, `"steps":[9,`),
		rep(`"turn":0`, `"turn":2`),
		rep(`"phase":"after"`, `"phase":"nowhere"`),
		rep(`"phase":"after"`, `"phase":"auction"`), // no auction
		rep(`"phase":"after"`, `"phase":"buy"`),     // nothing free under the seat
		rep(`"roll":[1,1]`, `"roll":[1,9]`),
		rep(`"round":0`, `"round":-1`),
		rep(`"round":0`, `"round":999`),
		rep(`"drawn":0`, `"drawn":99`),
		rep(`"event":-1`, `"event":28`),
		rep(`"deck":[`, `"deck":[0,`),
		rep(`"won":-1`, `"won":0`),
		rep(`"tie":false`, `"tie":true`),
		rep(`"offers":1`, `"offers":9`),
		rep(`"give":[1]`, `"give":[5]`),          // not its plot
		rep(`"give":[1]`, `"give":[1,1]`),        // twice
		rep(`"to":1`, `"to":0`),                  // to itself
		rep(`"counter":false`, `"counter":true`), // a counter offer from the seat on turn
		rep(`"asked":[-1`, `"asked":[9999`),
		rep(`"level":0`, `"level":9`),
	}
	for i, b := range bad {
		if b == s {
			t.Fatalf("case %d did not change the save", i)
		}
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("case %d loaded: %.160s", i, b)
		}
	}
}

// A loaded game plays on like the saved one.
func TestSaveAndLoadPlayOn(t *testing.T) {
	g := mk(t, `{"dice":"tablet","players":[{"colour":0},{"colour":1}]}`, 10)
	for range 30 {
		act(t, g, 0, randomMove(g, -1, kit.Rand(1, 2)))
	}
	b, _ := g.Save()
	h, err := load(b)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := h.Save()
	if string(b) != string(c) {
		t.Fatal("the loaded game differs")
	}
}

// The largest options and the largest action fit the room's limit for one action (link.MaxOpts, 512 bytes),
// so every request body stays far below link.MaxBody.
func TestBodiesFitTheLink(t *testing.T) {
	seat := `{"side":"right","colour":%d,"tablet":true,"level":3}`
	opts := `{"mode":"linked","length":"normal","dice":"tablet","players":[{"side":"near","colour":0},{"side":"far","colour":1},` +
		fmt.Sprintf(seat, 4) + `,` + fmt.Sprintf(seat, 5) + `]}`
	mk(t, opts, 1) // the game takes them
	all := make([]int, Places)
	for i := range all {
		all[i] = i
	}
	give, get := all[10:], all[:10] // the two-digit plots on one side: the longest lists
	big, _ := json.Marshal(map[string]any{"counter": map[string]any{"to": 3, "give": give, "get": get, "coins": -maxCoins}})
	for name, b := range map[string]string{"options": opts, "action": string(big)} {
		if len(b) > link.MaxOpts {
			t.Errorf("the largest %s has %d bytes, more than %d", name, len(b), link.MaxOpts)
		}
		t.Logf("largest %s: %d bytes", name, len(b))
	}
}

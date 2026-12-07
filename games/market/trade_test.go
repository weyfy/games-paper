package market

import (
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/table"
)

// The tricks a person may try on the tablet's trades. Every level answers with the same rule (accepts), so the
// tests use level 1 and level 3.

func tradeGame(t *testing.T, level int, n int) *state {
	t.Helper()
	ps := []table.Player{{Colour: 0}, {Colour: 1, Tablet: true, Level: level}}
	for i := 2; i < n; i++ {
		ps = append(ps, table.Player{Colour: i, Tablet: true, Level: 2})
	}
	g, err := start(options{Mode: modeHere, Players: ps, Dice: table.DiceTablet, Length: "normal"}, kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	g.Phase, g.Roll = phAfter, []int{1, 1}
	return g
}

// cheapest is the fewest coins seat 0 must add to give plus coins for get (nil: no plot), or -1 when no
// sum up to 3000 works.
func cheapest(g *state, give, get []int) int {
	for c := -3000; c <= 3000; c += 10 {
		if g.accepts(1, offer{From: 0, To: 1, Give: give, Get: get, Coins: c}) {
			return c
		}
	}
	return -1 << 20
}

// dearest is the most coins the tablet pays seat 0 for give, or a large negative number when it pays nothing.
func dearest(g *state, give []int) int {
	for c := 3000; c >= -3000; c -= 10 {
		if g.accepts(1, offer{From: 0, To: 1, Give: give, Get: []int{}, Coins: -c}) {
			return c
		}
	}
	return -1 << 20
}

// Junk for the plot that completes a set: the tablet asks the plot's price and half the set's worth on top.
func TestTrickJunkForASetPlot(t *testing.T) {
	for _, level := range []int{1, 3} {
		g := tradeGame(t, level, 2)
		wine := setOf[4]
		g.Owner[wine[0]], g.Owner[wine[1]], g.Owner[wine[2]] = 0, 0, 1
		g.Owner[1] = 0 // a fish quay as the junk
		for c := 0; c <= price(wine[2]); c += 10 {
			if g.accepts(1, offer{From: 0, To: 1, Give: []int{1}, Get: []int{wine[2]}, Coins: c}) {
				t.Fatalf("level %d gave the set plot for a fish quay and %d coins", level, c)
			}
		}
		need := price(wine[2]) - price(1) + g.setBonus(4)/2
		if c := cheapest(g, []int{1}, []int{wine[2]}); c < need {
			t.Fatalf("level %d gave the set plot for a fish quay and %d coins; at least %d", level, c, need)
		}
	}
}

// A plot under loan counts its price less the loan.
func TestTrickLoanedPlot(t *testing.T) {
	for _, level := range []int{1, 3} {
		g := tradeGame(t, level, 2)
		wine, timber := setOf[4][0], setOf[3][0]
		g.Owner[wine], g.Loan[wine] = 0, true
		g.Owner[timber] = 1
		for c := 0; c <= 60; c += 10 {
			if g.accepts(1, offer{From: 0, To: 1, Give: []int{wine}, Get: []int{timber}, Coins: c}) {
				t.Fatalf("level %d took a loaned wine quay and %d coins for its timber quay", level, c)
			}
		}
	}
}

// Round trips do not drain the tablet: what it pays for a plot is less than what it asks to give it back.
func TestTrickPingPong(t *testing.T) {
	old := table.Pause
	table.Pause = 0
	defer func() { table.Pause = old }()
	checked := 0
	for seed := uint64(1); seed <= 40; seed++ {
		g, err := start(options{Mode: modeHere, Players: seats(2, 3), Dice: table.DiceTablet, Length: "normal"}, kit.Rand(seed, 5))
		if err != nil {
			t.Fatal(err)
		}
		for k := 0; g.Phase != phOver && k < 600; k++ {
			g.play()
			if k%40 != 39 || g.Phase == phOver {
				continue
			}
			for i := range Places {
				if g.Owner[i] != 0 || (ring[i].Kind == quay && g.Steps[ring[i].Good] > 0) {
					continue
				}
				h := g.clone()
				h.Phase, h.Offer, h.Auction = phAfter, nil, nil
				buy := dearest(h, []int{i})
				if buy < -3000 {
					continue
				}
				h.trade(offer{From: 0, To: 1, Give: []int{i}, Get: []int{}, Coins: -buy})
				back := cheapest(h, []int{}, []int{i})
				if back > -3000 && back <= buy {
					t.Fatalf("seed %d, %s: the tablet pays %d and gives it back for %d", seed, ring[i].Name, buy, back)
				}
				checked++
			}
		}
	}
	if checked < 50 {
		t.Fatalf("only %d round trips checked", checked)
	}
	t.Logf("%d round trips checked", checked)
}

// The tablet does not pay for a trade with the coins it needs for rent.
func TestTrickReserveDrain(t *testing.T) {
	for _, level := range []int{1, 3} {
		g := tradeGame(t, level, 2)
		spice := setOf[5]
		g.Owner[spice[0]], g.Owner[spice[1]], g.Owner[spice[2]] = 1, 1, 0
		g.Ps[1].Coins = 400
		for c := 10; c <= 400; c += 10 {
			o := offer{From: 0, To: 1, Give: []int{spice[2]}, Get: []int{}, Coins: -c}
			if g.accepts(1, o) && g.Ps[1].Coins-c < styles[level].bidKeep+40 {
				t.Fatalf("level %d paid %d of its 400 coins", level, c)
			}
		}
	}
}

// Late in the game a whole set has few rounds left to pay, so the tablet pays little above the price.
func TestTrickLateTrade(t *testing.T) {
	g := tradeGame(t, 3, 2)
	spice := setOf[5]
	g.Owner[spice[0]], g.Owner[spice[1]], g.Owner[spice[2]] = 1, 1, 0
	early := dearest(g, []int{spice[2]})
	g.Round = g.seasons()*roundsPer - 1
	late := dearest(g, []int{spice[2]})
	if late >= early || late > price(spice[2])+g.setBonus(5) {
		t.Fatalf("the tablet pays %d early and %d in the last round", early, late)
	}
	t.Logf("for the last spice quay the tablet pays %d early, %d in the last round", early, late)
}

// In a game of three, the tablet does not lift a seat to the top with a trade.
func TestTrickKingmaker(t *testing.T) {
	g := tradeGame(t, 3, 3)
	wine := setOf[4]
	g.Owner[wine[0]], g.Owner[wine[1]], g.Owner[wine[2]] = 0, 0, 1
	g.Ps[0].Coins, g.Ps[2].Coins = 1000, 1100 // seat 2 leads a little
	for c := 0; c <= 2000; c += 10 {
		o := offer{From: 0, To: 1, Give: []int{}, Get: []int{wine[2]}, Coins: c}
		if !g.accepts(1, o) {
			continue
		}
		h := g.clone()
		h.trade(o)
		dp, ds := h.score(0)-g.score(0), h.score(1)-g.score(1)
		if h.score(0) > h.score(2) && dp >= ds {
			t.Fatalf("for %d coins the tablet lifts seat 0 to the top and gains less (%d against %d)", c, ds, dp)
		}
	}
}

// A person who floods a level 3 tablet with random offers each turn wins no more than one who never trades.
func TestTrickFloodOfOffers(t *testing.T) {
	old := table.Pause
	table.Pause = 0
	defer func() { table.Pause = old }()
	games := 200
	if testing.Short() {
		games = 60
	}
	plain, flood, taken := 0, 0, 0
	for seed := range games {
		for _, tricks := range []bool{false, true} {
			g, err := start(options{Mode: modeHere, Players: seats(2, 3), Dice: table.DiceTablet, Length: "normal"}, kit.Rand(uint64(seed), 9))
			if err != nil {
				t.Fatal(err)
			}
			rnd := kit.Rand(uint64(seed), 10)
			done := -1
			for k := 0; g.Phase != phOver; k++ {
				if k > 20000 {
					t.Fatal("no end")
				}
				if tricks && g.Turn == 0 && g.Phase == phRoll && g.Offer == nil && g.Auction == nil && done != g.Round {
					done = g.Round
					made := 0
					for try := 0; try < 60 && made < maxOffers; try++ {
						var mine, theirs []int
						for i := range Places {
							switch {
							case g.Owner[i] == 0 && rnd.IntN(6) == 0:
								mine = append(mine, i)
							case g.Owner[i] == 1 && rnd.IntN(6) == 0:
								theirs = append(theirs, i)
							}
						}
						if len(mine)+len(theirs) == 0 {
							continue
						}
						// The person tries the edge: the fewest coins (or the most asked) the tablet still takes.
						for c := -600; c <= 600; c += 10 {
							o := offer{From: 0, To: 1, Give: append([]int{}, mine...), Get: append([]int{}, theirs...), Coins: c}
							if g.accepts(1, o) {
								g.trade(o)
								made++
								taken++
								break
							}
						}
					}
				}
				g.play()
			}
			if g.Won == 0 && tricks {
				flood++
			} else if g.Won == 0 {
				plain++
			}
		}
	}
	t.Logf("level 2 against level 3: %d of %d without offers, %d of %d with a flood of offers (%d taken)",
		plain, games, flood, games, taken)
	if taken < games {
		t.Fatalf("only %d trades taken: the test does not try the tablet", taken)
	}
	if flood > plain+games/20 || flood*2 >= games {
		t.Fatalf("the flood of offers wins %d of %d games, without it %d", flood, games, plain)
	}
}

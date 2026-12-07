package poker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

func noPause(t *testing.T) {
	old := cards.Pause
	cards.Pause = 0
	t.Cleanup(func() { cards.Pause = old })
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func act(t *testing.T, g *state, seat int, a string) {
	t.Helper()
	if err := g.ActFor(seat, json.RawMessage(a)); err != nil {
		t.Fatalf("seat %d %s: %v (turn %d, phase %s)", seat, a, err, g.Turn, g.Phase)
	}
}

// hiddenFor lists the cards seat me must not see: the deck, and every other hand that the showdown did not
// turn (a folded hand, a hand given up unseen, every hand before the showdown).
func hiddenFor(g *state, me int) []cards.Card {
	h := append([]cards.Card{}, g.Deck...)
	over := g.Phase == phShow || g.Phase == phOver
	for i := range g.P {
		if i == me || (g.P[i].Shown && over) {
			continue
		}
		h = append(h, g.P[i].Cards...)
	}
	return h
}

// checkAll is run after every action: each of the six places' views (as ViewFor gives it to the room and
// as viewOf gives it to a computer player) passes CheckView and names no card it must not; the chips add
// up; and the save loads back to the same bytes.
func checkAll(t *testing.T, g *state) {
	t.Helper()
	for _, line := range g.Log {
		for _, bad := range []string{"You has", "You wins", "You takes", "You is"} {
			if strings.Contains(line, bad) {
				t.Fatalf("the log says %q: %q", bad, line)
			}
		}
	}
	for me := 0; me < maxSlots; me++ {
		seat := me
		if seat >= g.Seats() {
			seat = 0 // ViewFor gives seat 0's view for a seat that does not exist
		}
		for k, v := range []any{g.ViewFor(me), g.viewOf(me)} {
			who := seat
			if k == 1 {
				who = me
			}
			b, err := json.Marshal(v)
			must(t, err)
			if err := CheckView(b); err != nil {
				t.Fatalf("view of %d fails CheckView: %v\n%s", who, err, b)
			}
			if l := cards.Leaks(b, hiddenFor(g, who)); len(l) > 0 {
				t.Fatalf("the view of %d names hidden cards %v\n%s", who, l, b)
			}
		}
	}
	sum := 0
	for i := range g.P {
		if g.P[i].Chips < 0 {
			t.Fatalf("negative chips: %+v", g.P[i])
		}
		sum += g.P[i].Chips + g.P[i].Put
	}
	if g.Phase != phLobby && sum != g.Total {
		t.Fatalf("chips %d, total %d", sum, g.Total)
	}
	b, err := g.Save()
	must(t, err)
	g2, err := load(b)
	if err != nil {
		t.Fatalf("load of a save: %v\n%s", err, b)
	}
	b2, _ := g2.Save()
	if !bytes.Equal(b, b2) {
		t.Fatal("a loaded save saves differently")
	}
}

// personMove picks a random legal move from a person's view, as a client would.
func personMove(v view, rnd *rand.Rand) string {
	r := rnd.IntN(100)
	switch {
	case r < 12 && v.CanFold:
		return `{"fold":true}`
	case r < 40 && len(v.Raises) > 0:
		k := v.Raises[rnd.IntN(len(v.Raises))].Kind
		return `{"raise":"` + k + `"}`
	case v.CanCheck:
		return `{"check":true}`
	case v.CanCall:
		return `{"call":true}`
	}
	return `{"fold":true}`
}

type tally struct{ hands, showdowns, sidePots, splits, allIns, runouts, unshown, games, away, gone, ended int }

// play drives one game to its end: people by random legal moves, computer players by Think. In a linked
// game some people step away or leave, and the opener may end the game.
func play(t *testing.T, g *state, rnd *rand.Rand, tl *tally) {
	t.Helper()
	ctx := context.Background()
	lastHand := 0
	for step := 0; step < 20000; step++ {
		checkAll(t, g)
		if g.HandNo != lastHand {
			lastHand = g.HandNo
			tl.hands++
		}
		switch g.Phase {
		case phOver:
			tl.games++
			return
		case phShow:
			if len(g.Pots) > 1 {
				tl.sidePots++
			}
			for _, p := range g.Pots {
				if len(p.Winners) > 1 {
					tl.splits++
				}
			}
			if g.live() >= 2 {
				tl.showdowns++
				if g.Runout {
					tl.runouts++
				}
				for i := range g.P {
					if g.isLive(i) && !g.P[i].Shown {
						tl.unshown++
					}
				}
			}
			for i := range g.P {
				if g.P[i].Kind == person && !g.P[i].Ready {
					act(t, g, i, `{"next":true}`)
					break
				}
			}
			continue
		}
		if g.Mode == Linked {
			switch r := rnd.IntN(1000); {
			case r < 10:
				s := rnd.IntN(maxSlots)
				if g.Absent(s, awayLimit+time.Second) {
					tl.away++
				}
				continue
			case r < 12:
				s := 1 + rnd.IntN(maxSlots-1)
				if g.Absent(s, kit.Gone) {
					tl.gone++
				}
				continue
			case r < 13:
				act(t, g, 0, `{"end":true}`)
				tl.ended++
				continue
			}
		}
		turn := g.Turn
		if turn < 0 {
			t.Fatalf("no one to act in phase %s", g.Phase)
		}
		for i := range g.P {
			if g.P[i].AllIn {
				tl.allIns++
				break
			}
		}
		if g.P[turn].Kind == computer {
			job := g.Think()
			if job == nil {
				t.Fatal("a computer player's turn without a move")
			}
			n := g.Moves
			job(ctx)()
			if g.Moves != n+1 {
				t.Fatal("the computer player's move was not applied")
			}
			continue
		}
		seat := turn
		if g.Mode == Tablet {
			seat = 0
		}
		act(t, g, seat, personMove(g.viewOf(turn), rnd))
	}
	t.Fatalf("the game did not end: hand %d, phase %s", g.HandNo, g.Phase)
}

// Many random games, people and computer players mixed: after every action every seat's view is checked
// for hidden cards, the chips add up, the save loads back.
func TestRandomGamesKeepSecrets(t *testing.T) {
	noPause(t)
	rnd := rand.New(rand.NewPCG(11, 12))
	var tl tally
	games := 200
	if testing.Short() {
		games = 12
	}
	for k := 0; k < games; k++ {
		var g *state
		var err error
		if k%3 == 0 {
			g, err = newWith(json.RawMessage(fmt.Sprintf(`{"bots":%d,"level":%d,"rise":%v}`, 1+k%5, 1+k%3, k%2 == 0)), kit.Rand(uint64(k), 1))
			must(t, err)
		} else {
			g, err = newWith(json.RawMessage(`{"mode":"linked","name":"Opener"}`), kit.Rand(uint64(k), 2))
			must(t, err)
			checkAll(t, g)
			people, sat := 1+rnd.IntN(5), 0
			for i := 1; i < maxSlots && people > 1; i++ {
				if rnd.IntN(2) == 0 {
					act(t, g, i, fmt.Sprintf(`{"sit":"Seat %c"}`, 'A'+i))
					checkAll(t, g)
					people--
					sat++
				}
			}
			bots := rnd.IntN(6 - sat)
			if sat == 0 {
				bots = 1 + rnd.IntN(5)
			}
			act(t, g, 0, fmt.Sprintf(`{"deal":{"bots":%d,"level":%d,"rise":%v}}`, bots, 1+rnd.IntN(3), k%2 == 0))
		}
		play(t, g, rnd, &tl)
		if k%7 == 0 && g.count(g.seated) >= 2 {
			if err := g.ActFor(0, json.RawMessage(`{"again":true}`)); err == nil {
				play(t, g, rnd, &tl)
			}
		}
	}
	t.Logf("%+v", tl)
	if !testing.Short() && (tl.sidePots == 0 || tl.splits == 0 || tl.runouts == 0 || tl.unshown == 0 || tl.away == 0 || tl.gone == 0) {
		t.Fatalf("the random games missed a case: %+v", tl)
	}
}

// fresh starts a new hand at a linked table of n people with the given chips (they must add up to n*1000)
// and the button at seat button.
func fresh(t *testing.T, n, button int, chips ...int) *state {
	t.Helper()
	g, err := newWith(json.RawMessage(`{"mode":"linked","name":"Seat A"}`), kit.Rand(5, 5))
	must(t, err)
	for i := 1; i < n; i++ {
		act(t, g, i, fmt.Sprintf(`{"sit":"Seat %c"}`, 'A'+i))
	}
	act(t, g, 0, `{"deal":{"bots":0,"level":2}}`)
	for i, c := range chips {
		g.P[i].Chips = c
	}
	g.HandNo = 0
	for i := range g.P {
		g.P[i].Chips += g.P[i].Put
		g.P[i].Put, g.P[i].Bet = 0, 0
	}
	if len(chips) > 0 {
		for i, c := range chips {
			g.P[i].Chips = c
		}
	}
	g.Button = (button + maxSlots - 1) % maxSlots
	g.startHand()
	if g.Button != button {
		t.Fatalf("button %d, want %d", g.Button, button)
	}
	return g
}

// rig sets the own cards and the board to come.
func rig(t *testing.T, g *state, holes map[int]string, board string) {
	t.Helper()
	var used []cards.Card
	for i, h := range holes {
		g.P[i].Cards = hand(t, h)
		used = append(used, g.P[i].Cards...)
	}
	b := hand(t, board)
	var rest []cards.Card
	for _, c := range cards.Deck52() {
		if !cards.Has(used, c) && !cards.Has(b, c) {
			rest = append(rest, c)
		}
	}
	g.Deck = append(rest, b[4], b[3], b[0], b[1], b[2])
}

// Side pots: two short stacks all in, then the rest; each pot goes to the best hand among those in it.
func TestSidePotsInPlay(t *testing.T) {
	g := fresh(t, 4, 3, 100, 300, 1600, 2000)
	rig(t, g, map[int]string{0: "AS AH", 1: "KS KH", 2: "QS QH", 3: "7C 2D"}, "2S 5D 9C JH 3C")
	checkAll(t, g)
	act(t, g, 2, `{"raise":"all"}`)
	act(t, g, 3, `{"call":true}`)
	act(t, g, 0, `{"call":true}`)
	act(t, g, 1, `{"call":true}`)
	checkAll(t, g)
	if g.Phase != phShow || !g.Runout {
		t.Fatalf("phase %s runout %v", g.Phase, g.Runout)
	}
	want := []int{400, 600, 2600, 400}
	for i, w := range want {
		if g.P[i].Chips != w {
			t.Fatalf("chips %v, want %v; pots %+v", []int{g.P[0].Chips, g.P[1].Chips, g.P[2].Chips, g.P[3].Chips}, want, g.Pots)
		}
	}
	if len(g.Pots) != 3 || g.Pots[0].Amount != 400 || g.Pots[1].Amount != 600 || g.Pots[2].Amount != 2600 {
		t.Fatalf("pots %+v", g.Pots)
	}
	// After an all-in runout every live hand is shown.
	for i := 0; i < 4; i++ {
		if !g.P[i].Shown {
			t.Fatalf("seat %d not shown after a runout", i)
		}
	}
	// Everyone taps Next hand; the last tap deals.
	for i := 0; i < 4; i++ {
		if g.Phase != phShow {
			t.Fatalf("phase %s before seat %d is ready", g.Phase, i)
		}
		act(t, g, i, `{"next":true}`)
	}
	if g.Phase != phPlay || g.HandNo != 2 {
		t.Fatalf("phase %s hand %d", g.Phase, g.HandNo)
	}
	checkAll(t, g)
}

// The river: the last bettor shows first; a caller with a worse hand gives it up unseen; a folded hand is
// never shown.
func TestShowOnlyWhatTheRulesShow(t *testing.T) {
	g := fresh(t, 3, 2, 1000, 1000, 1000)
	rig(t, g, map[int]string{0: "AS KD", 1: "QH QC", 2: "7S 8S"}, "AH 4C 9D 2S JC")
	act(t, g, 2, `{"call":true}`)
	act(t, g, 0, `{"call":true}`)
	act(t, g, 1, `{"check":true}`)
	for street := 1; street <= 2; street++ {
		act(t, g, 0, `{"check":true}`)
		act(t, g, 1, `{"check":true}`)
		act(t, g, 2, `{"check":true}`)
	}
	act(t, g, 0, `{"raise":"min"}`)
	act(t, g, 1, `{"call":true}`)
	act(t, g, 2, `{"fold":true}`)
	checkAll(t, g)
	if g.Phase != phShow || !g.P[0].Shown || g.P[1].Shown || g.P[2].Shown {
		t.Fatalf("shown %v %v %v", g.P[0].Shown, g.P[1].Shown, g.P[2].Shown)
	}
	for me := 0; me < 3; me++ {
		b, _ := json.Marshal(g.ViewFor(me))
		if me != 1 && len(cards.Leaks(b, hand(t, "QH QC"))) > 0 {
			t.Fatalf("seat %d sees the hand given up unseen", me)
		}
		if me != 2 && len(cards.Leaks(b, hand(t, "7S 8S"))) > 0 {
			t.Fatalf("seat %d sees the folded hand", me)
		}
		if len(cards.Leaks(b, hand(t, "AS KD"))) != 2 {
			t.Fatalf("seat %d does not see the winning hand", me)
		}
		if me != 1 && strings.Contains(string(b), "queens") {
			t.Fatalf("seat %d reads the name of the hand given up: %s", me, b)
		}
	}
	if g.P[0].Chips != 1060 || g.P[1].Chips != 960 || g.P[2].Chips != 980 {
		t.Fatalf("chips %d %d %d", g.P[0].Chips, g.P[1].Chips, g.P[2].Chips)
	}
	// The other way round: the caller holds the better hand and shows it too.
	g = fresh(t, 2, 0, 1000, 1000)
	rig(t, g, map[int]string{0: "AS KD", 1: "QH QC"}, "QD 4C 9D 2S JC")
	act(t, g, 0, `{"call":true}`)
	act(t, g, 1, `{"check":true}`)
	for street := 1; street <= 3; street++ {
		if street == 3 {
			act(t, g, 1, `{"raise":"pot"}`)
			act(t, g, 0, `{"call":true}`)
			break
		}
		act(t, g, 1, `{"check":true}`)
		act(t, g, 0, `{"check":true}`)
	}
	if !g.P[1].Shown || g.P[0].Shown {
		t.Fatalf("bettor wins: shown %v %v", g.P[0].Shown, g.P[1].Shown)
	}
}

// Two players: the button posts the small blind and acts first before the flop, last after it.
func TestHeadsUpBlinds(t *testing.T) {
	g := fresh(t, 2, 1, 1000, 1000)
	if g.P[1].Bet != 10 || g.P[0].Bet != 20 || g.Turn != 1 {
		t.Fatalf("bets %d %d turn %d", g.P[0].Bet, g.P[1].Bet, g.Turn)
	}
	act(t, g, 1, `{"call":true}`)
	act(t, g, 0, `{"check":true}`)
	if g.Street != 1 || g.Turn != 0 {
		t.Fatalf("flop: street %d turn %d", g.Street, g.Turn)
	}
}

// Split pots: equal hands share, the odd chip goes to the first winner left of the button.
func TestOddChip(t *testing.T) {
	g, err := newWith(json.RawMessage(`{"mode":"linked","name":"Seat A"}`), kit.Rand(5, 5))
	must(t, err)
	act(t, g, 1, `{"sit":"Seat B"}`)
	act(t, g, 2, `{"sit":"Seat C"}`)
	act(t, g, 0, `{"deal":{"bots":0,"level":2}}`)
	for i := 0; i < 3; i++ {
		g.P[i] = place{Kind: g.P[i].Kind, Name: g.P[i].Name, Chips: 1000}
	}
	g.SB, g.BB, g.HandNo, g.Button = 5, 10, 0, 2
	g.startHand() // button 0, small blind 1, big blind 2
	rig(t, g, map[int]string{0: "2C 3D", 1: "KC KD", 2: "2D 3C"}, "5S 6D 7C 8H 9S")
	act(t, g, 0, `{"call":true}`)
	act(t, g, 1, `{"fold":true}`)
	act(t, g, 2, `{"check":true}`)
	for street := 1; street <= 3; street++ {
		act(t, g, 2, `{"check":true}`)
		act(t, g, 0, `{"check":true}`)
	}
	checkAll(t, g)
	if g.P[2].Won != 13 || g.P[0].Won != 12 || !slices.Equal(g.Pots[0].Winners, []int{0, 2}) {
		t.Fatalf("won %d and %d; pots %+v", g.P[0].Won, g.P[2].Won, g.Pots)
	}
}

// A short all-in raise does not reopen the raising for a player who already acted.
func TestShortAllInDoesNotReopen(t *testing.T) {
	g := fresh(t, 3, 0, 1950, 1000, 50) // small blind 1, big blind 2 (50 chips)
	act(t, g, 0, `{"call":true}`)
	act(t, g, 1, `{"call":true}`)
	act(t, g, 2, `{"check":true}`)
	if g.Street != 1 || g.Turn != 1 || g.P[2].Chips != 30 {
		t.Fatalf("flop: street %d turn %d", g.Street, g.Turn)
	}
	act(t, g, 1, `{"raise":"min"}`) // bets 20
	l := g.legal(2)
	if len(l.Raises) != 1 || l.Raises[0].Kind != "all" || l.Raises[0].To != 30 {
		t.Fatalf("seat 2 may raise %+v", l.Raises)
	}
	act(t, g, 2, `{"raise":"all"}`) // 30: ten more, less than a full raise
	if g.legal(0).Raises == nil {
		t.Fatal("seat 0 has not acted: it may raise")
	}
	act(t, g, 0, `{"call":true}`)
	l = g.legal(1)
	if g.Turn != 1 || len(l.Raises) != 0 || !l.Call || !l.Fold || l.ToCall != 10 {
		t.Fatalf("seat 1 after a short all-in: turn %d %+v", g.Turn, l)
	}
	act(t, g, 1, `{"call":true}`)
	if g.Street != 2 {
		t.Fatalf("street %d", g.Street)
	}
}

// An all-in that no one calls comes back in part: only the matched chips are in the pot.
func TestUncalledBetComesBack(t *testing.T) {
	g := fresh(t, 2, 0, 1000, 1000)
	act(t, g, 0, `{"raise":"all"}`)
	act(t, g, 1, `{"fold":true}`)
	checkAll(t, g)
	if g.P[0].Chips != 1020 || g.P[1].Chips != 980 || g.P[0].Shown || g.P[1].Shown {
		t.Fatalf("chips %d %d", g.P[0].Chips, g.P[1].Chips)
	}
	if !strings.Contains(strings.Join(g.Log, " "), "takes back 980") {
		t.Fatalf("log %q", g.Log)
	}
}

// The away rule: only on the own turn, only after 45 s; a check if free, else a fold. A person who left
// folds at once and sits out with the chips; the room judges this only on other seats' requests.
func TestAwayAndGone(t *testing.T) {
	g := fresh(t, 3, 0, 1000, 1000, 1000) // turn: seat 0
	if g.Absent(0, 44*time.Second) || g.Absent(1, time.Hour) {
		t.Fatal("judged too early or out of turn")
	}
	if !g.Absent(0, 46*time.Second) || !g.P[0].Folded || g.Turn != 1 {
		t.Fatalf("away on the turn: folded %v turn %d", g.P[0].Folded, g.Turn)
	}
	act(t, g, 1, `{"call":true}`)
	if !g.Absent(2, 50*time.Second) || g.P[2].Folded || g.P[2].Last != "checked" {
		t.Fatalf("away with a free check: %+v", g.P[2])
	}
	checkAll(t, g)
	// Seat 2 leaves on the flop: it folds out of turn, seat 1 wins, seat 2 sits out with its chips.
	if !g.Absent(2, kit.Gone) || g.Phase != phShow || g.P[1].Won == 0 {
		t.Fatalf("after a leave: phase %s", g.Phase)
	}
	if g.Absent(2, kit.Gone) {
		t.Fatal("a seat that left is judged twice")
	}
	checkAll(t, g)
	if !g.Absent(0, time.Minute) || g.P[0].Ready != true {
		t.Fatal("an away seat is not ready after the hand")
	}
	act(t, g, 1, `{"next":true}`)
	if g.Phase != phPlay || g.inHand(2) || !g.inHand(0) || !g.inHand(1) || g.P[2].Chips != 980 {
		t.Fatalf("the next hand: phase %s, seat 2 dealt %v, chips %d", g.Phase, g.inHand(2), g.P[2].Chips)
	}
	checkAll(t, g)
	// A game against the tablet has no away rule.
	tg, _ := newWith(nil, kit.Rand(1, 1))
	if tg.Absent(0, kit.Gone) {
		t.Fatal("away rule against the tablet")
	}
}

// The opener ends the game in the middle of a hand: every player gets back what it put in.
func TestOpenerEnds(t *testing.T) {
	g := fresh(t, 3, 0, 1000, 1000, 1000)
	act(t, g, 0, `{"raise":"pot"}`)
	if err := g.ActFor(1, json.RawMessage(`{"end":true}`)); err == nil {
		t.Fatal("seat 1 ended the game")
	}
	act(t, g, 0, `{"end":true}`)
	checkAll(t, g)
	if g.Phase != phOver || g.P[0].Chips != 1000 || g.P[1].Chips != 1000 || g.P[2].Chips != 1000 {
		t.Fatalf("phase %s chips %d %d %d", g.Phase, g.P[0].Chips, g.P[1].Chips, g.P[2].Chips)
	}
	v := g.viewOf(1)
	if len(v.Ranking) != 3 || v.Result == "" {
		t.Fatalf("ranking %v result %q", v.Ranking, v.Result)
	}
}

// The lobby: people sit, the opener deals; computer players fill the lowest free places; then the code
// closes.
func TestLobby(t *testing.T) {
	g, err := newWith(json.RawMessage(`{"mode":"linked"}`), kit.Rand(3, 3))
	must(t, err)
	if !g.Open() || g.Seats() != 6 {
		t.Fatal("a new linked game is not open for six")
	}
	if err := g.ActFor(0, json.RawMessage(`{"deal":{"bots":0,"level":2}}`)); err == nil {
		t.Fatal("dealt with one player")
	}
	act(t, g, 2, `{"sit":"  <b>Seat\u0000 C</b> "}`)
	act(t, g, 4, `{"sit":""}`)
	if g.P[2].Name != "bSeat Cb" || g.P[4].Name != "Player 5" || g.P[0].Name != "Player 1" {
		t.Fatalf("names %q %q %q", g.P[0].Name, g.P[2].Name, g.P[4].Name)
	}
	if err := g.ActFor(2, json.RawMessage(`{"deal":{"bots":1,"level":2}}`)); err == nil {
		t.Fatal("a seat that is not the opener dealt")
	}
	checkAll(t, g)
	act(t, g, 0, `{"deal":{"bots":5,"level":3,"rise":true}}`)
	kinds := []string{}
	for i := range g.P {
		kinds = append(kinds, g.P[i].Kind)
	}
	if !slices.Equal(kinds, []string{person, computer, person, computer, person, computer}) || g.Open() || g.Total != 6000 {
		t.Fatalf("kinds %v open %v total %d", kinds, g.Open(), g.Total)
	}
	if err := g.ActFor(1, json.RawMessage(`{"sit":"late"}`)); err == nil {
		t.Fatal("sat after the deal")
	}
	checkAll(t, g)
}

// Blinds double every ten hands with the option on.
func TestBlindsRise(t *testing.T) {
	noPause(t)
	g, err := newWith(json.RawMessage(`{"bots":1,"rise":true}`), kit.Rand(9, 9))
	must(t, err)
	for g.HandNo < 11 && g.Phase != phOver {
		switch {
		case g.Phase == phShow:
			act(t, g, 0, `{"next":true}`)
		case g.Turn == 0:
			v := g.viewOf(0)
			if v.CanFold {
				act(t, g, 0, `{"fold":true}`)
			} else {
				act(t, g, 0, `{"check":true}`)
			}
		default:
			g.Think()(context.Background())()
		}
	}
	if g.HandNo == 11 && (g.SB != 20 || g.BB != 40) {
		t.Fatalf("hand 11: blinds %d %d", g.SB, g.BB)
	}
}

// Bots get the view, not the state. By construction, decide takes a view and Think hands it the view of
// the player's place. And by test: other hands and the deck are swapped among the unseen cards; the view
// stays byte for byte the same and so does the move.
func TestBotsSeeOnlyTheirView(t *testing.T) {
	noPause(t)
	rnd := rand.New(rand.NewPCG(21, 22))
	checked := 0
	for k := 0; k < 40 && checked < 400; k++ {
		g, err := newWith(json.RawMessage(fmt.Sprintf(`{"bots":5,"level":%d}`, 1+k%3)), kit.Rand(uint64(k), 9))
		must(t, err)
		for step := 0; step < 400 && g.Phase != phOver; step++ {
			if g.Phase == phShow {
				act(t, g, 0, `{"next":true}`)
				continue
			}
			if g.Turn == 0 {
				act(t, g, 0, personMove(g.viewOf(0), rnd))
				continue
			}
			me := g.Turn
			before, _ := json.Marshal(g.viewOf(me))
			seed := rnd.Uint64()
			want := decide(g.viewOf(me), g.Level, kit.Rand(seed, 1))
			// Swap the unseen cards: every other hand and the deck, at random.
			var pool []cards.Card
			pool = append(pool, g.Deck...)
			for i := range g.P {
				if i != me {
					pool = append(pool, g.P[i].Cards...)
				}
			}
			rnd.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
			for i := range g.P {
				if i != me && len(g.P[i].Cards) == 2 {
					g.P[i].Cards = []cards.Card{pool[0], pool[1]}
					pool = pool[2:]
				}
			}
			g.Deck = pool
			after, _ := json.Marshal(g.viewOf(me))
			if !bytes.Equal(before, after) {
				t.Fatalf("the view changed with hidden cards:\n%s\n%s", before, after)
			}
			if got := decide(g.viewOf(me), g.Level, kit.Rand(seed, 1)); got != want {
				t.Fatalf("the move changed with hidden cards: %+v, %+v", want, got)
			}
			checked++
			g.Think()(context.Background())()
		}
	}
	t.Logf("%d computer moves checked", checked)
}

// A computer player's move takes well under a second: the worst case is level 3 on the flop against five.
func TestDecisionTime(t *testing.T) {
	rnd := rand.New(rand.NewPCG(1, 2))
	var worst, total time.Duration
	n := 0
	for k := 0; k < 30; k++ {
		g := fresh(t, 6, k%6, 1000, 1000, 1000, 1000, 1000, 1000)
		g.Level = 3
		for g.Phase == phPlay && g.Street < 2 {
			v := g.viewOf(g.Turn)
			t0 := time.Now()
			a := decide(v, 3, rnd)
			d := time.Since(t0)
			worst, total, n = max(worst, d), total+d, n+1
			if a.Fold && v.CanCheck {
				t.Fatal("folds when a check is free")
			}
			if err := g.move(g.Turn, a); err != nil {
				t.Fatalf("an illegal move %+v: %v", a, err)
			}
		}
	}
	t.Logf("level 3, six at the table: %d moves, mean %v, worst %v", n, total/time.Duration(n), worst)
	if worst > 300*time.Millisecond {
		t.Fatalf("a move took %v", worst)
	}
}

// A save from a file is hostile.
func TestHostileSaves(t *testing.T) {
	g := fresh(t, 3, 0, 1000, 1000, 1000)
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	for _, bad := range []func(m map[string]any){
		func(m map[string]any) { m["phase"] = "dance" },
		func(m map[string]any) { m["level"] = 4.0 },
		func(m map[string]any) { m["total"] = 9000.0 },
		func(m map[string]any) { m["turn"] = 7.0 },
		func(m map[string]any) { m["sb"] = 0.0 },
		func(m map[string]any) { m["extra"] = 1 },
		func(m map[string]any) { m["board"] = []any{"AS", "AS", "KS"} },
		func(m map[string]any) { p := m["p"].([]any)[1].(map[string]any); p["chips"] = -5.0 },
		func(m map[string]any) { p := m["p"].([]any)[1].(map[string]any); p["chips"] = p["chips"].(float64) + 1 },
		func(m map[string]any) { p := m["p"].([]any)[1].(map[string]any); p["cards"] = []any{"AS", "KS", "QS"} },
		func(m map[string]any) { p := m["p"].([]any)[1].(map[string]any); p["name"] = "<script>" },
		func(m map[string]any) {
			p, q := m["p"].([]any)[1].(map[string]any), m["p"].([]any)[2].(map[string]any)
			p["cards"] = q["cards"]
		},
		func(m map[string]any) { p := m["p"].([]any)[0].(map[string]any); p["kind"] = "computer" },
	} {
		must(t, json.Unmarshal(good, &m))
		bad(m)
		b, _ := json.Marshal(m)
		if _, err := load(b); err == nil {
			t.Errorf("a hostile save loads: %s", b)
		}
	}
}

// CheckView refuses a view of the wrong shape, a hidden card turned up, and chips that do not add up.
func TestCheckViewIsStrict(t *testing.T) {
	g := fresh(t, 3, 0, 1000, 1000, 1000)
	good, _ := json.Marshal(g.ViewFor(1))
	must(t, CheckView(good))
	for name, bad := range map[string]func(m map[string]any){
		"unknown field": func(m map[string]any) { m["deck"] = []any{} },
		"seven seats":   func(m map[string]any) { m["seats"] = append(m["seats"].([]any), m["seats"].([]any)[0]) },
		"three cards":   func(m map[string]any) { seat(m, 1)["cards"] = []any{"AS", "KS", "QS"} },
		"other's cards": func(m map[string]any) {
			seat(m, 2)["cards"] = []any{"2C", "2D"}
			seat(m, 2)["hidden"] = 0.0
			seat(m, 2)["hand"] = "x"
		},
		"a card twice":      func(m map[string]any) { m["board"] = []any{seat(m, 1)["cards"].([]any)[0]} },
		"negative chips":    func(m map[string]any) { seat(m, 0)["chips"] = -1.0 },
		"chips appear":      func(m map[string]any) { seat(m, 0)["chips"] = seat(m, 0)["chips"].(float64) + 10 },
		"bad seat":          func(m map[string]any) { m["seat"] = 6.0 },
		"bad state":         func(m map[string]any) { seat(m, 0)["state"] = "sleeping" },
		"html name":         func(m map[string]any) { seat(m, 0)["name"] = "<img src=x>" },
		"five raises":       func(m map[string]any) { m["raises"] = []any{1, 2, 3, 4, 5} },
		"moves not my turn": func(m map[string]any) { m["canCall"] = true },
		"board of street":   func(m map[string]any) { m["street"] = 2.0 },
		"long status":       func(m map[string]any) { m["status"] = strings.Repeat("x", 400) },
	} {
		var m map[string]any
		must(t, json.Unmarshal(good, &m))
		bad(m)
		b, _ := json.Marshal(m)
		if CheckView(b) == nil {
			t.Errorf("%s: CheckView takes %s", name, b)
		}
	}
}

func seat(m map[string]any, i int) map[string]any { return m["seats"].([]any)[i].(map[string]any) }

// The tablet's own player is "You": the log says "You win", never "You wins" (checkAll looks after every move).
func TestLogGrammarForYou(t *testing.T) {
	g := &state{P: [maxSlots]place{{Name: "You"}, {Name: "Seat 2"}}}
	if a, b := g.says(0, "wins", "win"), g.says(1, "wins", "win"); a != "You win" || b != "Seat 2 wins" {
		t.Fatalf("says: %q, %q", a, b)
	}
}

// The tablet sends its own name: it names the opener's seat at a shared table; alone the texts keep "You".
func TestOpenerName(t *testing.T) {
	g, err := newWith(json.RawMessage(`{"mode":"linked","name":"Anna"}`), kit.Rand(3, 3))
	must(t, err)
	if g.P[0].Name != "Anna" {
		t.Fatalf("the opener sits as %q", g.P[0].Name)
	}
	g, err = newWith(json.RawMessage(`{"mode":"tablet","bots":2,"level":1,"name":"Anna"}`), kit.Rand(3, 3))
	must(t, err)
	if g.P[0].Name != "You" {
		t.Fatalf("alone the seat is %q", g.P[0].Name)
	}
}

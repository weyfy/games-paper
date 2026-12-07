// Package liarsdice is the bluffing dice game for two. Each player has five dice under a cup. Each round both
// players roll and see only their own dice. They take turns to bid: "at least Q dice on the table show face F".
// Each bid must be higher than the last: more dice, or as many dice with a higher face. A player who doubts the
// last bid calls it a lie: all dice show. If the bid holds, the caller loses a die; if not, the bidder does.
// The loser of a round starts the next one. A player without dice loses the match. No face is wild.
//
// Two ways to play: against the tablet (three levels; it bluffs sometimes), or linked, where a game room (room/)
// rolls the dice and gives each of two tablets its own seat. A seat's view never holds the other seat's dice
// before the call (kit.Seated).
package liarsdice

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"time"

	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "liarsdice", Title: "Liar's dice",
		Blurb: "Bid on hidden dice, or call a lie. Against the tablet or two tablets.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

const (
	Dice    = 5 // dice of each player at the start of a match
	maxDice = 2 * Dice
	maxBids = maxDice * 6 // every bid is higher than the last: a round holds at most this many
	levels  = 3
	maxWin  = 1_000_000
)

// bid: at least Q dice on the table show face F.
type bid struct {
	Q  int `json:"q"`
	F  int `json:"f"`
	By int `json:"by"`
}

// higher: b may follow a, the bid before it.
func higher(b, a bid) bool { return b.Q > a.Q || (b.Q == a.Q && b.F > a.F) }

// result is the end of a round, after a call.
type result struct {
	Caller int `json:"caller"`
	Actual int `json:"actual"` // dice that show the face of the called bid
	Loser  int `json:"loser"`
}

type state struct {
	Mode  string   `json:"mode"`  // "tablet" or "linked"
	Level int      `json:"level"` // 1..3, the tablet's level
	Count [2]int   `json:"count"` // dice each player owns
	Dice  [2][]int `json:"dice"`  // this round's roll; at the end of a round the loser's roll still holds the lost die
	Bids  []bid    `json:"bids"`  // this round's bids, oldest first
	Turn  int      `json:"turn"`
	Round int      `json:"round"`
	Res   *result  `json:"res"`  // the end of the round; nil while it runs
	Next  [2]bool  `json:"next"` // ready for the next round or match
	Wins  [2]int   `json:"wins"` // matches won
	rnd   *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Mode  string `json:"mode"`
		Level int    `json:"level"`
	}{Mode: "tablet", Level: 2}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Mode: o.Mode, Level: o.Level, rnd: rnd}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	g.newMatch()
	return g, nil
}

func (g *state) checkSettings() error {
	if (g.Mode != "tablet" && g.Mode != "linked") || g.Level < 1 || g.Level > levels {
		return kit.Errorf("bad settings")
	}
	return nil
}

func (g *state) newMatch() {
	g.Count, g.Round = [2]int{Dice, Dice}, 0
	g.roll(g.rnd.IntN(2))
}

// roll starts a round: both players roll all their dice; first opens the bidding.
func (g *state) roll(first int) {
	for s := range 2 {
		g.Dice[s] = make([]int, g.Count[s])
		for i := range g.Dice[s] {
			g.Dice[s][i] = 1 + g.rnd.IntN(6)
		}
	}
	g.Bids, g.Turn, g.Res, g.Next = []bid{}, first, nil, [2]bool{}
	g.Round++
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	bad := kit.Errorf("bad save")
	if g.Turn < 0 || g.Turn > 1 || g.Round < 1 || g.Round > maxWin || len(g.Bids) > maxBids || g.Bids == nil {
		return nil, bad
	}
	for s := range 2 {
		n := g.Count[s]
		if r := g.Res; r != nil && r.Loser == s {
			n++
		}
		if g.Count[s] < 0 || g.Count[s] > Dice || len(g.Dice[s]) != n || g.Wins[s] < 0 || g.Wins[s] > maxWin {
			return nil, bad
		}
		for _, d := range g.Dice[s] {
			if d < 1 || d > 6 {
				return nil, bad
			}
		}
	}
	total := len(g.Dice[0]) + len(g.Dice[1])
	for i, b := range g.Bids {
		if b.Q < 1 || b.Q > total || b.F < 1 || b.F > 6 || b.By < 0 || b.By > 1 ||
			(i > 0 && (!higher(b, g.Bids[i-1]) || b.By == g.Bids[i-1].By)) {
			return nil, bad
		}
	}
	if r := g.Res; r != nil {
		if len(g.Bids) == 0 || r.Caller < 0 || r.Caller > 1 || r.Caller == g.Bids[len(g.Bids)-1].By ||
			r.Actual != g.count(g.Bids[len(g.Bids)-1].F) || r.Loser != g.loser(r.Caller) {
			return nil, bad
		}
	} else if g.Next[0] || g.Next[1] || g.Count[0] == 0 || g.Count[1] == 0 ||
		(len(g.Bids) > 0 && g.Bids[len(g.Bids)-1].By == g.Turn) {
		return nil, bad
	}
	g.rnd = kit.Rand(uint64(len(g.Bids)), uint64(time.Now().UnixNano()))
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// Outcome tells the room whether the match is over and who won it (kit.Ender): the one with dice left.
func (g *state) Outcome() (bool, int) { return g.over(), kit.Lead(g.Count[0], g.Count[1]) }

func (g *state) Seats() int {
	if g.Mode == "linked" {
		return 2
	}
	return 1
}

// total: the dice in play this round.
func (g *state) total() int { return len(g.Dice[0]) + len(g.Dice[1]) }

// count: dice of both players that show face f.
func (g *state) count(f int) int {
	n := 0
	for s := range 2 {
		for _, d := range g.Dice[s] {
			if d == f {
				n++
			}
		}
	}
	return n
}

// last is the bid on the table; Q 0 before the first.
func (g *state) last() bid {
	if len(g.Bids) == 0 {
		return bid{By: -1}
	}
	return g.Bids[len(g.Bids)-1]
}

// loser of a call by caller: the caller when the bid holds, else the bidder.
func (g *state) loser(caller int) int {
	b := g.last()
	if g.count(b.F) >= b.Q {
		return caller
	}
	return b.By
}

// over: the match has a winner.
func (g *state) over() bool { return g.Res != nil && (g.Count[0] == 0 || g.Count[1] == 0) }

func (g *state) myTurn(s int) error {
	if g.Res != nil {
		return kit.Errorf("the round is over")
	}
	if g.Turn != s {
		return kit.Errorf("wait for your turn")
	}
	return nil
}

func (g *state) doBid(s int, b bid) error {
	if err := g.myTurn(s); err != nil {
		return err
	}
	if b.F < 1 || b.F > 6 || b.Q < 1 {
		return kit.Errorf("no such bid")
	}
	if b.Q > g.total() {
		return kit.Errorf("only %d dice are on the table", g.total())
	}
	b.By = s
	if l := g.last(); l.Q > 0 && !higher(b, l) {
		return kit.Errorf("bid higher: more dice, or a higher face")
	}
	g.Bids = append(g.Bids, b)
	g.Turn = 1 - s
	return nil
}

func (g *state) call(s int) error {
	if err := g.myTurn(s); err != nil {
		return err
	}
	if len(g.Bids) == 0 {
		return kit.Errorf("there is no bid to call yet")
	}
	l := g.loser(s)
	g.Res = &result{Caller: s, Actual: g.count(g.last().F), Loser: l}
	g.Count[l]--
	if g.over() {
		g.Wins[1-l]++
	}
	if g.Mode == "tablet" {
		g.Next[1] = true
	}
	return nil
}

func (g *state) Act(raw json.RawMessage) error { return g.ActFor(0, raw) }

func (g *state) ActFor(seat int, raw json.RawMessage) error {
	if seat < 0 || seat >= g.Seats() {
		return kit.Errorf("no such seat")
	}
	var a struct {
		Bid *struct {
			Q int `json:"q"`
			F int `json:"f"`
		} `json:"bid"`
		Call bool `json:"call"`
		Next bool `json:"next"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return kit.Errorf("unknown action")
	}
	n := 0
	for _, set := range []bool{a.Bid != nil, a.Call, a.Next} {
		if set {
			n++
		}
	}
	if n != 1 {
		return kit.Errorf("unknown action")
	}
	switch {
	case a.Bid != nil:
		return g.doBid(seat, bid{Q: a.Bid.Q, F: a.Bid.F})
	case a.Call:
		return g.call(seat)
	}
	if g.Res == nil {
		return kit.Errorf("the round is not over")
	}
	g.Next[seat] = true
	if g.Next[0] && g.Next[1] {
		if g.over() {
			g.newMatch()
		} else {
			g.roll(g.Res.Loser)
		}
	}
	return nil
}

// stepPause is the shortest time the tablet takes for one step, so a player sees each bid arrive.
var stepPause = 1500 * time.Millisecond

// Think: the tablet's step (a bid or a call), in a game against the tablet.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.Res != nil || g.Turn != 1 {
		return nil
	}
	b, callIt := choose(g, 1, g.Level, kit.Rand(g.rnd.Uint64(), 5))
	stamp := g.stamp()
	return func(ctx context.Context) func() {
		t := time.NewTimer(stepPause)
		defer t.Stop()
		select {
		case <-t.C:
		case <-ctx.Done():
			return nil
		}
		return func() {
			if g.stamp() != stamp {
				return
			}
			if callIt {
				g.call(1)
			} else {
				g.doBid(1, b)
			}
		}
	}
}

// stamp changes with every step of the game, so a late step of the tablet is dropped.
func (g *state) stamp() [3]int { return [3]int{g.Round, len(g.Bids), g.Turn} }

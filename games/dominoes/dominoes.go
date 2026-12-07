// Package dominoes is the draw game for two with a double-six set: 28 tiles, seven in each hand, fourteen in
// the pile. The players lay tiles end to end; a tile must match the number at the open end it joins. A player
// who cannot lay a tile draws from the pile until one fits, or passes when the pile is empty. A round ends when
// a hand is empty, or when nobody can lay a tile (a blocked round). The winner of the round scores the pips in
// the other hand; the first to the target wins the match.
//
// Two ways to play: against the tablet (three levels), or linked, where a game room (room/) deals and gives
// each of two tablets its own seat. A seat's view never holds the other hand or the pile (kit.Seated).
package dominoes

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"slices"
	"time"

	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "dominoes", Title: "Dominoes",
		Blurb: "Match the open ends. Against the tablet or two tablets.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

const (
	Tiles  = 28 // a double-six set
	inHand = 7  // tiles dealt to each player
	levels = 3
	maxWin = 1_000_000
)

// Targets: the points that win a match.
var targets = map[int]bool{50: true, 100: true}

// tileA and tileB are the two numbers of each tile, A <= B, in the order 0|0, 0|1 … 0|6, 1|1 … 6|6.
var tileA, tileB [Tiles]int

func init() {
	k := 0
	for a := 0; a <= 6; a++ {
		for b := a; b <= 6; b++ {
			tileA[k], tileB[k] = a, b
			k++
		}
	}
}

func pips(t int) int        { return tileA[t] + tileB[t] }
func double(t int) bool     { return tileA[t] == tileB[t] }
func has(t, n int) bool     { return tileA[t] == n || tileB[t] == n }
func label(a, b int) string { return string([]byte{byte('0' + a), '|', byte('0' + b)}) }

// placed is one tile in the line. Flip draws it B|A, left to right; else A|B.
type placed struct {
	T    int  `json:"t"`
	Flip bool `json:"f"`
}

func (p placed) left() int {
	if p.Flip {
		return tileB[p.T]
	}
	return tileA[p.T]
}

func (p placed) right() int {
	if p.Flip {
		return tileA[p.T]
	}
	return tileB[p.T]
}

// result is the end of a round.
type result struct {
	Winner  int  `json:"winner"` // the seat that won the round; -1 for a blocked round with equal pips
	Points  int  `json:"points"`
	Blocked bool `json:"blocked"`
}

type state struct {
	Mode   string   `json:"mode"`   // "tablet" or "linked"
	Level  int      `json:"level"`  // 1..3, the tablet's level
	Target int      `json:"target"` // points that win the match
	Hands  [2][]int `json:"hands"`
	Pile   []int    `json:"pile"`  // the next tile to draw is the last one
	Line   []placed `json:"line"`  // left to right
	LeftN  int      `json:"leftN"` // tiles laid at the left end: Line[LeftN] is the opening tile
	Turn   int      `json:"turn"`
	Opener int      `json:"opener"` // the tile that opens the round, while the line is empty
	Score  [2]int   `json:"score"`
	Round  int      `json:"round"`
	Lacks  [2]uint8 `json:"lacks"`  // bit n: the seat drew or passed on an open end n this round
	Drew   [2]int   `json:"drew"`   // tiles each seat drew in its last turn
	Passed [2]bool  `json:"passed"` // the seat passed in its last turn
	LastBy int      `json:"lastBy"` // the seat that laid the newest tile, -1 before the first
	LastAt int      `json:"lastAt"` // the newest tile's place in the line, -1 before the first
	Res    *result  `json:"res"`    // the end of the round; nil while it runs
	Next   [2]bool  `json:"next"`   // ready for the next round or match
	Wins   [2]int   `json:"wins"`   // matches won
	rnd    *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Mode   string `json:"mode"`
		Level  int    `json:"level"`
		Target int    `json:"target"`
	}{Mode: "tablet", Level: 2, Target: 100}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Mode: o.Mode, Level: o.Level, Target: o.Target, rnd: rnd}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	g.deal()
	return g, nil
}

func (g *state) checkSettings() error {
	if (g.Mode != "tablet" && g.Mode != "linked") || g.Level < 1 || g.Level > levels || !targets[g.Target] {
		return kit.Errorf("bad settings")
	}
	return nil
}

// deal shuffles the set and starts a round. The highest double opens it; without a double, the heaviest tile.
func (g *state) deal() {
	set := g.rnd.Perm(Tiles)
	g.Hands = [2][]int{slices.Clone(set[:inHand]), slices.Clone(set[inHand : 2*inHand])}
	g.Pile = slices.Clone(set[2*inHand:])
	g.Line, g.LeftN = []placed{}, 0
	g.Round++
	g.Lacks, g.Drew, g.Passed, g.Next = [2]uint8{}, [2]int{}, [2]bool{}, [2]bool{}
	g.LastBy, g.LastAt, g.Res = -1, -1, nil
	g.Opener, g.Turn = opener(g.Hands)
}

// opener: the tile that opens a round, and the seat that holds it.
func opener(hands [2][]int) (int, int) {
	best, seat, bestRank := -1, 0, -1
	for s := range 2 {
		for _, t := range hands[s] {
			rank := pips(t) // the heaviest tile
			if double(t) {
				rank = 100 + tileA[t] // any double beats every other tile; the highest double first
			}
			if rank > bestRank || (rank == bestRank && t > best) {
				best, seat, bestRank = t, s, rank
			}
		}
	}
	return best, seat
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	var seen [Tiles]bool
	count := 0
	mark := func(t int) bool {
		if t < 0 || t >= Tiles || seen[t] {
			return false
		}
		seen[t] = true
		count++
		return true
	}
	for s := range 2 {
		for _, t := range g.Hands[s] {
			if !mark(t) {
				return nil, kit.Errorf("bad hand")
			}
		}
	}
	for _, t := range g.Pile {
		if !mark(t) {
			return nil, kit.Errorf("bad pile")
		}
	}
	for i, p := range g.Line {
		if !mark(p.T) || (i > 0 && g.Line[i-1].right() != p.left()) {
			return nil, kit.Errorf("bad line")
		}
	}
	if count != Tiles || g.Turn < 0 || g.Turn > 1 || g.Round < 1 || g.Round > maxWin ||
		g.LeftN < 0 || (g.LeftN > 0 && g.LeftN >= len(g.Line)) ||
		g.LastBy < -1 || g.LastBy > 1 || g.LastAt < -1 || g.LastAt >= len(g.Line) || (len(g.Line) > 0 && g.LastAt < 0) ||
		(len(g.Line) == 0 && !slices.Contains(g.Hands[g.Turn], g.Opener)) {
		return nil, kit.Errorf("bad save")
	}
	for s := range 2 {
		if g.Score[s] < 0 || g.Score[s] > maxWin || g.Wins[s] < 0 || g.Wins[s] > maxWin || g.Drew[s] < 0 || g.Drew[s] > Tiles {
			return nil, kit.Errorf("bad save")
		}
	}
	if r := g.Res; r != nil && (r.Winner < -1 || r.Winner > 1 || r.Points < 0 || r.Points > 2*Tiles*6) {
		return nil, kit.Errorf("bad save")
	}
	if g.Res == nil && (g.Next[0] || g.Next[1]) {
		return nil, kit.Errorf("bad save")
	}
	g.rnd = kit.Rand(uint64(len(g.Line)), uint64(time.Now().UnixNano()))
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// Outcome tells the room whether the match is over and who won it (kit.Ender).
func (g *state) Outcome() (bool, int) { return g.over(), kit.Lead(g.Score[0], g.Score[1]) }

func (g *state) Seats() int {
	if g.Mode == "linked" {
		return 2
	}
	return 1
}

// over: the match has a winner.
func (g *state) over() bool {
	return g.Res != nil && (g.Score[0] >= g.Target || g.Score[1] >= g.Target)
}

// move is one tile laid at one end: 0 the left end, 1 the right end.
type move struct{ T, End int }

// moves lists the legal moves of seat. An empty line takes only the opening tile.
func (g *state) moves(s int) []move {
	var out []move
	if len(g.Line) == 0 {
		if slices.Contains(g.Hands[s], g.Opener) {
			out = append(out, move{g.Opener, 0})
		}
		return out
	}
	l, r := g.Line[0].left(), g.Line[len(g.Line)-1].right()
	for _, t := range g.Hands[s] {
		if has(t, l) {
			out = append(out, move{t, 0})
		}
		if has(t, r) {
			out = append(out, move{t, 1})
		}
	}
	return out
}

func (g *state) ends() (int, int) {
	if len(g.Line) == 0 {
		return -1, -1
	}
	return g.Line[0].left(), g.Line[len(g.Line)-1].right()
}

func (g *state) myTurn(s int) error {
	if g.Res != nil {
		return kit.Errorf("the round is over")
	}
	if g.Turn != s {
		return kit.Errorf("wait for your turn")
	}
	return nil
}

func (g *state) play(s int, m move) error {
	if err := g.myTurn(s); err != nil {
		return err
	}
	if m.T < 0 || m.T >= Tiles || m.End < 0 || m.End > 1 {
		return kit.Errorf("no such tile")
	}
	k := slices.Index(g.Hands[s], m.T)
	if k < 0 {
		return kit.Errorf("that tile is not in your hand")
	}
	if !slices.Contains(g.moves(s), m) {
		if len(g.Line) == 0 {
			return kit.Errorf("the round opens with %s", label(tileA[g.Opener], tileB[g.Opener]))
		}
		return kit.Errorf("that tile does not fit there")
	}
	a, b := tileA[m.T], tileB[m.T]
	switch {
	case len(g.Line) == 0:
		g.Line = append(g.Line, placed{T: m.T})
		g.LastAt = 0
	case m.End == 0:
		l := g.Line[0].left()
		g.Line = slices.Insert(g.Line, 0, placed{T: m.T, Flip: b != l}) // its right number meets l
		g.LastAt = 0
		g.LeftN++
	default:
		r := g.Line[len(g.Line)-1].right()
		g.Line = append(g.Line, placed{T: m.T, Flip: a != r}) // its left number meets r
		g.LastAt = len(g.Line) - 1
	}
	g.Hands[s] = slices.Delete(g.Hands[s], k, k+1)
	g.LastBy = s
	if len(g.Hands[s]) == 0 {
		g.finish(s, false)
		return nil
	}
	g.pass(s)
	return nil
}

// pass gives the turn to the other seat and ends a blocked round.
func (g *state) pass(s int) {
	o := 1 - s
	g.Turn, g.Drew[o], g.Passed[o] = o, 0, false
	if len(g.Pile) == 0 && len(g.moves(0)) == 0 && len(g.moves(1)) == 0 {
		g.finish(-1, true)
	}
}

func (g *state) lack(s int) {
	l, r := g.ends()
	if l >= 0 {
		g.Lacks[s] |= 1<<l | 1<<r
	}
}

func (g *state) draw(s int) error {
	if err := g.myTurn(s); err != nil {
		return err
	}
	if len(g.moves(s)) > 0 {
		return kit.Errorf("a tile of yours fits: lay it")
	}
	if len(g.Pile) == 0 {
		return kit.Errorf("the pile is empty: pass")
	}
	t := g.Pile[len(g.Pile)-1]
	g.Pile = g.Pile[:len(g.Pile)-1]
	g.Hands[s] = append(g.Hands[s], t)
	g.Drew[s]++
	g.lack(s)
	return nil
}

func (g *state) doPass(s int) error {
	if err := g.myTurn(s); err != nil {
		return err
	}
	if len(g.moves(s)) > 0 {
		return kit.Errorf("a tile of yours fits: lay it")
	}
	if len(g.Pile) > 0 {
		return kit.Errorf("draw from the pile first")
	}
	g.Passed[s] = true
	g.lack(s)
	g.pass(s)
	return nil
}

func handPips(h []int) int {
	n := 0
	for _, t := range h {
		n += pips(t)
	}
	return n
}

// finish ends the round. winner is the seat that emptied its hand, or -1 for a blocked round: then the
// lower count of pips wins, and equal counts score nothing.
func (g *state) finish(winner int, blocked bool) {
	p := [2]int{handPips(g.Hands[0]), handPips(g.Hands[1])}
	if blocked {
		switch {
		case p[0] < p[1]:
			winner = 0
		case p[1] < p[0]:
			winner = 1
		}
	}
	r := &result{Winner: winner, Blocked: blocked}
	if winner >= 0 {
		r.Points = p[1-winner]
		g.Score[winner] += r.Points
	}
	g.Res = r
	if g.over() {
		w := 0
		if g.Score[1] > g.Score[0] {
			w = 1
		}
		g.Wins[w]++
	}
	if g.Mode == "tablet" {
		g.Next[1] = true
	}
}

func (g *state) Act(raw json.RawMessage) error { return g.ActFor(0, raw) }

func (g *state) ActFor(seat int, raw json.RawMessage) error {
	if seat < 0 || seat >= g.Seats() {
		return kit.Errorf("no such seat")
	}
	var a struct {
		Play *struct {
			T   int `json:"t"`
			End int `json:"end"`
		} `json:"play"`
		Draw bool `json:"draw"`
		Pass bool `json:"pass"`
		Next bool `json:"next"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return kit.Errorf("unknown action")
	}
	n := 0
	for _, set := range []bool{a.Play != nil, a.Draw, a.Pass, a.Next} {
		if set {
			n++
		}
	}
	if n != 1 {
		return kit.Errorf("unknown action")
	}
	switch {
	case a.Play != nil:
		return g.play(seat, move{a.Play.T, a.Play.End})
	case a.Draw:
		return g.draw(seat)
	case a.Pass:
		return g.doPass(seat)
	}
	if g.Res == nil {
		return kit.Errorf("the round is not over")
	}
	g.Next[seat] = true
	if g.Next[0] && g.Next[1] {
		if g.over() {
			g.Score, g.Round = [2]int{}, 0
		}
		g.deal()
	}
	return nil
}

// stepPause is the shortest time the tablet takes for one step, so a player sees each tile arrive.
var stepPause = 1200 * time.Millisecond

// Think: the tablet's step (lay, draw or pass), in a game against the tablet.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.Res != nil || g.Turn != 1 {
		return nil
	}
	m, ok := choose(g, 1, g.Level, kit.Rand(g.rnd.Uint64(), 5))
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
			switch {
			case ok:
				g.play(1, m)
			case len(g.Pile) > 0:
				g.draw(1)
			default:
				g.doPass(1)
			}
		}
	}
}

// stamp changes with every step of the game, so a late step of the tablet is dropped.
func (g *state) stamp() [4]int {
	return [4]int{g.Round, len(g.Line), len(g.Pile), g.Turn}
}

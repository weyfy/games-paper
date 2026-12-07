// Package chess is the chess game of the Games app: against the tablet (the Blunder engine, ./blunder) at
// eight levels, or two players on one tablet, with undo, optional clocks and a save after every move.
package chess

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"gamespaper/games/chess/blunder"
	"gamespaper/games/chess/rules"
	"gamespaper/kit"
	"gamespaper/kit/duo"
)

// Def lists the game.
func Def() kit.Def {
	return duo.Def(kit.Def{ID: "chess", Title: "Chess", Blurb: "Against the tablet at eight levels, two players, or two tablets.",
		New: newGame, Load: load}, link)
}

const maxPlies = 1200

type opts struct {
	Mode  string `json:"mode"`  // tablet | two
	Side  string `json:"side"`  // tablet mode: the player's side, w | b | random
	Level int    `json:"level"` // 1..8
	Clock int    `json:"clock"` // minutes per side; 0 = no clock
}

// saved is the save file's state. Moves are UCI; Load plays them again, so only legal games load.
type saved struct {
	Start   string   `json:"start"`
	Moves   []string `json:"moves"`
	Mode    string   `json:"mode"`
	Human   string   `json:"human"`
	Level   int      `json:"level"`
	Clock   int      `json:"clock"`
	WhiteMs int64    `json:"whiteMs"`
	BlackMs int64    `json:"blackMs"`
	Result  string   `json:"result"` // "", 1-0, 0-1, 1/2-1/2
	Reason  string   `json:"reason"` // mate, stalemate, repetition, fifty, material, resign, time, agreed
}

type game struct {
	saved
	pos       []rules.Pos // pos[i] is the position before Moves[i]; one more than Moves
	sans      []string
	keys      []string
	turnStart time.Time // when the running clock last started; zero = paused
	now       func() time.Time
	rnd       *rand.Rand
}

var clocks = []int{0, 5, 10, 15, 30, 60}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := opts{Mode: "tablet", Side: "w", Level: 3}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if o.Side == "random" {
		o.Side = []string{"w", "b"}[rnd.IntN(2)]
	}
	g := &game{saved: saved{Start: rules.StartFEN, Mode: o.Mode, Human: o.Side, Level: o.Level, Clock: o.Clock}, now: time.Now, rnd: rnd}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	g.WhiteMs = int64(o.Clock) * 60000
	g.BlackMs = g.WhiteMs
	if err := g.replay(); err != nil {
		return nil, err
	}
	g.turnStart = g.now()
	return g, nil
}

func (g *game) checkSettings() error {
	if g.Mode != "tablet" && g.Mode != "two" {
		return kit.Errorf("unknown mode")
	}
	if g.Mode == "two" {
		g.Human = ""
	} else if g.Human != "w" && g.Human != "b" {
		return kit.Errorf("unknown side")
	}
	if g.Level < 1 || g.Level > len(levels) {
		return kit.Errorf("level out of range")
	}
	if !slices.Contains(clocks, g.Clock) {
		return kit.Errorf("unknown clock")
	}
	return nil
}

func load(data []byte) (kit.Game, error) {
	g := &game{now: time.Now, rnd: kit.Rand(uint64(time.Now().UnixNano()), 7)}
	if err := kit.Decode(data, &g.saved); err != nil {
		return nil, err
	}
	if err := g.checkSettings(); err != nil {
		return nil, err
	}
	limit := int64(g.Clock) * 60000
	if g.WhiteMs < 0 || g.BlackMs < 0 || g.WhiteMs > limit || g.BlackMs > limit {
		return nil, kit.Errorf("clock out of range")
	}
	result, reason := g.Result, g.Reason
	g.Result, g.Reason = "", ""
	if err := g.replay(); err != nil {
		return nil, err
	}
	if g.Result == "" && result != "" { // an end the rules do not see: resign, time, agreed draw
		ok := map[string]bool{"resign": result != "1/2-1/2", "time": result != "1/2-1/2", "agreed": result == "1/2-1/2"}[reason]
		if !ok || (result != "1-0" && result != "0-1" && result != "1/2-1/2") {
			return nil, kit.Errorf("saved result does not fit")
		}
		g.Result, g.Reason = result, reason
	}
	return g, nil // paused until Resume
}

// replay builds every position from Start and Moves; it refuses an illegal move or a move after the end.
func (g *game) replay() error {
	if len(g.Moves) > maxPlies {
		return kit.Errorf("game too long")
	}
	p, err := rules.ParseFEN(g.Start)
	if err != nil {
		return err
	}
	moves := g.Moves
	g.Moves, g.pos, g.sans, g.keys = nil, []rules.Pos{p}, nil, []string{p.Key()}
	for _, u := range moves {
		if g.Result != "" {
			return kit.Errorf("a move after the end of the game")
		}
		if err := g.push(u); err != nil {
			return err
		}
	}
	return nil
}

func (g *game) cur() *rules.Pos { return &g.pos[len(g.pos)-1] }

// push plays one move by the rules and records the end of the game.
func (g *game) push(u string) error {
	p := g.cur()
	m, ok := p.Find(u)
	if !ok {
		return kit.Errorf("That move is not allowed.")
	}
	san := p.SAN(m)
	q := p.Play(m)
	g.Moves = append(g.Moves, u)
	g.sans = append(g.sans, san)
	g.pos = append(g.pos, q)
	g.keys = append(g.keys, q.Key())
	g.Result, g.Reason = "", ""
	switch {
	case len(q.Legal()) == 0 && q.InCheck():
		g.Result, g.Reason = map[bool]string{true: "0-1", false: "1-0"}[q.White], "mate"
	case len(q.Legal()) == 0:
		g.Result, g.Reason = "1/2-1/2", "stalemate"
	case q.Insufficient():
		g.Result, g.Reason = "1/2-1/2", "material"
	case q.Half >= 100:
		g.Result, g.Reason = "1/2-1/2", "fifty"
	default:
		n := 0
		for _, k := range g.keys {
			if k == g.keys[len(g.keys)-1] {
				n++
			}
		}
		if n >= 3 {
			g.Result, g.Reason = "1/2-1/2", "repetition"
		}
	}
	return nil
}

func (g *game) pop() {
	n := len(g.Moves) - 1
	g.Moves, g.sans, g.pos, g.keys = g.Moves[:n], g.sans[:n], g.pos[:n+1], g.keys[:n+1]
	g.Result, g.Reason = "", ""
}

// Clock. Only the side to move uses time; a paused game uses none.
func (g *game) running() bool { return g.Clock > 0 && g.Result == "" && !g.turnStart.IsZero() }

func (g *game) left(white bool) int64 {
	ms := g.BlackMs
	if white {
		ms = g.WhiteMs
	}
	if g.running() && g.cur().White == white {
		ms -= g.now().Sub(g.turnStart).Milliseconds()
	}
	return max(ms, 0)
}

// charge books the time used so far to the side to move; it ends the game when that side's time is up.
func (g *game) charge() {
	if !g.running() {
		return
	}
	white := g.cur().White
	ms := g.left(white)
	if white {
		g.WhiteMs = ms
	} else {
		g.BlackMs = ms
	}
	g.turnStart = g.now()
	if ms == 0 {
		g.Result, g.Reason = map[bool]string{true: "0-1", false: "1-0"}[white], "time"
	}
}

func (g *game) Pause() {
	g.charge()
	g.turnStart = time.Time{}
}

func (g *game) Resume() {
	if g.turnStart.IsZero() {
		g.turnStart = g.now()
	}
}

type action struct {
	Move   string `json:"move,omitempty"`
	Undo   bool   `json:"undo,omitempty"`
	Resign bool   `json:"resign,omitempty"`
	Draw   bool   `json:"draw,omitempty"`
	Flag   bool   `json:"flag,omitempty"` // the screen's clock shows 0
}

func (g *game) humanToMove() bool {
	return g.Mode == "two" || (g.cur().White == (g.Human == "w"))
}

func (g *game) Act(raw json.RawMessage) error {
	var a action
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	switch {
	case a.Move != "":
		if g.Result != "" {
			return kit.Errorf("The game is over. Undo a move or start a new game.")
		}
		if !g.humanToMove() {
			return kit.Errorf("The tablet is to move.")
		}
		g.charge()
		if g.Result != "" {
			return nil // the time ran out before the move
		}
		return g.push(a.Move)
	case a.Undo:
		return g.undo()
	case a.Resign:
		if g.Result != "" {
			return kit.Errorf("The game is over.")
		}
		g.charge()
		loser := g.cur().White
		if g.Mode == "tablet" {
			loser = g.Human == "w"
		}
		g.Result, g.Reason = map[bool]string{true: "0-1", false: "1-0"}[loser], "resign"
	case a.Draw:
		if g.Result != "" || g.Mode != "two" {
			return kit.Errorf("A draw needs two players.")
		}
		g.charge()
		g.Result, g.Reason = "1/2-1/2", "agreed"
	case a.Flag:
		g.charge()
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

func (g *game) undo() error {
	if len(g.Moves) == 0 {
		return kit.Errorf("Nothing to undo.")
	}
	if g.Mode == "two" {
		g.pop()
		return nil
	}
	// Against the tablet: back to the player's turn, at least one of the player's moves undone.
	humanWhite := g.Human == "w"
	n := len(g.Moves)
	for n > 0 {
		n--
		if g.pos[n].White == humanWhite {
			break
		}
	}
	if g.pos[n].White != humanWhite {
		return kit.Errorf("Nothing of yours to undo.")
	}
	for len(g.Moves) > n {
		g.pop()
	}
	g.Resume()
	return nil
}

func (g *game) Save() ([]byte, error) {
	g.charge()
	return json.Marshal(g.saved)
}

// Think: the tablet's move, when it is the tablet's turn.
func (g *game) Think() func(ctx context.Context) func() {
	if g.Mode != "tablet" || g.Result != "" || g.humanToMove() {
		return nil
	}
	// The engine gets the position after the last capture or pawn move and the moves since: its
	// history then holds every position that can repeat.
	i := len(g.Moves)
	for i > 0 && g.pos[i].Half > 0 {
		i--
	}
	fen, moves := g.pos[i].FEN(), slices.Clone(g.Moves[i:])
	lv, seed := levels[g.Level-1], g.rnd.Uint64()
	return func(ctx context.Context) func() {
		start := time.Now()
		u := engineMove(ctx, fen, moves, lv, seed)
		if u == "" || ctx.Err() != nil {
			return nil
		}
		// A short pause: the player sees the own move drawn before the answer.
		if d := 400*time.Millisecond - time.Since(start); d > 0 {
			select {
			case <-time.After(d):
			case <-ctx.Done():
				return nil
			}
		}
		return func() {
			g.charge()
			if g.Result == "" {
				g.push(u)
			}
		}
	}
}

// Levels. 1-4 score every move shallowly and pick at random among the moves near the best: they miss things
// on purpose. 5-8 are Blunder's own search with more depth and time. The numbers are not Elo ratings.
type level struct {
	rootDepth int8  // 1-4: depth of the scoring search
	margin    int   // 1-4: centipawns below the best that still count
	depth     uint8 // 5-8: the search's depth limit
	ms        int64 // 5-8: the search's time limit
}

var levels = []level{
	{rootDepth: 1, margin: 300},
	{rootDepth: 1, margin: 120},
	{rootDepth: 2, margin: 60},
	{rootDepth: 3, margin: 25},
	{depth: 4, ms: 1000},
	{depth: 6, ms: 1500},
	{depth: 64, ms: 2500},
	{depth: 64, ms: 5000},
}

var (
	engMu sync.Mutex
	eng   *blunder.Engine
)

func engineMove(ctx context.Context, fen string, moves []string, lv level, seed uint64) string {
	engMu.Lock()
	defer engMu.Unlock()
	if eng == nil {
		eng = blunder.New(16) // MB; the tablet has 2 GB
	}
	if err := eng.SetPosition(fen, moves); err != nil {
		return ""
	}
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			eng.Stop()
		case <-done:
		}
	}()
	if lv.rootDepth == 0 {
		u, _ := eng.Best(lv.depth, lv.ms, 0)
		return u
	}
	scores := eng.RootScores(lv.rootDepth)
	if len(scores) == 0 {
		return ""
	}
	sort.SliceStable(scores, func(i, j int) bool { return scores[i].Score > scores[j].Score })
	var near []string
	for _, s := range scores {
		if s.Score >= scores[0].Score-lv.margin {
			near = append(near, s.Move)
		}
	}
	return near[rand.New(rand.NewPCG(seed, 1)).IntN(len(near))]
}

// The view: what the screen draws.
type view struct {
	Board    [64]string          `json:"board"` // a1 first; "P" white pawn, "n" black knight, "" empty
	White    bool                `json:"white"` // white to move
	Mode     string              `json:"mode"`
	Human    string              `json:"human"`
	Level    int                 `json:"level"`
	Legal    map[string][]string `json:"legal"` // from square -> target squares
	Promo    []string            `json:"promo"` // "e7e8": these moves ask for a piece
	Last     []string            `json:"last"`  // the last move's two squares
	Check    string              `json:"check"` // the square of a king in check
	Moves    []string            `json:"moves"` // SAN
	Result   string              `json:"result"`
	Status   string              `json:"status"`
	Clock    int                 `json:"clock"`
	WhiteMs  int64               `json:"whiteMs"`
	BlackMs  int64               `json:"blackMs"`
	Running  string              `json:"running"`  // w | b | ""
	TakenW   string              `json:"takenW"`   // white pieces that are off the board
	TakenB   string              `json:"takenB"`   // black pieces that are off the board
	Material int                 `json:"material"` // white minus black, in pawns
	CanUndo  bool                `json:"canUndo"`
}

var reasons = map[string]string{"mate": "Checkmate", "stalemate": "Stalemate", "repetition": "Draw: the same position three times",
	"fifty": "Draw: fifty moves without a capture or pawn move", "material": "Draw: nobody can mate",
	"resign": "Resigned", "time": "Time is up", "agreed": "Draw agreed"}

func (g *game) View() any {
	p := g.cur()
	v := view{White: p.White, Mode: g.Mode, Human: g.Human, Level: g.Level, Legal: map[string][]string{},
		Moves: g.sans, Result: g.Result, Clock: g.Clock, Promo: []string{}, Last: []string{}}
	if v.Moves == nil {
		v.Moves = []string{}
	}
	for s := range p.B {
		v.Board[s] = rules.Letter(p.B[s])
	}
	if g.Result == "" && g.humanToMove() {
		for _, m := range p.Legal() {
			f, t := rules.SquareName(m.From), rules.SquareName(m.To)
			if m.Promo != 0 {
				if m.Promo != rules.Queen {
					continue
				}
				v.Promo = append(v.Promo, f+t)
			}
			v.Legal[f] = append(v.Legal[f], t)
		}
	}
	if n := len(g.Moves); n > 0 {
		v.Last = []string{g.Moves[n-1][:2], g.Moves[n-1][2:4]}
	}
	if p.InCheck() {
		v.Check = rules.SquareName(p.KingSq(p.White))
	}
	side := map[bool]string{true: "White", false: "Black"}
	switch {
	case g.Result == "1/2-1/2":
		v.Status = reasons[g.Reason]
	case g.Result != "":
		v.Status = reasons[g.Reason] + ". " + side[g.Result == "1-0"] + " wins."
	case g.Mode == "tablet" && !g.humanToMove():
		v.Status = "The tablet thinks."
	case g.Mode == "tablet":
		v.Status = "Your move."
		if p.InCheck() {
			v.Status = "Check. Your move."
		}
	default:
		v.Status = side[p.White] + " to move."
		if p.InCheck() {
			v.Status = "Check. " + v.Status
		}
	}
	if g.Clock > 0 {
		v.WhiteMs, v.BlackMs = g.left(true), g.left(false)
		if g.running() {
			v.Running = map[bool]string{true: "w", false: "b"}[p.White]
		}
	}
	// Taken pieces: the start set minus what is on the board (promotions can make this uneven; never negative).
	count := map[int8]int{}
	for _, x := range p.B {
		count[x]++
	}
	full := map[int8]int{rules.Pawn: 8, rules.Knight: 2, rules.Bishop: 2, rules.Rook: 2, rules.Queen: 1}
	value := map[int8]int{rules.Pawn: 1, rules.Knight: 3, rules.Bishop: 3, rules.Rook: 5, rules.Queen: 9}
	var tw, tb strings.Builder
	for _, k := range []int8{rules.Queen, rules.Rook, rules.Bishop, rules.Knight, rules.Pawn} {
		for i := count[k]; i < full[k]; i++ {
			tw.WriteString(rules.Letter(k))
		}
		for i := count[-k]; i < full[k]; i++ {
			tb.WriteString(rules.Letter(-k))
		}
		v.Material += (count[k] - count[-k]) * value[k]
	}
	v.TakenW, v.TakenB = tw.String(), tb.String()
	v.CanUndo = len(g.Moves) > 0 && (g.Mode == "two" || slices.ContainsFunc(g.pos[:len(g.Moves)], func(q rules.Pos) bool { return q.White == (g.Human == "w") }))
	return v
}

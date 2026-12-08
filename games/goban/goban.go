// Package goban is Go on a 9x9 or 13x13 board: two players on one tablet or on two tablets, or one player against
// the tablet on 9x9 (ai.go, three levels). Rules: a stone or group without liberties is captured; suicide is not
// allowed; a move may not repeat an earlier position (positional superko). Two passes in a row start the count:
// the players mark dead groups (against the tablet, the tablet marks them first), then area scoring (stones plus
// surrounded points) with komi 6.5 for white decides.
package goban

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/duo"
)

// Def lists the game.
func Def() kit.Def {
	return duo.Def(kit.Def{ID: "goban", Title: "Go", Blurb: "Go on a small board. Against the tablet, a friend or two tablets.", New: newGame, Load: load,
		Ways: []string{kit.WayTablet, kit.WayTwo}}, link)
}

const (
	pass   = -1
	komi   = 6.5
	tablet = "tablet" // State.Mode against the tablet; "" is two players
	levels = 3
)

type state struct {
	// Against the tablet: Mode "tablet", the level 1 to 3 and the player's colour (1 black, 2 white). Two players
	// leave all three empty, so their saves and views are the same as before the tablet could play.
	Mode     string `json:"mode,omitempty"`
	Level    int    `json:"level,omitempty"`
	Human    int    `json:"human,omitempty"`
	Size     int    `json:"size"`
	Moves    []int  `json:"moves"` // a point (row*size+col) or -1 for a pass
	Dead     []int  `json:"dead"`  // in the count: points of stones marked dead
	Phase    string `json:"phase"` // "play", "count" or "over"
	Resigned int    `json:"resigned"`
	// A game on two devices (kit/duo, duo.go): the count needs both players. Counter is the side that marks
	// now (1 or 2); Agree is the side that tapped Done and waits for the other's Done. Both 0 outside the count.
	Linked  bool `json:"linked,omitempty"`
	Counter int  `json:"counter,omitempty"`
	Agree   int  `json:"agree,omitempty"`
	// Derived by replaying Moves.
	b     []int8
	caps  [3]int // stones each player has captured
	seen  map[string]bool
	turn  int8
	trail [][]int8 // the board before each move, for undo
	rnd   *rand.Rand
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := struct {
		Mode   string `json:"mode"` // "tablet", or none for two players
		Level  int    `json:"level"`
		Human  int    `json:"human"`
		Size   int    `json:"size"`
		Linked bool   `json:"linked"`
	}{Size: 9}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	if o.Size != 9 && o.Size != 13 {
		return nil, kit.Errorf("the board is 9 or 13 points wide")
	}
	g := &state{Size: o.Size, Phase: "play", Linked: o.Linked}
	switch o.Mode {
	case tablet:
		g.Mode, g.Level, g.Human = tablet, o.Level, o.Human
		if g.Level == 0 {
			g.Level = 2
		}
		if g.Human == 0 {
			g.Human = 1
		}
	case "":
		if o.Level != 0 || o.Human != 0 {
			return nil, kit.Errorf("bad settings")
		}
	default:
		return nil, kit.Errorf("bad settings")
	}
	if err := g.checkMode(); err != nil {
		return nil, err
	}
	if rnd == nil {
		rnd = kit.Rand(1, 2)
	}
	g.rnd = rnd
	g.replay(nil)
	return g, nil
}

// checkMode: the tablet plays 9x9 only, on one tablet, at levels 1 to 3, either colour.
func (g *state) checkMode() error {
	switch g.Mode {
	case "":
		if g.Level != 0 || g.Human != 0 {
			return kit.Errorf("bad settings")
		}
	case tablet:
		if g.Size != bs {
			return kit.Errorf("the tablet plays on 9 x 9 only")
		}
		if g.Linked || g.Level < 1 || g.Level > levels || (g.Human != 1 && g.Human != 2) {
			return kit.Errorf("bad settings")
		}
	default:
		return kit.Errorf("bad settings")
	}
	return nil
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if (g.Size != 9 && g.Size != 13) || len(g.Moves) > 4*g.Size*g.Size || (g.Phase != "play" && g.Phase != "count" && g.Phase != "over") ||
		g.Resigned < 0 || g.Resigned > 2 || len(g.Dead) > g.Size*g.Size {
		return nil, kit.Errorf("bad file")
	}
	if err := g.checkMode(); err != nil {
		return nil, err
	}
	if err := g.replay(g.Moves); err != nil {
		return nil, err
	}
	passed := g.twoPasses()
	if (g.Phase == "play" && (passed || g.Resigned != 0)) || (g.Phase == "count" && !passed) || (g.Phase == "over" && !passed && g.Resigned == 0) {
		return nil, kit.Errorf("the phase does not fit the moves")
	}
	if g.Resigned != 0 && g.Phase != "over" {
		return nil, kit.Errorf("bad resign")
	}
	if g.Linked && g.Phase == "count" {
		if (g.Counter != 1 && g.Counter != 2) || (g.Agree != 0 && g.Agree != 3-g.Counter) {
			return nil, kit.Errorf("bad count turn")
		}
	} else if g.Counter != 0 || g.Agree != 0 {
		return nil, kit.Errorf("bad count turn")
	}
	seen := map[int]bool{}
	for _, p := range g.Dead {
		if p < 0 || p >= len(g.b) || g.b[p] == 0 || seen[p] || g.Phase == "play" {
			return nil, kit.Errorf("bad dead mark")
		}
		seen[p] = true
	}
	if g.Dead == nil {
		g.Dead = []int{}
	}
	g.rnd = kit.Rand(uint64(len(g.Moves)), uint64(time.Now().UnixNano()))
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// replay rebuilds the board from moves and checks each one.
func (g *state) replay(moves []int) error {
	n := g.Size * g.Size
	g.b, g.caps, g.turn, g.trail = make([]int8, n), [3]int{}, 1, nil
	g.seen = map[string]bool{string(byteBoard(g.b)): true}
	g.Moves = []int{}
	for _, m := range moves {
		if err := g.play(m); err != nil {
			return err
		}
	}
	if g.Dead == nil {
		g.Dead = []int{}
	}
	return nil
}

func byteBoard(b []int8) []byte {
	out := make([]byte, len(b))
	for i, v := range b {
		out[i] = byte(v)
	}
	return out
}

func (g *state) neighbours(p int) []int {
	n, r, c := g.Size, p/g.Size, p%g.Size
	out := make([]int, 0, 4)
	if r > 0 {
		out = append(out, p-n)
	}
	if r < n-1 {
		out = append(out, p+n)
	}
	if c > 0 {
		out = append(out, p-1)
	}
	if c < n-1 {
		out = append(out, p+1)
	}
	return out
}

// group returns the stones of the group at p and its number of liberties.
func group(g *state, b []int8, p int) ([]int, int) {
	col := b[p]
	stones, libs := []int{p}, map[int]bool{}
	seen := map[int]bool{p: true}
	for i := 0; i < len(stones); i++ {
		for _, q := range g.neighbours(stones[i]) {
			switch {
			case b[q] == 0:
				libs[q] = true
			case b[q] == col && !seen[q]:
				seen[q] = true
				stones = append(stones, q)
			}
		}
	}
	return stones, len(libs)
}

// try returns the board after a stone of the side to move at m and the stones it takes, or why it is not legal.
func (g *state) try(m int) ([]int8, int, error) {
	if m < 0 || m >= len(g.b) {
		return nil, 0, kit.Errorf("not a point of the board")
	}
	if g.b[m] != 0 {
		return nil, 0, kit.Errorf("this point is taken")
	}
	b := append([]int8(nil), g.b...)
	b[m] = g.turn
	taken := 0
	for _, q := range g.neighbours(m) {
		if b[q] == 3-g.turn {
			if stones, libs := group(g, b, q); libs == 0 {
				for _, s := range stones {
					b[s] = 0
				}
				taken += len(stones)
			}
		}
	}
	if _, libs := group(g, b, m); libs == 0 {
		return nil, 0, kit.Errorf("suicide is not allowed")
	}
	if g.seen[string(byteBoard(b))] {
		return nil, 0, kit.Errorf("this would repeat an earlier position (ko)")
	}
	return b, taken, nil
}

// legalAt: the side to move may place a stone at m.
func (g *state) legalAt(m int) bool {
	_, _, err := g.try(m)
	return err == nil
}

// snap copies what the tablet's search reads, so the search can run while the game goes on.
func (g *state) snap() *state {
	s := &state{Size: g.Size, Moves: append([]int{}, g.Moves...), b: append([]int8(nil), g.b...), turn: g.turn,
		seen: make(map[string]bool, len(g.seen))}
	for k := range g.seen {
		s.seen[k] = true
	}
	return s
}

// play applies one move for the player to move, or returns why it is not legal.
func (g *state) play(m int) error {
	if g.twoPasses() {
		return kit.Errorf("both players passed")
	}
	before := append([]int8(nil), g.b...)
	if m != pass {
		b, taken, err := g.try(m)
		if err != nil {
			return err
		}
		g.seen[string(byteBoard(b))] = true
		g.b = b
		g.caps[g.turn] += taken
	}
	g.trail = append(g.trail, before)
	g.Moves = append(g.Moves, m)
	g.turn = 3 - g.turn
	return nil
}

func (g *state) twoPasses() bool {
	n := len(g.Moves)
	return n >= 2 && g.Moves[n-1] == pass && g.Moves[n-2] == pass
}

// mover is the side that acts now: in the count of a game on two devices the counter, else the side to play.
func (g *state) mover() int {
	if g.Linked && g.Phase == "count" {
		return g.Counter
	}
	return int(g.turn)
}

// humanToMove: two players always; against the tablet, the player's own turn.
func (g *state) humanToMove() bool { return g.Mode != tablet || int(g.turn) == g.Human }

// back undoes moves: one, and against the tablet on to the player's turn.
func (g *state) back() error {
	g.Phase, g.Dead, g.Counter, g.Agree = "play", []int{}, 0, 0
	moves := g.Moves[:len(g.Moves)-1]
	for g.Mode == tablet && len(moves) > 0 && (len(moves)%2 == 0) != (g.Human == 1) {
		moves = moves[:len(moves)-1]
	}
	return g.replay(moves)
}

// canUndo: there is a move to take back; against the tablet, one of the player's own.
func (g *state) canUndo() bool {
	if g.Resigned != 0 {
		return false
	}
	if g.Mode == tablet {
		return len(g.Moves) >= g.Human
	}
	return len(g.Moves) > 0
}

// passTurn passes for the side to move; the second pass in a row starts the count. Against the tablet, the
// tablet marks the stones it thinks dead (dead, or its own guess when nil).
func (g *state) passTurn(dead []int) {
	g.play(pass)
	if !g.twoPasses() {
		return
	}
	g.Phase = "count"
	if g.Linked {
		g.Counter = int(g.turn) // the player who passed first marks first
	}
	if g.Mode == tablet {
		if dead == nil {
			dead = g.guessDead()
		}
		g.Dead = dead
	}
}

func (g *state) Act(raw json.RawMessage) error {
	var a struct {
		Play   *int `json:"play"`
		Pass   bool `json:"pass"`
		Undo   bool `json:"undo"`
		Resign bool `json:"resign"`
		Mark   *int `json:"mark"` // in the count: a stone whose group turns dead or alive
		Done   bool `json:"done"` // end the count
		Resume bool `json:"resume"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	if !a.Undo && g.Phase == "play" && !g.humanToMove() {
		return kit.Errorf("wait for the tablet")
	}
	switch {
	case a.Undo:
		if !g.canUndo() {
			return kit.Errorf("nothing to undo")
		}
		return g.back()
	case g.Phase == "over":
		return kit.Errorf("the game is over")
	case a.Resign:
		g.Resigned, g.Phase, g.Counter, g.Agree = g.mover(), "over", 0, 0
		if g.Mode == tablet {
			g.Resigned = g.Human
		}
	case a.Mark != nil:
		p := *a.Mark
		if g.Phase != "count" {
			return kit.Errorf("mark dead stones after two passes")
		}
		if p < 0 || p >= len(g.b) || g.b[p] == 0 {
			return kit.Errorf("tap a stone")
		}
		stones, _ := group(g, g.b, p)
		dead := map[int]bool{}
		for _, d := range g.Dead {
			dead[d] = true
		}
		was := dead[p]
		for _, s := range stones {
			dead[s] = !was
		}
		g.Dead = []int{}
		for i := range g.b {
			if dead[i] {
				g.Dead = append(g.Dead, i)
			}
		}
		g.Agree = 0 // a changed count needs the other player's Done again
	case a.Done:
		if g.Phase != "count" {
			return kit.Errorf("count after two passes")
		}
		if g.Linked && g.Agree == 0 {
			// On two devices the first Done offers this count; the other player's Done accepts it.
			g.Agree, g.Counter = g.Counter, 3-g.Counter
			return nil
		}
		g.Phase, g.Counter, g.Agree = "over", 0, 0
	case a.Resume:
		// Back to play from the count: undo the last pass (against the tablet, on to the player's turn).
		if g.Phase != "count" {
			return kit.Errorf("the game is not in the count")
		}
		return g.back()
	case g.Phase != "play":
		return kit.Errorf("mark dead stones, then tap Done")
	case a.Pass:
		g.passTurn(nil)
	case a.Play != nil:
		return g.play(*a.Play)
	default:
		return kit.Errorf("unknown action")
	}
	return nil
}

// count returns the area of each player (stones plus surrounded points) and the owner of each empty or dead point.
func (g *state) count() (area [3]int, owner []int8) {
	b := append([]int8(nil), g.b...)
	for _, d := range g.Dead {
		b[d] = 0
	}
	owner = make([]int8, len(b))
	seen := make([]bool, len(b))
	for p := range b {
		if b[p] != 0 {
			area[b[p]]++
			owner[p] = b[p]
			continue
		}
		if seen[p] {
			continue
		}
		region, borders := []int{p}, [3]bool{}
		seen[p] = true
		for i := 0; i < len(region); i++ {
			for _, q := range g.neighbours(region[i]) {
				if b[q] != 0 {
					borders[b[q]] = true
				} else if !seen[q] {
					seen[q] = true
					region = append(region, q)
				}
			}
		}
		var who int8
		if borders[1] && !borders[2] {
			who = 1
		} else if borders[2] && !borders[1] {
			who = 2
		}
		for _, q := range region {
			owner[q] = who
		}
		area[who] += len(region)
	}
	return area, owner
}

type view struct {
	Size     int     `json:"size"`
	Cells    []int8  `json:"cells"`
	Turn     int8    `json:"turn"`
	Last     int     `json:"last"` // the last stone, or -1
	Caps     [3]int  `json:"caps"`
	Phase    string  `json:"phase"`
	Dead     []int   `json:"dead"`
	Owner    []int8  `json:"owner"` // in the count and after: who holds each point
	Black    float64 `json:"black"`
	White    float64 `json:"white"`
	CanUndo  bool    `json:"canUndo"`
	Status   string  `json:"status"`
	Passes   int     `json:"passes"`
	Resigned int     `json:"resigned"`
	Counter  int     `json:"counter"`         // on two devices, in the count: the side that marks now
	Agree    int     `json:"agree"`           // on two devices, in the count: the side that tapped Done
	Mode     string  `json:"mode,omitempty"`  // "tablet" against the tablet
	Level    int     `json:"level,omitempty"` // against the tablet
	Human    int     `json:"human,omitempty"` // against the tablet: the player's colour
}

func (g *state) View() any {
	v := view{Size: g.Size, Cells: g.b, Turn: g.turn, Last: -1, Caps: g.caps, Phase: g.Phase, Dead: g.Dead,
		Owner: []int8{}, CanUndo: g.canUndo(), Resigned: g.Resigned, Counter: g.Counter, Agree: g.Agree,
		Mode: g.Mode, Level: g.Level, Human: g.Human}
	if n := len(g.Moves); n > 0 {
		v.Last = g.Moves[n-1]
		if g.Moves[n-1] == pass {
			v.Passes = 1
		}
	}
	name := [3]string{"", "Black", "White"}
	if g.Phase != "play" && g.Resigned == 0 {
		area, owner := g.count()
		v.Owner = owner
		v.Black, v.White = float64(area[1]), float64(area[2])+komi
	}
	if g.Mode == tablet {
		v.Status = g.tabletStatus(v)
		return v
	}
	switch {
	case g.Resigned != 0:
		v.Status = name[g.Resigned] + " resigned. " + name[3-g.Resigned] + " wins."
	case g.Phase == "count" && g.Agree != 0:
		v.Status = fmt.Sprintf("%s tapped Done. %s: Done to agree, or tap a group. Black %g, White %g (komi %g).",
			name[g.Agree], name[g.Counter], v.Black, v.White, komi)
	case g.Phase == "count" && g.Linked:
		v.Status = fmt.Sprintf("%s taps dead groups, then Done. Black %g, White %g (komi %g).", name[g.Counter], v.Black, v.White, komi)
	case g.Phase == "count":
		v.Status = fmt.Sprintf("Tap dead groups, then Done. Black %g, White %g (komi %g).", v.Black, v.White, komi)
	case g.Phase == "over" && v.Black > v.White:
		v.Status = fmt.Sprintf("Black wins by %g: %g to %g.", v.Black-v.White, v.Black, v.White)
	case g.Phase == "over":
		v.Status = fmt.Sprintf("White wins by %g: %g to %g.", v.White-v.Black, v.White, v.Black)
	case v.Passes == 1:
		v.Status = name[3-g.turn] + " passed. " + name[g.turn] + " to play."
	default:
		v.Status = name[g.turn] + " to play."
	}
	return v
}

// tabletStatus: the bar's line against the tablet.
func (g *state) tabletStatus(v view) string {
	me, it := float64(v.Black), float64(v.White)
	if g.Human == 2 {
		me, it = it, me
	}
	switch {
	case g.Resigned != 0:
		return "You resigned. The tablet wins."
	case g.Phase == "count":
		return fmt.Sprintf("The tablet marked the stones it thinks dead. Tap a group to change that, then Done. You %g, the tablet %g.", me, it)
	case g.Phase == "over" && me > it:
		return fmt.Sprintf("You win by %g: %g to %g.", me-it, me, it)
	case g.Phase == "over":
		return fmt.Sprintf("The tablet wins by %g: %g to %g.", it-me, it, me)
	case !g.humanToMove():
		return "The tablet thinks."
	case v.Passes == 1 && len(g.Moves) > 0:
		return "The tablet passed. Pass too to end the game and count, or play on."
	}
	return "Your turn."
}

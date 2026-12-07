// Package table holds what the table games share: the players round the tablet (side, colour and sign, a person
// or the tablet), the dice setting and the pause of a tablet player. The tablet lies flat on the table; each
// player sits at one side of it. The screen draws each player's things at that player's side.
package table

import (
	"context"
	"math/rand/v2"
	"time"

	"gamespaper/kit"
)

// Sides of the tablet as the upright screen shows them, in the order of play round the table.
var Sides = []string{"near", "left", "far", "right"}

// Colours is the number of player colours. Each colour has its own sign (shell/Theme.qml, seatSign).
const Colours = 6

// Levels is the number of levels of a tablet player.
const Levels = 3

// Dice settings: the players roll real dice and tap the number, or the tablet rolls.
const (
	DiceReal   = "real"
	DiceTablet = "tablet"
)

// Player is one seat at the table.
type Player struct {
	Side   string `json:"side"`   // near, left, far, right
	Colour int    `json:"colour"` // 0..Colours-1: colour and sign
	Tablet bool   `json:"tablet"` // the tablet plays this seat
	Level  int    `json:"level"`  // 1..Levels for a tablet seat; 0 for a person
}

// Rules say which tables a game allows.
type Rules struct {
	Min, Max int
	OneSide  bool // at most one player per side (a board with a start at each side)
	PerSide  int  // at most this many players per side (0: two)
}

// SideIndex is the place of a side in Sides, or -1.
func SideIndex(s string) int {
	for i, x := range Sides {
		if x == s {
			return i
		}
	}
	return -1
}

// Check tests a list of players against the rules: count, sides, colours, levels.
func (r Rules) Check(ps []Player) error {
	if len(ps) < r.Min || len(ps) > r.Max {
		return kit.Errorf("this game needs %d to %d players", r.Min, r.Max)
	}
	per := r.PerSide
	if per == 0 {
		per = 2
	}
	if r.OneSide {
		per = 1
	}
	sides := map[string]int{}
	colours := map[int]bool{}
	for _, p := range ps {
		if SideIndex(p.Side) < 0 {
			return kit.Errorf("bad side")
		}
		sides[p.Side]++
		if sides[p.Side] > per {
			if per == 1 {
				return kit.Errorf("two players sit at one side")
			}
			return kit.Errorf("too many players at one side")
		}
		if p.Colour < 0 || p.Colour >= Colours || colours[p.Colour] {
			return kit.Errorf("each player needs a colour of their own")
		}
		colours[p.Colour] = true
		if p.Tablet && (p.Level < 1 || p.Level > Levels) || !p.Tablet && p.Level != 0 {
			return kit.Errorf("bad level")
		}
	}
	return nil
}

// Defaults gives n people round the table: two face each other, three and four take the free sides.
func Defaults(n int) []Player {
	order := []string{"near", "far", "left", "right", "near", "far"}
	if n == 3 {
		order = []string{"near", "left", "far"}
	}
	ps := make([]Player, n)
	for i := range ps {
		ps[i] = Player{Side: order[i%len(order)]}
	}
	ps = Ordered(ps)
	for i := range ps {
		ps[i].Colour = i
	}
	return ps
}

// Seats gives the decoded players, or the defaults when the options held no list. Call it after decoding, never
// pre-fill the options with Defaults: Go's decoder reuses the elements of a pre-filled list and keeps every field
// the JSON leaves out, so a seat sent as {"colour":1} would keep the side, tablet and level of a default seat
// (found in Harbour market; helper/seats_test.go checks every game with seats).
func Seats(decoded, defaults []Player) []Player {
	if decoded == nil {
		return defaults
	}
	return decoded
}

// Ordered sorts players into the order of play round the table: near, left, far, right (stable).
func Ordered(ps []Player) []Player {
	out := make([]Player, 0, len(ps))
	for _, s := range Sides {
		for _, p := range ps {
			if p.Side == s {
				out = append(out, p)
			}
		}
	}
	return out
}

// CheckDice tests the dice setting.
func CheckDice(s string) error {
	if s != DiceReal && s != DiceTablet {
		return kit.Errorf("bad dice setting")
	}
	return nil
}

// Pause is how long a tablet player waits before it acts, so the people at the table can follow. Tests set 0.
var Pause = 2500 * time.Millisecond

// Wait waits for Pause; it returns false when ctx ends first.
func Wait(ctx context.Context) bool {
	if Pause <= 0 {
		return ctx.Err() == nil
	}
	select {
	case <-time.After(Pause):
		return true
	case <-ctx.Done():
		return false
	}
}

// Roll rolls one die.
func Roll(rnd *rand.Rand) int { return rnd.IntN(6) + 1 }

// Name is the token of player i in a status text; the screen puts in the player's colour or sign name.
func Name(i int) string { return "{" + string(rune('0'+i)) + "}" }

// Reseed gives a loaded game a new random source.
func Reseed(n int) *rand.Rand { return kit.Rand(uint64(n), uint64(time.Now().UnixNano())) }

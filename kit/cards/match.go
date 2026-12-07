package cards

import (
	"context"
	"encoding/json"
	"errors"
	mrand "math/rand/v2"
	"time"

	"gamespaper/kit"
)

// The ways to play a card game.
const (
	Tablet = "tablet" // against the tablet: seat 1 is the tablet's player
	Linked = "linked" // two devices through the game room: seat 0 and seat 1
	Same   = "same"   // two people on one tablet (only a game without a secret on the screen)
)

// MaxWins caps a stored score (a hostile save).
const MaxWins = 1_000_000

// Match is the part every card game shares: the way to play, the tablet's level and the score of the
// finished deals. Embed it in a game's state; its fields join the game's JSON.
type Match struct {
	Mode  string  `json:"mode"`
	Level int     `json:"level"` // 1..Levels, the tablet's level
	Wins  [2]int  `json:"wins"`  // points or deals won before this deal
	Moves int     `json:"moves"` // actions in this deal; the tablet's move applies only if this did not change
	Again [2]bool `json:"again"` // a seat asked for the next deal
}

// Options are the new-game options every card game reads: embed them in the game's own options struct.
type Options struct {
	Mode  string `json:"mode"`
	Level int    `json:"level"`
}

// Defaults: against the tablet, level 2.
func Defaults() Options { return Options{Mode: Tablet, Level: 2} }

// Check tests the settings; same tells whether the game allows two people on one tablet.
func (m *Match) Check(levels int, same bool) error {
	ok := m.Mode == Tablet || m.Mode == Linked || (same && m.Mode == Same)
	if !ok || m.Level < 1 || m.Level > levels {
		return errors.New("bad settings")
	}
	if m.Wins[0] < 0 || m.Wins[1] < 0 || m.Wins[0] > MaxWins || m.Wins[1] > MaxWins || m.Moves < 0 || m.Moves > 100_000 {
		return errors.New("bad score")
	}
	return nil
}

// Seats: 2 in a linked game, else 1 (the tablet plays seat 1, or both people share seat 0's screen).
func (m *Match) Seats() int {
	if m.Mode == Linked {
		return 2
	}
	return 1
}

// Rand is the random source of a new game: Secure in a linked game (the room deals), else rnd.
func (m *Match) Rand(rnd *mrand.Rand) *mrand.Rand {
	if m.Mode == Linked || rnd == nil {
		return Secure()
	}
	return rnd
}

// Reseed gives a loaded game a fresh random source.
func Reseed() *mrand.Rand { a, b := Seed(); return kit.Rand(a, b) }

// Seat checks a seat number for ActFor.
func (m *Match) Seat(seat int) error {
	if seat < 0 || seat >= m.Seats() {
		return errors.New("no such seat")
	}
	return nil
}

// TheyName is how a seat's view names the other player.
func (m *Match) TheyName() string {
	if m.Mode == Tablet {
		return "The tablet"
	}
	return "They"
}

// Pause is the tablet's short wait before its card shows, so a player sees each card arrive.
var Pause = 900 * time.Millisecond

// Wait sleeps for d unless ctx ends first; false when it ended.
func Wait(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-ctx.Done():
		return false
	}
}

// TabletMove makes the job of kit.Thinker for a game against the tablet: pick is quick and runs under the
// helper's lock; apply runs later if the game did not change in the meantime (m.Moves is the same).
func TabletMove(m *Match, apply func()) func(ctx context.Context) func() {
	n := m.Moves
	return func(ctx context.Context) func() {
		if !Wait(ctx, Pause) {
			return nil
		}
		return func() {
			if m.Moves == n {
				apply()
			}
		}
	}
}

// One tells whether exactly one of the flags is set (an action names one thing).
func One(flags ...bool) bool {
	n := 0
	for _, f := range flags {
		if f {
			n++
		}
	}
	return n == 1
}

// Outcome is kit.Ender for a card game, read from seat 0's view (its Common part): the deal is over, and the
// seat that won it, or -1 for a draw. A deal is a round of the evening; Again asks through the lobby.
func Outcome(view any) (bool, int) {
	b, err := json.Marshal(view)
	if err != nil {
		return false, -1
	}
	var c struct {
		Phase  string `json:"phase"`
		Result string `json:"result"`
	}
	if json.Unmarshal(b, &c) != nil || c.Phase != "over" {
		return false, -1
	}
	switch c.Result {
	case "win":
		return true, 0
	case "loss":
		return true, 1
	}
	return true, -1
}

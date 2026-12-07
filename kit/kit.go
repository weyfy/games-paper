// Package kit is the contract between the helper and each game. A game is one Go package under games/<id>
// with a Def() function; build.sh lists the packages named in games.list in helper/registry_gen.go.
package kit

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"time"
)

// MaxSave is the largest save file a game may write or read (bytes).
const MaxSave = 1 << 20

// Game is one running game. The helper calls it under one lock: a game needs no locks of its own.
type Game interface {
	// View is what the screen draws: any value that encodes to JSON.
	View() any
	// Act applies one action of the player. An error leaves the game unchanged and shows as a notice.
	Act(act json.RawMessage) error
	// Save returns the state as JSON. Load of the same bytes must give the same game.
	Save() ([]byte, error)
}

// Thinker is a game in which the tablet plays a side or computes something slow.
// Think returns nil when nothing is to do. Else the helper runs job outside the lock;
// job returns a function that the helper runs under the lock to apply the result.
// The helper drops the result when the game changed in the meantime (an undo, a new game).
type Thinker interface {
	Think() (job func(ctx context.Context) (apply func()))
}

// Clocked is a game with a running clock. The helper calls Pause when the player leaves the game
// and Resume when the game opens; a loaded game starts paused.
type Clocked interface {
	Pause()
	Resume()
}

// Def describes one game for the list.
type Def struct {
	ID    string // the folder name under games/ and the line in games.list
	Title string // the name in the list
	Blurb string // one short line under the name
	// New starts a game. opts is the JSON the screen sent ("{}" for the defaults).
	New func(opts json.RawMessage, rnd *rand.Rand) (Game, error)
	// Load rebuilds a game from Save's bytes. The bytes come from a file: treat them as hostile.
	Load func(data []byte) (Game, error)
	// CheckView, for a game that can be played on two devices (link/): it checks one view that came from the
	// game room before the screen gets it. A game without it can not be linked.
	CheckView func(view json.RawMessage) error
	// Ways says who can play the game, in the order of the "Who plays?" cards: WayTablet (against the
	// tablet), WayTwo (two people at one tablet), WayTablets (two tablets; needs CheckView and kit.Seated).
	// A game without Ways has its own sheet and no "Who plays?" row (puzzles, tools).
	Ways []string
}

// The ways to play a game (Def.Ways). The shell shows them as "Against the tablet", "Two people, one tablet",
// "Two tablets" (docs/play-together.md, section 1).
const (
	WayTablet  = "tablet"
	WayTwo     = "two"
	WayTablets = "tablets"
)

// Starter is a game for two devices that decides itself which seat moves first (Sea battle draws it). The room
// then seats the device that is to start on that seat. A game without it starts with seat 0.
type Starter interface {
	FirstSeat() int
}

// Ender tells whether a round is over and who won it (-1: a draw). The room counts the rounds of the evening
// per pair of names and game; it counts a round once, when over turns true.
type Ender interface {
	Outcome() (over bool, winner int)
}

// Lead is the seat with more points of two, or -1 when they are equal: the winner for an Ender.
func Lead(a, b int) int {
	switch {
	case a > b:
		return 0
	case b > a:
		return 1
	}
	return -1
}

// Decode reads JSON into v strictly: unknown fields, trailing data and oversized input are errors.
func Decode(data []byte, v any) error {
	if len(data) > MaxSave {
		return errors.New("data too large")
	}
	if len(bytes.TrimSpace(data)) == 0 {
		data = []byte("{}")
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return err
	}
	if d.More() {
		return errors.New("trailing data")
	}
	return nil
}

// Errorf makes a short error for the player's notice line.
func Errorf(format string, args ...any) error { return fmt.Errorf(format, args...) }

// Rand returns a random source seeded from two numbers (tests use fixed seeds).
func Rand(a, b uint64) *rand.Rand { return rand.New(rand.NewPCG(a, b)) }

// Seated is a game that more than one device plays: a game room (room/) gives each seat only its own view
// and takes each seat's actions. Seat 0 is the player who made the game. On a single tablet the helper uses
// View and Act, which are ViewFor(0) and ActFor(0, ...).
type Seated interface {
	Game
	// Seats is the number of players who join from a device: 1 when the tablet (or the room) plays the
	// other side, 2 for two devices, up to 6 (link.MaxSeats) for a game of more players (see Crowd).
	Seats() int
	// ViewFor is what seat sees. It never holds what the other seat hides (a hidden fleet, a hand of cards).
	ViewFor(seat int) any
	// ActFor applies one action of seat. A seat acts only for itself.
	ActFor(seat int, act json.RawMessage) error
}

// Gone is the away time the room gives Crowd.Absent for a seat whose player left the table for good.
const Gone = time.Duration(math.MaxInt64)

// Crowd is a seated game for more than two devices (Poker). Two-seat games do not have it, and the room
// treats them as before. The room asks it only while it handles a request: it keeps no timer for it.
type Crowd interface {
	Seated
	// Open tells whether seats may still be taken. Once it is false, the room closes the table's code; a seat
	// that nobody took stays empty (its peer word is "left").
	Open() bool
	// Absent is called on a request of another seat for each taken seat whose device holds no request: away is
	// how long it has not asked, or Gone after it left the table. The game may act for that seat (one action
	// at most) and returns true when it changed. A player who is not the opener leaves without ending the table.
	Absent(seat int, away time.Duration) bool
}

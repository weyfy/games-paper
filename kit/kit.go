// Package kit is the contract between the helper and each game. A game is one Go package under games/<id>
// with a Def() function; build.sh lists the packages named in games.list in helper/registry_gen.go.
package kit

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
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

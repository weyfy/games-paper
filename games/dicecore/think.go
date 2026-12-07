package dicecore

import (
	"context"
	"time"

	"gamespaper/kit/table"
)

// Limit bounds the tablet's thought. The dice games decide from small tables, far below it (see the tests).
var Limit = 3 * time.Second

// Job is the tablet's turn step for kit.Thinker: it waits table.Pause so the people can follow, then runs
// decide under Limit. decide returns the step to apply; the game's apply must check that nothing moved since.
func Job(decide func(ctx context.Context) func()) func(ctx context.Context) func() {
	return func(ctx context.Context) func() {
		if !table.Wait(ctx) {
			return nil
		}
		tctx, cancel := context.WithTimeout(ctx, Limit)
		defer cancel()
		apply := decide(tctx)
		if ctx.Err() != nil {
			return nil
		}
		return apply
	}
}

// Thinks tells whether the tablet acts now for the seat on turn: a tablet seat that does not wait for a
// person's real dice.
func (s Setup) Thinks(p Pos) bool { return !p.Over() && s.Tablet(p.Turn) && !p.Ask }

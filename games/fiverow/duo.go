package fiverow

import (
	"gamespaper/kit"
	"gamespaper/kit/duo"
)

// link: the game on two devices through the game room (kit/duo). Player 1 is side 0 and moves first. The board
// size ("size") passes through.
var link = duo.Entry{
	Two: duo.Pass("size"),
	Turn: func(g kit.Game) int {
		s := g.(*state)
		if s.end {
			return -1
		}
		return int(s.p.turn) - 1
	},
	Winner: func(g kit.Game) int { return int(g.(*state).win) - 1 },
	Acts:   []string{"play"},
}

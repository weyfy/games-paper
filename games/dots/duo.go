package dots

import (
	"gamespaper/kit"
	"gamespaper/kit/duo"
)

// link: the game on two devices through the game room (kit/duo). Player 1 is side 0 and draws first. The board
// size ("size") passes through. More boxes win; equal boxes are a draw.
var link = duo.Entry{
	Two: duo.Pass("size"),
	Turn: func(g kit.Game) int {
		s := g.(*state)
		if s.over() {
			return -1
		}
		return int(s.turn) - 1
	},
	Winner: func(g kit.Game) int {
		s := g.(*state).score()
		switch {
		case s[1] > s[2]:
			return 0
		case s[2] > s[1]:
			return 1
		}
		return -1
	},
	Acts: []string{"line"},
}

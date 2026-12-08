package konane

import (
	"gamespaper/kit"
	"gamespaper/kit/duo"
)

// link: the game on two devices through the game room (kit/duo). Player 1 is side 0, plays dark and starts.
var link = duo.Entry{
	Two: duo.Pass("size"),
	Turn: func(g kit.Game) int {
		s := g.(*state)
		if s.over() {
			return -1
		}
		return int(s.p.turn) - 1
	},
	Winner: func(g kit.Game) int { return int(g.(*state).winner()) - 1 },
	Acts:   []string{"remove", "jump"},
}

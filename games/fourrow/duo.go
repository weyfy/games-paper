package fourrow

import (
	"gamespaper/kit"
	"gamespaper/kit/duo"
)

// link: the game on two devices through the game room (kit/duo). Black (1) is side 0 and moves first.
var link = duo.Entry{
	Turn: func(g kit.Game) int {
		s := g.(*state)
		if s.over() {
			return -1
		}
		return int(s.toMove()) - 1
	},
	Winner: func(g kit.Game) int { return int(g.(*state).winner()) - 1 },
	Acts:   []string{"drop"},
}

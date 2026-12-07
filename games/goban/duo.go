package goban

import (
	"encoding/json"

	"gamespaper/kit"
	"gamespaper/kit/duo"
)

// link: the game on two devices through the game room (kit/duo). Black is side 0 and plays first. After two
// passes the player who passed first marks dead groups and taps Done; the other player agrees with Done, or
// changes a mark and offers the count back, or resumes play. A player may resign on their own turn.
var link = duo.Entry{
	Two: func(opts json.RawMessage) (json.RawMessage, error) {
		o := struct {
			Mode string `json:"mode"`
			Size int    `json:"size"`
		}{Size: 9}
		if err := kit.Decode(opts, &o); err != nil || o.Mode != "linked" {
			return nil, kit.Errorf("bad options")
		}
		return json.Marshal(map[string]any{"size": o.Size, "linked": true})
	},
	Turn: func(g kit.Game) int {
		s := g.(*state)
		if s.Phase == "over" {
			return -1
		}
		return s.mover() - 1
	},
	Winner: func(g kit.Game) int {
		s := g.(*state)
		if s.Resigned != 0 {
			return 2 - s.Resigned
		}
		if a, _ := s.count(); float64(a[1]) > float64(a[2])+komi {
			return 0
		}
		return 1
	},
	Acts: []string{"play", "pass", "resign", "mark", "done", "resume"},
}

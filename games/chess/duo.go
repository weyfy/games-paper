package chess

import (
	"encoding/json"

	"gamespaper/kit"
	"gamespaper/kit/duo"
)

// link: the game on two devices through the game room (kit/duo). White is side 0 and moves first. A game on
// two devices has no clock and no draw by agreement (on one tablet both players tap it together); the rules'
// own draws stay. A player may resign on their own turn.
var link = duo.Entry{
	Two: func(opts json.RawMessage) (json.RawMessage, error) {
		var o struct {
			Mode string `json:"mode"`
		}
		if err := kit.Decode(opts, &o); err != nil || o.Mode != "linked" {
			return nil, kit.Errorf("bad options")
		}
		return json.RawMessage(`{"mode":"two","clock":0}`), nil
	},
	Turn: func(g kit.Game) int {
		s := g.(*game)
		switch {
		case s.Result != "":
			return -1
		case s.cur().White:
			return 0
		}
		return 1
	},
	Winner: func(g kit.Game) int {
		switch g.(*game).Result {
		case "1-0":
			return 0
		case "0-1":
			return 1
		}
		return -1
	},
	Acts: []string{"move", "resign"},
}

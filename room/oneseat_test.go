package room

import (
	"strings"
	"testing"

	"gamespaper/games/goban"
	"gamespaper/games/seabattle"
	"gamespaper/games/war"
	"gamespaper/kit"
)

// War against the tablet, or two people at one screen, has one seat and no player of the room (kit.Thinker): the
// room does not start it, as it does not start Go against the tablet. Linked War starts, and so does Sea battle
// against the room (its player thinks through kit.Thinker).
func TestRoomRefusesOneSeatGames(t *testing.T) {
	r, _ := newRoom(t, Config{Games: []kit.Def{war.Def(), goban.Def(), seabattle.Def()}})
	for i, body := range []string{
		`{"game":"war","opts":{"mode":"tablet","level":3}}`,
		`{"game":"war","opts":{"mode":"same","level":1}}`,
		`{"game":"war","opts":{}}`,
		`{"game":"goban","opts":{"mode":"tablet","level":3,"human":2}}`,
	} {
		x := must(t, call(r, req{path: "/api/new", body: body, remote: addrN(10 + i)}), 400)
		if !strings.Contains(strings.ToLower(x.body), "can not be played in the room") {
			t.Errorf("%s: %s", body, x.body)
		}
	}
	must(t, call(r, req{path: "/api/new", body: `{"game":"war","opts":{"mode":"linked","level":1}}`, remote: addrN(20)}), 200)
	must(t, call(r, req{path: "/api/new", body: `{"game":"seabattle","opts":{"mode":"tablet","level":3}}`, remote: addrN(21)}), 200)
}

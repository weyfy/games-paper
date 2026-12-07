package room

import (
	"encoding/json"
	"math/rand/v2"
	"reflect"
	"testing"

	"gamespaper/kit"
	"gamespaper/link"
)

// G-9: every game the room makes deals from ChaCha8 seeded from crypto/rand (cards.Secure), with a code and
// through the lobby: no hidden card, die or word of a room game follows a source whose output tells its state.
func TestRoomGamesDealFromASecureSource(t *testing.T) {
	var got []*rand.Rand
	d := coinDef("coin")
	inner := d.New
	d.New = func(o json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
		got = append(got, rnd)
		return inner(o, rnd)
	}
	r, _ := lobbyRoom(t, Config{Games: []kit.Def{d}})
	must(t, call(r, req{path: "/api/new", body: `{"game":"coin","opts":{"first":0}}`, remote: addrN(5)}), 200)
	a, _ := enterAs(t, r, "Anna", addrN(1), newKey(), "coin")
	b, _ := enterAs(t, r, "Ben", addrN(2), newKey(), "coin")
	askFor(t, r, a, b, "coin", `{}`, "me", 200)
	l := now(t, r, b)
	lob(t, must(t, lpost(r, b, "answer", link.AnswerReq{Ask: l.Asks[0].ID, Yes: true}), 200))
	if len(got) < 2 {
		t.Fatalf("the room made %d games", len(got))
	}
	seen := map[uint64]bool{}
	for i, rnd := range got {
		src := reflect.ValueOf(rnd).Elem().FieldByName("src")
		if src.Kind() != reflect.Interface || src.IsNil() || src.Elem().Type().String() != "*rand.ChaCha8" {
			t.Errorf("game %d deals from %v, want *rand.ChaCha8 (cards.Secure)", i, src.Elem().Type())
			continue
		}
		v := rnd.Uint64()
		if seen[v] {
			t.Errorf("game %d deals as another game did", i)
		}
		seen[v] = true
	}
}

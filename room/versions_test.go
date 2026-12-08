package room

import (
	"encoding/json"
	"slices"
	"testing"

	"gamespaper/link"
)

// enterProto: a device of another lobby version enters, as a tablet of 0.6.0 (proto 1) does.
func enterProto(t *testing.T, r *Room, name string, n, proto int, games ...string) (dev, link.Lobby) {
	t.Helper()
	key := newKey()
	b, _ := json.Marshal(link.EnterReq{Name: name, Key: key, Proto: proto, Games: games})
	x := must(t, call(r, req{path: "/api/lobby/enter", body: string(b), remote: addrN(n)}), 200)
	e, err := link.ParseEntry([]byte(x.body))
	if err != nil {
		t.Fatalf("bad entry %s: %v", x.body, err)
	}
	return dev{e.Token, e.Lobby.Me, addrN(n), key}, e.Lobby
}

func gamesOf(l link.Lobby, id int) []string {
	for _, p := range l.People {
		if p.ID == id {
			return p.Games
		}
	}
	return nil
}

// A tablet of another version sits in the lobby and sees the others, each with the games it has too (a tablet
// of 0.6.0 takes no list longer than its own). Its questions are refused with words that say which side is older.
func TestLobbyOtherVersions(t *testing.T) {
	r, _ := lobbyRoom(t, Config{})
	anna, _ := enterAs(t, r, "Anna", addrN(1), newKey(), "seabattle", "coin", "dice")
	old, ol := enterProto(t, r, "Ben", 2, link.LobbyProto-1, "coin")
	if g := gamesOf(ol, anna.id); !slices.Equal(g, []string{"coin"}) {
		t.Fatalf("the older tablet sees Anna's games %v, want only its own [coin]", g)
	}
	if g := gamesOf(ol, old.id); !slices.Equal(g, []string{"coin"}) {
		t.Fatalf("own games %v", g)
	}
	al := now(t, r, anna)
	if g := gamesOf(al, anna.id); !slices.Equal(g, []string{"seabattle", "coin", "dice"}) {
		t.Fatalf("Anna's own games %v", g)
	}
	if g := gamesOf(al, old.id); !slices.Equal(g, []string{"coin"}) {
		t.Fatalf("Anna sees Ben's games %v", g)
	}
	newer, _ := enterProto(t, r, "Cleo", 3, link.LobbyProto+1, "coin", "dice")
	if x := askFor(t, r, old, anna, "coin", `{}`, link.FirstMe, 409); !hasText(x.body, link.TabletOlder) {
		t.Fatalf("the older tablet asks: %s", x.body)
	}
	if x := askFor(t, r, newer, anna, "coin", `{}`, link.FirstMe, 409); !hasText(x.body, link.RoomOlder) {
		t.Fatalf("the newer tablet asks: %s", x.body)
	}
	if x := askFor(t, r, anna, old, "coin", `{}`, link.FirstMe, 409); !hasText(x.body, link.OtherOlder) {
		t.Fatalf("Anna asks the older tablet: %s", x.body)
	}
	// Two tablets of the same older version do not play in this room either: its games are of its own version.
	old2, _ := enterProto(t, r, "Dan", 4, link.LobbyProto-1, "coin")
	if x := askFor(t, r, old, old2, "coin", `{}`, link.FirstMe, 409); !hasText(x.body, link.TabletOlder) {
		t.Fatalf("two older tablets: %s", x.body)
	}
}

func hasText(body, text string) bool {
	p, err := link.ParseProblem([]byte(body))
	return err == nil && p.Error == text
}

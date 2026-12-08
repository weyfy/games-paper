package link_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"gamespaper/link"
)

// A room of 0.6.0 takes at most 32 games at enter and refuses a longer list with its own words. The tablet
// says plainly what to do instead: the room is older and must be updated.
func TestHallSaysTheRoomIsOlder(t *testing.T) {
	link.FastRetries(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch q.URL.Path {
		case "/api/hello":
			w.Write([]byte(`{"room":"gamesroom","v":1,"games":[{"id":"seabattle","title":"Sea battle"}]}`))
		case "/api/lobby/enter": // the words and the status of room/lobby.go in 0.6.0
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"The room did not understand: too many games."}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error":"no"}`))
		}
	}))
	defer srv.Close()
	h := link.NewHall(link.Settings{Address: srv.Listener.Addr().String(), Name: "Anna", Key: key1}, []string{"seabattle"})
	if err := h.Connect(); err != nil {
		t.Fatal(err)
	}
	for n := 0; hstep(t, h); n++ {
		if n > 20 {
			t.Fatal("no end")
		}
	}
	v := h.View()
	if v.State != "off" || v.Note != link.RoomOlder {
		t.Fatalf("state %q, note %q; want off, %q", v.State, v.Note, link.RoomOlder)
	}
}

package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"gamespaper/room"
)

// Every game of the room answers /api/rules with its own text, but for the older board games, whose rules
// the browser page does not show (it plays none of them).
func TestRoomHasTheRulesOfItsGames(t *testing.T) {
	cfg := config()
	without := []string{"chess", "dots", "draughts", "fiverow", "fourrow", "goban", "mancala", "mill", "reversi"}
	r := room.New(cfg)
	defer r.Close()
	var none []string
	for _, d := range cfg.Games {
		hq := httptest.NewRequest(http.MethodGet, "http://room/api/rules?game="+d.ID, nil)
		hq.RemoteAddr, hq.Host = "[fd00::20]:40000", "[fd00::5]:8116"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, hq)
		body, _ := io.ReadAll(w.Result().Body)
		switch {
		case w.Code == http.StatusNotFound:
			none = append(none, d.ID)
		case w.Code != http.StatusOK || string(body) != cfg.Rules[d.ID] || len(body) < 100:
			t.Errorf("%s: %d, %d bytes", d.ID, w.Code, len(body))
		}
	}
	slices.Sort(none)
	if !slices.Equal(none, without) {
		t.Errorf("games without rules: %v, want %v", none, without)
	}
	for _, id := range []string{"foxgeese", "konane", "honeycomb"} {
		if cfg.Rules[id] == "" {
			t.Errorf("%s has no rules in the room", id)
		}
	}
}

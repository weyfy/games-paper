package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"gamespaper/games/seabattle"
	"gamespaper/kit"
	"gamespaper/link"
)

// A fake room answers every view at once with a higher count: the helper must not ask and save in a
// fast loop (review S3). Requests and redraws keep to the link's token bucket (the burst, then one a
// refill); the save file is written only at the start (no seat yet, the seat, the first look's count).
func TestFastRoomDoesNotWearTheFlash(t *testing.T) {
	if testing.Short() {
		t.Skip("runs 6 s")
	}
	g, err := seabattle.Def().New(json.RawMessage(`{"mode":"linked"}`), rand.New(rand.NewPCG(1, 2)))
	if err != nil {
		t.Fatal(err)
	}
	view, _ := json.Marshal(g.(kit.Seated).ViewFor(0))
	var mu sync.Mutex
	views := 0
	room := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch q.URL.Path {
		case "/api/hello":
			fmt.Fprint(w, `{"room":"gamesroom","v":1,"games":[{"id":"seabattle","title":"Sea battle"}]}`)
		case "/api/new":
			fmt.Fprintf(w, `{"seat":0,"token":%q,"game":"seabattle","code":"123456"}`, strings.Repeat("0123456789abcdef", 2))
		case "/api/view":
			mu.Lock()
			views++
			i := views
			mu.Unlock()
			fmt.Fprintf(w, `{"seq":%d,"game":"seabattle","seat":0,"seats":2,"code":"123456","peers":["here","waiting"],"n":%d,"thinking":false,"view":%s}`, i+1, i, view)
		default:
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"error":"Not here."}`)
		}
	}))
	defer room.Close()
	tb := newTablet(t, strings.TrimPrefix(room.URL, "http://"))
	hostOn(tb)
	time.Sleep(6 * time.Second)
	tb.s.handle(inLeave, `{"game":"seabattle"}`)
	tb.s.mu.Lock()
	saves := tb.s.saves
	tb.s.mu.Unlock()
	mu.Lock()
	defer mu.Unlock()
	tb.k.mu.Lock()
	draws := 0
	for _, m := range tb.k.msgs {
		if strings.Contains(m, `"view":{`) {
			draws++ // a view message: one redraw of the e-ink screen
		}
	}
	tb.k.mu.Unlock()
	t.Logf("in 6 s: %d view requests, %d views sent to the screen, %d save files written", views, draws, saves)
	burst, refill := link.Pacing()
	most := 1 + burst + int(6*time.Second/refill) + 1 // the first look, the burst, one a refill
	if views > most || draws > most+3 || saves > 3 {
		t.Fatalf("in 6 s the helper asked %d times (at most %d), drew %d times and saved %d times (at most 3)",
			views, most, draws, saves)
	}
}

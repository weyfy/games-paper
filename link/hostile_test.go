package link_test

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net"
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

// fakeRoom answers like a game room, but its views come from a test: a hostile or broken room.
type fakeRoom struct {
	mu    sync.Mutex
	views int                                // view requests so far
	view  func(i int) (seq, n int, v string) // the i-th view answer
}

const fakeToken = "0123456789abcdef0123456789abcdef"

func (f *fakeRoom) ServeHTTP(w http.ResponseWriter, q *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch q.URL.Path {
	case "/api/hello":
		fmt.Fprint(w, `{"room":"gamesroom","v":1,"games":[{"id":"seabattle","title":"Sea battle"}]}`)
	case "/api/new":
		fmt.Fprintf(w, `{"seat":0,"token":%q,"game":"seabattle","code":"123456"}`, fakeToken)
	case "/api/view":
		f.mu.Lock()
		f.views++
		seq, n, v := f.view(f.views)
		f.mu.Unlock()
		fmt.Fprintf(w, `{"seq":%d,"game":"seabattle","seat":0,"seats":2,"peers":["here","here"],"n":%d,"thinking":false,"view":%s}`, seq, n, v)
	default:
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"error":"Not here."}`)
	}
}

func (f *fakeRoom) count() int { f.mu.Lock(); defer f.mu.Unlock(); return f.views }

func startFake(t *testing.T, f *fakeRoom) string {
	t.Helper()
	s := httptest.NewServer(f)
	t.Cleanup(s.Close)
	return strings.TrimPrefix(s.URL, "http://")
}

// goodView is a real Sea battle view of seat 0, as the room sends it.
func goodView(t *testing.T) string {
	t.Helper()
	g, err := seabattle.Def().New(json.RawMessage(`{"mode":"linked"}`), rand.New(rand.NewPCG(1, 2)))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(g.(kit.Seated).ViewFor(0))
	return string(b)
}

// withField replaces one field of a view.
func withField(t *testing.T, view, key, value string) string {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(view), &m); err != nil {
		t.Fatal(err)
	}
	m[key] = json.RawMessage(value)
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func hostAt(t *testing.T, addr string) *link.Remote {
	t.Helper()
	r, err := link.Start(seabattle.Def(), json.RawMessage(`{"link":"host","opts":{"mode":"linked"}}`), link.Settings{Address: addr})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// A fake or broken room sends a view of the wrong shape: the tablet refuses it before the page sees it,
// and the screen says so in plain words (review S2).
func TestHostileViewIsRefused(t *testing.T) {
	good := goodView(t)
	ships := make([]string, 20000)
	for i := range ships {
		ships[i] = `{"len":1}` // 20,000 of them stay under the 256 KiB reply limit
	}
	cells := strings.Repeat("0,", 99)
	bad := map[string]string{
		"a ship a billion cells long": withField(t, good, "ships", `[{"len":1000000000,"at":0,"dir":0,"sunk":false}]`),
		"20,000 ships":                withField(t, good, "ships", "["+strings.Join(ships, ",")+"]"),
		"a ship off the grid":         withField(t, good, "ships", `[{"len":4,"at":100,"dir":0,"sunk":false}]`),
		"a ship turned three ways":    withField(t, good, "ships", `[{"len":4,"at":0,"dir":2,"sunk":false}]`),
		"a grid of 1,000 cells":       withField(t, good, "mine", "["+strings.Repeat("0,", 999)+"0]"),
		"a cell code 9":               withField(t, good, "theirs", "["+cells+"9]"),
		"a status of 100 KiB":         withField(t, good, "status", `"`+strings.Repeat("x", 100<<10)+`"`),
		"an unknown field":            withField(t, good, "extra", `1`),
		"a shot off the grid":         withField(t, good, "lastIn", `[100]`),
		"no grid at all":              `{}`,
	}
	for name, v := range bad {
		t.Run(name, func(t *testing.T) {
			f := &fakeRoom{view: func(i int) (int, int, string) { return i + 1, 0, v }}
			r := hostAt(t, startFake(t, f))
			got := until(t, r, 6, func(v gview) bool { return v.Link.State == "ended" || v.Phase != "" })
			if got.Phase != "" || got.Link.State != "ended" {
				t.Fatalf("the page got the view: phase %q, state %q", got.Phase, got.Link.State)
			}
			if !strings.Contains(got.Link.Text, "can not show") || !strings.Contains(got.Link.Text, "update Games on both tablets and the game room") {
				t.Fatalf("text %q", got.Link.Text)
			}
			b, _ := json.Marshal(r.View())
			if len(b) > 2000 {
				t.Fatalf("the screen still gets %d bytes", len(b))
			}
		})
	}
	// The real view passes.
	f := &fakeRoom{view: func(i int) (int, int, string) { return i + 1, 0, good }}
	r := hostAt(t, startFake(t, f))
	if v := until(t, r, 6, func(v gview) bool { return v.Phase == "place" }); v.Link.State != "play" {
		t.Fatalf("%+v", v.Link)
	}
}

// A fake room that answers at once with ever higher counts must not drive the tablet into a fast loop:
// the requests are paced, the save file stays, and the seat's action count moves one step at a time
// (review S3). This one runs on the real clock; pace_test.go has the same over 10 virtual minutes.
func TestFastRoomIsPaced(t *testing.T) {
	if testing.Short() {
		t.Skip("runs 5 s")
	}
	good := goodView(t)
	for _, jump := range []int{1, 1000} {
		f := &fakeRoom{view: func(i int) (int, int, string) { return i + 1, i * jump, good }}
		r := hostAt(t, startFake(t, f))
		saves, last := 0, ""
		start := time.Now()
		for time.Since(start) < 5*time.Second {
			if !step(t, r) {
				break
			}
			b, _ := r.Save()
			if string(b) != last {
				saves, last = saves+1, string(b)
			}
		}
		t.Logf("count +%d per answer: %d view requests and %d different saves in %v", jump, f.count(), saves, time.Since(start).Round(time.Millisecond))
		// Paced by the token bucket: the first look is free, then the burst at once, then one a refill
		// (5 in 5 s, one more for the edges). The save changes only at the start: no seat yet, the seat,
		// and the first look's count. Later answers raise the count in memory, never in the save.
		max := 1 + link.Burst() + int(5*time.Second/link.Refill()) + 1
		if f.count() > max || saves > 3 {
			t.Fatalf("count +%d: %d requests and %d saves in 5 s", jump, f.count(), saves)
		}
		var s struct {
			Link struct{ N int } `json:"link"`
		}
		json.Unmarshal([]byte(last), &s)
		if s.Link.N > f.count() {
			t.Fatalf("count +%d: the seat's count jumped to %d after %d answers", jump, s.Link.N, f.count())
		}
	}
}

// After "offline", Try again taps the switch again: the room may have stopped since the first tap.
func TestTryAgainTapsTheSwitchAgain(t *testing.T) {
	link.FastRetries(t)
	var mu sync.Mutex
	taps := 0
	sw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		mu.Lock()
		taps++
		mu.Unlock()
		fmt.Fprint(w, "<p>Done.</p>")
	}))
	defer sw.Close()
	ln, err := net.Listen("tcp", "127.0.0.1:0") // a room address where nothing listens
	if err != nil {
		t.Fatal(err)
	}
	gone := ln.Addr().String()
	ln.Close()
	r, err := link.Start(seabattle.Def(), json.RawMessage(`{"link":"host","opts":{"mode":"linked"}}`),
		link.Settings{Address: gone, Start: sw.URL + "/do/games/gamesroom"})
	if err != nil {
		t.Fatal(err)
	}
	until(t, r, 20, func(v gview) bool { return v.Link.State == "offline" })
	mu.Lock()
	first := taps
	mu.Unlock()
	if first != 1 {
		t.Fatalf("%d taps before offline", first)
	}
	if err := r.Act(json.RawMessage(`{"link":"retry"}`)); err != nil {
		t.Fatal(err)
	}
	until(t, r, 20, func(v gview) bool { return v.Link.State == "offline" })
	mu.Lock()
	defer mu.Unlock()
	if taps != 2 {
		t.Fatalf("Try again tapped the switch %d times, want once more", taps-first)
	}
}

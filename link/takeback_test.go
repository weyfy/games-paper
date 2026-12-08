package link_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"gamespaper/games/seabattle"
	"gamespaper/kit"
	"gamespaper/link"
	"gamespaper/room"
)

// A tap while a lobby request is on its way: the room has done the request, the tablet has not heard the
// answer yet. The gate below holds that answer, so the tests do not depend on how loaded the machine is.

// gatedRoom is a real game room on the loopback address that can hold the answer to one request.
type gatedRoom struct {
	addr string
	mu   sync.Mutex
	now  time.Time
	gate *gate
}

// gate holds the answer of the next request to path: served tells that the room has done it, release lets
// the answer go.
type gate struct {
	path    string
	served  chan struct{}
	release chan struct{}
	once    sync.Once
	fail    bool // the tablet gets 502 in place of the room's answer
	before  bool // hold the request before the room does it; done closes once it has
	done    chan struct{}
}

func (g *gate) open() { g.once.Do(func() { close(g.release) }) }

func startGated(t *testing.T) *gatedRoom {
	t.Helper()
	link.NoPacing(t)
	link.FastRetries(t)
	g := &gatedRoom{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	r := room.New(room.Config{Hold: 100 * time.Millisecond, Games: []kit.Def{seabattle.Def()}, Now: g.clock})
	ln, err := room.Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	g.addr = ln.Addr().String()
	srv := r.Server()
	h := srv.Handler
	srv.Handler = http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		g.mu.Lock()
		gt := g.gate
		if gt != nil && gt.path == q.URL.Path {
			g.gate = nil
		} else {
			gt = nil
		}
		g.mu.Unlock()
		if gt == nil {
			h.ServeHTTP(w, q)
			return
		}
		if gt.before { // the bytes left the tablet before it stopped: the room does the request later
			close(gt.served)
			<-gt.release
			h.ServeHTTP(w, q)
			close(gt.done)
			return
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, q)
		close(gt.served)
		<-gt.release
		if gt.fail {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		for k, v := range rec.Header() {
			w.Header()[k] = v
		}
		w.WriteHeader(rec.Code)
		w.Write(rec.Body.Bytes())
	})
	go srv.Serve(ln)
	t.Cleanup(func() {
		g.mu.Lock()
		if g.gate != nil {
			g.gate.open()
		}
		g.mu.Unlock()
		r.Close()
		srv.Close()
	})
	return g
}

func (g *gatedRoom) clock() time.Time { g.mu.Lock(); defer g.mu.Unlock(); return g.now }

// skip moves the room's clock on (one address enters at most every 2 s).
func (g *gatedRoom) skip(d time.Duration) { g.mu.Lock(); g.now = g.now.Add(d); g.mu.Unlock() }

// hold arms the gate for the next request to path.
func (g *gatedRoom) hold(t *testing.T, path string) *gate {
	gt := &gate{path: path, served: make(chan struct{}), release: make(chan struct{})}
	g.mu.Lock()
	g.gate = gt
	g.mu.Unlock()
	t.Cleanup(gt.open)
	return gt
}

// holdBefore arms the gate for the next request to path, before the room does it.
func (g *gatedRoom) holdBefore(t *testing.T, path string) *gate {
	gt := g.hold(t, path)
	gt.before, gt.done = true, make(chan struct{})
	return gt
}

// enterHall connects a hall and steps it until it is in the lobby.
func (g *gatedRoom) enterHall(t *testing.T, name, key string) *link.Hall {
	t.Helper()
	h := link.NewHall(link.Settings{Address: g.addr, Name: name, Key: key}, []string{"seabattle"})
	if err := h.Connect(); err != nil {
		t.Fatal(err)
	}
	for range 10 {
		if h.View().State == "on" {
			g.skip(3 * time.Second)
			return h
		}
		safeStep(t, h)
	}
	t.Fatalf("%s never came into the lobby: %+v", name, h.View())
	return nil
}

// safeStep runs one step of the hall as the helper does and fails the test on a fault in it.
func safeStep(t *testing.T, h *link.Hall) {
	t.Helper()
	job, _ := h.Think()
	if job == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	safeApply(t, job(ctx))
}

func safeApply(t *testing.T, apply func()) {
	t.Helper()
	if apply == nil {
		return
	}
	var fault any
	func() {
		defer func() { fault = recover() }()
		apply()
	}()
	if fault != nil {
		t.Fatalf("a step of Hall.Think faulted: %v", fault)
	}
}

// hallUntil steps the hall until ok holds.
func hallUntil(t *testing.T, h *link.Hall, what string, ok func(link.HallView) bool) {
	t.Helper()
	for range 40 {
		if ok(h.View()) {
			return
		}
		safeStep(t, h)
	}
	t.Fatalf("%s: never reached: %+v", what, h.View())
}

// annaAndBen brings two halls into the lobby and gives Anna's id.
func annaAndBen(t *testing.T, g *gatedRoom) (anna, ben *link.Hall, annaID int) {
	t.Helper()
	anna = g.enterHall(t, "Anna", key1)
	ben = g.enterHall(t, "Ben", "00000000000000000000000000000002")
	hallUntil(t, anna, "Anna sees Ben", func(v link.HallView) bool { return len(v.People) == 2 })
	for _, p := range ben.View().People {
		if !p.Me {
			annaID = p.ID
		}
	}
	if annaID == 0 {
		t.Fatalf("Ben does not see Anna: %+v", ben.View())
	}
	return anna, ben, annaID
}

func askAnna(t *testing.T, ben *link.Hall, anna int) {
	t.Helper()
	if err := ben.Ask(link.AskReq{To: anna, Game: "seabattle", Opts: json.RawMessage(`{"mode":"linked"}`), First: link.FirstMe}); err != nil {
		t.Fatal(err)
	}
}

// sendHeld starts the hall's next step (it must be a tap) and gives a channel with its apply, once the room has
// done it and the gate lets the answer go.
func sendHeld(t *testing.T, h *link.Hall, gt *gate, ctx context.Context) <-chan func() {
	t.Helper()
	job, held := h.Think()
	if job == nil || held {
		t.Fatalf("the tap is not the next step (held %v)", held)
	}
	got := make(chan func(), 1)
	go func() { got <- job(ctx) }()
	select {
	case <-gt.served:
	case <-time.After(5 * time.Second):
		t.Fatal("the room never got the request")
	}
	return got
}

// noQuestion: neither tablet shows an open question, and Ben has nothing left to send.
func noQuestion(t *testing.T, anna, ben *link.Hall) {
	t.Helper()
	hallUntil(t, ben, "Ben's taps sent", func(link.HallView) bool { return !ben.Pending() })
	hallUntil(t, anna, "Anna's screen without the question", func(v link.HallView) bool { return len(v.Asks) == 0 })
	for range 3 { // Ben's next looks at the lobby
		safeStep(t, ben)
	}
	if v := ben.View(); v.Asked != nil || ben.Asking("seabattle") || v.Note != "" {
		t.Fatalf("Ben's screen still shows his question: %+v, note %q", v.Asked, v.Note)
	}
}

// Ben taps "ask", Anna's screen shows the question, Ben taps "take back" before his tablet has heard the room's
// answer to the ask. The ask's answer must not fault, and the question is taken back in the room.
func TestHallTakeBackWhileTheAskIsOnItsWay(t *testing.T) {
	g := startGated(t)
	anna, ben, annaID := annaAndBen(t, g)
	askAnna(t, ben, annaID)
	gt := g.hold(t, "/api/lobby/ask")
	got := sendHeld(t, ben, gt, context.Background())
	hallUntil(t, anna, "Anna's screen with the question", func(v link.HallView) bool { return len(v.Asks) == 1 })

	ben.TakeBack()
	if ben.Asking("seabattle") {
		t.Fatal("after the take back Ben's tablet still waits for an answer")
	}
	gt.open()
	safeApply(t, <-got)
	noQuestion(t, anna, ben)
}

// The same, and Ben asks again before the first ask's answer came: the first question is taken back, the second
// one reaches Anna. No tap is dropped in place of another.
func TestHallAskAgainWhileTheTakenBackAskIsOnItsWay(t *testing.T) {
	g := startGated(t)
	anna, ben, annaID := annaAndBen(t, g)
	askAnna(t, ben, annaID)
	gt := g.hold(t, "/api/lobby/ask")
	got := sendHeld(t, ben, gt, context.Background())
	hallUntil(t, anna, "Anna's screen with the question", func(v link.HallView) bool { return len(v.Asks) == 1 })
	first := anna.View().Asks[0].ID

	ben.TakeBack()
	askAnna(t, ben, annaID)
	gt.open()
	safeApply(t, <-got)
	hallUntil(t, ben, "Ben's taps sent", func(link.HallView) bool { return !ben.Pending() })
	hallUntil(t, anna, "Anna's screen with the second question", func(v link.HallView) bool {
		return len(v.Asks) == 1 && v.Asks[0].ID != first
	})
	if v := ben.View(); v.Asked == nil || v.Asked.ID == first || v.Note != "" {
		t.Fatalf("Ben's screen: %+v, note %q", v.Asked, v.Note)
	}
}

// The ask's step is stopped while it is on its way (the tablet woke up, the screen connected again): the room
// may have the question, the tablet never heard. A take back then still reaches the room.
func TestHallTakeBackAfterTheAskWasStopped(t *testing.T) {
	g := startGated(t)
	anna, ben, annaID := annaAndBen(t, g)
	askAnna(t, ben, annaID)
	gt := g.hold(t, "/api/lobby/ask")
	ctx, cancel := context.WithCancel(context.Background())
	got := sendHeld(t, ben, gt, ctx)
	cancel()
	if apply := <-got; apply != nil {
		t.Fatal("a stopped step still gave its apply")
	}
	hallUntil(t, anna, "Anna's screen with the question", func(v link.HallView) bool { return len(v.Asks) == 1 })
	ben.Wake()
	ben.TakeBack()
	gt.open()
	noQuestion(t, anna, ben)
}

// The ask's step is stopped while it is on its way and Ben takes nothing back: the ask goes again, and the
// room's "Take back your question first." (it has the question already) is no error for Ben.
func TestHallAskAgainAfterTheAskWasStopped(t *testing.T) {
	g := startGated(t)
	anna, ben, annaID := annaAndBen(t, g)
	askAnna(t, ben, annaID)
	gt := g.hold(t, "/api/lobby/ask")
	ctx, cancel := context.WithCancel(context.Background())
	got := sendHeld(t, ben, gt, ctx)
	cancel()
	<-got
	ben.Wake()
	gt.open()
	hallUntil(t, ben, "Ben's screen with his question", func(v link.HallView) bool { return v.Asked != nil })
	hallUntil(t, anna, "Anna's screen with the question", func(v link.HallView) bool { return len(v.Asks) == 1 })
	if v := ben.View(); v.Note != "" {
		t.Fatalf("Ben's screen says %q", v.Note)
	}
}

// Leave and a new Connect while the ask is on its way: the old answer changes nothing in the new session.
func TestHallOldAnswerAfterLeaveChangesNothing(t *testing.T) {
	g := startGated(t)
	_, ben, annaID := annaAndBen(t, g)
	askAnna(t, ben, annaID)
	gt := g.hold(t, "/api/lobby/ask")
	got := sendHeld(t, ben, gt, context.Background())
	ben.Leave() // the helper runs the returned request; here the room's answer is enough
	if err := ben.Connect(); err != nil {
		t.Fatal(err)
	}
	gt.open()
	safeApply(t, <-got)
	if v := ben.View(); v.State != "connecting" || ben.Lobby() != nil || ben.Pending() {
		t.Fatalf("the old answer changed the new session: %+v, lobby %v, pending %v", v, ben.Lobby(), ben.Pending())
	}
}

// The room did the ask, but the tablet got an error in place of its answer (a proxy, a timeout): the ask would
// go again. Ben takes it back: the room's open question is taken back, not asked again.
func TestHallTakeBackAfterTheAskFailedOnItsWay(t *testing.T) {
	g := startGated(t)
	anna, ben, annaID := annaAndBen(t, g)
	askAnna(t, ben, annaID)
	gt := g.hold(t, "/api/lobby/ask")
	gt.fail = true
	got := sendHeld(t, ben, gt, context.Background())
	hallUntil(t, anna, "Anna's screen with the question", func(v link.HallView) bool { return len(v.Asks) == 1 })
	gt.open()
	safeApply(t, <-got)
	ben.TakeBack()
	noQuestion(t, anna, ben)
}

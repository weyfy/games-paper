package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"gamespaper/games/seabattle"
	"gamespaper/kit"
	"gamespaper/link"
	"gamespaper/room"
)

// A tap while the tablet's ask is on its way: the room has the question (the other tablet shows it), the tablet
// has not heard the room's answer yet. A gate holds that answer, so the tests do not depend on machine load.

type heldRoom struct {
	addr string
	mu   sync.Mutex
	path string        // the next request to this path waits for open
	done chan struct{} // closed once the room has served it
	open chan struct{}
}

func startHeld(t *testing.T) *heldRoom {
	t.Helper()
	g := &heldRoom{}
	r := room.New(room.Config{Hold: 3 * time.Second, Games: []kit.Def{seabattle.Def()}})
	ln, err := room.Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	g.addr = ln.Addr().String()
	srv := r.Server()
	h := srv.Handler
	srv.Handler = http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		g.mu.Lock()
		hold := g.path != "" && g.path == q.URL.Path
		var done, open chan struct{}
		if hold {
			g.path, done, open = "", g.done, g.open
		}
		g.mu.Unlock()
		if !hold {
			h.ServeHTTP(w, q)
			return
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, q)
		close(done)
		<-open
		for k, v := range rec.Header() {
			w.Header()[k] = v
		}
		w.WriteHeader(rec.Code)
		w.Write(rec.Body.Bytes())
	})
	go srv.Serve(ln)
	t.Cleanup(func() { r.Close(); srv.Close() })
	return g
}

// hold makes the room keep its answer to the next request to path; the function it gives lets it go.
func (g *heldRoom) hold(t *testing.T, path string) (served <-chan struct{}, release func()) {
	done, open := make(chan struct{}), make(chan struct{})
	g.mu.Lock()
	g.path, g.done, g.open = path, done, open
	g.mu.Unlock()
	var once sync.Once
	release = func() { once.Do(func() { close(open) }) }
	t.Cleanup(release)
	return done, release
}

func (p *slate) faults() []string {
	p.k.mu.Lock()
	defer p.k.mu.Unlock()
	var f []string
	for _, m := range p.k.msgs {
		if m.typ == outNotice && strings.Contains(m.body, "Something went wrong") {
			f = append(f, m.body)
		}
	}
	return f
}

func heldPair(t *testing.T) (*heldRoom, *slate, *slate, int) {
	t.Helper()
	g := startHeld(t)
	a, b := newSlate(t, g.addr, "Anna", ""), newSlate(t, g.addr, "Ben", "")
	connectBoth(t, a, b)
	anna := 0
	for _, x := range b.hall().People {
		if !x.Me {
			anna = x.ID
		}
	}
	b.s.handle(inOpen, `{"game":"seabattle"}`)
	return g, a, b, anna
}

func (p *slate) askHeld(g *heldRoom, other *slate, to int) func() {
	p.t.Helper()
	served, release := g.hold(p.t, "/api/lobby/ask")
	p.lobby(fmt.Sprintf(`{"do":"ask","to":%d,"game":"seabattle","opts":{"mode":"linked"},"first":"me"}`, to))
	select {
	case <-served:
	case <-time.After(10 * time.Second):
		p.t.Fatal("the room never got the question")
	}
	other.waitHall("the question", func(v link.HallView) bool { return len(v.Asks) == 1 })
	return release
}

func noOpenQuestion(t *testing.T, a, b *slate) {
	t.Helper()
	a.waitHall("the take back", func(v link.HallView) bool { return len(v.Asks) == 0 })
	b.waitHall("no question of Ben's", func(v link.HallView) bool { return v.Asked == nil && v.Note == "" })
	time.Sleep(300 * time.Millisecond) // the room's answer to the take back is in: nothing comes back
	if v := b.hall(); v.Asked != nil || len(a.hall().Asks) != 0 {
		t.Fatalf("the question came back: Ben %+v, Anna %+v", v.Asked, a.hall().Asks)
	}
	if f := b.faults(); len(f) > 0 {
		t.Fatalf("Ben's lobby faulted: %v", f)
	}
}

// Ben taps "ask", Anna's screen shows it, Ben taps "take back" before his tablet heard the room's answer.
func TestTogetherTakeBackWhileTheAskIsOnItsWay(t *testing.T) {
	g, a, b, anna := heldPair(t)
	release := b.askHeld(g, a, anna)
	b.lobby(`{"do":"takeback"}`)
	release()
	noOpenQuestion(t, a, b)
	// The lobby goes on: the next question reaches Anna at once.
	b.lobby(fmt.Sprintf(`{"do":"ask","to":%d,"game":"seabattle","opts":{"mode":"linked"},"first":"me"}`, anna))
	a.waitHall("the next question", func(v link.HallView) bool { return len(v.Asks) == 1 })
}

// The same with Back to the list (the page's leave takes the question back).
func TestTogetherBackToTheListWhileTheAskIsOnItsWay(t *testing.T) {
	g, a, b, anna := heldPair(t)
	release := b.askHeld(g, a, anna)
	b.s.handle(inLeave, `{"game":"seabattle","back":true}`)
	release()
	noOpenQuestion(t, a, b)
}

// A fault in a step of the lobby: the helper's rescue ends the step, and the lobby starts its next one at
// once, not on the next tap. Here the fault is made by hand; the tap that waits behind it is Ben's question.
func TestTogetherLobbyGoesOnAfterAFault(t *testing.T) {
	g := startHeld(t)
	a, b := newSlate(t, g.addr, "Anna", ""), newSlate(t, g.addr, "Ben", "")
	connectBoth(t, a, b)
	anna := 0
	for _, x := range b.hall().People {
		if !x.Me {
			anna = x.ID
		}
	}
	b.s.mu.Lock()
	b.s.stopHall() // the step that faults below
	if err := b.s.hall.Ask(link.AskReq{To: anna, Game: "seabattle", Opts: []byte(`{"mode":"linked"}`), First: link.FirstMe}); err != nil {
		b.s.mu.Unlock()
		t.Fatal(err)
	}
	b.s.mu.Unlock()
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer b.s.rescueHall()
		panic("a fault in the lobby's step")
	}()
	<-done
	if len(b.faults()) != 1 {
		t.Fatalf("notices: %v", b.faults())
	}
	a.waitHall("Ben's question", func(v link.HallView) bool { return len(v.Asks) == 1 })
	b.waitHall("Ben's question", func(v link.HallView) bool { return v.Asked != nil && v.Note == "" })
}

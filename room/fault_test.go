package room

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"math/rand/v2"
	"strings"
	"sync"
	"testing"
	"time"

	"gamespaper/kit"
	"gamespaper/link"
)

// fragile is coin with a fault: it panics in the call its options name. The panic's value carries a text a
// player could have typed, which the room's log must never show.
type fragile struct {
	coin
	At string `json:"at"` // view, act, think, job, apply, new, first, outcome
}

const fragileText = "Anna's secret move"

func (f *fragile) fail(at string) {
	if f.At == at {
		panic(fragileText)
	}
}
func (f *fragile) ViewFor(s int) any { f.fail("view"); return f.coin.ViewFor(s) }
func (f *fragile) ActFor(s int, a json.RawMessage) error {
	f.fail("act")
	return f.coin.ActFor(s, a)
}
func (f *fragile) FirstSeat() int       { f.fail("first"); return 0 }
func (f *fragile) Outcome() (bool, int) { f.fail("outcome"); return f.coin.Outcome() }
func (f *fragile) Think() func(context.Context) func() {
	f.fail("think")
	if f.At != "job" && f.At != "apply" {
		return nil
	}
	return func(context.Context) func() {
		f.fail("job")
		return func() { f.fail("apply") }
	}
}

func fragileDef() kit.Def {
	return kit.Def{ID: "fragile", Title: "Fragile", New: func(o json.RawMessage, _ *rand.Rand) (kit.Game, error) {
		var f fragile
		if err := json.Unmarshal(o, &f); err != nil {
			return nil, err
		}
		f.fail("new")
		f.Winner = -1
		return &f, nil
	}, CheckView: func(json.RawMessage) error { return nil }}
}

// syncBuf is a log that the think goroutine and the test may write and read at once.
type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.b.Write(p) }
func (s *syncBuf) String() string              { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

// answers fails the test unless a request from another address gets its answer within 2 s.
func answers(t *testing.T, r *Room) {
	t.Helper()
	done := make(chan int, 1)
	go func() {
		done <- call(r, req{path: "/api/new", body: `{"game":"coin","opts":{"first":0}}`, remote: addrN(2)}).code
	}()
	select {
	case c := <-done:
		if c != 200 {
			t.Fatalf("the next request got %d", c)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the room no longer answers")
	}
}

// closes fails the test unless Close returns within 2 s.
func closes(t *testing.T, r *Room) {
	t.Helper()
	done := make(chan struct{})
	go func() { r.Close(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Close does not return")
	}
}

// G-1: a game that fails (a panic in its own code) ends its own table only. The room answers the next request,
// its other tables play on, Close returns, and the log names the game but not the panic's text.
func TestGameFaultEndsOnlyItsTable(t *testing.T) {
	for _, at := range []string{"view", "act", "think", "job", "apply", "new"} {
		t.Run(at, func(t *testing.T) {
			var logged syncBuf
			r, _ := newRoom(t, Config{Games: []kit.Def{fragileDef(), coinDef("coin")}, Log: log.New(&logged, "", 0)})
			other := host2(t, r, addrN(3)) // a table of another device, which plays on
			x := call(r, req{path: "/api/new", body: `{"game":"fragile","opts":{"at":"` + at + `"}}`, remote: addrN(1)})
			switch at {
			case "new":
				must(t, x, 400)
			default:
				must(t, x, 200)
				tk, _ := link.ParseTicket([]byte(x.body))
				if at == "act" {
					must(t, call(r, req{path: "/api/act", body: `{"n":1,"act":{"win":true}}`, token: tk.Token, remote: addrN(1)}), 200)
				}
				deadline := time.Now().Add(2 * time.Second)
				for {
					st := state(t, must(t, call(r, req{path: "/api/view?since=0", token: tk.Token, remote: addrN(1)}), 200))
					if st.Ended == link.EndedClosed {
						break
					}
					if time.Now().After(deadline) {
						t.Fatalf("the table did not end: %+v", st)
					}
					time.Sleep(10 * time.Millisecond)
				}
			}
			answers(t, r)
			st := state(t, must(t, call(r, req{path: "/api/view?since=0", token: other.Token, remote: addrN(3)}), 200))
			if st.Ended != "" {
				t.Fatalf("another table ended: %+v", st)
			}
			closes(t, r)
			if !strings.Contains(logged.String(), "game failed in ") || !strings.Contains(logged.String(), "fragile") {
				t.Fatalf("the log does not name the failed game: %q", logged.String())
			}
			if strings.Contains(logged.String(), "secret") {
				t.Fatalf("the log shows the panic's text: %q", logged.String())
			}
		})
	}
}

// host2 makes a coin table for two from remote.
func host2(t *testing.T, r *Room, remote string) link.Ticket {
	t.Helper()
	x := must(t, call(r, req{path: "/api/new", body: `{"game":"coin","opts":{"first":0}}`, remote: remote}), 200)
	tk, _ := link.ParseTicket([]byte(x.body))
	return tk
}

// G-1 in the lobby: a game that fails while the lobby makes its table (New, FirstSeat) or counts its round
// (Outcome) ends that question or table only.
func TestGameFaultInTheLobby(t *testing.T) {
	var logged syncBuf
	r, _ := lobbyRoom(t, Config{Games: []kit.Def{fragileDef(), coinDef("coin")}, Log: log.New(&logged, "", 0)})
	a, _ := enterAs(t, r, "Anna", addrN(1), newKey(), "fragile", "coin")
	b, _ := enterAs(t, r, "Ben", addrN(2), newKey(), "fragile", "coin")
	askFor(t, r, a, b, "fragile", `{"at":"new"}`, "me", 400)
	askFor(t, r, a, b, "fragile", `{"at":"first"}`, "me", 400)
	askFor(t, r, a, b, "fragile", `{"at":"outcome"}`, "me", 200)
	l := now(t, r, b)
	if len(l.Asks) != 1 {
		t.Fatalf("no question: %+v", l)
	}
	l = lob(t, must(t, lpost(r, b, "answer", link.AnswerReq{Ask: l.Asks[0].ID, Yes: true}), 200))
	if l.Table == nil || l.Table.Ticket == nil {
		t.Fatalf("no table: %+v", l)
	}
	tok := l.Table.Ticket.Token
	st := state(t, must(t, call(r, req{path: "/api/act", body: `{"n":1,"act":{"win":true}}`, token: tok, remote: b.remote}), 200))
	if st.Ended != link.EndedClosed {
		t.Fatalf("the table of the failed game did not end: %+v", st)
	}
	answers(t, r)
	closes(t, r)
	if strings.Contains(logged.String(), "secret") || !strings.Contains(logged.String(), "game failed in new: fragile") ||
		!strings.Contains(logged.String(), "game failed in outcome: fragile") {
		t.Fatalf("log: %q", logged.String())
	}
}

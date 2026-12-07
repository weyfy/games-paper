package room

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"testing"
	"time"

	"gamespaper/kit"
	"gamespaper/link"
)

// crowd is a tiny game for up to six devices (kit.Crowd): seat 0 starts it; then the seats take turns.
// An absent seat on its turn passes after 45 s away; a gone seat passes at once.
type crowd struct {
	seats   int
	started bool
	turn    int
	moves   int
	absent  []string
}

func (g *crowd) View() any                   { return g.ViewFor(0) }
func (g *crowd) Act(a json.RawMessage) error { return g.ActFor(0, a) }
func (g *crowd) Save() ([]byte, error)       { return json.Marshal(map[string]int{"moves": g.moves}) }
func (g *crowd) Seats() int                  { return g.seats }
func (g *crowd) Open() bool                  { return !g.started }
func (g *crowd) ViewFor(seat int) any {
	return map[string]any{"started": g.started, "turn": g.turn, "moves": g.moves, "seat": seat}
}

func (g *crowd) ActFor(seat int, raw json.RawMessage) error {
	var a struct {
		Start bool `json:"start"`
		Move  bool `json:"move"`
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	switch {
	case a.Start && seat == 0 && !g.started:
		g.started = true
	case a.Move && g.started && seat == g.turn:
		g.moves++
		g.turn = (g.turn + 1) % g.seats
	default:
		return kit.Errorf("not now")
	}
	return nil
}

func (g *crowd) Absent(seat int, away time.Duration) bool {
	if !g.started || seat != g.turn || away < 45*time.Second {
		return false
	}
	what := "away"
	if away == kit.Gone {
		what = "gone"
	}
	g.absent = append(g.absent, fmt.Sprintf("%d %s", seat, what))
	g.moves++
	g.turn = (g.turn + 1) % g.seats
	return true
}

func crowdDef(seats int, last **crowd) kit.Def {
	return kit.Def{ID: "crowd", Title: "Crowd", New: func(json.RawMessage, *rand.Rand) (kit.Game, error) {
		g := &crowd{seats: seats}
		*last = g
		return g, nil
	}, Load: func([]byte) (kit.Game, error) { return nil, kit.Errorf("no") }, CheckView: func(json.RawMessage) error { return nil }}
}

func joinAt(t *testing.T, r *Room, code, remote string, seat int) link.Ticket {
	t.Helper()
	x := must(t, call(r, req{path: "/api/join", body: `{"code":"` + code + `"}`, remote: remote}), 200)
	tk, err := link.ParseTicket([]byte(x.body))
	if err != nil || tk.Seat != seat {
		t.Fatalf("bad ticket %q (want seat %d): %v", x.body, seat, err)
	}
	return tk
}

func act(t *testing.T, r *Room, tok string, n int, a string, code int) res {
	t.Helper()
	return must(t, call(r, req{path: "/api/act", body: fmt.Sprintf(`{"n":%d,"act":%s}`, n, a), token: tok}), code)
}

// Six seats: five devices join one by one; the code closes when the last seat is taken.
func TestSixSeatsJoinInTurn(t *testing.T) {
	var g *crowd
	r, _ := newRoom(t, Config{Games: []kit.Def{crowdDef(6, &g)}})
	x := must(t, call(r, req{path: "/api/new", body: `{"game":"crowd"}`}), 200)
	host, _ := link.ParseTicket([]byte(x.body))
	if host.Code == "" {
		t.Fatal("no code for a table of six")
	}
	for i := 1; i < 6; i++ {
		joinAt(t, r, host.Code, fmt.Sprintf("[fd00::%d]:1", 30+i), i)
		st := look(t, r, host.Token)
		if (i < 5) != (st.Code == host.Code) || st.Seats != 6 || len(st.Peers) != 6 {
			t.Fatalf("after join %d: %+v", i, st)
		}
	}
	must(t, call(r, req{path: "/api/join", body: `{"code":"` + host.Code + `"}`, remote: "[fd00::50]:1"}), 404)
}

// The opener starts with three of six seats taken: the code closes, the empty seats read "left", a late
// device gets "no game has this code", and a rotation of codes never reopens the table.
func TestStartClosesTheCode(t *testing.T) {
	var g *crowd
	r, _ := newRoom(t, Config{Games: []kit.Def{crowdDef(6, &g)}})
	x := must(t, call(r, req{path: "/api/new", body: `{"game":"crowd"}`}), 200)
	host, _ := link.ParseTicket([]byte(x.body))
	joinAt(t, r, host.Code, "[fd00::31]:1", 1)
	joinAt(t, r, host.Code, "[fd00::32]:1", 2)
	st := state(t, act(t, r, host.Token, 1, `{"start":true}`, 200))
	if st.Code != "" {
		t.Fatalf("the code stays after the start: %+v", st)
	}
	want := []string{"here", "here", "here", "left", "left", "left"}
	for i, p := range st.Peers {
		if p != want[i] {
			t.Fatalf("peers %v, want %v", st.Peers, want)
		}
	}
	must(t, call(r, req{path: "/api/join", body: `{"code":"` + host.Code + `"}`, remote: "[fd00::33]:1"}), 404)
	r.mu.Lock()
	r.rotate()
	n := len(r.codes)
	r.mu.Unlock()
	if n != 0 {
		t.Fatalf("a rotation gave a started table a new code")
	}
}

// A seat that is away on its turn is played by the game, but only when another seat asks; a seat that holds
// a request is never judged; a seat that leaves is played as gone and the table goes on.
func TestAbsentSeatOnlyOnRequests(t *testing.T) {
	var g *crowd
	r, c := newRoom(t, Config{Games: []kit.Def{crowdDef(3, &g)}, Hold: 5 * time.Second})
	x := must(t, call(r, req{path: "/api/new", body: `{"game":"crowd"}`}), 200)
	host, _ := link.ParseTicket([]byte(x.body))
	b := joinAt(t, r, host.Code, "[fd00::31]:1", 1)
	cc := joinAt(t, r, host.Code, "[fd00::32]:1", 2)
	act(t, r, host.Token, 1, `{"start":true}`, 200)
	act(t, r, host.Token, 2, `{"move":true}`, 200) // seat 1's turn now
	c.add(44 * time.Second)
	look(t, r, host.Token)
	if len(g.absent) != 0 {
		t.Fatalf("judged before 45 s: %v", g.absent)
	}
	c.add(2 * time.Second)
	r.mu.Lock()
	before := len(g.absent)
	r.mu.Unlock()
	if before != 0 {
		t.Fatal("the room acted without a request")
	}
	st := look(t, r, host.Token)
	if len(g.absent) != 2 || g.absent[0] != "1 away" || g.absent[1] != "2 away" || g.turn != 0 {
		t.Fatalf("absent %v turn %d", g.absent, g.turn)
	}
	_ = st
	// Seat 1 holds a request: it is here, even after a long time.
	act(t, r, host.Token, 3, `{"move":true}`, 200) // seat 1's turn
	done := make(chan res)
	go func() {
		done <- call(r, req{path: fmt.Sprintf("/api/view?since=%d", look(t, r, b.Token).Seq), token: b.Token})
	}()
	deadline := time.Now().Add(2 * time.Second)
	for {
		r.mu.Lock()
		p := r.tokens[b.Token].t.seats[1].polls
		r.mu.Unlock()
		if p > 0 || time.Now().After(deadline) {
			break
		}
		time.Sleep(time.Millisecond)
	}
	c.add(time.Minute)
	look(t, r, cc.Token)
	if len(g.absent) != 2 {
		t.Fatalf("a seat with a held request was judged: %v", g.absent)
	}
	act(t, r, b.Token, 1, `{"move":true}`, 200) // wakes the held request
	<-done
	act(t, r, cc.Token, 1, `{"move":true}`, 200)
	act(t, r, host.Token, 4, `{"move":true}`, 200) // seat 1's turn again
	// Seat 1 leaves: the table goes on, the game plays seat 1 as gone, its token is dead.
	must(t, call(r, req{path: "/api/leave", body: `{}`, token: b.Token}), 200)
	if g.absent[len(g.absent)-1] != "1 gone" {
		t.Fatalf("absent %v", g.absent)
	}
	st = look(t, r, host.Token)
	if st.Ended != "" || st.Peers[1] != link.PeerLeft {
		t.Fatalf("after seat 1 left: %+v", st)
	}
	must(t, call(r, req{path: "/api/view?since=0", token: b.Token}), 410)
	// The opener leaves: the table ends for all.
	must(t, call(r, req{path: "/api/leave", body: `{}`, token: host.Token}), 200)
	if st := look(t, r, cc.Token); st.Ended != link.EndedLeft {
		t.Fatalf("after the opener left: %+v", st)
	}
}

// One address with six-seat tables: still 4 tables at most, so at most 24 seats and tokens; the room holds
// at most 16 tables of 6, 96 tokens.
func TestSixSeatsKeepTheLimits(t *testing.T) {
	var g *crowd
	r, _ := newRoom(t, Config{Games: []kit.Def{crowdDef(6, &g)}})
	const me = "[fd00::66]:1"
	for k := 0; k < 4; k++ {
		x := must(t, call(r, req{path: "/api/new", body: `{"game":"crowd"}`, remote: me}), 200)
		tk, _ := link.ParseTicket([]byte(x.body))
		for i := 1; i < 6; i++ {
			joinAt(t, r, tk.Code, me, i)
		}
	}
	must(t, call(r, req{path: "/api/new", body: `{"game":"crowd"}`, remote: me}), 429)
	r.mu.Lock()
	n := len(r.tokens)
	r.mu.Unlock()
	if n != 24 {
		t.Fatalf("%d tokens, want 24", n)
	}
}

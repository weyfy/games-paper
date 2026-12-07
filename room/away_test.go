package room

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"gamespaper/link"
)

// These tests run on the real clock with a short away time: a held request must wake when someone else turns
// away, not at the end of its own hold (found with two emulators: the asker's card said "Ben is away" while
// Ben's tablet already showed the question, and a sleeping tablet showed as here for up to two minutes).

const testAway = 300 * time.Millisecond

func heldLobby(r *Room, d dev, since uint64) (chan res, time.Time) {
	got := make(chan res, 1)
	go func() { got <- lget(r, d, since) }()
	return got, time.Now()
}

func within(t *testing.T, got chan res, start time.Time, limit time.Duration) link.Lobby {
	t.Helper()
	select {
	case x := <-got:
		if d := time.Since(start); d > limit {
			t.Fatalf("the held request answered after %v", d)
		}
		return lob(t, must(t, x, 200))
	case <-time.After(5 * time.Second):
		t.Fatal("the held request did not wake")
	}
	return link.Lobby{}
}

func TestLobbyAwayAndBackWakeTheOthers(t *testing.T) {
	r, _ := lobbyRoom(t, Config{Now: time.Now, Away: testAway, Hold: 20 * time.Second})
	anna, ben := enter(t, r, "Anna", 1), enter(t, r, "Ben", 2)
	l := now(t, r, anna)
	if person(l, ben.id).State != link.PersonHere {
		t.Fatalf("%+v", l.People)
	}
	// Ben's tablet sleeps: Anna's held request tells it once his 300 ms are up.
	got, start := heldLobby(r, anna, l.Seq)
	waitLobbyPolls(t, r, 1)
	l = within(t, got, start, 2*time.Second)
	if person(l, ben.id).State != link.PersonAway {
		t.Fatalf("Ben is not away: %+v", l.People)
	}
	// Ben wakes: Anna's next held request tells it at once.
	got, _ = heldLobby(r, anna, l.Seq)
	waitLobbyPolls(t, r, 1)
	start = time.Now()
	now(t, r, ben)
	l = within(t, got, start, time.Second)
	if person(l, ben.id).State != link.PersonHere {
		t.Fatalf("Ben is back but Anna sees %+v", l.People)
	}
}

// A tablet whose held request breaks off (it sleeps, its Wi-Fi goes) turns away 300 ms later; a request that
// began while it still held one must hear that too.
func TestLobbyAwayAfterAHeldRequestBreaksOff(t *testing.T) {
	r, _ := lobbyRoom(t, Config{Now: time.Now, Away: testAway, Hold: 20 * time.Second})
	anna, ben := enter(t, r, "Anna", 1), enter(t, r, "Ben", 2)
	seq := now(t, r, ben).Seq
	ctx, stop := context.WithCancel(context.Background())
	benDone := make(chan int, 1)
	go func() {
		hq := httptest.NewRequest(http.MethodGet, fmt.Sprintf("http://room/api/lobby?since=%d", seq), nil).WithContext(ctx)
		hq.RemoteAddr, hq.Host = ben.remote, "[fd00::5]:8116"
		hq.Header.Set("Authorization", "Bearer "+ben.tok)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, hq)
		benDone <- w.Code
	}()
	waitLobbyPolls(t, r, 1)
	l := now(t, r, anna)
	got, start := heldLobby(r, anna, l.Seq)
	waitLobbyPolls(t, r, 2)
	time.Sleep(2 * testAway) // longer than the away time: Ben's open request keeps him here
	select {
	case <-got:
		t.Fatal("Anna's request woke while Ben still held his")
	default:
	}
	stop()
	<-benDone
	l = within(t, got, start, 4*testAway+time.Second)
	if person(l, ben.id).State != link.PersonAway {
		t.Fatalf("Ben is not away: %+v", l.People)
	}
}

func TestSeatAwayWakesTheOtherSeat(t *testing.T) {
	r, _ := newRoom(t, Config{Now: time.Now, Away: testAway, Hold: 20 * time.Second})
	a := host(t, r, "")
	join(t, r, a.Code, "[fd00::30]:1")
	st := look(t, r, a.Token)
	if st.Peers[1] != link.PeerHere {
		t.Fatalf("peers %v", st.Peers)
	}
	got := make(chan res, 1)
	start := time.Now()
	go func() { got <- call(r, req{path: fmt.Sprintf("/api/view?since=%d", st.Seq), token: a.Token}) }()
	select {
	case x := <-got:
		if d := time.Since(start); d > 2*time.Second {
			t.Fatalf("the held view answered after %v", d)
		}
		if st := state(t, must(t, x, 200)); st.Peers[1] != link.PeerAway {
			t.Fatalf("the silent seat is not away: %v", st.Peers)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the held view did not wake")
	}
}

// Nobody turns away: a held request stays held to its end, however often other requests come and go.
func TestHeldRequestsStayHeldWhileAllAreHere(t *testing.T) {
	r, _ := lobbyRoom(t, Config{Now: time.Now, Away: 10 * time.Second, Hold: 600 * time.Millisecond})
	anna, ben := enter(t, r, "Anna", 1), enter(t, r, "Ben", 2)
	l := now(t, r, anna)
	got, start := heldLobby(r, anna, l.Seq)
	waitLobbyPolls(t, r, 1)
	for range 5 {
		now(t, r, ben)
		time.Sleep(50 * time.Millisecond)
	}
	x := <-got
	if d := time.Since(start); d < 550*time.Millisecond {
		t.Fatalf("answered after %v, before the hold's end", d)
	}
	if lob(t, must(t, x, 200)).Seq != l.Seq {
		t.Fatal("the lobby changed while nobody did anything")
	}
}

// After a round both tablets hold the lobby's request. When one leaves the table (Another game), the other's
// held lobby request wakes at once and shows no table, so its end card can say so (found with two emulators:
// the end card waited for the whole hold).
func TestLeavingALobbyTableWakesTheLobby(t *testing.T) {
	r, _ := lobbyRoom(t, Config{Now: time.Now, Away: 10 * time.Second, Hold: 20 * time.Second})
	anna, ben := enter(t, r, "Anna", 1), enter(t, r, "Ben", 2)
	l := lob(t, askFor(t, r, ben, anna, "coin", `{}`, link.FirstMe, 200))
	a := lob(t, must(t, lpost(r, anna, "answer", link.AnswerReq{Ask: l.Asked.ID, Yes: true}), 200))
	annaTok := a.Table.Ticket.Token
	look(t, r, annaTok)
	must(t, call(r, req{path: "/api/act", body: `{"n":1,"act":{"win":true}}`, token: annaTok}), 200)
	l = now(t, r, ben)
	if l.Table == nil {
		t.Fatal("Ben has no table before the end")
	}
	got, start := heldLobby(r, ben, l.Seq)
	waitLobbyPolls(t, r, 1)
	must(t, call(r, req{path: "/api/leave", body: `{}`, token: annaTok}), 200)
	if l = within(t, got, start, time.Second); l.Table != nil {
		t.Fatalf("Ben's lobby still shows the table: %+v", l.Table)
	}
}

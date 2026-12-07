package link_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gamespaper/games/seabattle"
	"gamespaper/link"
)

const key1 = "00000000000000000000000000000001"

// step runs the hall's next step to its end, as the helper does, and tells whether one ran.
func hstep(t *testing.T, h *link.Hall) bool {
	t.Helper()
	job, _ := h.Think()
	if job == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if apply := job(ctx); apply != nil {
		apply()
	}
	return true
}

func person(id int, name string) string {
	return fmt.Sprintf(`{"id":%d,"name":%q,"sign":0,"state":"here","proto":1,"games":["seabattle"]}`, id, name)
}

// A hostile room's lobby never reaches the screen: every field is checked before use.
func TestHallRefusesHostileLobbies(t *testing.T) {
	link.FastRetries(t)
	good := `{"seq":1,"me":1,"people":[` + person(1, "Anna") + `],"asks":[]}`
	for _, lobby := range []string{
		`{"seq":1,"me":1,"people":[` + person(1, "<b>Anna</b>") + `],"asks":[]}`,
		`{"seq":1,"me":1,"people":[` + person(1, "Anna‮") + `],"asks":[]}`,
		`{"seq":1,"me":1,"people":[` + person(1, "Anna\n") + `],"asks":[]}`,
		`{"seq":1,"me":1,"people":[` + person(1, strings.Repeat("A", 16)) + `],"asks":[]}`,
		`{"seq":1,"me":2,"people":[` + person(1, "Anna") + `],"asks":[]}`,
		`{"seq":1,"me":1,"people":[` + person(1, "Anna") + `,` + person(1, "Ben") + `],"asks":[]}`,
		`{"seq":1,"me":1,"people":[` + strings.Repeat(person(1, "A")+",", 9) + person(9, "B") + `],"asks":[]}`,
		`{"seq":1,"me":1,"people":[{"id":1,"name":"Anna","sign":9,"state":"here","proto":1,"games":[]}],"asks":[]}`,
		`{"seq":1,"me":1,"people":[{"id":1,"name":"Anna","sign":0,"state":"boss","proto":1,"games":[]}],"asks":[]}`,
		`{"seq":1,"me":1,"people":[{"id":1,"name":"Anna","sign":0,"state":"here","proto":1,"games":["../x"]}],"asks":[]}`,
		`{"seq":1,"me":1,"people":[` + person(1, "Anna") + `],"asks":[{"id":1,"from":7,"to":1,"game":"seabattle","first":"me","state":"open"}]}`,
		`{"seq":1,"me":1,"people":[` + person(1, "Anna") + `,` + person(2, "Ben") + `],"asks":[{"id":1,"from":2,"to":1,"game":"seabattle","first":"turn","state":"open"}]}`,
		`{"seq":1,"me":1,"people":[` + person(1, "Anna") + `],"asks":[],"asked":{"id":1,"from":2,"to":1,"game":"seabattle","first":"me","state":"open"}}`,
		`{"seq":1,"me":1,"people":[` + person(1, "Anna") + `],"asks":[],"table":{"game":"seabattle","seat":0,"with":1,"names":["Anna","Ben"],"signs":[0,1],"wins":[0,0]}}`,
		`{"seq":1,"me":1,"people":[` + person(1, "Anna") + `],"asks":[],"table":{"game":"seabattle","seat":0,"with":2,"names":["Anna","Ben"],"signs":[0,1],"wins":[-1,0]}}`,
		`{"seq":1,"me":1,"people":[` + person(1, "Anna") + `],"asks":[],"table":{"game":"seabattle","seat":0,"with":2,"names":["Anna","B\u0000"],"signs":[0,1],"wins":[0,0]}}`,
		`{"seq":1,"me":1,"people":[` + person(1, "Anna") + `],"asks":[],"table":{"ticket":{"seat":1,"token":"` + key1 + `","game":"seabattle"},"game":"seabattle","seat":0,"with":2,"names":["Anna","Ben"],"signs":[0,1],"wins":[0,0]}}`,
		`{"seq":1,"me":1,"people":[` + person(1, "Anna") + `],"asks":[],"table":{"ticket":{"seat":0,"token":"` + key1 + `","game":"seabattle","code":"123456"},"game":"seabattle","seat":0,"with":2,"names":["Anna","Ben"],"signs":[0,1],"wins":[0,0]}}`,
		`{"seq":1,"me":1,"people":[` + person(1, "Anna") + `],"asks":[],"table":{"game":"seabattle","seat":0,"with":2,"names":["Anna","Ben"],"signs":[0,1],"wins":[0,0],"opts":[1]}}`,
		`{"seq":1,"me":1,"people":[` + person(1, "Anna") + `],"asks":[],"admin":true}`,
		good + ` {}`,
		`{"seq":1,"me":1,"people":[` + person(1, "Anna") + `],"asks":[` + strings.Repeat(`{},`, 3000) + `{}]}`,
	} {
		if _, err := link.ParseLobby([]byte(lobby)); err == nil {
			t.Errorf("taken: %.200s", lobby)
		}
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
			switch q.URL.Path {
			case "/api/hello":
				fmt.Fprint(w, `{"room":"gamesroom","v":1,"games":[{"id":"seabattle","title":"Sea battle"}]}`)
			case "/api/lobby/enter":
				fmt.Fprintf(w, `{"token":%q,"lobby":%s}`, key1, lobby)
			}
		}))
		h := link.NewHall(link.Settings{Address: strings.TrimPrefix(srv.URL, "http://"), Name: "Anna", Key: key1}, []string{"seabattle"})
		if err := h.Connect(); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 20 && hstep(t, h); i++ {
		}
		if v := h.View(); v.State != "offline" || len(v.People) != 0 {
			t.Errorf("hall %+v after %.100s", v, lobby)
		}
		if job, _ := h.Think(); job != nil {
			t.Error("offline, and still a step to run")
		}
		srv.Close()
	}
	if _, err := link.ParseLobby([]byte(good)); err != nil {
		t.Fatal(err)
	}
}

// The room does not answer: after the back-off the hall rests (nothing runs) until Try again.
func TestHallOfflineRunsNothingUntilTryAgain(t *testing.T) {
	link.FastRetries(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close() // nobody listens: connection refused
	h := link.NewHall(link.Settings{Address: addr, Name: "Anna", Key: key1, Label: "the box"}, []string{"seabattle"})
	if err := h.Connect(); err != nil {
		t.Fatal(err)
	}
	n := 0
	for hstep(t, h) {
		n++
		if n > 20 {
			t.Fatal("no end")
		}
	}
	if v := h.View(); v.State != "offline" || v.Text != "The box does not answer." {
		t.Fatalf("%+v", v)
	}
	h.Retry()
	if job, _ := h.Think(); job == nil {
		t.Fatal("Try again runs nothing")
	}
}

// Leave tells the room within one second, even when the room hangs.
func TestHallLeaveHasOneSecond(t *testing.T) {
	block := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		switch q.URL.Path {
		case "/api/hello":
			fmt.Fprint(w, `{"room":"gamesroom","v":1,"games":[{"id":"seabattle","title":"Sea battle"}]}`)
		case "/api/lobby/enter":
			fmt.Fprintf(w, `{"token":%q,"lobby":{"seq":1,"me":1,"people":[%s],"asks":[]}}`, key1, person(1, "Anna"))
		case "/api/lobby/leave":
			<-block
		}
	}))
	defer srv.Close()
	defer close(block)
	h := link.NewHall(link.Settings{Address: strings.TrimPrefix(srv.URL, "http://"), Name: "Anna", Key: key1}, []string{"seabattle"})
	h.Connect()
	hstep(t, h)
	hstep(t, h)
	if h.View().State != "on" {
		t.Fatal(h.View())
	}
	start := time.Now()
	h.Leave()()
	if d := time.Since(start); d > 1200*time.Millisecond {
		t.Fatalf("leave took %v", d)
	}
	if job, _ := h.Think(); job != nil || h.On() {
		t.Fatal("something runs after leave")
	}
}

func TestHallNeedsNameRoomAndKey(t *testing.T) {
	for _, s := range []link.Settings{{Name: "Anna", Key: key1}, {Address: "room.example:8116", Key: key1},
		{Address: "room.example:8116", Name: "Anna"}} {
		if link.NewHall(s, nil).Connect() == nil {
			t.Errorf("connected with %+v", s)
		}
	}
	if !link.ValidLabel("the game room") || link.ValidLabel("the <b>") || link.ValidLabel(" x") ||
		link.ValidLabel(strings.Repeat("a", 31)) || link.ValidLabel("a‮b") {
		t.Fatal("label check")
	}
}

func TestPairedSaves(t *testing.T) {
	def := seabattle.Def()
	tb := link.Table{Ticket: &link.Ticket{Seat: 1, Token: key1, Game: "seabattle"}, Game: "seabattle", Seat: 1, With: 4,
		Names: []string{"Anna", "Ben"}, Signs: []int{0, 1}, Wins: []int{2, 1}, Opts: json.RawMessage(`{"mode":"linked"}`)}
	set := link.Settings{Address: "room.example:8116"}
	p, err := link.Seat(def, set, tb)
	if err != nil {
		t.Fatal(err)
	}
	b, err := p.Save()
	if err != nil || !link.IsPairedSave(b) {
		t.Fatalf("%s %v", b, err)
	}
	q, err := link.LoadPaired(b, def, set)
	if err != nil {
		t.Fatalf("%s: %v", b, err)
	}
	if q.With() != 4 || string(q.Opts()) != `{"mode":"linked"}` {
		t.Fatal("lost")
	}
	var lv struct {
		Link struct {
			Names []string `json:"names"`
			With  string   `json:"with"`
			Wins  []int    `json:"wins"`
			Seat  int      `json:"seat"`
		} `json:"link"`
	}
	vb, _ := json.Marshal(q.View())
	json.Unmarshal(vb, &lv)
	if lv.Link.With != "Anna" || lv.Link.Seat != 1 || lv.Link.Wins[0] != 2 {
		t.Fatalf("%s", vb)
	}
	s := string(b)
	for _, bad := range []string{
		strings.Replace(s, `"Anna"`, `"<b>"`, 1),
		strings.Replace(s, `"wins":[2,1]`, `"wins":[2]`, 1),
		strings.Replace(s, `"with":4`, `"with":0`, 1),
		strings.Replace(s, `"v":1,"with"`, `"v":2,"with"`, 1),
		strings.Replace(s, `"together":{`, `"together":{"x":1,`, 1),
		strings.Replace(s, `"seat":1`, `"seat":5`, 1),
		`{"together":{}}`, `{"link":{},"together":null}`,
	} {
		if bad == s {
			t.Fatalf("the test did not change %s", s)
		}
		if _, err := link.LoadPaired([]byte(bad), def, set); err == nil {
			t.Errorf("loaded %s", bad)
		}
	}
	if _, err := link.Seat(def, set, link.Table{Game: "seabattle"}); err == nil {
		t.Fatal("a seat without a ticket")
	}
}

func FuzzParseLobby(f *testing.F) {
	f.Add(`{"seq":1,"me":1,"people":[` + person(1, "Anna") + `],"asks":[]}`)
	f.Add(`{"token":"` + key1 + `","lobby":{"seq":1,"me":1,"people":[` + person(1, "Anna") + `],"asks":[]}}`)
	f.Fuzz(func(t *testing.T, s string) {
		if l, err := link.ParseLobby([]byte(s)); err == nil {
			b, _ := json.Marshal(l)
			if _, err := link.ParseLobby(b); err != nil {
				t.Fatalf("taken %q, but not again: %v", s, err)
			}
		}
		link.ParseEntry([]byte(s))
		link.ParseEnter([]byte(s))
		link.ParseAsk([]byte(s))
		link.ParseAnswer([]byte(s))
		link.ParseTakeBack([]byte(s))
		link.LoadPaired([]byte(s), seabattle.Def(), link.Settings{})
	})
}

// A hostile room answers every held lobby request at once with a new lobby, forever. The hall uses the same
// token bucket as a table's view requests (remote.go): over 10 minutes at most Burst + 10 min / Refill + 1
// lobby requests; an honest room (one answer per 90 s hold) is never paced.
func TestHallHostileLobbyIsPaced(t *testing.T) {
	for _, hostile := range []bool{true, false} {
		clk := link.FakeClock(t)
		var mu = make(chan struct{}, 1)
		seq, reqs := 1, 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
			mu <- struct{}{}
			defer func() { <-mu }()
			lobby := func() string {
				return fmt.Sprintf(`{"seq":%d,"me":1,"people":[%s],"asks":[]}`, seq, person(1, "Anna"))
			}
			switch q.URL.Path {
			case "/api/hello":
				fmt.Fprint(w, `{"room":"gamesroom","v":1,"games":[{"id":"seabattle","title":"Sea battle"}]}`)
			case "/api/lobby/enter":
				fmt.Fprintf(w, `{"token":%q,"lobby":%s}`, key1, lobby())
			case "/api/lobby":
				reqs++
				if !hostile {
					clk.Advance(link.Hold) // an honest room holds the request until it runs out
				}
				seq++
				fmt.Fprint(w, lobby())
			}
		}))
		h := link.NewHall(link.Settings{Address: strings.TrimPrefix(srv.URL, "http://"), Name: "Anna", Key: key1}, []string{"seabattle"})
		if err := h.Connect(); err != nil {
			t.Fatal(err)
		}
		start := clk.Now()
		waited := time.Duration(0)
		for clk.Now().Sub(start) < 10*time.Minute {
			before := clk.Now()
			if !hstep(t, h) {
				t.Fatalf("the hall stopped: %+v", h.View())
			}
			if !hostile {
				waited += clk.Now().Sub(before) - link.Hold
			}
		}
		mu <- struct{}{}
		n := reqs
		<-mu
		srv.Close()
		most := link.Burst() + int(10*time.Minute/link.Refill()) + 1
		t.Logf("hostile %v: %d lobby requests in 10 minutes (at most %d)", hostile, n, most)
		if n > most {
			t.Errorf("hostile %v: %d lobby requests in 10 minutes, at most %d", hostile, n, most)
		}
		if !hostile && waited > 0 {
			t.Errorf("an honest room's lobby waited %v for tokens", waited)
		}
	}
}

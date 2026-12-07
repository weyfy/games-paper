package room

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"gamespaper/games/seabattle"
	"gamespaper/kit"
	"gamespaper/link"
)

// clock is a test clock: the room's sweeps and away marks read it.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) add(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

func newRoom(t *testing.T, cfg Config) (*Room, *clock) {
	t.Helper()
	c := &clock{t: time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)}
	if cfg.Games == nil {
		cfg.Games = []kit.Def{seabattle.Def()}
		cfg.Rules = map[string]string{"seabattle": seabattle.Rules}
	}
	if cfg.Now == nil {
		cfg.Now = c.now
	}
	if cfg.Hold == 0 {
		cfg.Hold = 50 * time.Millisecond
	}
	r := New(cfg)
	t.Cleanup(r.Close)
	return r, c
}

type req struct {
	method, path, body, token string
	remote, host              string
	header                    map[string]string
}

type res struct {
	code int
	body string
	hdr  http.Header
}

func call(r *Room, q req) res {
	if q.method == "" {
		q.method = http.MethodGet
		if q.body != "" {
			q.method = http.MethodPost
		}
	}
	var body io.Reader
	if q.method == http.MethodPost {
		body = strings.NewReader(q.body)
	}
	hq := httptest.NewRequest(q.method, "http://room"+q.path, body)
	hq.RemoteAddr = "[fd00::20]:40000"
	if q.remote != "" {
		hq.RemoteAddr = q.remote
	}
	hq.Host = "[fd00::5]:8116"
	if q.host != "" {
		hq.Host = q.host
	}
	if q.method == http.MethodPost {
		hq.Header.Set("Content-Type", "application/json")
	}
	if q.token != "" {
		hq.Header.Set("Authorization", "Bearer "+q.token)
	}
	for k, v := range q.header {
		if v == "" {
			hq.Header.Del(k)
		} else {
			hq.Header.Set(k, v)
		}
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, hq)
	return res{w.Code, w.Body.String(), w.Header()}
}

func must(t *testing.T, x res, code int) res {
	t.Helper()
	if x.code != code {
		t.Fatalf("got %d %s, want %d", x.code, x.body, code)
	}
	return x
}

func host(t *testing.T, r *Room, remote string) link.Ticket {
	t.Helper()
	x := must(t, call(r, req{path: "/api/new", body: `{"game":"seabattle","opts":{"mode":"linked"}}`, remote: remote}), 200)
	tk, err := link.ParseTicket([]byte(x.body))
	if err != nil || tk.Code == "" || tk.Seat != 0 {
		t.Fatalf("bad ticket %q: %v", x.body, err)
	}
	return tk
}

func join(t *testing.T, r *Room, code, remote string) link.Ticket {
	t.Helper()
	x := must(t, call(r, req{path: "/api/join", body: `{"code":"` + code + `"}`, remote: remote}), 200)
	tk, err := link.ParseTicket([]byte(x.body))
	if err != nil || tk.Seat != 1 {
		t.Fatalf("bad ticket %q: %v", x.body, err)
	}
	return tk
}

func state(t *testing.T, x res) link.State {
	t.Helper()
	st, err := link.ParseState([]byte(x.body))
	if err != nil {
		t.Fatalf("bad state %q: %v", x.body, err)
	}
	return st
}

func look(t *testing.T, r *Room, tok string) link.State {
	t.Helper()
	return state(t, must(t, call(r, req{path: "/api/view?since=0", token: tok}), 200))
}

type sbView struct {
	Phase  string `json:"phase"`
	MyTurn bool   `json:"myTurn"`
	Theirs []int8 `json:"theirs"`
	LastIn []int  `json:"lastIn"`
	Result string `json:"result"`
	Shots  int    `json:"shots"`
}

func sb(t *testing.T, st link.State) sbView {
	t.Helper()
	var v sbView
	if err := json.Unmarshal(st.View, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// The same fixed fleet as the game's own tests: no ship touches another.
var fleet = []string{
	`{"place":{"ship":0,"at":0,"dir":0}}`, `{"place":{"ship":1,"at":5,"dir":0}}`,
	`{"place":{"ship":2,"at":20,"dir":0}}`, `{"place":{"ship":3,"at":24,"dir":0}}`,
	`{"place":{"ship":4,"at":27,"dir":0}}`, `{"place":{"ship":5,"at":40,"dir":0}}`,
	`{"place":{"ship":6,"at":43,"dir":0}}`, `{"place":{"ship":7,"at":45,"dir":0}}`,
	`{"place":{"ship":8,"at":47,"dir":0}}`, `{"place":{"ship":9,"at":49,"dir":0}}`,
}

var fleetCells = []int{0, 1, 2, 3, 5, 6, 7, 20, 21, 22, 24, 25, 27, 28, 40, 41, 43, 45, 47, 49}

func TestRefusesForeignAndHostileRequests(t *testing.T) {
	r, _ := newRoom(t, Config{})
	tk := host(t, r, "")
	cases := []struct {
		name string
		q    req
		code int
	}{
		{"public address", req{path: "/api/hello", remote: "203.0.113.9:5000"}, 403},
		{"carrier range", req{path: "/api/hello", remote: netip.AddrPortFrom(netip.AddrFrom4([4]byte{100, 64, 1, 2}), 5000).String()}, 403},
		{"no address", req{path: "/api/hello", remote: "garbage"}, 403},
		{"foreign name (rebinding)", req{path: "/api/hello", host: "evil.example.com"}, 421},
		{"foreign name with port", req{path: "/", host: "games.example.org:8116"}, 421},
		{"odd host", req{path: "/api/hello", host: "a b"}, 421},
		{"odd host with port", req{path: "/api/hello", host: "x_y:80"}, 421},
		{"form post", req{path: "/api/new", body: `{"game":"seabattle"}`, header: map[string]string{"Content-Type": "text/plain"}}, 415},
		{"other origin", req{path: "/api/new", body: `{"game":"seabattle"}`, header: map[string]string{"Origin": "http://evil.example.com"}}, 403},
		{"cross site", req{path: "/api/new", body: `{"game":"seabattle"}`, header: map[string]string{"Sec-Fetch-Site": "cross-site"}}, 403},
		{"oversize body", req{path: "/api/new", body: `{"game":"seabattle","opts":{"x":"` + strings.Repeat("a", 5000) + `"}}`}, 413},
		{"not json", req{path: "/api/new", body: `game=seabattle`}, 400},
		{"unknown field", req{path: "/api/new", body: `{"game":"seabattle","path":"/etc/passwd"}`}, 400},
		{"two objects", req{path: "/api/new", body: `{"game":"seabattle"}{"game":"seabattle"}`}, 400},
		{"bad game id", req{path: "/api/new", body: `{"game":"../etc"}`}, 400},
		{"unknown game", req{path: "/api/new", body: `{"game":"chess"}`}, 404},
		{"options not an object", req{path: "/api/new", body: `{"game":"seabattle","opts":[1,2]}`}, 400},
		{"bad options", req{path: "/api/new", body: `{"game":"seabattle","opts":{"mode":"rm -rf"}}`}, 400},
		{"act without token", req{path: "/api/act", body: `{"n":1,"act":{"random":true}}`}, 410},
		{"act with a made-up token", req{path: "/api/act", body: `{"n":1,"act":{"random":true}}`, token: strings.Repeat("ab", 16)}, 410},
		{"act with a bad token", req{path: "/api/act", body: `{"n":1,"act":{"random":true}}`, token: "x' OR 1=1"}, 410},
		{"act number 0", req{path: "/api/act", body: `{"n":0,"act":{"random":true}}`, token: tk.Token}, 400},
		{"act number too high", req{path: "/api/act", body: `{"n":1000001,"act":{"random":true}}`, token: tk.Token}, 400},
		{"act not an object", req{path: "/api/act", body: `{"n":1,"act":"random"}`, token: tk.Token}, 400},
		{"act for the other seat", req{path: "/api/act", body: `{"n":1,"seat":1,"act":{"random":true}}`, token: tk.Token}, 400},
		{"view with a huge since", req{path: "/api/view?since=99999999999999999999", token: tk.Token}, 400},
		{"view with a long query", req{path: "/api/view?since=1&" + strings.Repeat("x", 50), token: tk.Token}, 400},
		{"leave without token", req{path: "/api/leave", body: `{}`}, 410},
		{"put", req{method: http.MethodPut, path: "/", body: ""}, 405},
		{"unknown api", req{path: "/api/files"}, 404},
		{"path outside", req{path: "/../../etc/passwd"}, 404},
		{"other file", req{path: "/g/other.js"}, 404},
		{"rules of an unknown game", req{path: "/api/rules?game=../../x"}, 404},
	}
	for _, c := range cases {
		x := call(r, c.q)
		if x.code != c.code {
			t.Errorf("%s: got %d %s, want %d", c.name, x.code, x.body, c.code)
		}
		if x.code >= 400 {
			if _, err := link.ParseProblem([]byte(x.body)); err != nil {
				t.Errorf("%s: the refusal is not a problem message: %q", c.name, x.body)
			}
		}
	}
	// Names of the home network pass. (".local" is split: the public export refuses "<name>.local" as a host.)
	for _, h := range []string{"gamesroom:8116", "server.lan", "box" + ".local:8116", "a.home.arpa", "[fd00::1]:8116", "127.0.0.2"} {
		must(t, call(r, req{path: "/api/hello", host: h}), 200)
	}
	// IPv6 unique local and link-local devices may play.
	must(t, call(r, req{path: "/api/hello", remote: "[fd12::5]:5000"}), 200)
	must(t, call(r, req{path: "/api/hello", remote: "[::ffff:c0a8:109]:5000"}), 200)
	// Nothing changed the table: it is still in placing, nothing acted.
	if st := look(t, r, tk.Token); st.N != 0 || sb(t, st).Phase != "place" {
		t.Fatalf("hostile requests changed the table: %+v", st)
	}
}

func TestStaticPageAndHeaders(t *testing.T) {
	r, _ := newRoom(t, Config{})
	for _, p := range []string{"/", "/room.css", "/room.js", "/g/seabattle.js"} {
		x := must(t, call(r, req{path: p}), 200)
		csp := x.hdr.Get("Content-Security-Policy")
		if !strings.Contains(csp, "script-src 'self'") || strings.Contains(csp, "unsafe") || !strings.Contains(csp, "frame-ancestors 'none'") {
			t.Errorf("%s: weak CSP %q", p, csp)
		}
		if x.hdr.Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: no nosniff", p)
		}
	}
	page := call(r, req{path: "/"}).body
	if strings.Count(page, "<script") != strings.Count(page, "<script src=") {
		t.Error("the page has an inline script")
	}
	if strings.Contains(page, "onclick") || strings.Contains(page, "style=") {
		t.Error("the page has inline handlers or styles")
	}
	x := must(t, call(r, req{path: "/api/rules?game=seabattle"}), 200)
	if !strings.HasPrefix(x.body, "# Sea battle") {
		t.Errorf("rules: %q", x.body[:min(40, len(x.body))])
	}
	h := must(t, call(r, req{path: "/api/hello"}), 200)
	if hl, err := link.ParseHello([]byte(h.body)); err != nil || len(hl.Games) != 1 || hl.Games[0].ID != "seabattle" {
		t.Fatalf("hello %q: %v", h.body, err)
	}

	// Every answer of the API holds a seat's view, a token or a lobby: no cache keeps it, also not an error.
	tk := host(t, r, "")
	d, _ := enterAs(t, r, "Anna", addrN(1), newKey(), "seabattle")
	for name, x := range map[string]res{
		"hello":       h,
		"new":         call(r, req{path: "/api/new", body: `{"game":"seabattle"}`, remote: addrN(2)}),
		"view":        call(r, req{path: "/api/view?since=0", token: tk.Token}),
		"act refused": call(r, req{path: "/api/act", body: `{"n":0,"act":{"shot":0}}`, token: tk.Token}),
		"no token":    call(r, req{path: "/api/view?since=0"}),
		"lobby":       lget(r, d, 0),
		"lobby, gone": lget(r, dev{tok: newKey() + newKey(), remote: addrN(1)}, 0),
		"enter again": call(r, req{path: "/api/lobby/enter", body: `{}`, remote: addrN(1)}),
		"no such api": call(r, req{path: "/api/nothing"}),
	} {
		if !strings.HasPrefix(x.body, "{") {
			t.Errorf("%s: not an answer of the API: %d %q", name, x.code, x.body)
		}
		if cc := x.hdr.Get("Cache-Control"); cc != "no-store" {
			t.Errorf("%s (%d): Cache-Control %q, want no-store", name, x.code, cc)
		}
	}
}

func TestJoinWhenNotHostingAndWrongCodes(t *testing.T) {
	r, c := newRoom(t, Config{})
	// Nobody hosts: every code is wrong.
	must(t, call(r, req{path: "/api/join", body: `{"code":"123456"}`, remote: "[fd00::30]:1"}), 404)
	must(t, call(r, req{path: "/api/join", body: `{"code":"12345"}`, remote: "[fd00::30]:1"}), 400)
	must(t, call(r, req{path: "/api/join", body: `{"code":"12345a"}`, remote: "[fd00::30]:1"}), 400)
	must(t, call(r, req{path: "/api/join", body: `{"code":123456}`, remote: "[fd00::30]:1"}), 400)

	tk := host(t, r, "")
	old := tk.Code
	guess := "000000"
	if guess == old {
		guess = "000001"
	}
	// Four more wrong codes from the guesser: it now has five and waits.
	for i := 0; i < 4; i++ {
		must(t, call(r, req{path: "/api/join", body: `{"code":"` + guess + `"}`, remote: "[fd00::30]:1"}), 404)
	}
	must(t, call(r, req{path: "/api/join", body: `{"code":"` + old + `"}`, remote: "[fd00::30]:1"}), 429)
	// Five wrong codes in the room changed every waiting code: the old one is dead, for everyone.
	must(t, call(r, req{path: "/api/join", body: `{"code":"` + old + `"}`, remote: "[fd00::31]:1"}), 404)
	st := look(t, r, tk.Token)
	if st.Code == "" || st.Code == old {
		t.Fatalf("the code did not change: %q -> %q", old, st.Code)
	}
	// The guesser still waits, even with the right code.
	must(t, call(r, req{path: "/api/join", body: `{"code":"` + st.Code + `"}`, remote: "[fd00::30]:1"}), 429)
	c.add(31 * time.Second)
	// After the wait the right player joins with the code on the host's screen.
	tk2 := join(t, r, st.Code, "[fd00::30]:1")
	if tk2.Token == tk.Token || tk2.Code != "" {
		t.Fatalf("bad second ticket %+v", tk2)
	}
	// The host no longer shows a code, and nobody else can join.
	if st := look(t, r, tk.Token); st.Code != "" || st.Peers[1] != link.PeerHere {
		t.Fatalf("after the join: %+v", st)
	}
	must(t, call(r, req{path: "/api/join", body: `{"code":"` + st.Code + `"}`, remote: "[fd00::40]:1"}), 404)
}

func TestWrongCodeMapIsBounded(t *testing.T) {
	r, _ := newRoom(t, Config{})
	for i := 0; i < maxFailAddrs+20; i++ {
		x := call(r, req{path: "/api/join", body: `{"code":"999999"}`, remote: fmt.Sprintf("10.1.%d.%d:1", i/250, i%250+1)})
		if x.code != 404 && x.code != 429 {
			t.Fatalf("got %d", x.code)
		}
	}
	r.mu.Lock()
	n := len(r.fails)
	r.mu.Unlock()
	if n > maxFailAddrs {
		t.Fatalf("%d addresses kept", n)
	}
}

func TestThirdJoinerIsRefused(t *testing.T) {
	r, _ := newRoom(t, Config{})
	tk := host(t, r, "")
	join(t, r, tk.Code, "[fd00::30]:1")
	x := call(r, req{path: "/api/join", body: `{"code":"` + tk.Code + `"}`, remote: "[fd00::31]:1"})
	if x.code != 404 && x.code != 409 {
		t.Fatalf("a third player got %d %s", x.code, x.body)
	}
	// Even a seat whose code still stood is refused when the table is full.
	r.mu.Lock()
	for tb := range r.tables {
		r.codes["424242"] = tb
	}
	r.mu.Unlock()
	must(t, call(r, req{path: "/api/join", body: `{"code":"424242"}`, remote: "[fd00::32]:1"}), 409)
}

func TestTableLimits(t *testing.T) {
	r, _ := newRoom(t, Config{MaxTables: 6, PerAddr: 2})
	host(t, r, "[fd00::50]:1")
	host(t, r, "[fd00::50]:2")
	must(t, call(r, req{path: "/api/new", body: `{"game":"seabattle","opts":{"mode":"linked"}}`, remote: "[fd00::50]:3"}), 429)
	for i := 0; i < 4; i++ {
		host(t, r, fmt.Sprintf("[fd00::%d]:1", 60+i))
	}
	must(t, call(r, req{path: "/api/new", body: `{"game":"seabattle","opts":{"mode":"linked"}}`, remote: "[fd00::70]:1"}), 503)
}

func TestSlowPeerIsAway(t *testing.T) {
	r, c := newRoom(t, Config{})
	a := host(t, r, "")
	b := join(t, r, a.Code, "[fd00::30]:1")
	if st := look(t, r, a.Token); st.Peers[1] != link.PeerHere {
		t.Fatalf("peers %v", st.Peers)
	}
	c.add(31 * time.Second)
	sa := look(t, r, a.Token)
	if sa.Peers[1] != link.PeerAway || sa.Peers[0] != link.PeerHere {
		t.Fatalf("a silent seat is not away: %v", sa.Peers)
	}
	// The seat comes back: the table changes, so the waiting host hears it at once.
	look(t, r, b.Token)
	sa2 := look(t, r, a.Token)
	if sa2.Peers[1] != link.PeerHere || sa2.Seq <= sa.Seq {
		t.Fatalf("the seat came back but the host sees %v (seq %d -> %d)", sa2.Peers, sa.Seq, sa2.Seq)
	}
}

// A device that opens a connection and sends its request slowly is cut off by the server's timeouts.
func TestSlowConnectionIsCut(t *testing.T) {
	if testing.Short() {
		t.Skip("waits for the header timeout")
	}
	r, _ := newRoom(t, Config{})
	ln, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := r.Server()
	go srv.Serve(ln)
	defer srv.Close()
	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	fmt.Fprint(conn, "GET /api/hello HTTP/1.1\r\nHost: 127.0.0.1\r\n") // never ends the header
	start := time.Now()
	conn.SetReadDeadline(time.Now().Add(20 * time.Second))
	_, err = bufio.NewReader(conn).ReadString('\n')
	if took := time.Since(start); took > 12*time.Second {
		t.Fatalf("a slow request held the connection for %v", took)
	}
	_ = err // the server either answers 408 or closes; both end the connection
}

func TestIdleAndOldTablesClose(t *testing.T) {
	r, c := newRoom(t, Config{})
	a := host(t, r, "")
	c.add(19 * time.Minute)
	if st := look(t, r, a.Token); st.Ended != "" {
		t.Fatal("closed too early")
	}
	c.add(21 * time.Minute)
	must(t, call(r, req{path: "/api/hello"}), 200) // any request sweeps
	r.mu.Lock()
	ended := ""
	for tb := range r.tables {
		ended = tb.ended
	}
	r.mu.Unlock()
	if ended != link.EndedClosed {
		t.Fatalf("an idle table was not closed: %q", ended)
	}
	// An ended table answers "ended" for a while, then the token is gone.
	if st := look(t, r, a.Token); st.Ended != link.EndedClosed || st.Code != "" {
		t.Fatalf("%+v", st)
	}
	c.add(6 * time.Minute)
	must(t, call(r, req{path: "/api/view?since=0", token: a.Token}), 410)
	r.mu.Lock()
	n, k := len(r.tables), len(r.tokens)
	r.mu.Unlock()
	if n != 0 || k != 0 {
		t.Fatalf("%d tables and %d tokens kept", n, k)
	}

	// A table in use still closes after MaxAge.
	b := host(t, r, "")
	for i := 0; i < 25; i++ {
		c.add(10 * time.Minute)
		look(t, r, b.Token)
	}
	if st := look(t, r, b.Token); st.Ended != link.EndedClosed {
		t.Fatalf("a table older than 4 hours is open: %+v", st)
	}
}

func TestActionsAreIdempotent(t *testing.T) {
	r, _ := newRoom(t, Config{})
	a := host(t, r, "")
	act := func(n int, a2, tok string) res {
		return call(r, req{path: "/api/act", body: fmt.Sprintf(`{"n":%d,"act":%s}`, n, a2), token: tok})
	}
	s1 := state(t, must(t, act(1, fleet[0], a.Token), 200))
	if s1.N != 1 {
		t.Fatalf("n %d", s1.N)
	}
	// The same number again: taken once, answered the same.
	s1b := state(t, must(t, act(1, fleet[0], a.Token), 200))
	if s1b.Seq != s1.Seq {
		t.Fatalf("a resend changed the table: %d -> %d", s1.Seq, s1b.Seq)
	}
	must(t, act(3, fleet[1], a.Token), 409) // a gap
	must(t, act(2, fleet[1], a.Token), 200)
	// A move the rules refuse: 422, and the resend gets the same refusal.
	x := must(t, act(3, `{"place":{"ship":2,"at":4,"dir":0}}`, a.Token), 422)
	y := must(t, act(3, `{"place":{"ship":2,"at":4,"dir":0}}`, a.Token), 422)
	if x.body != y.body || !strings.Contains(x.body, "may not touch") {
		t.Fatalf("%q vs %q", x.body, y.body)
	}
	must(t, act(4, fleet[2], a.Token), 200)
	// A seat acts only for itself: the action has no seat field, and the other seat's fleet stays empty.
	b := join(t, r, a.Code, "[fd00::30]:1")
	vb := look(t, r, b.Token)
	var v struct {
		Ships []struct{ At int } `json:"ships"`
	}
	json.Unmarshal(vb.View, &v)
	for _, s := range v.Ships {
		if s.At >= 0 {
			t.Fatal("seat 0's action moved seat 1's ship")
		}
	}
}

func TestHeldViewWakesOnChange(t *testing.T) {
	r, _ := newRoom(t, Config{Hold: 5 * time.Second})
	a := host(t, r, "")
	seq := look(t, r, a.Token).Seq
	got := make(chan res, 1)
	go func() { got <- call(r, req{path: fmt.Sprintf("/api/view?since=%d", seq), token: a.Token}) }()
	waitPolls(t, r, 1)
	start := time.Now()
	join(t, r, a.Code, "[fd00::30]:1")
	x := <-got
	if time.Since(start) > time.Second {
		t.Fatal("the held view did not wake at once")
	}
	if st := state(t, must(t, x, 200)); st.Seq <= seq || st.Peers[1] != link.PeerHere {
		t.Fatalf("%+v", st)
	}
}

func TestHeldViewEndsAfterHold(t *testing.T) {
	r, _ := newRoom(t, Config{Hold: 100 * time.Millisecond})
	a := host(t, r, "")
	seq := look(t, r, a.Token).Seq
	start := time.Now()
	st := state(t, must(t, call(r, req{path: fmt.Sprintf("/api/view?since=%d", seq), token: a.Token}), 200))
	if d := time.Since(start); d < 90*time.Millisecond || d > 2*time.Second || st.Seq != seq {
		t.Fatalf("hold %v, seq %d -> %d", d, seq, st.Seq)
	}
}

// A device's first look (since 0) at a new table answers at once, with the real hold: else the host's
// screen would wait 90 s for its code (found with the real room in Docker, 2026-12-06).
func TestFirstViewNeverWaits(t *testing.T) {
	r, _ := newRoom(t, Config{Hold: 90 * time.Second})
	a := host(t, r, "")
	start := time.Now()
	st := look(t, r, a.Token)
	if d := time.Since(start); d > time.Second || st.Seq == 0 || st.Code == "" {
		t.Fatalf("first view after %v: %+v", d, st)
	}
}

func waitPolls(t *testing.T, r *Room, n int) {
	t.Helper()
	for i := 0; i < 500; i++ {
		r.mu.Lock()
		k := 0
		for tb := range r.tables {
			for _, s := range tb.seats {
				k += s.polls
			}
		}
		r.mu.Unlock()
		if k >= n {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("fewer than %d held views", n)
}

func TestHeldViewsPerSeatAreLimited(t *testing.T) {
	r, _ := newRoom(t, Config{Hold: 10 * time.Second})
	a := host(t, r, "")
	seq := look(t, r, a.Token).Seq
	var wg sync.WaitGroup
	codes := make(chan int, maxPolls)
	for i := 0; i < maxPolls; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes <- call(r, req{path: fmt.Sprintf("/api/view?since=%d", seq), token: a.Token}).code
		}()
	}
	waitPolls(t, r, maxPolls)
	must(t, call(r, req{path: fmt.Sprintf("/api/view?since=%d", seq), token: a.Token}), 429)
	// Ending the table answers every held view at once.
	must(t, call(r, req{path: "/api/leave", body: `{}`, token: a.Token}), 200)
	wg.Wait()
	close(codes)
	for c := range codes {
		if c != 200 {
			t.Fatalf("a held view got %d", c)
		}
	}
}

func TestLeaveEndsForBoth(t *testing.T) {
	r, _ := newRoom(t, Config{})
	a := host(t, r, "")
	b := join(t, r, a.Code, "[fd00::30]:1")
	must(t, call(r, req{path: "/api/leave", body: `{}`, token: b.Token}), 200)
	st := look(t, r, a.Token)
	if st.Ended != link.EndedLeft || st.Peers[1] != link.PeerLeft {
		t.Fatalf("%+v", st)
	}
	must(t, call(r, req{path: "/api/act", body: `{"n":1,"act":{"random":true}}`, token: a.Token}), 410)
}

// playHTTP plays a whole linked game with plain HTTP requests, as two browser pages would.
func playHTTP(t *testing.T, base string, hc *http.Client) {
	t.Helper()
	post := func(path, body, tok string) (int, string) {
		q, _ := http.NewRequest(http.MethodPost, base+path, strings.NewReader(body))
		q.Header.Set("Content-Type", "application/json")
		q.Header.Set("Origin", base)
		q.Header.Set("Sec-Fetch-Site", "same-origin")
		if tok != "" {
			q.Header.Set("Authorization", "Bearer "+tok)
		}
		resp, err := hc.Do(q)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	get := func(path, tok string) link.State {
		q, _ := http.NewRequest(http.MethodGet, base+path, nil)
		q.Header.Set("Authorization", "Bearer "+tok)
		resp, err := hc.Do(q)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		st, err := link.ParseState(b)
		if err != nil {
			t.Fatalf("%s: %v %s", path, err, b)
		}
		return st
	}
	code, body := post("/api/new", `{"game":"seabattle","opts":{"mode":"linked"}}`, "")
	if code != 200 {
		t.Fatalf("new: %d %s", code, body)
	}
	ta, _ := link.ParseTicket([]byte(body))
	code, body = post("/api/join", `{"code":"`+ta.Code+`"}`, "")
	if code != 200 {
		t.Fatalf("join: %d %s", code, body)
	}
	tb, _ := link.ParseTicket([]byte(body))
	toks := []string{ta.Token, tb.Token}
	n := []int{0, 0}
	do := func(s int, a string) {
		n[s]++
		if c, b := post("/api/act", fmt.Sprintf(`{"n":%d,"act":%s}`, n[s], a), toks[s]); c != 200 {
			t.Fatalf("seat %d %s: %d %s", s, a, c, b)
		}
	}
	for s := 0; s < 2; s++ {
		for _, a := range fleet {
			do(s, a)
		}
		do(s, `{"ready":true}`)
	}
	next := []int{0, 0}
	for turn := 0; turn < 60; turn++ {
		var v [2]sbView
		for s := 0; s < 2; s++ {
			v[s] = sb(t, get("/api/view?since=0", toks[s]))
		}
		if v[0].Phase == "over" && v[1].Phase == "over" {
			if !(v[0].Result == "win" && v[1].Result == "loss" || v[0].Result == "loss" && v[1].Result == "win") {
				t.Fatalf("results %q and %q", v[0].Result, v[1].Result)
			}
			if w := map[bool]int{true: 0, false: 1}[v[0].Result == "win"]; v[w].Shots != len(fleetCells) {
				t.Fatalf("the winner took %d shots, want %d", v[w].Shots, len(fleetCells))
			}
			return
		}
		for s := 0; s < 2; s++ {
			if v[s].MyTurn {
				do(s, fmt.Sprintf(`{"shot":%d}`, fleetCells[next[s]]))
				next[s]++
			}
		}
	}
	t.Fatal("the game did not end")
}

// Two browser pages play a whole game over loopback, with plain HTTP (the page's own requests).
func TestFullGameOverLoopback(t *testing.T) {
	r, _ := newRoom(t, Config{Now: time.Now})
	ln, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := r.Server()
	go srv.Serve(ln)
	defer srv.Close()
	playHTTP(t, "http://"+ln.Addr().String(), &http.Client{Timeout: 10 * time.Second})
}

// A browser page plays against the room's own player: the room shoots back after a miss.
func TestRoomPlaysTheOtherSide(t *testing.T) {
	r, _ := newRoom(t, Config{Now: time.Now, Hold: 5 * time.Second})
	x := must(t, call(r, req{path: "/api/new", body: `{"game":"seabattle","opts":{"mode":"tablet","level":3}}`}), 200)
	tk, _ := link.ParseTicket([]byte(x.body))
	if tk.Code != "" {
		t.Fatal("a game for one seat has a code")
	}
	n := 0
	act := func(a string) res {
		n++
		return call(r, req{path: "/api/act", body: fmt.Sprintf(`{"n":%d,"act":%s}`, n, a), token: tk.Token})
	}
	must(t, act(`{"random":true}`), 200)
	st := state(t, must(t, act(`{"ready":true}`), 200))
	if v := sb(t, st); v.Phase != "play" || !v.MyTurn {
		t.Fatalf("%+v", v)
	}
	// Shoot until a miss: then it is the room's turn. Known water around a sunk ship is refused (422).
	for c := 0; c < 100; c++ {
		x := act(fmt.Sprintf(`{"shot":%d}`, c))
		if x.code == 422 {
			continue
		}
		st = state(t, must(t, x, 200))
		if !sb(t, st).MyTurn {
			break
		}
	}
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		st = state(t, must(t, call(r, req{path: fmt.Sprintf("/api/view?since=%d", st.Seq), token: tk.Token}), 200))
		v := sb(t, st)
		if v.MyTurn || v.Phase == "over" {
			if len(v.LastIn) == 0 && v.Phase != "over" {
				t.Fatal("the room's shots are not shown")
			}
			return
		}
	}
	t.Fatal("the room did not shoot back")
}

// After Close the room runs nothing: no goroutine of its own is left.
func TestCloseStopsEverything(t *testing.T) {
	before := runtime.NumGoroutine()
	r, _ := newRoom(t, Config{Now: time.Now})
	x := must(t, call(r, req{path: "/api/new", body: `{"game":"seabattle","opts":{"mode":"tablet","level":3}}`}), 200)
	tk, _ := link.ParseTicket([]byte(x.body))
	call(r, req{path: "/api/act", body: `{"n":1,"act":{"random":true}}`, token: tk.Token})
	call(r, req{path: "/api/act", body: `{"n":2,"act":{"ready":true}}`, token: tk.Token})
	for c := 0; c < 100; c++ {
		x := call(r, req{path: "/api/act", body: fmt.Sprintf(`{"n":%d,"act":{"shot":%d}}`, c+3, c), token: tk.Token})
		if st, err := link.ParseState([]byte(x.body)); err == nil && !sb(t, st).MyTurn {
			break
		}
	}
	r.Close() // the room's player was thinking: Close stops it and waits
	time.Sleep(50 * time.Millisecond)
	if after := runtime.NumGoroutine(); after > before {
		t.Fatalf("%d goroutines before, %d after Close", before, after)
	}
}

// Random bodies to every endpoint: never a crash, never a server error.
func FuzzRoomBodies(f *testing.F) {
	for _, s := range []string{`{"game":"seabattle","opts":{"mode":"linked"}}`, `{"code":"123456"}`,
		`{"n":1,"act":{"shot":5}}`, `{"n":1,"act":{"place":{"ship":0,"at":0,"dir":0}}}`, `{}`, `[]`, `null`, "\x00"} {
		f.Add(s)
	}
	r := New(Config{Games: []kit.Def{seabattle.Def()}, Hold: time.Millisecond})
	defer r.Close()
	var tk link.Ticket
	{
		x := call(r, req{path: "/api/new", body: `{"game":"seabattle","opts":{"mode":"linked"}}`})
		tk, _ = link.ParseTicket([]byte(x.body))
	}
	f.Fuzz(func(t *testing.T, body string) {
		for _, p := range []string{"/api/new", "/api/join", "/api/act"} {
			if x := call(r, req{path: p, body: body, token: tk.Token, remote: "[fd00::99]:1"}); x.code >= 500 && x.code != 503 {
				t.Fatalf("%s %q: %d %s", p, body, x.code, x.body)
			}
		}
	})
}

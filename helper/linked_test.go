package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"gamespaper/games/seabattle"
	"gamespaper/kit"
	"gamespaper/link"
	"gamespaper/room"
)

// startRoom runs a real game room on the loopback address.
func startRoom(t *testing.T) string {
	t.Helper()
	r := room.New(room.Config{Games: []kit.Def{seabattle.Def()}}) // the real hold (90 s), as on the home server
	ln, err := room.Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := r.Server()
	go srv.Serve(ln)
	t.Cleanup(func() { r.Close(); srv.Close() })
	return ln.Addr().String()
}

type seaView struct {
	Phase  string `json:"phase"`
	MyTurn bool   `json:"myTurn"`
	Result string `json:"result"`
	Link   struct {
		State   string `json:"state"`
		Code    string `json:"code"`
		Pending bool   `json:"pending"`
		Note    string `json:"note"`
	} `json:"link"`
}

// tablet is one helper as the tablet runs it, with the screen's messages kept.
type tablet struct {
	t *testing.T
	s *server
	k *sink
}

func newTablet(t *testing.T, addr string) *tablet {
	t.Helper()
	k := &sink{}
	s := newServer([]kit.Def{seabattle.Def()}, t.TempDir(), k.out)
	s.room = link.Settings{Address: addr}
	t.Cleanup(s.stop)
	return &tablet{t, s, k}
}

func (tb *tablet) view() seaView {
	tb.k.mu.Lock()
	defer tb.k.mu.Unlock()
	for i := len(tb.k.msgs) - 1; i >= 0; i-- {
		var m struct {
			Game string  `json:"game"`
			View seaView `json:"view"`
		}
		if json.Unmarshal([]byte(tb.k.msgs[i]), &m) == nil && m.Game == "seabattle" {
			return m.View
		}
	}
	return seaView{}
}

// wait waits until the screen shows what ok wants; the helper's own requests run meanwhile.
func (tb *tablet) wait(what string, ok func(seaView) bool) seaView {
	tb.t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if v := tb.view(); ok(v) {
			return v
		}
		time.Sleep(5 * time.Millisecond)
	}
	tb.t.Fatalf("the screen never showed %s: %+v", what, tb.view())
	return seaView{}
}

func (tb *tablet) act(a string) {
	tb.t.Helper()
	tb.s.handle(inAct, `{"game":"seabattle","act":`+a+`}`)
	tb.wait("the move taken", func(v seaView) bool { return !v.Link.Pending })
}

var fixedFleet = []string{
	`{"place":{"ship":0,"at":0,"dir":0}}`, `{"place":{"ship":1,"at":5,"dir":0}}`,
	`{"place":{"ship":2,"at":20,"dir":0}}`, `{"place":{"ship":3,"at":24,"dir":0}}`,
	`{"place":{"ship":4,"at":27,"dir":0}}`, `{"place":{"ship":5,"at":40,"dir":0}}`,
	`{"place":{"ship":6,"at":43,"dir":0}}`, `{"place":{"ship":7,"at":45,"dir":0}}`,
	`{"place":{"ship":8,"at":47,"dir":0}}`, `{"place":{"ship":9,"at":49,"dir":0}}`,
}

var fixedCells = []int{0, 1, 2, 3, 5, 6, 7, 20, 21, 22, 24, 25, 27, 28, 40, 41, 43, 45, 47, 49}

func hostOn(tb *tablet) string {
	tb.t.Helper()
	tb.s.handle(inNew, `{"game":"seabattle","opts":{"link":"host","opts":{"mode":"linked"}}}`)
	v := tb.wait("a code", func(v seaView) bool { return v.Link.State == "waiting" && v.Link.Code != "" })
	return v.Link.Code
}

// Two tablet helpers play a whole game through the room over loopback, as two tablets would.
func TestTwoHelpersPlayLinked(t *testing.T) {
	addr := startRoom(t)
	a, b := newTablet(t, addr), newTablet(t, addr)
	code := hostOn(a)
	b.s.handle(inNew, `{"game":"seabattle","opts":{"link":"join","code":"`+code+`"}}`)
	b.wait("the table", func(v seaView) bool { return v.Link.State == "play" && v.Phase == "place" })
	a.wait("the second player", func(v seaView) bool { return v.Link.State == "play" })
	for _, tb := range []*tablet{a, b} {
		for _, x := range fixedFleet {
			tb.act(x)
		}
		tb.act(`{"ready":true}`)
	}
	tbs := []*tablet{a, b}
	for _, tb := range tbs {
		tb.wait("play", func(v seaView) bool { return v.Phase == "play" })
	}
	next := []int{0, 0}
	for shots := 0; shots < 60; shots++ {
		turn := -1
		deadline := time.Now().Add(10 * time.Second)
		for turn < 0 && time.Now().Before(deadline) {
			for i, tb := range tbs {
				v := tb.view()
				if v.Phase == "over" {
					other := tbs[1-i].wait("the end", func(v seaView) bool { return v.Phase == "over" })
					if v.Result == other.Result || v.Result == "" {
						t.Fatalf("results %q and %q", v.Result, other.Result)
					}
					return
				}
				if v.MyTurn && !v.Link.Pending {
					turn = i
				}
			}
			time.Sleep(5 * time.Millisecond)
		}
		if turn < 0 {
			t.Fatalf("nobody's turn: %+v %+v", a.view(), b.view())
		}
		tbs[turn].act(fmt.Sprintf(`{"shot":%d}`, fixedCells[next[turn]]))
		next[turn]++
	}
	t.Fatal("the game did not end")
}

// A helper hosts; a browser page (plain HTTP, as the page's script sends it) joins and plays.
func TestHelperAgainstBrowser(t *testing.T) {
	addr := startRoom(t)
	a := newTablet(t, addr)
	code := hostOn(a)
	base := "http://" + addr
	post := func(path, body, tok string) string {
		t.Helper()
		q, _ := http.NewRequest(http.MethodPost, base+path, strings.NewReader(body))
		q.Header.Set("Content-Type", "application/json")
		q.Header.Set("Origin", base)
		q.Header.Set("Sec-Fetch-Site", "same-origin")
		if tok != "" {
			q.Header.Set("Authorization", "Bearer "+tok)
		}
		resp, err := http.DefaultClient.Do(q)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != 200 {
			t.Fatalf("%s %s: %d %s", path, body, resp.StatusCode, b)
		}
		return string(b)
	}
	get := func(tok string) seaView {
		q, _ := http.NewRequest(http.MethodGet, base+"/api/view?since=0", nil)
		q.Header.Set("Authorization", "Bearer "+tok)
		resp, err := http.DefaultClient.Do(q)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		st, err := link.ParseState(b)
		if err != nil {
			t.Fatal(err)
		}
		var v seaView
		json.Unmarshal(st.View, &v)
		return v
	}
	// The page itself loads.
	resp, err := http.Get(base + "/")
	if err != nil {
		t.Fatal(err)
	}
	page, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(page), "/room.js") {
		t.Fatal("no page")
	}
	tk, err := link.ParseTicket([]byte(post("/api/join", `{"code":"`+code+`"}`, "")))
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	act := func(x string) { n++; post("/api/act", fmt.Sprintf(`{"n":%d,"act":%s}`, n, x), tk.Token) }
	for _, x := range fixedFleet {
		act(x)
	}
	act(`{"ready":true}`)
	a.wait("the browser's player", func(v seaView) bool { return v.Link.State == "play" && v.Phase == "place" })
	a.act(`{"random":true}`)
	a.act(`{"ready":true}`)
	a.wait("play", func(v seaView) bool { return v.Phase == "play" })
	// The browser shoots every cell in order (known water is refused with 422 and skipped); the tablet's
	// player shoots the browser's fleet. Whoever sinks the other fleet first wins.
	cell, ai := 0, 0
	for i := 0; i < 400; i++ {
		v := get(tk.Token)
		if v.Phase == "over" {
			av := a.wait("the end", func(v seaView) bool { return v.Phase == "over" })
			if av.Result == v.Result {
				t.Fatalf("both %q", v.Result)
			}
			return
		}
		if v.MyTurn {
			n++
			q, _ := http.NewRequest(http.MethodPost, base+"/api/act", strings.NewReader(fmt.Sprintf(`{"n":%d,"act":{"shot":%d}}`, n, cell)))
			q.Header.Set("Content-Type", "application/json")
			q.Header.Set("Authorization", "Bearer "+tk.Token)
			resp, err := http.DefaultClient.Do(q)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close() // 200, or 422 for known water: both move on
			cell++
			continue
		}
		if av := a.view(); av.MyTurn && !av.Link.Pending && ai < len(fixedCells) {
			a.act(fmt.Sprintf(`{"shot":%d}`, fixedCells[ai])) // the tablet's player shoots the browser's fleet
			ai++
			continue
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the game did not end")
}

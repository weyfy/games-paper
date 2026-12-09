package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gamespaper/games/crosstiles"
	"gamespaper/games/dicecore"
	"gamespaper/games/doppelkopf"
	"gamespaper/games/mystery"
	"gamespaper/games/pig"
	"gamespaper/games/seabattle"
	"gamespaper/games/skat"
	"gamespaper/kit"
	"gamespaper/link"
	"gamespaper/room"
)

// countingRoom is a real game room on the loopback address that counts the requests it serves and the ones
// open right now: the proof of "exactly one held request per tablet" and of "nothing while off".
type countingRoom struct {
	addr   string
	open   atomic.Int64
	served atomic.Int64
	r      *room.Room
	srv    *http.Server
}

func startCounting(t *testing.T, hold time.Duration) *countingRoom {
	t.Helper()
	return startCountingWith(t, room.Config{Hold: hold})
}

func startCountingWith(t *testing.T, cfg room.Config) *countingRoom {
	t.Helper()
	cfg.Games = []kit.Def{seabattle.Def()}
	c := &countingRoom{r: room.New(cfg)}
	ln, err := room.Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	c.addr = ln.Addr().String()
	c.srv = c.r.Server()
	h := c.srv.Handler
	c.srv.Handler = http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		c.served.Add(1)
		c.open.Add(1)
		defer c.open.Add(-1)
		h.ServeHTTP(w, q)
	})
	go c.srv.Serve(ln)
	t.Cleanup(func() { c.r.Close(); c.srv.Close() })
	return c
}

// steady waits until exactly n requests are open and stay so for 300 ms.
func (c *countingRoom) steady(t *testing.T, what string, n int64) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	since := time.Now()
	for time.Now().Before(deadline) {
		if c.open.Load() != n {
			since = time.Now()
		} else if time.Since(since) > 300*time.Millisecond {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("%s: %d requests open, want %d", what, c.open.Load(), n)
}

type typedSink struct {
	mu   sync.Mutex
	msgs []typedMsg
}

type typedMsg struct {
	typ  uint32
	body string
}

func (k *typedSink) out(typ uint32, v any) {
	b, _ := json.Marshal(v)
	k.mu.Lock()
	k.msgs = append(k.msgs, typedMsg{typ, string(b)})
	k.mu.Unlock()
}

func (k *typedSink) last(typ uint32) (string, int) {
	k.mu.Lock()
	defer k.mu.Unlock()
	n := 0
	body := ""
	for _, m := range k.msgs {
		if m.typ == typ {
			n++
			body = m.body
		}
	}
	return body, n
}

type togView struct {
	Phase  string `json:"phase"`
	MyTurn bool   `json:"myTurn"`
	Result string `json:"result"`
	Link   struct {
		State    string   `json:"state"`
		Text     string   `json:"text"`
		Hint     string   `json:"hint"`
		Together bool     `json:"together"`
		Names    []string `json:"names"`
		Signs    []int    `json:"signs"`
		Wins     []int    `json:"wins"`
		Seat     int      `json:"seat"`
		With     string   `json:"with"`
		Why      string   `json:"why"`
		Pending  bool     `json:"pending"`
	} `json:"link"`
}

// slate is one tablet: its helper, its data folder, and what its screen got.
type slate struct {
	t   *testing.T
	s   *server
	k   *typedSink
	dir string
}

func newSlate(t *testing.T, addr, name, dir string) *slate {
	t.Helper()
	if dir == "" {
		dir = t.TempDir()
	}
	k := &typedSink{}
	s := newServer([]kit.Def{seabattle.Def()}, dir, k.out)
	s.room = link.Settings{Address: addr, Name: name}
	t.Cleanup(s.stop)
	return &slate{t, s, k, dir}
}

func (p *slate) lobby(body string) { p.s.handle(inLobby, body) }

func (p *slate) hall() link.HallView {
	b, _ := p.k.last(outLobby)
	var v link.HallView
	json.Unmarshal([]byte(b), &v)
	return v
}

func (p *slate) waitHall(what string, ok func(link.HallView) bool) link.HallView {
	p.t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if v := p.hall(); ok(v) {
			return v
		}
		time.Sleep(5 * time.Millisecond)
	}
	p.t.Fatalf("the lobby never showed %s: %+v", what, p.hall())
	return link.HallView{}
}

func (p *slate) view() togView {
	p.k.mu.Lock()
	defer p.k.mu.Unlock()
	for i := len(p.k.msgs) - 1; i >= 0; i-- {
		if p.k.msgs[i].typ != outView {
			continue
		}
		var m struct {
			Game string  `json:"game"`
			View togView `json:"view"`
		}
		if json.Unmarshal([]byte(p.k.msgs[i].body), &m) == nil && m.Game == "seabattle" {
			return m.View
		}
	}
	return togView{}
}

func (p *slate) wait(what string, ok func(togView) bool) togView {
	p.t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if v := p.view(); ok(v) {
			return v
		}
		time.Sleep(5 * time.Millisecond)
	}
	p.t.Fatalf("the screen never showed %s: %+v", what, p.view())
	return togView{}
}

func (p *slate) act(a string) {
	p.t.Helper()
	p.s.handle(inAct, `{"game":"seabattle","act":`+a+`}`)
	p.wait("the move taken", func(v togView) bool { return !v.Link.Pending })
}

func (p *slate) me() link.HallPerson {
	for _, x := range p.hall().People {
		if x.Me {
			return x
		}
	}
	return link.HallPerson{}
}

// idle tells whether the helper runs nothing at all: no lobby step, no game step.
func (p *slate) idle() bool {
	p.s.mu.Lock()
	defer p.s.mu.Unlock()
	if p.s.hallBusy {
		return false
	}
	for _, e := range p.s.games {
		if e.thinking {
			return false
		}
	}
	return true
}

func connectBoth(t *testing.T, a, b *slate) {
	t.Helper()
	a.lobby(`{"do":"connect"}`)
	b.lobby(`{"do":"connect"}`)
	for _, p := range []*slate{a, b} {
		p.waitHall("both", func(v link.HallView) bool { return v.State == "on" && len(v.People) == 2 })
	}
}

// playRound plays Sea battle to its end with fixed fleets and shots; it gives the winner's index.
func playRound(t *testing.T, tbs []*slate) int {
	t.Helper()
	for _, p := range tbs {
		p.wait("the fleet", func(v togView) bool { return v.Phase == "place" && v.Link.State == "play" })
		for _, x := range fixedFleet {
			p.act(x)
		}
		p.act(`{"ready":true}`)
	}
	for _, p := range tbs {
		p.wait("play", func(v togView) bool { return v.Phase == "play" })
	}
	next := []int{0, 0}
	for shots := 0; shots < 60; shots++ {
		turn := -1
		deadline := time.Now().Add(10 * time.Second)
		for turn < 0 && time.Now().Before(deadline) {
			for i, p := range tbs {
				v := p.view()
				if v.Phase == "over" {
					tbs[1-i].wait("the end", func(v togView) bool { return v.Phase == "over" })
					if v.Result == "won" {
						return i
					}
					return 1 - i
				}
				if v.MyTurn && !v.Link.Pending {
					turn = i
				}
			}
			time.Sleep(5 * time.Millisecond)
		}
		if turn < 0 {
			t.Fatalf("nobody's turn: %+v %+v", tbs[0].view(), tbs[1].view())
		}
		tbs[turn].act(fmt.Sprintf(`{"shot":%d}`, fixedCells[next[turn]]))
		next[turn]++
	}
	t.Fatal("the round did not end")
	return -1
}

// A whole evening on two tablets, with the room's open requests counted at every step: off, connected,
// a question and a yes, a round, Again on both at once, an end in the middle, wake, Leave.
func TestTogetherEveningOneRequestPerTablet(t *testing.T) {
	c := startCounting(t, 3*time.Second)
	a, b := newSlate(t, c.addr, "Anna", ""), newSlate(t, c.addr, "Ben", "")
	for _, p := range []*slate{a, b} {
		p.s.handle(inReady, `{}`)
		p.s.handle(inOpen, `{"game":"seabattle"}`) // a solo game on screen
		p.s.handle(inLeave, `{"game":"seabattle"}`)
	}
	time.Sleep(300 * time.Millisecond)
	if n := c.served.Load(); n != 0 {
		t.Fatalf("off: the room served %d requests", n)
	}
	if !a.idle() || !b.idle() {
		t.Fatal("off: something runs")
	}
	connectBoth(t, a, b)
	c.steady(t, "connected, list on screen", 2)
	if _, err := os.Stat(filepath.Join(a.dir, "room.json")); err != nil {
		t.Fatal("the device key was not kept")
	}

	// Ben opens Sea battle, picks Two tablets and asks Anna.
	b.s.handle(inOpen, `{"game":"seabattle"}`)
	b.lobby(fmt.Sprintf(`{"do":"ask","to":%d,"game":"seabattle","opts":{"mode":"linked"},"first":"me"}`, a.me().ID))
	b.waitHall("the question open", func(v link.HallView) bool { return v.Asked != nil && v.Asked.Name == "Anna" })
	v := a.waitHall("the invitation", func(v link.HallView) bool { return len(v.Asks) == 1 })
	if v.Asks[0].Name != "Ben" || v.Asks[0].Text != "Ben starts." || v.Asks[0].Game != "seabattle" {
		t.Fatalf("Anna's card %+v", v.Asks[0])
	}
	c.steady(t, "asked", 2)
	a.lobby(fmt.Sprintf(`{"do":"answer","ask":%d,"yes":true}`, v.Asks[0].ID))
	for _, p := range []*slate{a, b} {
		p.wait("the table", func(v togView) bool { return v.Link.Together && v.Link.State == "play" })
		if g, n := p.k.last(outOpenUp); n == 0 || !strings.Contains(g, "seabattle") {
			t.Fatal("the page was not opened")
		}
	}
	av := a.view()
	if av.Link.Names[av.Link.Seat] != "Anna" || av.Link.With != "Ben" {
		t.Fatalf("Anna's seat band %+v", av.Link)
	}
	c.steady(t, "playing", 2)

	win := playRound(t, []*slate{a, b})
	for _, p := range []*slate{a, b} {
		p.wait("the round counted", func(v togView) bool { return len(v.Link.Wins) == 2 && v.Link.Wins[0]+v.Link.Wins[1] == 1 })
	}
	c.steady(t, "end card", 2)

	// Again on both at once: one new table, the rounds stay.
	a.lobby(`{"do":"again","game":"seabattle"}`)
	b.lobby(`{"do":"again","game":"seabattle"}`)
	for _, p := range []*slate{a, b} {
		p.wait("the next round", func(v togView) bool { return v.Phase == "place" && v.Link.Together && v.Link.State == "play" })
	}
	c.steady(t, "next round", 2)
	if w := a.view().Link.Wins; w[0]+w[1] != 1 {
		t.Fatalf("wins %v (winner %d)", w, win)
	}

	// Anna ends it in the middle ("End it" on the leave question): the screen sends the end and goes back to
	// the list at once. Leaving the page must not cancel the end on its way; Ben reads why.
	a.s.handle(inAct, `{"game":"seabattle","act":{"link":"end"}}`)
	a.s.handle(inLeave, `{"game":"seabattle","back":true}`)
	bv := b.wait("ended", func(v togView) bool { return v.Link.State == "ended" })
	if bv.Link.Text != "Anna ended the game." {
		t.Fatalf("Ben reads %q", bv.Link.Text)
	}
	c.steady(t, "end card and list", 2)

	// A wake after a long quiet: still one request each.
	a.lobby(`{"do":"wake"}`)
	b.lobby(`{"do":"wake"}`)
	c.steady(t, "after wake", 2)

	// Leave: nothing runs any more, on either side.
	b.s.handle(inLeave, `{"game":"seabattle"}`)
	a.lobby(`{"do":"leave"}`)
	b.lobby(`{"do":"leave"}`)
	c.steady(t, "after leave", 0)
	if !a.idle() || !b.idle() {
		t.Fatal("after leave: something runs")
	}
	n := c.served.Load()
	time.Sleep(500 * time.Millisecond)
	if c.served.Load() != n {
		t.Fatal("a request after leave")
	}
}

// Again from one side: the round is over, Ben taps Again, Anna still looks at her end card. The table's request
// stopped with the result, so Anna's lobby request brings the question; her yes opens the next round on both.
func TestTogetherAgainFromOneSide(t *testing.T) {
	c := startCounting(t, 3*time.Second)
	a, b := newSlate(t, c.addr, "Anna", ""), newSlate(t, c.addr, "Ben", "")
	connectBoth(t, a, b)
	b.s.handle(inOpen, `{"game":"seabattle"}`)
	b.lobby(fmt.Sprintf(`{"do":"ask","to":%d,"game":"seabattle","opts":{"mode":"linked"},"first":"me"}`, a.me().ID))
	v := a.waitHall("the invitation", func(v link.HallView) bool { return len(v.Asks) == 1 })
	a.lobby(fmt.Sprintf(`{"do":"answer","ask":%d,"yes":true}`, v.Asks[0].ID))
	for _, p := range []*slate{a, b} {
		p.wait("the table", func(v togView) bool { return v.Link.Together && v.Link.State == "play" })
	}
	playRound(t, []*slate{a, b})
	for _, p := range []*slate{a, b} {
		p.wait("the round counted", func(v togView) bool { return len(v.Link.Wins) == 2 && v.Link.Wins[0]+v.Link.Wins[1] == 1 })
	}
	c.steady(t, "end card", 2)
	a.s.mu.Lock()
	live := a.s.rest()
	a.s.mu.Unlock()
	if live {
		t.Fatal("a round with its result still holds the table's request")
	}

	b.lobby(`{"do":"again","game":"seabattle"}`)
	v = a.waitHall("Again reaches the end card", func(v link.HallView) bool { return len(v.Asks) == 1 })
	if v.Asks[0].Name != "Ben" || v.Asks[0].Game != "seabattle" {
		t.Fatalf("Anna's card %+v", v.Asks[0])
	}
	c.steady(t, "asked again", 2)
	a.lobby(fmt.Sprintf(`{"do":"answer","ask":%d,"yes":true}`, v.Asks[0].ID))
	for _, p := range []*slate{a, b} {
		p.wait("the next round", func(v togView) bool { return v.Phase == "place" && v.Link.Together && v.Link.State == "play" })
	}
	c.steady(t, "next round", 2)
	if w := a.view().Link.Wins; w[0]+w[1] != 1 {
		t.Fatalf("wins %v", w)
	}
}

// After the round Ben chooses another game while Anna still looks at her end card: her lobby request hears that
// the table is gone at once (the room wakes the lobby when its table ends), and the table's request fetches
// why, once. The hold is long so a missed wake-up fails (found with two emulators: the card stayed).
func TestTogetherAnotherGameReachesTheEndCard(t *testing.T) {
	c := startCounting(t, 30*time.Second)
	a, b := newSlate(t, c.addr, "Anna", ""), newSlate(t, c.addr, "Ben", "")
	connectBoth(t, a, b)
	b.s.handle(inOpen, `{"game":"seabattle"}`)
	b.lobby(fmt.Sprintf(`{"do":"ask","to":%d,"game":"seabattle","opts":{"mode":"linked"},"first":"me"}`, a.me().ID))
	v := a.waitHall("the invitation", func(v link.HallView) bool { return len(v.Asks) == 1 })
	a.lobby(fmt.Sprintf(`{"do":"answer","ask":%d,"yes":true}`, v.Asks[0].ID))
	for _, p := range []*slate{a, b} {
		p.wait("the table", func(v togView) bool { return v.Link.Together && v.Link.State == "play" })
	}
	playRound(t, []*slate{a, b})
	for _, p := range []*slate{a, b} {
		p.wait("the round counted", func(v togView) bool { return len(v.Link.Wins) == 2 && v.Link.Wins[0]+v.Link.Wins[1] == 1 })
	}
	c.steady(t, "end card", 2)

	// Another game: the screen ends the table and goes back to the list.
	b.s.handle(inAct, `{"game":"seabattle","act":{"link":"end"}}`)
	b.s.handle(inLeave, `{"game":"seabattle","back":true}`)
	av := a.wait("ended", func(v togView) bool { return v.Link.State == "ended" })
	if av.Link.Text != "Ben chose another game." {
		t.Fatalf("Anna reads %q", av.Link.Text)
	}
	c.steady(t, "list and end card", 2) // the two lobby requests: the table's one more request has ended
}

// Ben asks before anyone is there; Anna connects later and is asked at once. Going back takes it back.
func TestTogetherWaitForSomeone(t *testing.T) {
	c := startCounting(t, 3*time.Second)
	a, b := newSlate(t, c.addr, "Anna", ""), newSlate(t, c.addr, "Ben", "")
	b.lobby(`{"do":"connect"}`)
	b.waitHall("on", func(v link.HallView) bool { return v.State == "on" })
	b.s.handle(inOpen, `{"game":"seabattle"}`)
	b.lobby(`{"do":"ask","to":0,"game":"seabattle","opts":{"mode":"linked"},"first":"chance"}`)
	if b.hall().Want != "seabattle" {
		t.Fatal("not waiting")
	}
	a.lobby(`{"do":"connect"}`)
	v := a.waitHall("the invitation", func(v link.HallView) bool { return len(v.Asks) == 1 })
	if v.Asks[0].Text != "Chance decides who starts." {
		t.Fatal(v.Asks[0].Text)
	}
	b.s.handle(inLeave, `{"game":"seabattle"}`) // the rules reader: the question stays
	time.Sleep(200 * time.Millisecond)
	if b.hall().Asked == nil || len(a.hall().Asks) != 1 {
		t.Fatal("the rules reader took the question back")
	}
	b.s.handle(inLeave, `{"game":"seabattle","back":true}`) // back to the list
	a.waitHall("the card gone", func(v link.HallView) bool { return len(v.Asks) == 0 })
	if b.hall().Asked != nil || b.hall().Want != "" {
		t.Fatal("the question stays")
	}
	c.steady(t, "both on the list", 2)
}

// Close and reopen the app: the device key takes the old place (the same id), no "Anna 2".
func TestTogetherReopenKeepsThePlace(t *testing.T) {
	c := startCounting(t, 3*time.Second)
	dir := t.TempDir()
	a, b := newSlate(t, c.addr, "Anna", dir), newSlate(t, c.addr, "Ben", "")
	connectBoth(t, a, b)
	id := a.me().ID
	set := link.LoadSettings(dir)
	if !link.ValidToken(set.Key) {
		t.Fatal("no key in room.json")
	}
	// The app is killed: no leave reaches the room.
	a.s.mu.Lock()
	a.s.stopHall()
	a.s.mu.Unlock()
	a2 := newSlate(t, c.addr, "Anna", dir)
	a2.s.room = link.LoadSettings(dir)
	a2.s.room.Address = c.addr
	a2.lobby(`{"do":"connect"}`)
	v := a2.waitHall("on", func(v link.HallView) bool { return v.State == "on" && len(v.People) == 2 })
	if a2.me().ID != id || a2.me().Name != "Anna" {
		t.Fatalf("reopened as %+v, was %d; people %+v", a2.me(), id, v.People)
	}
}

// The end of the app leaves the lobby within a second and leaves nothing running.
func TestTogetherStopLeaves(t *testing.T) {
	c := startCounting(t, 3*time.Second)
	a, b := newSlate(t, c.addr, "Anna", ""), newSlate(t, c.addr, "Ben", "")
	connectBoth(t, a, b)
	start := time.Now()
	a.s.stop()
	if d := time.Since(start); d > 1500*time.Millisecond {
		t.Fatalf("stop took %v", d)
	}
	b.waitHall("Anna gone", func(v link.HallView) bool { return len(v.People) == 1 })
	c.steady(t, "one tablet left", 1)
}

// A name from the screen is checked; a bad one changes nothing.
func TestTogetherNames(t *testing.T) {
	a := newSlate(t, "", "", "")
	a.lobby(`{"do":"connect"}`)
	if a.hall().State != "noroom" {
		t.Fatal(a.hall().State)
	}
	a.lobby(`{"do":"name","name":"  Anna   Lena "}`)
	if a.s.room.Name != "Anna Lena" || link.LoadSettings(a.dir).Name != "Anna Lena" {
		t.Fatalf("name %q", a.s.room.Name)
	}
	for _, bad := range []string{`<b>`, `Anna‮`, `ABCDEFGHIJKLM`, ``} {
		a.lobby(`{"do":"name","name":"` + bad + `"}`)
		if a.s.room.Name != "Anna Lena" {
			t.Fatalf("%q was taken", bad)
		}
	}
	for _, bad := range []string{`{"do":"nothing"}`, `{"do":"ask","game":"nogame","first":"me"}`, `{"do":"connect","x":1}`, `[]`} {
		a.lobby(bad)
	}
	if !a.idle() {
		t.Fatal("something runs")
	}
}

// A tap does not wait for the held lobby request: with the room's real 90 s hold, the question, the yes and
// the take back each reach the room at once (the held request gives way, and comes back after).
func TestTogetherTapsDoNotWaitForTheHold(t *testing.T) {
	c := startCounting(t, 90*time.Second)
	a := newSlate(t, c.addr, "Anna", "")
	b := newSlate(t, c.addr, "Ben", "")
	a.lobby(`{"do":"connect"}`)
	b.lobby(`{"do":"connect"}`)
	a.waitHall("Ben", func(v link.HallView) bool { return len(v.People) == 2 })
	b.waitHall("Anna", func(v link.HallView) bool { return len(v.People) == 2 })
	c.steady(t, "both connected", 2)
	quick := func(what string, p *slate, ok func(link.HallView) bool) {
		t.Helper()
		start := time.Now()
		p.waitHall(what, ok)
		if d := time.Since(start); d > 3*time.Second {
			t.Fatalf("%s took %v", what, d)
		}
	}
	anna := 0
	for _, x := range b.hall().People {
		if !x.Me {
			anna = x.ID
		}
	}
	b.s.handle(inOpen, `{"game":"seabattle"}`)
	b.lobby(fmt.Sprintf(`{"do":"ask","to":%d,"game":"seabattle","opts":{"mode":"linked"},"first":"me"}`, anna))
	quick("the question", a, func(v link.HallView) bool { return len(v.Asks) == 1 })
	b.lobby(`{"do":"takeback"}`)
	quick("the take back", a, func(v link.HallView) bool { return len(v.Asks) == 0 })
	c.steady(t, "after the take back", 2)
	b.lobby(fmt.Sprintf(`{"do":"ask","to":%d,"game":"seabattle","opts":{"mode":"linked"},"first":"me"}`, anna))
	v := a.waitHall("the second question", func(v link.HallView) bool { return len(v.Asks) == 1 })
	start := time.Now()
	a.lobby(fmt.Sprintf(`{"do":"answer","ask":%d,"yes":true}`, v.Asks[0].ID))
	a.wait("the table", func(v togView) bool { return v.Link.Together && v.Link.State == "play" })
	b.wait("the table", func(v togView) bool { return v.Link.Together && v.Link.State == "play" })
	if d := time.Since(start); d > 3*time.Second {
		t.Fatalf("the yes took %v", d)
	}
	c.steady(t, "playing", 2)
}

// A yes after the question ran out: the card reads "The question ran out." and [Ask Ben] asks back with the
// same game and options, Ben still starting.
func TestTogetherLateYesAsksBack(t *testing.T) {
	var skew atomic.Int64
	c := startCountingWith(t, room.Config{Hold: 90 * time.Second,
		Now: func() time.Time { return time.Now().Add(time.Duration(skew.Load())) }})
	a := newSlate(t, c.addr, "Anna", "")
	b := newSlate(t, c.addr, "Ben", "")
	a.lobby(`{"do":"connect"}`)
	b.lobby(`{"do":"connect"}`)
	a.waitHall("Ben", func(v link.HallView) bool { return len(v.People) == 2 })
	b.waitHall("Anna", func(v link.HallView) bool { return len(v.People) == 2 })
	anna := 0
	for _, x := range b.hall().People {
		if !x.Me {
			anna = x.ID
		}
	}
	b.s.handle(inOpen, `{"game":"seabattle"}`)
	b.lobby(fmt.Sprintf(`{"do":"ask","to":%d,"game":"seabattle","opts":{"mode":"linked"},"first":"me"}`, anna))
	v := a.waitHall("the question", func(v link.HallView) bool { return len(v.Asks) == 1 })
	if v.Asks[0].Text != "Ben starts." {
		t.Fatal(v.Asks[0].Text)
	}
	skew.Store(int64(4 * time.Minute)) // the tablet slept with the card on screen
	a.lobby(fmt.Sprintf(`{"do":"answer","ask":%d,"yes":true}`, v.Asks[0].ID))
	v = a.waitHall("the late card", func(v link.HallView) bool { return v.Late != nil })
	if v.Note != "The question ran out." || v.Late.Name != "Ben" || v.Late.Game != "seabattle" {
		t.Fatalf("%+v %+v", v.Note, v.Late)
	}
	a.lobby(`{"do":"askback"}`)
	w := b.waitHall("the question back", func(v link.HallView) bool { return len(v.Asks) == 1 })
	if w.Asks[0].Name != "Anna" || w.Asks[0].Game != "seabattle" || w.Asks[0].Text != "You start." {
		t.Fatalf("%+v", w.Asks[0])
	}
	if a.hall().Late != nil {
		t.Fatal("the late card stays")
	}
	c.steady(t, "after the question back", 2)
}

// At start the lobby knows the room from room.json: the first lobby view (on ready) reads "off", not "noroom",
// and nothing runs. (Found in the emulator: the Together tab asked for an address that was set.)
func TestTogetherStartKnowsTheRoom(t *testing.T) {
	dir := t.TempDir()
	if err := link.SaveSettings(dir, link.Settings{Address: "room.example:8116", Name: "Anna"}); err != nil {
		t.Fatal(err)
	}
	k := &typedSink{}
	s := newServer([]kit.Def{seabattle.Def()}, dir, k.out)
	t.Cleanup(s.stop)
	s.loadRoom()
	s.handle(inReady, `{}`)
	p := &slate{t, s, k, dir}
	if v := p.hall(); v.State != "off" || v.Name != "Anna" {
		t.Fatalf("state %q name %q", v.State, v.Name)
	}
	if !p.idle() {
		t.Fatal("something runs before Connect")
	}
}

// A game with a code while connected: its own view request is the tablet's one request (M1); the lobby rests.
// Back on the list, the lobby's request comes back, and the code game's stops.
func TestTogetherCodeGameRestsTheLobby(t *testing.T) {
	c := startCounting(t, 2*time.Second)
	a := newSlate(t, c.addr, "Anna", "")
	a.lobby(`{"do":"connect"}`)
	a.waitHall("on", func(v link.HallView) bool { return v.State == "on" })
	c.steady(t, "connected", 1)
	a.s.handle(inOpen, `{"game":"seabattle"}`)
	a.s.handle(inNew, `{"game":"seabattle","opts":{"link":"host","opts":{"mode":"linked"}}}`)
	a.wait("the code", func(v togView) bool { return v.Link.State == "waiting" })
	c.steady(t, "a code game on screen", 1)
	a.s.mu.Lock()
	held := a.s.hallHeld || a.s.hallBusy
	a.s.mu.Unlock()
	if held {
		t.Fatal("the lobby holds a request beside the code game")
	}
	a.s.handle(inLeave, `{"game":"seabattle","back":true}`)
	c.steady(t, "back on the list", 1)
	a.s.mu.Lock()
	held = a.s.hallHeld || a.s.hallBusy
	a.s.mu.Unlock()
	if !held {
		t.Fatal("the lobby did not come back")
	}
}

// A yes in the lobby keeps the reader's own game of the same kind: its save waits in <id>.solo.json while the
// game together uses <id>.json, and comes back when that game is done and the reader goes back to the list.
// Nothing on the screen asks. New on the page of a lobby game brings it back too, before the new game.
func TestTogetherKeepsTheSoloGame(t *testing.T) {
	c := startCounting(t, 3*time.Second)
	a, b := newSlate(t, c.addr, "Anna", ""), newSlate(t, c.addr, "Ben", "")
	save, solo := filepath.Join(a.dir, "seabattle.json"), filepath.Join(a.dir, "seabattle.solo.json")

	// Anna's own game: one ship placed.
	a.s.handle(inOpen, `{"game":"seabattle"}`)
	a.wait("the own game", func(v togView) bool { return v.Phase == "place" && !v.Link.Together })
	a.act(fixedFleet[0])
	a.s.handle(inLeave, `{"game":"seabattle","back":true}`)
	own, err := os.ReadFile(save)
	if err != nil || link.IsPairedSave(unwrap(t, own)) {
		t.Fatalf("no own save: %v", err)
	}

	together := func() {
		t.Helper()
		b.s.handle(inOpen, `{"game":"seabattle"}`)
		b.lobby(fmt.Sprintf(`{"do":"ask","to":%d,"game":"seabattle","opts":{"mode":"linked"},"first":"me"}`, a.me().ID))
		v := a.waitHall("the invitation", func(v link.HallView) bool { return len(v.Asks) == 1 })
		a.lobby(fmt.Sprintf(`{"do":"answer","ask":%d,"yes":true}`, v.Asks[0].ID))
		for _, p := range []*slate{a, b} {
			p.wait("the table", func(v togView) bool { return v.Link.Together && v.Link.State == "play" })
		}
		if kept, err := os.ReadFile(solo); err != nil || string(kept) != string(own) {
			t.Fatalf("the own game was not kept aside: %v", err)
		}
		if b, _ := os.ReadFile(save); !link.IsPairedSave(unwrap(t, b)) {
			t.Fatal("the game together is not in seabattle.json")
		}
	}
	back := func(what string) {
		t.Helper()
		if _, err := os.Stat(solo); !os.IsNotExist(err) {
			t.Fatalf("%s: the own game is still aside: %v", what, err)
		}
		if got, _ := os.ReadFile(save); string(got) != string(own) {
			t.Fatalf("%s: the own game did not come back", what)
		}
	}

	connectBoth(t, a, b)
	together()
	// Ben ends it; Anna reads why, goes back to the list, and opens Sea battle: her own game.
	b.s.handle(inAct, `{"game":"seabattle","act":{"link":"end"}}`)
	b.s.handle(inLeave, `{"game":"seabattle","back":true}`)
	a.wait("ended", func(v togView) bool { return v.Link.State == "ended" })
	a.s.handle(inLeave, `{"game":"seabattle"}`) // the rules reader: the end card stays
	if _, err := os.Stat(solo); err != nil {
		t.Fatal("the rules reader brought the own game back")
	}
	a.s.handle(inOpen, `{"game":"seabattle"}`)
	a.s.handle(inLeave, `{"game":"seabattle","back":true}`)
	back("back to the list")
	a.s.handle(inOpen, `{"game":"seabattle"}`)
	a.wait("the own game again", func(v togView) bool { return v.Phase == "place" && !v.Link.Together })
	a.s.mu.Lock()
	g := a.s.games["seabattle"].g
	a.s.mu.Unlock()
	if data, _ := g.Save(); string(data) != string(unwrap(t, own)) {
		t.Fatal("the page does not show the own game")
	}
	a.s.handle(inLeave, `{"game":"seabattle","back":true}`)

	// The next question: kept again. New on the lobby game's page brings it back before the new game.
	b.s.handle(inLeave, `{"game":"seabattle","back":true}`)
	together()
	a.s.handle(inNew, `{"game":"seabattle","opts":{}}`)
	if _, err := os.Stat(solo); !os.IsNotExist(err) {
		t.Fatalf("New left the own game aside: %v", err)
	}
}

// unwrap gives the game's state from a save file's envelope.
func unwrap(t *testing.T, b []byte) []byte {
	t.Helper()
	var env envelope
	if err := json.Unmarshal(b, &env); err != nil {
		t.Fatal(err)
	}
	return env.State
}

// The invite says "real dice" before the yes, and a card game's home rules: the asking tablet's options come
// through the room as they are.
func TestTogetherInviteSaysTheOptions(t *testing.T) {
	notice := inviteNotice(t, []kit.Def{pig.Def(), doppelkopf.Def(), skat.Def()})
	if n := notice("pig", `{"mode":"linked","dice":"real","goal":100}`); n != dicecore.RealTwo {
		t.Fatalf("real dice: notice %q", n)
	}
	if n := notice("pig", `{"mode":"linked","dice":"tablet","goal":100}`); n != "" {
		t.Fatalf("tablet dice: notice %q", n)
	}
	for _, c := range []struct{ game, opts, want string }{
		{"doppelkopf", `{"mode":"linked","level":2,"deals":8,"duty":false,"noNines":false,"poverty":true,"second":true}`,
			"Rules on: Poverty · Second ten of hearts"},
		{"doppelkopf", `{"mode":"linked","level":2,"deals":24,"duty":true,"noNines":false,"poverty":false,"second":false}`,
			"Rules on: Compulsory solos"},
		{"doppelkopf", `{"mode":"linked","level":2,"deals":8}`, ""},
		{"skat", `{"mode":"linked","level":2,"deals":12,"tour":true,"kontra":true,"ramsch":false,"bock":true}`,
			"Rules on: Kontra and Re · Bock"},
		{"skat", `{"mode":"linked","level":2,"deals":12,"tour":true}`, ""},
	} {
		if n := notice(c.game, c.opts); n != c.want {
			t.Fatalf("%s %s: notice %q, want %q", c.game, c.opts, n, c.want)
		}
	}
}

// The same for the two games that say their options in a line of their own. A second test with its own room:
// a room takes ten questions of one device in a minute (maxAskRate), and one test must stay under that.
func TestTogetherInviteSaysTheOptionsLine(t *testing.T) {
	notice := inviteNotice(t, []kit.Def{mystery.Def(), crosstiles.Def()})
	for _, c := range []struct{ game, opts, want string }{
		{"mystery", `{"mode":"linked","level":1,"places":3,"fill":true}`, "Rules: 3 seats · tablet seats at Gentle · sheet fills itself"},
		{"mystery", `{"mode":"linked","level":3,"places":4,"fill":false}`, "Rules: 4 seats · tablet seats at Strong · sheet by hand"},
		{"crosstiles", `{"mode":"linked","level":2,"lang":"en","short":true}`, "English words, short game."},
		{"crosstiles", `{"mode":"linked","level":2,"lang":"de"}`, "German words, whole game."},
	} {
		if n := notice(c.game, c.opts); n != c.want {
			t.Fatalf("%s %s: notice %q, want %q", c.game, c.opts, n, c.want)
		}
	}
}

// inviteNotice: a room with these games and two tablets in it; the function it gives lets Anna ask Ben for a
// game with options, reads the notice Ben's question shows and takes the question back.
func inviteNotice(t *testing.T, defs []kit.Def) func(game, opts string) string {
	t.Helper()
	r := room.New(room.Config{Hold: 3 * time.Second, Games: defs})
	ln, err := room.Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := r.Server()
	go srv.Serve(ln)
	t.Cleanup(func() { r.Close(); srv.Close() })
	slate := func(name string) *slate {
		k := &typedSink{}
		s := newServer(defs, t.TempDir(), k.out)
		s.room = link.Settings{Address: ln.Addr().String(), Name: name}
		t.Cleanup(s.stop)
		return &slate{t, s, k, ""}
	}
	a, b := slate("Anna"), slate("Ben")
	connectBoth(t, a, b)
	notice := func(game, opts string) string {
		t.Helper()
		var ben int
		for _, x := range a.hall().People {
			if !x.Me {
				ben = x.ID
			}
		}
		a.lobby(fmt.Sprintf(`{"do":"ask","to":%d,"game":"%s","opts":%s,"first":"me"}`, ben, game, opts))
		b.waitHall("the question", func(v link.HallView) bool { return len(v.Asks) == 1 })
		body, _ := b.k.last(outLobby)
		var v struct {
			Asks []struct {
				Notice string `json:"notice"`
			} `json:"asks"`
		}
		json.Unmarshal([]byte(body), &v)
		a.lobby(`{"do":"takeback"}`)
		b.waitHall("no question", func(v link.HallView) bool { return len(v.Asks) == 0 })
		if len(v.Asks) != 1 {
			t.Fatalf("asks: %s", body)
		}
		return v.Asks[0].Notice
	}
	return notice
}

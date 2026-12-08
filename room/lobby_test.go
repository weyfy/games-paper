package room

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/netip"
	"runtime"
	"strings"
	"testing"
	"time"

	"gamespaper/games/seabattle"
	"gamespaper/kit"
	"gamespaper/link"
)

// coin is a tiny game for two seats: {"win":true} wins the round for the seat that sends it, {"again":true}
// starts the next round. Its options pick the first seat, so the lobby's seating can be checked.
type coin struct {
	First  int `json:"first"`
	Winner int `json:"winner"`
}

func (c *coin) View() any                   { return c.ViewFor(0) }
func (c *coin) Act(a json.RawMessage) error { return c.ActFor(0, a) }
func (c *coin) Save() ([]byte, error)       { return json.Marshal(c) }
func (c *coin) Seats() int                  { return 2 }
func (c *coin) ViewFor(int) any             { return map[string]int{"first": c.First, "winner": c.Winner} }
func (c *coin) FirstSeat() int              { return c.First }
func (c *coin) Outcome() (bool, int)        { return c.Winner >= 0, c.Winner }
func (c *coin) ActFor(s int, a json.RawMessage) error {
	var x struct {
		Win   bool `json:"win"`
		Again bool `json:"again"`
	}
	if err := kit.Decode(a, &x); err != nil {
		return kit.Errorf("unknown action")
	}
	if x.Again {
		c.Winner = -1
	} else if x.Win && c.Winner < 0 {
		c.Winner = s
	}
	return nil
}

func coinDef(id string) kit.Def {
	return kit.Def{ID: id, Title: "Coin", New: func(o json.RawMessage, _ *rand.Rand) (kit.Game, error) {
		var c coin
		if err := kit.Decode(o, &c); err != nil || c.First < 0 || c.First > 1 {
			return nil, kit.Errorf("bad options")
		}
		c.Winner = -1
		return &c, nil
	}, CheckView: func(json.RawMessage) error { return nil }}
}

func lobbyRoom(t *testing.T, cfg Config) (*Room, *clock) {
	t.Helper()
	if cfg.Games == nil {
		cfg.Games = []kit.Def{seabattle.Def(), coinDef("coin"), coinDef("dice")}
	}
	return newRoom(t, cfg)
}

type dev struct {
	tok    string
	id     int
	remote string
	key    string
}

var keyN int

func newKey() string { keyN++; return fmt.Sprintf("%032x", keyN) }

// ipN is a test device's address in one private network; addrN adds a port.
func ipN(n int) netip.Addr { return netip.AddrFrom4([4]byte{192, 168, 1, byte(n)}) }

func addrN(n int) string { return netip.AddrPortFrom(ipN(n), 4000).String() }

func enterAs(t *testing.T, r *Room, name, remote, key string, games ...string) (dev, link.Lobby) {
	t.Helper()
	if len(games) == 0 {
		games = []string{"seabattle", "coin", "dice"}
	}
	b, _ := json.Marshal(link.EnterReq{Name: name, Key: key, Proto: link.LobbyProto, Games: games})
	x := must(t, call(r, req{path: "/api/lobby/enter", body: string(b), remote: remote}), 200)
	e, err := link.ParseEntry([]byte(x.body))
	if err != nil {
		t.Fatalf("bad entry %s: %v", x.body, err)
	}
	return dev{e.Token, e.Lobby.Me, remote, key}, e.Lobby
}

func enter(t *testing.T, r *Room, name string, n int) dev {
	t.Helper()
	d, _ := enterAs(t, r, name, addrN(n), newKey())
	return d
}

func lob(t *testing.T, x res) link.Lobby {
	t.Helper()
	l, err := link.ParseLobby([]byte(x.body))
	if err != nil {
		t.Fatalf("bad lobby %q: %v", x.body, err)
	}
	return l
}

func lpost(r *Room, d dev, path string, v any) res {
	b, _ := json.Marshal(v)
	return call(r, req{path: "/api/lobby/" + path, body: string(b), token: d.tok, remote: d.remote})
}

func lget(r *Room, d dev, since uint64) res {
	return call(r, req{path: fmt.Sprintf("/api/lobby?since=%d", since), token: d.tok, remote: d.remote})
}

func askFor(t *testing.T, r *Room, from, to dev, game, opts, first string, code int) res {
	t.Helper()
	return must(t, lpost(r, from, "ask", link.AskReq{To: to.id, Game: game, Opts: json.RawMessage(opts), First: first}), code)
}

func now(t *testing.T, r *Room, d dev) link.Lobby {
	t.Helper()
	return lob(t, must(t, lget(r, d, 0), 200))
}

func person(l link.Lobby, id int) link.Person {
	for _, p := range l.People {
		if p.ID == id {
			return p
		}
	}
	return link.Person{}
}

func TestLobbyEnterChecksEveryField(t *testing.T) {
	r, _ := lobbyRoom(t, Config{})
	k := newKey()
	for _, body := range []string{
		``, `{}`, `{"name":"","key":"` + k + `","proto":1,"games":[]}`,
		`{"name":"Anna Bertha Cleo","key":"` + k + `","proto":1,"games":[]}`, // 16 runes
		`{"name":"<b>","key":"` + k + `","proto":1,"games":[]}`,
		`{"name":" Anna","key":"` + k + `","proto":1,"games":[]}`,
		`{"name":"Anna  B","key":"` + k + `","proto":1,"games":[]}`,
		`{"name":"Anna‮","key":"` + k + `","proto":1,"games":[]}`,
		`{"name":"\u202eAnna","key":"` + k + `","proto":1,"games":[]}`, // a right-to-left override (Cf)
		`{"name":"Ben\u0000","key":"` + k + `","proto":1,"games":[]}`,  // NUL (Cc)
		`{"name":"Cl\u200beo","key":"` + k + `","proto":1,"games":[]}`, // a zero-width space (Cf)
		`{"name":"Анна","key":"` + k + `","proto":1,"games":[]}`,       // not Latin letters
		`{"name":"Anna","key":"short","proto":1,"games":[]}`,
		`{"name":"Anna","key":"` + k + `","proto":0,"games":[]}`,
		`{"name":"Anna","key":"` + k + `","proto":1}`,
		`{"name":"Anna","key":"` + k + `","proto":1,"games":["Sea"]}`,
		`{"name":"Anna","key":"` + k + `","proto":1,"games":["coin","coin"]}`,
		`{"name":"Anna","key":"` + k + `","proto":1,"games":[],"admin":true}`,
		`{"name":"Anna","key":"` + k + `","proto":1,"games":[]} {}`,
	} {
		must(t, call(r, req{method: http.MethodPost, path: "/api/lobby/enter", body: body}), 400)
	}
	must(t, call(r, req{path: "/api/lobby/enter", body: `{"name":"` + strings.Repeat("a", 3000) + `"}`}), 413)
	// Letters with marks are fine: Jürgen, Zoë.
	_, l := enterAs(t, r, "Jürgen-Zoë 2", addrN(9), newKey(), "seabattle", "nogame")
	if p := person(l, l.Me); p.Name != "Jürgen-Zoë 2" || len(p.Games) != 1 || p.Games[0] != "seabattle" {
		t.Fatalf("person %+v: the room keeps only games it has", p)
	}
}

func TestLobbyLimitsDevicesAndPlacesPerAddress(t *testing.T) {
	r, _ := lobbyRoom(t, Config{})
	for i := range link.MaxLobby {
		enter(t, r, fmt.Sprintf("P%d", i), 10+i)
	}
	b, _ := json.Marshal(link.EnterReq{Name: "Late", Key: newKey(), Proto: 1, Games: []string{}})
	x := must(t, call(r, req{path: "/api/lobby/enter", body: string(b), remote: addrN(50)}), 429)
	if !strings.Contains(x.body, "full") {
		t.Fatal(x.body)
	}
	r.mu.Lock()
	if len(r.lob.devs) != link.MaxLobby || len(r.lob.tokens) != link.MaxLobby {
		t.Fatal("a refused enter left something behind")
	}
	r.mu.Unlock()

	// Two places per address (a tablet and a phone), the third is refused; -lobby-per-address 1 allows one.
	// (An address enters at most once per enterAddrGap: the clock moves on between.)
	r2, c2 := lobbyRoom(t, Config{})
	enter(t, r2, "A", 1)
	c2.add(enterAddrGap)
	enter(t, r2, "B", 1)
	c2.add(enterAddrGap)
	b, _ = json.Marshal(link.EnterReq{Name: "C", Key: newKey(), Proto: 1, Games: []string{}})
	x = must(t, call(r2, req{path: "/api/lobby/enter", body: string(b), remote: addrN(1)}), 429)
	if !strings.Contains(x.body, "already") {
		t.Fatal(x.body)
	}
	r3, c3 := lobbyRoom(t, Config{LobbyPerAddr: 1})
	enter(t, r3, "A", 1)
	c3.add(enterAddrGap)
	x = must(t, call(r3, req{path: "/api/lobby/enter", body: string(b), remote: addrN(1)}), 429)
	if !strings.Contains(x.body, "already") {
		t.Fatal(x.body)
	}
}

func TestLobbyAllowKeepsOthersOnTheCode(t *testing.T) {
	r, _ := lobbyRoom(t, Config{LobbyAllow: []netip.Addr{ipN(22), ipN(25)}})
	enter(t, r, "Anna", 22)
	enter(t, r, "Ben", 25)
	b, _ := json.Marshal(link.EnterReq{Name: "Cleo", Key: newKey(), Proto: 1, Games: []string{}})
	for _, p := range []string{"/api/lobby/enter", "/api/lobby/ask", "/api/lobby/answer", "/api/lobby/leave"} {
		must(t, call(r, req{path: p, body: string(b), remote: addrN(30)}), 403)
	}
	must(t, call(r, req{path: "/api/lobby?since=0", remote: addrN(30)}), 403)
	host(t, r, addrN(30)) // the code path stays open
}

func TestSameNameGetsANumberAndAKeyTakesItsPlaceBack(t *testing.T) {
	r, c := lobbyRoom(t, Config{})
	anna, _ := enterAs(t, r, "Anna", addrN(1), newKey())
	ben := enter(t, r, "Ben", 2)
	other, l := enterAs(t, r, "anna", addrN(3), newKey())
	if p := person(l, other.id); p.Name != "anna 2" {
		t.Fatalf("got %q, want anna 2", p.Name)
	}
	// Anna's tablet restarts (its leave was lost): the same key takes over the same place.
	c.add(enterKeyGap)
	again, l := enterAs(t, r, "Anna", addrN(1), anna.key)
	if again.id != anna.id || len(l.People) != 3 || person(l, anna.id).Name != "Anna" {
		t.Fatalf("id %d, want %d; people %+v", again.id, anna.id, l.People)
	}
	must(t, lget(r, anna, 0), 410) // the old token died
	// A device that left and comes back gets its old id; a new device never gets a used id.
	must(t, lpost(r, ben, "leave", struct{}{}), 200)
	must(t, lget(r, ben, 0), 410)
	back, _ := enterAs(t, r, "Ben", addrN(2), ben.key)
	if back.id != ben.id {
		t.Fatalf("Ben came back as %d, was %d", back.id, ben.id)
	}
	cleo := enter(t, r, "Cleo", 4)
	if cleo.id <= other.id {
		t.Fatalf("a used id came again: %d", cleo.id)
	}
}

func TestQuestionLimits(t *testing.T) {
	r, c := lobbyRoom(t, Config{})
	anna, ben := enter(t, r, "Anna", 1), enter(t, r, "Ben", 2)
	l := lob(t, askFor(t, r, ben, anna, "coin", `{}`, link.FirstMe, 200))
	// One open question per asker.
	x := askFor(t, r, ben, anna, "dice", `{}`, link.FirstMe, 429)
	if !strings.Contains(x.body, "Take back") {
		t.Fatal(x.body)
	}
	// Ten questions a minute: take back, ask again.
	for i := 1; i < 10; i++ {
		must(t, lpost(r, ben, "takeback", link.TakeBackReq{Ask: l.Asked.ID}), 200)
		l = lob(t, askFor(t, r, ben, anna, "coin", `{}`, link.FirstMe, 200))
	}
	must(t, lpost(r, ben, "takeback", link.TakeBackReq{Ask: l.Asked.ID}), 200)
	askFor(t, r, ben, anna, "coin", `{}`, link.FirstMe, 429)
	c.add(61 * time.Second)
	askFor(t, r, ben, anna, "coin", `{}`, link.FirstMe, 200)
	r.mu.Lock()
	if n := len(r.lob.asks); n != 1 {
		t.Fatalf("%d questions kept, want 1: old ones must go", n)
	}
	r.mu.Unlock()
	// Questions the room refuses.
	cleo := enter(t, r, "Cleo", 3)
	askFor(t, r, cleo, cleo, "coin", `{}`, link.FirstMe, 400)
	askFor(t, r, cleo, dev{id: 999}, "coin", `{}`, link.FirstMe, 410)
	askFor(t, r, cleo, anna, "nogame", `{}`, link.FirstMe, 409)
	askFor(t, r, cleo, anna, "coin", `{"first":7}`, link.FirstMe, 400)
	askFor(t, r, cleo, anna, "coin", `[]`, link.FirstMe, 400)
	must(t, lpost(r, cleo, "ask", map[string]any{"to": anna.id, "game": "coin", "first": "later"}), 400)
	old, _ := enterAs(t, r, "Old", addrN(4), newKey(), "coin")
	r.mu.Lock()
	r.lob.devs[old.id].proto = link.LobbyProto + 1
	r.mu.Unlock()
	if x := askFor(t, r, cleo, old, "coin", `{}`, link.FirstMe, 409); !strings.Contains(x.body, "versions") {
		t.Fatal(x.body)
	}
	few, _ := enterAs(t, r, "Few", addrN(5), newKey(), "seabattle")
	if x := askFor(t, r, cleo, few, "coin", `{}`, link.FirstMe, 409); !strings.Contains(x.body, "does not have") {
		t.Fatal(x.body)
	}
}

func TestHeldLobbyRequestsPerDeviceAreLimited(t *testing.T) {
	r, _ := lobbyRoom(t, Config{Hold: 5 * time.Second})
	anna := enter(t, r, "Anna", 1)
	seq := now(t, r, anna).Seq
	done := make(chan int, 3)
	for range 3 {
		go func() { done <- lget(r, anna, seq).code }()
	}
	waitLobbyPolls(t, r, 3)
	must(t, lget(r, anna, seq), 429)
	enter(t, r, "Ben", 2) // a change wakes all three
	for range 3 {
		if c := <-done; c != 200 {
			t.Fatalf("held request answered %d", c)
		}
	}
}

func waitLobbyPolls(t *testing.T, r *Room, n int) {
	t.Helper()
	for range 500 {
		r.mu.Lock()
		k := 0
		for _, d := range r.lob.devs {
			k += d.polls
		}
		r.mu.Unlock()
		if k >= n {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("not %d held lobby requests", n)
}

// A question waits 60 s from the moment the asked device's request took it, 3 minutes at most.
func TestQuestionRunsOut(t *testing.T) {
	r, c := lobbyRoom(t, Config{})
	anna, ben := enter(t, r, "Anna", 1), enter(t, r, "Ben", 2)
	l := lob(t, askFor(t, r, ben, anna, "coin", `{}`, link.FirstMe, 200))
	c.add(2 * time.Minute) // Anna's tablet sleeps: the question still waits
	if got := now(t, r, anna); len(got.Asks) != 1 {
		t.Fatalf("asks %+v", got.Asks)
	}
	c.add(59 * time.Second)
	if now(t, r, ben).Asked.State != link.AskOpen {
		t.Fatal("ran out early")
	}
	c.add(2 * time.Second)
	if got := now(t, r, ben).Asked; got.State != link.AskLate {
		t.Fatalf("asked %+v", got)
	}
	if got := now(t, r, anna); len(got.Asks) != 0 {
		t.Fatal("the card stays")
	}
	x := must(t, lpost(r, anna, "answer", link.AnswerReq{Ask: l.Asked.ID, Yes: true}), 410)
	if !strings.Contains(x.body, "ran out") {
		t.Fatal(x.body)
	}
	// Never shown: 3 minutes.
	l = lob(t, askFor(t, r, ben, anna, "coin", `{}`, link.FirstMe, 200))
	c.add(3*time.Minute - time.Second)
	r.mu.Lock()
	r.sweep()
	st := r.lob.asks[l.Asked.ID].state
	r.mu.Unlock()
	if st != link.AskOpen {
		t.Fatal(st)
	}
	c.add(2 * time.Second)
	if now(t, r, ben).Asked.State != link.AskLate {
		t.Fatal("3 minutes passed")
	}
}

// A held request ends at the next expiry of a question it concerns, not at the end of the 90 s.
func TestHeldRequestEndsWhenItsQuestionRunsOut(t *testing.T) {
	r, c := lobbyRoom(t, Config{Hold: 20 * time.Second})
	anna, ben := enter(t, r, "Anna", 1), enter(t, r, "Ben", 2)
	askFor(t, r, ben, anna, "coin", `{}`, link.FirstMe, 200)
	l := now(t, r, anna) // shown now
	c.add(askWait - 200*time.Millisecond)
	start := time.Now()
	x := lob(t, must(t, lget(r, ben, l.Seq), 200))
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("held %v", d)
	}
	_ = x
}

func TestNotNowAndTakeBack(t *testing.T) {
	r, _ := lobbyRoom(t, Config{})
	anna, ben := enter(t, r, "Anna", 1), enter(t, r, "Ben", 2)
	l := lob(t, askFor(t, r, ben, anna, "coin", `{}`, link.FirstMe, 200))
	a := now(t, r, anna)
	if len(a.Asks) != 1 || a.Asks[0].From != ben.id || a.Asks[0].Game != "coin" || a.Asks[0].First != link.FirstMe {
		t.Fatalf("Anna sees %+v", a.Asks)
	}
	must(t, lpost(r, anna, "answer", link.AnswerReq{Ask: l.Asked.ID, Yes: false}), 200)
	must(t, lpost(r, anna, "answer", link.AnswerReq{Ask: l.Asked.ID, Yes: false}), 200) // a resend
	if got := now(t, r, ben).Asked; got.State != link.AskNo {
		t.Fatalf("Ben sees %+v", got)
	}
	must(t, lpost(r, anna, "answer", link.AnswerReq{Ask: l.Asked.ID, Yes: true}), 410)
	// Take back, then a late yes: 410 "Ben took it back."
	l = lob(t, askFor(t, r, ben, anna, "coin", `{}`, link.FirstMe, 200))
	must(t, lpost(r, ben, "takeback", link.TakeBackReq{Ask: l.Asked.ID}), 200)
	x := must(t, lpost(r, anna, "answer", link.AnswerReq{Ask: l.Asked.ID, Yes: true}), 410)
	if !strings.Contains(x.body, "Ben took it back.") {
		t.Fatal(x.body)
	}
	// Nobody answers a question to someone else, nor takes back another's.
	cleo := enter(t, r, "Cleo", 3)
	l = lob(t, askFor(t, r, ben, anna, "coin", `{}`, link.FirstMe, 200))
	must(t, lpost(r, cleo, "answer", link.AnswerReq{Ask: l.Asked.ID, Yes: true}), 410)
	must(t, lpost(r, cleo, "takeback", link.TakeBackReq{Ask: l.Asked.ID}), 410)
	// The asked device leaves: the asker reads "gone".
	must(t, lpost(r, anna, "leave", struct{}{}), 200)
	if got := now(t, r, ben).Asked; got.State != link.AskGone {
		t.Fatalf("Ben sees %+v", got)
	}
}

func TestYesSeatsBothAndTicketsStayUntilUsed(t *testing.T) {
	r, _ := lobbyRoom(t, Config{})
	anna, ben := enter(t, r, "Anna", 1), enter(t, r, "Ben", 2)
	// Ben asks, Ben starts; coin's option puts the starter on seat 1.
	l := lob(t, askFor(t, r, ben, anna, "coin", `{"first":1}`, link.FirstMe, 200))
	a := lob(t, must(t, lpost(r, anna, "answer", link.AnswerReq{Ask: l.Asked.ID, Yes: true}), 200))
	if a.Table == nil || a.Table.Ticket == nil || a.Table.Seat != 0 || a.Table.With != ben.id {
		t.Fatalf("Anna's table %+v", a.Table)
	}
	// A repeated yes gives the same ticket.
	a2 := lob(t, must(t, lpost(r, anna, "answer", link.AnswerReq{Ask: l.Asked.ID, Yes: true}), 200))
	if a2.Table.Ticket.Token != a.Table.Ticket.Token {
		t.Fatal("a second ticket")
	}
	// Take back after yes is refused: the game starts.
	must(t, lpost(r, ben, "takeback", link.TakeBackReq{Ask: l.Asked.ID}), 409)
	b := now(t, r, ben)
	if b.Asked.State != link.AskYes || b.Table == nil || b.Table.Ticket == nil || b.Table.Seat != 1 ||
		b.Table.Names[1] != "Ben" || b.Table.Names[0] != "Anna" {
		t.Fatalf("Ben's lobby %+v %+v", b.Asked, b.Table)
	}
	// Ben's ticket is in every lobby answer until his first view of the table.
	if now(t, r, ben).Table.Ticket == nil {
		t.Fatal("ticket gone before use")
	}
	st := look(t, r, b.Table.Ticket.Token)
	if st.Lobby == nil || st.Lobby.Table == nil || st.Lobby.Table.Ticket != nil || st.Seats != 2 {
		t.Fatalf("table state %+v", st.Lobby)
	}
	if now(t, r, ben).Table.Ticket != nil {
		t.Fatal("ticket repeated after use")
	}
	if now(t, r, anna).Table.Ticket == nil {
		t.Fatal("Anna's ticket went with Ben's view")
	}
	// Both see each other as here, not playing.
	if p := person(now(t, r, anna), ben.id); p.State != link.PersonHere {
		t.Fatal(p.State)
	}
	// The lobby token is not a seat token, and the seat token not a lobby token.
	must(t, call(r, req{path: "/api/view?since=0", token: anna.tok}), 410)
	must(t, call(r, req{path: "/api/lobby?since=0", token: b.Table.Ticket.Token}), 410)
}

// Both ask each other for the same game: a yes for both. Different games: both questions stand.
func TestTwoMatchingQuestionsStartTheGame(t *testing.T) {
	r, _ := lobbyRoom(t, Config{})
	anna, ben := enter(t, r, "Anna", 1), enter(t, r, "Ben", 2)
	askFor(t, r, ben, anna, "coin", `{"first":1}`, link.FirstMe, 200)
	a := lob(t, askFor(t, r, anna, ben, "coin", `{"first":0}`, link.FirstMe, 200))
	if a.Table == nil || a.Table.Ticket == nil {
		t.Fatalf("Anna got no table: %+v", a)
	}
	st := look(t, r, a.Table.Ticket.Token)
	var v map[string]int
	json.Unmarshal(st.View, &v)
	// The earlier question decides: Ben's options (first seat 1) and Ben starts, so Ben sits on seat 1.
	if v["first"] != 1 || a.Table.Seat != 0 || now(t, r, ben).Table.Seat != 1 {
		t.Fatalf("view %v, Anna's seat %d", v, a.Table.Seat)
	}
	cleo, dora := enter(t, r, "Cleo", 3), enter(t, r, "Dora", 4)
	askFor(t, r, cleo, dora, "coin", `{}`, link.FirstMe, 200)
	d := lob(t, askFor(t, r, dora, cleo, "dice", `{}`, link.FirstMe, 200))
	if d.Table != nil || d.Asked.State != link.AskOpen || len(d.Asks) != 1 {
		t.Fatalf("Dora %+v", d)
	}
}

func TestPlayingIsBusyButAgainWorks(t *testing.T) {
	r, _ := lobbyRoom(t, Config{})
	anna, ben, cleo := enter(t, r, "Anna", 1), enter(t, r, "Ben", 2), enter(t, r, "Cleo", 3)
	l := lob(t, askFor(t, r, ben, anna, "coin", `{}`, link.FirstMe, 200))
	a := lob(t, must(t, lpost(r, anna, "answer", link.AnswerReq{Ask: l.Asked.ID, Yes: true}), 200))
	old := a.Table.Ticket.Token
	if p := person(now(t, r, cleo), anna.id); p.State != link.PersonPlaying {
		t.Fatal(p.State)
	}
	if x := askFor(t, r, cleo, anna, "coin", `{}`, link.FirstMe, 409); !strings.Contains(x.body, "Anna is playing.") {
		t.Fatal(x.body)
	}
	askFor(t, r, anna, cleo, "coin", `{}`, link.FirstMe, 409) // "End your game first."
	// Anna wins the round; the room counts it once.
	tb := now(t, r, ben).Table
	look(t, r, tb.Ticket.Token)
	must(t, call(r, req{path: "/api/act", body: `{"n":1,"act":{"win":true}}`, token: old}), 200)
	must(t, call(r, req{path: "/api/act", body: `{"n":2,"act":{"win":true}}`, token: old}), 422)
	// The round is over: the table takes no further move from either seat, not even the game's own next
	// round (both tablets now hold the lobby's request, so one would not see it). Again goes through the lobby.
	tb2 := look(t, r, tb.Ticket.Token)
	if !tb2.Over {
		t.Fatal("the table does not say the round is over")
	}
	if x := call(r, req{path: "/api/act", body: `{"n":1,"act":{"again":true}}`, token: tb.Ticket.Token}); x.code != 422 ||
		!strings.Contains(x.body, "Again asks for the next one") {
		t.Fatalf("%d %s", x.code, x.body)
	}
	if st := look(t, r, old); !st.Over {
		t.Fatal("a move after the round reopened it")
	}
	// Again: Ben asks Anna with "turn": Ben started, so Anna starts now. Her table's own request brings it.
	askFor(t, r, ben, anna, "coin", `{}`, link.FirstTurn, 200)
	st := look(t, r, old)
	if st.Lobby == nil || len(st.Lobby.Asks) != 1 || st.Lobby.Asks[0].First != link.FirstYou ||
		st.Lobby.Table.Wins[st.Seat] != 1 {
		t.Fatalf("Anna's table state lobby %+v", st.Lobby)
	}
	must(t, lpost(r, anna, "answer", link.AnswerReq{Ask: st.Lobby.Asks[0].ID, Yes: true}), 200)
	// The old table ended "again"; its last answer brings the new ticket.
	st = look(t, r, old)
	if st.Ended == "" || st.Why != link.WhyAgain || st.Lobby == nil || st.Lobby.Table == nil ||
		st.Lobby.Table.Ticket == nil || st.Lobby.Table.Ticket.Token == old {
		t.Fatalf("old table %+v %+v", st.Why, st.Lobby)
	}
	if w := st.Lobby.Table.Wins; w[st.Lobby.Table.Seat] != 1 || w[1-st.Lobby.Table.Seat] != 0 {
		t.Fatalf("wins %v", w)
	}
}

func TestLobbyTableEndTexts(t *testing.T) {
	r, c := lobbyRoom(t, Config{})
	anna, ben := enter(t, r, "Anna", 1), enter(t, r, "Ben", 2)
	start := func() (string, string) {
		l := lob(t, askFor(t, r, ben, anna, "coin", `{}`, link.FirstMe, 200))
		a := lob(t, must(t, lpost(r, anna, "answer", link.AnswerReq{Ask: l.Asked.ID, Yes: true}), 200))
		return a.Table.Ticket.Token, now(t, r, ben).Table.Ticket.Token
	}
	ta, tb := start()
	must(t, call(r, req{path: "/api/leave", body: `{}`, token: tb}), 200)
	if st := look(t, r, ta); st.Why != link.WhyLeft {
		t.Fatal(st.Why)
	}
	ta, tb = start()
	must(t, call(r, req{path: "/api/act", body: `{"n":1,"act":{"win":true}}`, token: ta}), 200)
	must(t, call(r, req{path: "/api/leave", body: `{}`, token: tb}), 200)
	if st := look(t, r, ta); st.Why != link.WhyAnother {
		t.Fatal(st.Why)
	}
	ta, _ = start()
	c.add(21 * time.Minute) // both tablets slept
	if st := look(t, r, ta); st.Why != link.WhyIdle || st.Ended != link.EndedClosed {
		t.Fatal(st.Why)
	}
	// They slept 21 minutes: the lobby forgot them too. The keys bring their places back.
	must(t, lget(r, anna, 0), 410)
	anna, _ = enterAs(t, r, "Anna", anna.remote, anna.key)
	ben, _ = enterAs(t, r, "Ben", ben.remote, ben.key)
	ta, tb = start()
	for range 25 { // both play on, for more than 4 hours
		c.add(10 * time.Minute)
		look(t, r, ta)
		look(t, r, tb)
	}
	if st := look(t, r, ta); st.Why != link.WhyAge {
		t.Fatal(st.Why)
	}
	// The lobby places stay: no time cap on them.
	now(t, r, anna)
	now(t, r, ben)
}

func TestAwayAndGone(t *testing.T) {
	r, c := lobbyRoom(t, Config{})
	anna, ben := enter(t, r, "Anna", 1), enter(t, r, "Ben", 2)
	c.add(31 * time.Second)
	l := now(t, r, ben)
	if person(l, anna.id).State != link.PersonAway || person(l, ben.id).State != link.PersonHere {
		t.Fatalf("%+v", l.People)
	}
	c.add(20 * time.Minute)
	l = now(t, r, ben)
	if len(l.People) != 1 {
		t.Fatalf("Anna is still there: %+v", l.People)
	}
	must(t, lget(r, anna, 0), 410)
}

func TestRoomCloseAnswersHeldLobbyRequests(t *testing.T) {
	r, _ := lobbyRoom(t, Config{Hold: 20 * time.Second})
	anna := enter(t, r, "Anna", 1)
	seq := now(t, r, anna).Seq
	done := make(chan int)
	go func() { done <- lget(r, anna, seq).code }()
	waitLobbyPolls(t, r, 1)
	start := time.Now()
	r.Close()
	if c := <-done; c != 200 || time.Since(start) > 5*time.Second {
		t.Fatalf("answered %d after %v", c, time.Since(start))
	}
	b, _ := json.Marshal(link.EnterReq{Name: "Ben", Key: newKey(), Proto: 1, Games: []string{}})
	must(t, call(r, req{path: "/api/lobby/enter", body: string(b), remote: addrN(2)}), 503)
}

// A flood of devices that come and go, and of questions, never grows the room's memory.
func TestLobbyMemoryStaysBounded(t *testing.T) {
	r, c := lobbyRoom(t, Config{})
	anna := enter(t, r, "Anna", 1)
	for i := range 300 {
		if i%100 == 0 {
			c.add(enterAddrGap) // the addresses come again
		}
		d := enter(t, r, "X", 100+i%100)
		askFor(t, r, d, anna, "coin", `{}`, link.FirstMe, 200)
		must(t, lpost(r, d, "leave", struct{}{}), 200)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.lob.devs) != 1 || len(r.lob.tokens) != 1 || len(r.lob.asks) != 0 || len(r.lob.keys) > maxKeys {
		t.Fatalf("devs %d tokens %d asks %d keys %d", len(r.lob.devs), len(r.lob.tokens), len(r.lob.asks), len(r.lob.keys))
	}
}

// The room runs nothing of its own: after held lobby requests end, no goroutine is left.
func TestLobbyLeavesNoGoroutine(t *testing.T) {
	r, _ := lobbyRoom(t, Config{Hold: 30 * time.Millisecond})
	srv := &http.Server{Handler: r}
	_ = srv
	before := runtime.NumGoroutine()
	anna, ben := enter(t, r, "Anna", 1), enter(t, r, "Ben", 2)
	seq := now(t, r, anna).Seq
	for range 3 {
		lget(r, anna, seq)
		lget(r, ben, seq)
	}
	l := lob(t, askFor(t, r, ben, anna, "coin", `{}`, link.FirstMe, 200))
	must(t, lpost(r, anna, "answer", link.AnswerReq{Ask: l.Asked.ID, Yes: true}), 200)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	for ctx.Err() == nil && runtime.NumGoroutine() > before {
		time.Sleep(10 * time.Millisecond)
	}
	if n := runtime.NumGoroutine(); n > before {
		t.Fatalf("%d goroutines, %d before", n, before)
	}
}

func FuzzLobbyBodies(f *testing.F) {
	for _, s := range []string{`{"name":"Anna","key":"00000000000000000000000000000001","proto":1,"games":["coin"]}`,
		`{"to":2,"game":"coin","opts":{},"first":"me"}`, `{"ask":1,"yes":true}`, `{"ask":1}`, `{}`, `[]`, `null`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, body string) {
		r, _ := lobbyRoom(t, Config{})
		anna := enter(t, r, "Anna", 1)
		enter(t, r, "Ben", 2)
		for _, p := range []string{"enter", "ask", "answer", "takeback", "leave"} {
			x := call(r, req{path: "/api/lobby/" + p, body: body, token: anna.tok, remote: anna.remote})
			if x.code >= 500 {
				t.Fatalf("%s %q: %d", p, body, x.code)
			}
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		if len(r.lob.devs) > link.MaxLobby {
			t.Fatal("over the limit")
		}
	})
}

// G-2: enters are paced (one per device every 5 s, one per address every 2 s, 429 above) and an enter wakes the
// lobby only when it changes what the others see. The review's probe: 101 enters of one device woke every held
// request of the lobby and of each lobby table 101 times.
func TestEnterSpamWakesNobody(t *testing.T) {
	r, c := lobbyRoom(t, Config{})
	a := enter(t, r, "Anna", 1)
	b := enter(t, r, "Ben", 2)
	l := lob(t, askFor(t, r, a, b, "coin", `{"first":0}`, "me", 200))
	must(t, lpost(r, b, "answer", link.AnswerReq{Ask: l.Asked.ID, Yes: true}), 200)
	ev := enter(t, r, "Eve", 3)
	seqs := func() (uint64, uint64) {
		r.mu.Lock()
		defer r.mu.Unlock()
		for x := range r.tables {
			if x.lobby && x.ended == "" {
				return r.lob.seq, x.seq
			}
		}
		t.Fatal("no lobby table")
		return 0, 0
	}
	s0, t0 := seqs()
	enterReq := func(name, remote, key string) res {
		bb, _ := json.Marshal(link.EnterReq{Name: name, Key: key, Proto: link.LobbyProto, Games: []string{"seabattle", "coin", "dice"}})
		return call(r, req{path: "/api/lobby/enter", body: string(bb), remote: remote})
	}
	for i := range 100 {
		must(t, enterReq("Eve", ev.remote, ev.key), 429)                   // the same device again
		must(t, enterReq("Eve", addrN(100+i), ev.key), 429)                // its key from other addresses
		must(t, enterReq(fmt.Sprintf("X%d", i), ev.remote, newKey()), 429) // new keys from its address
	}
	if s, tq := seqs(); s != s0 || tq != t0 {
		t.Fatalf("300 refused enters woke the lobby: seq %d -> %d, table %d -> %d", s0, s, t0, tq)
	}
	// After the pause the device may enter again; the same name, games and presence wake nobody.
	c.add(enterKeyGap)
	must(t, enterReq("Eve", ev.remote, ev.key), 200)
	if s, tq := seqs(); s != s0 || tq != t0 {
		t.Fatalf("an enter that changed nothing woke the lobby: seq %d -> %d, table %d -> %d", s0, s, t0, tq)
	}
	// A new name is news: the others see it.
	c.add(enterKeyGap)
	must(t, enterReq("Eva", ev.remote, ev.key), 200)
	if s, _ := seqs(); s == s0 {
		t.Fatal("a new name did not wake the lobby")
	}
}

// G-3: the evening's memory of pairs (who started, rounds won) stays bounded when devices with ever new keys
// come, play one round and go (the review's probe: one entry per cycle, without end).
func TestPairMemoryStaysBounded(t *testing.T) {
	r, c := lobbyRoom(t, Config{})
	b := enter(t, r, "Ben", 2)
	for range 3 * maxKeys {
		c.add(enterAddrGap)
		a := enter(t, r, "Eve", 3)
		l := lob(t, askFor(t, r, a, b, "coin", `{"first":0}`, "me", 200))
		l = lob(t, must(t, lpost(r, b, "answer", link.AnswerReq{Ask: l.Asked.ID, Yes: true}), 200))
		if l.Table == nil || l.Table.Ticket == nil {
			t.Fatal("no ticket")
		}
		tok := l.Table.Ticket.Token
		must(t, call(r, req{path: "/api/act", body: `{"n":1,"act":{"win":true}}`, token: tok, remote: b.remote}), 200)
		must(t, call(r, req{path: "/api/leave", body: `{}`, token: tok, remote: b.remote}), 200)
		must(t, lpost(r, a, "leave", struct{}{}), 200)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.lob.starter) > maxKeys || len(r.lob.wins) > maxKeys || len(r.lob.keys) > maxKeys {
		t.Fatalf("starter %d, wins %d, keys %d after %d devices; at most %d each", len(r.lob.starter),
			len(r.lob.wins), len(r.lob.keys), 3*maxKeys, maxKeys)
	}
}

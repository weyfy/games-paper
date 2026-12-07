package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"gamespaper/games/codebreaker"
	"gamespaper/games/fourrow"
	"gamespaper/games/letterstwo"
	"gamespaper/kit"
	"gamespaper/link"
	"gamespaper/room"
)

// The linked games of helper P1 ("duel"), each played by two real helpers through a real room on loopback.

func duelRoom(t *testing.T, defs ...kit.Def) string {
	t.Helper()
	r := room.New(room.Config{Games: defs})
	ln, err := room.Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := r.Server()
	go srv.Serve(ln)
	t.Cleanup(func() { r.Close(); srv.Close() })
	return ln.Addr().String()
}

// duelTablet is one helper with the screen's messages kept, for one game.
type duelTablet struct {
	t    *testing.T
	s    *server
	k    *sink
	game string
}

func newDuelTablet(t *testing.T, addr string, def kit.Def) *duelTablet {
	t.Helper()
	k := &sink{}
	s := newServer([]kit.Def{def}, t.TempDir(), k.out)
	s.room = link.Settings{Address: addr}
	t.Cleanup(s.stop)
	return &duelTablet{t, s, k, def.ID}
}

// last returns the screen's last view of the game as raw JSON.
func (d *duelTablet) last() json.RawMessage {
	d.k.mu.Lock()
	defer d.k.mu.Unlock()
	for i := len(d.k.msgs) - 1; i >= 0; i-- {
		var m struct {
			Game string          `json:"game"`
			View json.RawMessage `json:"view"`
		}
		if json.Unmarshal([]byte(d.k.msgs[i]), &m) == nil && m.Game == d.game && len(m.View) > 0 {
			return m.View
		}
	}
	return nil
}

type duelLink struct {
	Link struct {
		State   string `json:"state"`
		Code    string `json:"code"`
		Pending bool   `json:"pending"`
		Note    string `json:"note"`
		Text    string `json:"text"`
	} `json:"link"`
}

func (d *duelTablet) link() duelLink {
	var l duelLink
	json.Unmarshal(d.last(), &l)
	return l
}

// wait waits until the screen's last view passes ok, decoded into v.
func (d *duelTablet) wait(what string, v any, ok func() bool) {
	d.t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if b := d.last(); b != nil && json.Unmarshal(b, v) == nil && ok() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	d.t.Fatalf("%s: the screen never showed %s: %s", d.game, what, d.last())
}

func (d *duelTablet) act(a string) {
	d.t.Helper()
	d.s.handle(inAct, `{"game":"`+d.game+`","act":`+a+`}`)
	var l duelLink
	d.wait("the move taken", &l, func() bool { return !l.Link.Pending })
}

// pairUp: a hosts with opts, b joins with the code; both wait until the table plays.
func pairUp(t *testing.T, addr string, def kit.Def, opts string) (a, b *duelTablet) {
	t.Helper()
	a, b = newDuelTablet(t, addr, def), newDuelTablet(t, addr, def)
	a.s.handle(inNew, `{"game":"`+def.ID+`","opts":{"link":"host","opts":`+opts+`}}`)
	var l duelLink
	a.wait("a code", &l, func() bool { return l.Link.State == "waiting" && l.Link.Code != "" })
	b.s.handle(inNew, `{"game":"`+def.ID+`","opts":{"link":"join","code":"`+l.Link.Code+`"}}`)
	b.wait("the table", &l, func() bool { return l.Link.State == "play" })
	a.wait("the second player", &l, func() bool { return l.Link.State == "play" })
	return a, b
}

// noSecret fails when any message the screen of d got holds secret.
func (d *duelTablet) noSecret(secret, stage string) {
	d.t.Helper()
	d.k.mu.Lock()
	defer d.k.mu.Unlock()
	for _, m := range d.k.msgs {
		if strings.Contains(m, secret) {
			d.t.Fatalf("%s: a message to the screen holds the secret %q: %s", stage, secret, m)
		}
	}
}

// Letters for two on two helpers: the finder's screen never gets the word before the round ends.
func TestLettersForTwoLinked(t *testing.T) {
	def := letterstwo.Def()
	addr := duelRoom(t, def)
	a, b := pairUp(t, addr, def, `{"mode":"linked","lang":"en","rounds":2}`)
	type lv struct {
		duelLink
		Phase  string   `json:"phase"`
		Word   string   `json:"word"`
		Slots  []string `json:"slots"`
		Me     int      `json:"me"`
		They   int      `json:"they"`
		Result string   `json:"result"`
	}
	var v lv
	a.wait("set", &v, func() bool { return v.Phase == "set" })
	a.act(`{"set":"qzxwvj"}`)
	b.wait("guess", &v, func() bool { return v.Phase == "guess" && len(v.Slots) == 6 })
	for _, c := range []string{"q", "x", "a", "b", "c", "d", "e", "f", "g"} {
		b.act(`{"pick":"` + c + `"}`)
		b.noSecret("qzxwvj", "pick "+c)
	}
	b.act(`{"pick":"h"}`) // the eighth miss
	b.wait("the word", &v, func() bool { return v.Phase == "shown" && v.Word == "qzxwvj" && v.They == 1 })
	b.act(`{"next":true}`)
	b.wait("set", &v, func() bool { return v.Phase == "set" })
	b.act(`{"set":"jvwxzk"}`)
	a.wait("guess", &v, func() bool { return v.Phase == "guess" })
	for _, c := range []string{"j", "v", "w", "x", "z"} {
		a.act(`{"pick":"` + c + `"}`)
		a.noSecret("jvwxzk", "pick "+c)
	}
	a.act(`{"pick":"k"}`)
	// a won both rounds: as the setter of round 1 and as the finder of round 2.
	a.wait("the end", &v, func() bool { return v.Phase == "over" && v.Result == "win" && v.Me == 2 })
	b.wait("the end", &v, func() bool { return v.Phase == "over" && v.Result == "loss" && v.They == 2 })
	a.act(`{"again":true}`)
	b.act(`{"again":true}`)
	b.wait("a new match", &v, func() bool { return v.Phase == "set" && v.Me == 0 })
}

// Code breaker on two helpers: the breaker's screen never gets the code before the round ends.
func TestCodeBreakerLinked(t *testing.T) {
	def := codebreaker.Def()
	addr := duelRoom(t, def)
	a, b := pairUp(t, addr, def, `{"mode":"linked","rounds":2}`)
	type cv struct {
		duelLink
		Phase  string            `json:"phase"`
		Code   string            `json:"code"`
		Rows   []json.RawMessage `json:"rows"`
		Me     int               `json:"me"`
		They   int               `json:"they"`
		Result string            `json:"result"`
	}
	var v cv
	a.wait("make", &v, func() bool { return v.Phase == "make" })
	b.noSecret("FEDC", "before the code")
	a.act(`{"set":"FEDC"}`)
	b.wait("break", &v, func() bool { return v.Phase == "break" })
	wrong := []string{"AAAA", "BBBB", "CCCC", "DDDD", "EEEE", "FFFF", "ABCD", "BCDE", "CDEF", "DEFA"}
	for i, x := range wrong {
		b.act(`{"try":"` + x + `"}`)
		if i < len(wrong)-1 {
			b.noSecret("FEDC", "try "+x)
		}
	}
	b.wait("the code", &v, func() bool { return v.Phase == "shown" && v.Code == "FEDC" && v.They == 11 })
	b.act(`{"next":true}`)
	b.wait("make", &v, func() bool { return v.Phase == "make" })
	b.act(`{"set":"CAFE"}`)
	a.wait("break", &v, func() bool { return v.Phase == "break" })
	for _, x := range []string{"AABB", "CCDD"} {
		a.act(`{"try":"` + x + `"}`)
		a.noSecret("CAFE", "try "+x)
	}
	a.act(`{"try":"CAFE"}`)
	// a hid a code that was not found (11 points); b's code was found in three tries (3 points).
	a.wait("the end", &v, func() bool { return v.Phase == "over" && v.Result == "win" && v.Me == 11 && v.They == 3 })
	b.wait("the end", &v, func() bool { return v.Phase == "over" && v.Result == "loss" && v.Code == "CAFE" })
	a.act(`{"again":true}`)
	b.act(`{"again":true}`)
	b.wait("a new match", &v, func() bool { return v.Phase == "make" && v.Me == 0 })
}

// duoView is the part of a linked board game's view (kit/duo) that the tests read.
type duoView struct {
	duelLink
	Duo struct {
		Side      int    `json:"side"`
		Mine      bool   `json:"mine"`
		Over      bool   `json:"over"`
		Result    string `json:"result"`
		Me        int    `json:"me"`
		They      int    `json:"they"`
		Again     bool   `json:"again"`
		TheyAgain bool   `json:"theyAgain"`
	} `json:"duo"`
}

// duoPlay makes each move in turn: a moves first, then b, and so on. Each move waits until the other screen
// shows its turn.
func duoPlay(first, second *duelTablet, moves ...string) {
	ts := [2]*duelTablet{first, second}
	for i, m := range moves {
		me, other := ts[i%2], ts[1-i%2]
		var v duoView
		me.wait("its turn", &v, func() bool { return v.Duo.Mine })
		me.act(m)
		if i < len(moves)-1 {
			other.wait("its turn", &v, func() bool { return v.Duo.Mine || v.Duo.Over })
		}
	}
}

// Four in a row on two helpers: a game to the end, then another game with the sides swapped.
func TestFourInARowLinked(t *testing.T) {
	def := fourrow.Def()
	addr := duelRoom(t, def)
	a, b := pairUp(t, addr, def, `{"mode":"linked"}`)
	var v duoView
	a.wait("side 0", &v, func() bool { return v.Duo.Side == 0 && v.Duo.Mine })
	duoPlay(a, b, `{"drop":3}`, `{"drop":4}`, `{"drop":3}`, `{"drop":4}`, `{"drop":3}`, `{"drop":4}`, `{"drop":3}`)
	a.wait("the win", &v, func() bool { return v.Duo.Over && v.Duo.Result == "win" && v.Duo.Me == 1 })
	b.wait("the loss", &v, func() bool { return v.Duo.Over && v.Duo.Result == "loss" && v.Duo.They == 1 })
	a.act(`{"again":true}`)
	b.wait("the other wants another game", &v, func() bool { return v.Duo.TheyAgain && !v.Duo.Again })
	b.act(`{"again":true}`)
	b.wait("the next game, b moves first", &v, func() bool { return !v.Duo.Over && v.Duo.Side == 0 && v.Duo.Mine })
	a.wait("the next game", &v, func() bool { return !v.Duo.Over && v.Duo.Side == 1 && v.Duo.Me == 1 })
	duoPlay(b, a, `{"drop":0}`, `{"drop":1}`, `{"drop":0}`, `{"drop":1}`, `{"drop":0}`, `{"drop":1}`, `{"drop":0}`)
	b.wait("the win", &v, func() bool { return v.Duo.Over && v.Duo.Result == "win" && v.Duo.Me == 1 && v.Duo.They == 1 })
}

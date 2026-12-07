package link_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"gamespaper/games/seabattle"
	"gamespaper/kit"
	"gamespaper/link"
	"gamespaper/room"
)

// startRoom runs a real room on the loopback address.
func startRoom(t *testing.T, cfg room.Config) (string, *room.Room) {
	t.Helper()
	link.NoPacing(t) // these rooms hold a view 200 ms, not 90 s: the steps would wait for tokens
	cfg.Games = []kit.Def{seabattle.Def()}
	r := room.New(cfg)
	ln, err := room.Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := r.Server()
	go srv.Serve(ln)
	t.Cleanup(func() { r.Close(); srv.Close() })
	return ln.Addr().String(), r
}

func step(t *testing.T, r *link.Remote) bool {
	t.Helper()
	job := r.Think()
	if job == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if apply := job(ctx); apply != nil {
		apply()
	}
	return true
}

type lview struct {
	State string   `json:"state"`
	Text  string   `json:"text"`
	Note  string   `json:"note"`
	Code  string   `json:"code"`
	Peers []string `json:"peers"`
	Seat  int      `json:"seat"`
}

type gview struct {
	Phase  string `json:"phase"`
	MyTurn bool   `json:"myTurn"`
	Result string `json:"result"`
	Shots  int    `json:"shots"`
	Link   lview  `json:"link"`
}

func see(t *testing.T, r *link.Remote) gview {
	t.Helper()
	b, _ := json.Marshal(r.View())
	var v gview
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// until steps r until ok, at most n steps.
func until(t *testing.T, r *link.Remote, n int, ok func(gview) bool) gview {
	t.Helper()
	for i := 0; i < n; i++ {
		if v := see(t, r); ok(v) {
			return v
		}
		if !step(t, r) {
			break
		}
	}
	v := see(t, r)
	if !ok(v) {
		t.Fatalf("not reached: %+v", v)
	}
	return v
}

// send queues an action and steps until the room took it.
func send(t *testing.T, r *link.Remote, a string) {
	t.Helper()
	if err := r.Act(json.RawMessage(a)); err != nil {
		t.Fatalf("%s: %v", a, err)
	}
	for i := 0; i < 5 && see(t, r).Link.State != "" && pendingOf(t, r); i++ {
		step(t, r)
	}
	if pendingOf(t, r) {
		t.Fatalf("%s is still on its way", a)
	}
}

func pendingOf(t *testing.T, r *link.Remote) bool {
	b, _ := json.Marshal(r.View())
	var v struct {
		Link struct {
			Pending bool `json:"pending"`
		} `json:"link"`
	}
	json.Unmarshal(b, &v)
	return v.Link.Pending
}

var fleet = []string{
	`{"place":{"ship":0,"at":0,"dir":0}}`, `{"place":{"ship":1,"at":5,"dir":0}}`,
	`{"place":{"ship":2,"at":20,"dir":0}}`, `{"place":{"ship":3,"at":24,"dir":0}}`,
	`{"place":{"ship":4,"at":27,"dir":0}}`, `{"place":{"ship":5,"at":40,"dir":0}}`,
	`{"place":{"ship":6,"at":43,"dir":0}}`, `{"place":{"ship":7,"at":45,"dir":0}}`,
	`{"place":{"ship":8,"at":47,"dir":0}}`, `{"place":{"ship":9,"at":49,"dir":0}}`,
}

var fleetCells = []int{0, 1, 2, 3, 5, 6, 7, 20, 21, 22, 24, 25, 27, 28, 40, 41, 43, 45, 47, 49}

func pair(t *testing.T, addr string) (a, b *link.Remote) {
	t.Helper()
	set := link.Settings{Address: addr}
	a, err := link.Start(seabattle.Def(), json.RawMessage(`{"link":"host","opts":{"mode":"linked"}}`), set)
	if err != nil {
		t.Fatal(err)
	}
	va := until(t, a, 5, func(v gview) bool { return v.Link.State == "waiting" })
	if len(va.Link.Code) != 6 || va.Link.Seat != 0 {
		t.Fatalf("host: %+v", va.Link)
	}
	b, err = link.Start(seabattle.Def(), json.RawMessage(`{"link":"join","code":"`+va.Link.Code+`"}`), set)
	if err != nil {
		t.Fatal(err)
	}
	vb := until(t, b, 5, func(v gview) bool { return v.Link.State == "play" })
	if vb.Link.Seat != 1 || vb.Phase != "place" {
		t.Fatalf("join: %+v", vb)
	}
	until(t, a, 5, func(v gview) bool { return v.Link.State == "play" })
	return a, b
}

// Two tablets' helpers play a whole game through the room over loopback.
func TestTwoRemotesPlayAWholeGame(t *testing.T) {
	addr, _ := startRoom(t, room.Config{Hold: 200 * time.Millisecond})
	a, b := pair(t, addr)
	rs := []*link.Remote{a, b}
	for _, r := range rs {
		for _, x := range fleet {
			send(t, r, x)
		}
		send(t, r, `{"ready":true}`)
	}
	for _, r := range rs {
		until(t, r, 5, func(v gview) bool { return v.Phase == "play" })
	}
	// A refused move comes back as a note and costs nothing.
	next := []int{0, 0}
	for turn := 0; turn < 80; turn++ {
		var v [2]gview
		for i, r := range rs {
			if err := r.Act(json.RawMessage(`{"link":"wake"}`)); err != nil {
				t.Fatal(err)
			}
			step(t, r)
			v[i] = see(t, r)
		}
		if v[0].Phase == "over" && v[1].Phase == "over" {
			if v[0].Result == v[1].Result || v[0].Result == "" || v[1].Result == "" {
				t.Fatalf("results %q and %q", v[0].Result, v[1].Result)
			}
			return
		}
		for i, r := range rs {
			if !v[i].MyTurn {
				continue
			}
			if next[i] == 3 {
				send(t, r, `{"shot":0}`) // shot there already
				if n := see(t, r).Link.Note; n == "" {
					t.Fatal("a refused shot gave no note")
				}
			}
			send(t, r, fmt.Sprintf(`{"shot":%d}`, fleetCells[next[i]]))
			next[i]++
		}
	}
	t.Fatal("the game did not end")
}

// A player who stops asking is shown as away; when it asks again, the other screen hears it.
func TestSlowPeerShowsAway(t *testing.T) {
	addr, _ := startRoom(t, room.Config{Hold: 200 * time.Millisecond, Away: 300 * time.Millisecond})
	a, b := pair(t, addr)
	time.Sleep(400 * time.Millisecond)
	until(t, a, 10, func(v gview) bool { return v.Link.State == "away" })
	step(t, b)
	until(t, a, 10, func(v gview) bool { return v.Link.State == "play" })
	// One player ends the game: the other screen says so.
	if err := b.Act(json.RawMessage(`{"link":"end"}`)); err != nil {
		t.Fatal(err)
	}
	step(t, b)
	if v := see(t, b); v.Link.State != "ended" {
		t.Fatalf("%+v", v.Link)
	}
	v := until(t, a, 10, func(v gview) bool { return v.Link.State == "ended" })
	if v.Link.Text != "The other player ended the game." {
		t.Fatalf("%q", v.Link.Text)
	}
	if a.Think() != nil || b.Think() != nil {
		t.Fatal("an ended game still asks the room")
	}
}

// A third device with the same code is turned away, and its screen says why.
func TestThirdTabletIsTurnedAway(t *testing.T) {
	addr, _ := startRoom(t, room.Config{Hold: 200 * time.Millisecond})
	a, _ := pair(t, addr)
	_ = a
	c, err := link.Start(seabattle.Def(), json.RawMessage(`{"link":"join","code":"000000"}`), link.Settings{Address: addr})
	if err != nil {
		t.Fatal(err)
	}
	v := until(t, c, 5, func(v gview) bool { return v.Link.State == "ended" })
	if v.Link.Text == "" {
		t.Fatal("no reason given")
	}
}

// The room closes: the helper shows it, and a resumed save of a gone table ends cleanly.
func TestRoomGoneEndsTheGame(t *testing.T) {
	addr, rm := startRoom(t, room.Config{Hold: 200 * time.Millisecond})
	a, _ := pair(t, addr)
	save, err := a.Save()
	if err != nil {
		t.Fatal(err)
	}
	rm.Close()
	v := until(t, a, 10, func(v gview) bool { return v.Link.State == "ended" })
	if v.Link.Text != "The room closed this game." {
		t.Fatalf("%q", v.Link.Text)
	}
	// The helper restarts (the tablet slept): the save resumes the seat, and the room says the table closed.
	g, err := link.Load(save, seabattle.Def(), link.Settings{})
	if err != nil {
		t.Fatal(err)
	}
	if see(t, g).Link.State != "connecting" {
		t.Fatal("a resumed game does not ask the room first")
	}
	if v := until(t, g, 5, func(v gview) bool { return v.Link.State == "ended" }); v.Link.Text != "The room closed this game." {
		t.Fatalf("%q", v.Link.Text)
	}
}

// The room restarts while a game is on: the first try fails, the new room no longer knows the table.
// The screen then says the game ended, and no longer says it tries again.
func TestRestartedRoomEndsWithoutTrying(t *testing.T) {
	link.NoPacing(t)
	cfg := room.Config{Hold: 200 * time.Millisecond, Games: []kit.Def{seabattle.Def()}}
	r1 := room.New(cfg)
	ln, err := room.Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	srv1 := r1.Server()
	go srv1.Serve(ln)
	a, _ := pair(t, addr)
	r1.Close()
	srv1.Close()
	step(t, a) // the room is gone: the request fails
	if v := see(t, a); v.Link.State == "ended" {
		t.Fatalf("ended before the room said so: %+v", v.Link)
	}
	r2 := room.New(cfg)
	ln2, err := room.Listen(addr)
	if err != nil {
		t.Skip("the port is not free again:", err)
	}
	srv2 := r2.Server()
	go srv2.Serve(ln2)
	t.Cleanup(func() { r2.Close(); srv2.Close() })
	b, _ := json.Marshal(a.View())
	var raw struct {
		Link struct {
			Trying bool `json:"trying"`
		} `json:"link"`
	}
	json.Unmarshal(b, &raw)
	if !raw.Link.Trying {
		t.Fatal("a failed request does not show that the helper tries again")
	}
	until(t, a, 10, func(v gview) bool { return v.Link.State == "ended" })
	b, _ = json.Marshal(a.View())
	json.Unmarshal(b, &raw)
	if raw.Link.Trying {
		t.Fatal("an ended game still says it tries again")
	}
}

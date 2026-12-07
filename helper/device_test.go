//go:build device

package main

// A probe for two real tablets and the real game room. It is a test binary that runs on the tablet itself:
//
//	tools/go.sh env GOOS=linux GOARCH=arm64 go test -c -tags device -o dist/probe/linkprobe ./helper
//	tablet 1:  GP_ROLE=host GP_CODEFILE=/tmp/gp-code ./linkprobe -test.run TestDeviceLinked -test.v
//	tablet 2:  GP_ROLE=join GP_CODE=<the code> ./linkprobe -test.run TestDeviceLinked -test.v
//
// It runs the helper's own server as the app does, with the room settings the tablet holds, and plays one
// whole Sea battle through the room. Saves go to a temporary folder, never to the app's own.
// GP_PAUSE_MS is the pause between two shots (default 1200), about a quick player.

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"gamespaper/games/seabattle"
	"gamespaper/kit"
	"gamespaper/link"
)

func TestDeviceLinked(t *testing.T) {
	role := os.Getenv("GP_ROLE")
	if role != "host" && role != "join" {
		t.Skip("GP_ROLE is host or join")
	}
	set := link.LoadSettings(defaultDir)
	if set.Address == "" {
		t.Fatal("this device has no game room set")
	}
	pause := 1200 * time.Millisecond
	if n, err := strconv.Atoi(os.Getenv("GP_PAUSE_MS")); err == nil && n >= 0 && n <= 60000 {
		pause = time.Duration(n) * time.Millisecond
	}
	k := &sink{}
	s := newServer([]kit.Def{seabattle.Def()}, t.TempDir(), k.out)
	s.room = set
	defer s.stop()
	tb := &tablet{t, s, k}

	start := time.Now()
	logf := func(f string, a ...any) {
		fmt.Printf("%7.1fs %s: %s\n", time.Since(start).Seconds(), role, fmt.Sprintf(f, a...))
	}
	last, retries := "", 0
	until := func(what string, limit time.Duration, ok func(seaView) bool) seaView {
		t.Helper()
		deadline := time.Now().Add(limit)
		for time.Now().Before(deadline) {
			v := tb.view()
			if st := v.Link.State + "/" + v.Phase; st != last {
				logf("state %s %q", st, v.Link.Note)
				last = st
			}
			if ok(v) {
				return v
			}
			if v.Link.State == "offline" { // a person would tap "Try again"
				retries++
				logf("offline: Try again (%d)", retries)
				s.handle(inAct, `{"game":"seabattle","act":{"link":"retry"}}`)
				time.Sleep(2 * time.Second)
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("after %s the screen never showed %s: %+v", limit, what, tb.view())
		return seaView{}
	}
	act := func(a string) time.Duration {
		t.Helper()
		t0 := time.Now()
		s.handle(inAct, `{"game":"seabattle","act":`+a+`}`)
		time.Sleep(5 * time.Millisecond)
		until("the move taken", 4*time.Minute, func(v seaView) bool { return !v.Link.Pending && v.Link.State == "play" })
		return time.Since(t0)
	}

	if role == "host" {
		s.handle(inNew, `{"game":"seabattle","opts":{"link":"host","opts":{"mode":"linked"}}}`)
		v := until("a code", 5*time.Minute, func(v seaView) bool { return v.Link.State == "waiting" && v.Link.Code != "" })
		logf("the room answered and gave a code")
		if f := os.Getenv("GP_CODEFILE"); f != "" {
			if err := os.WriteFile(f, []byte(v.Link.Code), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	} else {
		code := os.Getenv("GP_CODE")
		if !link.ValidCode(code) {
			t.Fatal("GP_CODE is not a code")
		}
		s.handle(inNew, `{"game":"seabattle","opts":{"link":"join","code":"`+code+`"}}`)
	}
	until("the table with both players", 10*time.Minute, func(v seaView) bool { return v.Link.State == "play" && v.Phase == "place" })
	logf("both players sit; placing the fleet")
	act(`{"random":true}`)
	act(`{"ready":true}`)
	until("play", 10*time.Minute, func(v seaView) bool { return v.Phase == "play" || v.Phase == "over" })

	var took []time.Duration
	var waited time.Duration // the longest wait for the other player's move to show
	cell := 0
	for {
		w0 := time.Now()
		v := until("my turn or the end", 10*time.Minute, func(v seaView) bool {
			return v.Phase == "over" || (v.MyTurn && !v.Link.Pending && v.Link.State == "play")
		})
		if v.Phase == "over" {
			logf("the end: %s", v.Result)
			break
		}
		if cell >= 100 {
			t.Fatal("100 cells shot and no end")
		}
		c := cell
		if role == "join" {
			c = 99 - cell
		}
		cell++
		w := time.Since(w0)
		if w > waited {
			waited = w
		}
		d := act(fmt.Sprintf(`{"shot":%d}`, c))
		took = append(took, d)
		if os.Getenv("GP_QUIET") == "" {
			logf("shot %d at cell %d: waited %v for my turn, the shot took %v", cell, c, w.Round(10*time.Millisecond), d.Round(time.Millisecond))
		}
		time.Sleep(pause)
	}
	sort.Slice(took, func(i, j int) bool { return took[i] < took[j] })
	if n := len(took); n > 0 {
		slow := 0
		for _, d := range took {
			if d > time.Second {
				slow++
			}
		}
		logf("%d shots; one shot took: fastest %v, middle %v, slowest %v; over 1 s: %d; longest wait for my turn %v; Try again taps: %d; whole game %v",
			n, took[0].Round(time.Millisecond), took[n/2].Round(time.Millisecond), took[n-1].Round(time.Millisecond),
			slow, waited.Round(10*time.Millisecond), retries, time.Since(start).Round(time.Second))
	}
}

// TestDeviceTogether plays together on two real tablets through the lobby (docs/play-together.md, M10).
// Both tablets run it at about the same time; each scene logs its times:
//
//	tablet 1:  GP_ASK=1 ./linkprobe -test.run TestDeviceTogether -test.v
//	tablet 2:            ./linkprobe -test.run TestDeviceTogether -test.v
//
// GP_SCENES picks scenes (default all, in this order): connect, invite, again, another, sleep, reopen,
// roomstop, leave. GP_NAME overrides the tablet's name (default: the name in room.json, else "Probe").
// GP_SLEEP_S is the pause that stands for sleep (default 120). For roomstop, stop the room by hand when the
// log says so; the probe waits for "does not answer", taps Try again until it is back, and logs both times.
// The probe keeps its own data folder (a temporary copy of the room settings, with its own device key).
func TestDeviceTogether(t *testing.T) {
	set := link.LoadSettings(defaultDir)
	if set.Address == "" {
		t.Skip("this device has no game room set")
	}
	set.Key = ""
	if n := os.Getenv("GP_NAME"); n != "" {
		set.Name = n
	}
	if set.Name == "" {
		set.Name = "Probe"
	}
	asker := os.Getenv("GP_ASK") == "1"
	sleepFor := 120 * time.Second
	if n, err := strconv.Atoi(os.Getenv("GP_SLEEP_S")); err == nil && n >= 0 && n <= 3600 {
		sleepFor = time.Duration(n) * time.Second
	}
	scenes := map[string]bool{}
	for _, s := range strings.Split(os.Getenv("GP_SCENES"), ",") {
		if s != "" {
			scenes[s] = true
		}
	}
	want := func(s string) bool { return len(scenes) == 0 || scenes[s] }
	dir := t.TempDir()
	if err := link.SaveSettings(dir, set); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	logf := func(f string, a ...any) {
		fmt.Printf("%7.1fs %s: %s\n", time.Since(start).Seconds(), set.Name, fmt.Sprintf(f, a...))
	}
	open := func() *slate {
		p := newSlate(t, set.Address, set.Name, dir)
		p.s.room = link.LoadSettings(dir)
		p.s.handle(inReady, `{}`)
		return p
	}
	p := open()
	hall := func(what string, limit time.Duration, ok func(link.HallView) bool) link.HallView {
		t.Helper()
		t0 := time.Now()
		deadline := t0.Add(limit)
		for time.Now().Before(deadline) {
			if v := p.hall(); ok(v) {
				logf("%s after %v", what, time.Since(t0).Round(10*time.Millisecond))
				return v
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("after %v the lobby never showed %s: %+v", limit, what, p.hall())
		return link.HallView{}
	}
	screen := func(what string, limit time.Duration, ok func(togView) bool) togView {
		t.Helper()
		t0 := time.Now()
		deadline := t0.Add(limit)
		for time.Now().Before(deadline) {
			if v := p.view(); ok(v) {
				logf("%s after %v", what, time.Since(t0).Round(10*time.Millisecond))
				return v
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("after %v the screen never showed %s: %+v", limit, what, p.view())
		return togView{}
	}
	other := func() link.HallPerson {
		for _, x := range p.hall().People {
			if !x.Me {
				return x
			}
		}
		return link.HallPerson{}
	}
	round := func() {
		screen("the fleet", 2*time.Minute, func(v togView) bool { return v.Phase == "place" && v.Link.State == "play" })
		p.s.handle(inAct, `{"game":"seabattle","act":{"random":true}}`)
		p.s.handle(inAct, `{"game":"seabattle","act":{"ready":true}}`)
		screen("play", 10*time.Minute, func(v togView) bool { return v.Phase == "play" })
		for cell := 0; ; {
			v := screen("my turn or the end", 10*time.Minute, func(v togView) bool {
				return v.Phase == "over" || (v.MyTurn && !v.Link.Pending)
			})
			if v.Phase == "over" {
				logf("the round ended: %s; rounds %v", v.Result, v.Link.Wins)
				return
			}
			c := cell
			if !asker {
				c = 99 - cell
			}
			cell++
			p.s.handle(inAct, fmt.Sprintf(`{"game":"seabattle","act":{"shot":%d}}`, c))
			time.Sleep(300 * time.Millisecond)
		}
	}
	idle := func(what string) {
		t.Helper()
		time.Sleep(time.Second)
		if !p.idle() {
			t.Fatalf("%s: something still runs", what)
		}
		logf("%s: nothing runs", what)
	}

	p.lobby(`{"do":"connect"}`)
	hall("both tablets in the lobby", 5*time.Minute, func(v link.HallView) bool { return v.State == "on" && len(v.People) >= 2 })
	if want("invite") {
		if asker {
			p.s.handle(inOpen, `{"game":"seabattle"}`)
			p.lobby(fmt.Sprintf(`{"do":"ask","to":%d,"game":"seabattle","opts":{"mode":"linked"},"first":"me"}`, other().ID))
			logf("asked %s", other().Name)
		} else {
			v := hall("the invitation", 5*time.Minute, func(v link.HallView) bool { return len(v.Asks) > 0 })
			p.lobby(fmt.Sprintf(`{"do":"answer","ask":%d,"yes":true}`, v.Asks[0].ID))
			logf("said yes")
		}
		screen("the table", 2*time.Minute, func(v togView) bool { return v.Link.Together && v.Link.State == "play" })
		round()
	}
	if want("again") {
		p.lobby(`{"do":"again","game":"seabattle"}`)
		logf("Again")
		screen("the next round", 3*time.Minute, func(v togView) bool { return v.Phase == "place" && v.Link.State == "play" })
		round()
	}
	if want("another") {
		if asker {
			p.s.handle(inAct, `{"game":"seabattle","act":{"link":"end"}}`)
			logf("Another game")
		}
		v := screen("the game ended", 3*time.Minute, func(v togView) bool { return v.Link.State == "ended" })
		logf("the end card reads %q", v.Link.Text)
		p.s.handle(inLeave, `{"game":"seabattle"}`)
		hall("the lobby again", time.Minute, func(v link.HallView) bool { return v.State == "on" })
	}
	if want("sleep") {
		p.s.mu.Lock()
		p.s.stopHall() // what sleep does: the request dies, nothing runs
		p.s.mu.Unlock()
		logf("sleep for %v", sleepFor)
		time.Sleep(sleepFor)
		p.lobby(`{"do":"wake"}`)
		hall("awake, the other here", 2*time.Minute, func(v link.HallView) bool {
			return v.State == "on" && len(v.People) >= 2 && other().State == link.PersonHere
		})
	}
	if want("reopen") {
		id := p.me().ID
		p.s.mu.Lock()
		p.s.stopHall() // killed: no leave reaches the room
		p.s.mu.Unlock()
		p = open()
		p.lobby(`{"do":"connect"}`)
		hall("reopened", 2*time.Minute, func(v link.HallView) bool { return v.State == "on" })
		if p.me().ID != id {
			t.Fatalf("reopened as %d, was %d", p.me().ID, id)
		}
		logf("the key took the old place (id %d)", id)
	}
	if want("roomstop") {
		logf("stop the game room now")
		t0 := time.Now()
		for p.hall().State != "offline" {
			if time.Since(t0) > 10*time.Minute {
				t.Fatal("the room never went away")
			}
			time.Sleep(time.Second)
		}
		logf("does not answer, after %v; tapping Try again until it is back", time.Since(t0).Round(time.Second))
		for t1 := time.Now(); p.hall().State != "on"; {
			if time.Since(t1) > 20*time.Minute {
				t.Fatal("the room did not come back")
			}
			if p.hall().State == "offline" {
				p.lobby(`{"do":"retry"}`)
			}
			time.Sleep(10 * time.Second)
		}
		logf("back after %v", time.Since(t0).Round(time.Second))
	}
	if want("leave") {
		p.lobby(`{"do":"leave"}`)
		idle("after Leave")
		time.Sleep(10 * time.Second)
		idle("10 s after Leave")
	}
}

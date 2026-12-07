//go:build !race

// The helper as a whole, with every game of the build: message storms, bad save files, a data folder that
// can not be written, and no goroutine left behind after the tablet thought and the player left.
package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/cards"
	"gamespaper/kit/table"
)

// lastView returns the last view the helper sent for game id, or nil.
func (k *sink) lastView(id string) view {
	k.mu.Lock()
	defer k.mu.Unlock()
	for i := len(k.msgs) - 1; i >= 0; i-- {
		var m struct {
			Game string `json:"game"`
			View view   `json:"view"`
		}
		if json.Unmarshal([]byte(k.msgs[i]), &m) == nil && m.Game == id && m.View != nil {
			return m.View
		}
	}
	return nil
}

func (k *sink) count(part string) int {
	k.mu.Lock()
	defer k.mu.Unlock()
	n := 0
	for _, m := range k.msgs {
		if strings.Contains(m, part) {
			n++
		}
	}
	return n
}

// waitGoroutines waits until at most n goroutines run; it fails after limit.
func waitGoroutines(t *testing.T, n int, limit time.Duration, what string) {
	t.Helper()
	end := time.Now().Add(limit)
	for runtime.NumGoroutine() > n {
		if time.Now().After(end) {
			buf := make([]byte, 1<<16)
			buf = buf[:runtime.Stack(buf, true)]
			t.Fatalf("%s: %d goroutines, %d before\n%s", what, runtime.NumGoroutine(), n, buf)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// Open, new, act and leave for every game, in random order, from eight goroutines at once; the tablet thinks
// in some of them. Afterwards no goroutine stays, and every save file loads.
func TestServerStorm(t *testing.T) {
	table.Pause, cards.Pause = 0, 0
	base := runtime.NumGoroutine()
	dir := t.TempDir()
	k := &sink{}
	defs, drs := driven(), drivers()
	s := newServer(registry(), dir, k.out)
	var wg sync.WaitGroup
	stopAt := time.Now().Add(3 * time.Second)
	for w := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := rand.New(rand.NewPCG(uint64(w), 3))
			for time.Now().Before(stopAt) {
				def := defs[r.IntN(len(defs))]
				dr := drs[def.ID]
				req := func(extra string) string { return `{"game":"` + def.ID + `"` + extra + `}` }
				switch r.IntN(10) {
				case 0:
					s.handle(inReady, `{}`)
				case 1, 2:
					s.handle(inOpen, req(""))
				case 3:
					opts := append(append([]string{}, dr.opts...), dr.tablet...)
					if len(opts) > 0 {
						s.handle(inNew, req(`,"opts":`+opts[r.IntN(len(opts))]))
					}
				case 4:
					s.handle(inLeave, req(""))
				case 5:
					// The first seven hostile actions are each one JSON value; the eighth ("{...} {}") would break the
					// request around it, and the helper rightly answers that with "a message the helper does not read".
					s.handle(inAct, req(`,"act":`+hostile(dr.keys)[r.IntN(7)]))
				default:
					s.mu.Lock()
					var v view
					if e := s.games[def.ID]; e != nil && e.g != nil {
						v = getView(e.g)
					}
					s.mu.Unlock()
					if v != nil {
						cands := dr.cands(v, r, r.IntN(300))
						if len(cands) > 0 {
							s.handle(inAct, req(`,"act":`+cands[r.IntN(len(cands))]))
						}
					}
				}
			}
		}()
	}
	wg.Wait()
	views := k.count(`"view":{`)
	s.stop()
	waitGoroutines(t, base, 3*time.Second, "after the storm and stop")
	for _, def := range defs {
		if !s.st.has(def.ID) {
			continue
		}
		data, err := s.st.load(def.ID)
		if err != nil {
			t.Errorf("%s: save file: %v", def.ID, err)
			continue
		}
		if _, err := s.loadGame(def, data); err != nil {
			t.Errorf("%s: save does not load: %v", def.ID, err)
		}
	}
	if k.has(`"error":true`) && k.count(`"error":true`) > k.count("not ready") {
		for _, m := range k.msgs {
			if strings.Contains(m, `"error":true`) {
				t.Errorf("error notice in the storm: %s", m)
				break
			}
		}
	}
	t.Logf("%d messages, %d views, %d saves written", len(k.msgs), views, s.saves)
}

// Bad save files of every kind, for every game: the helper keeps the file as .bad, says so and starts a new game.
func TestServerBadSaveEveryGame(t *testing.T) {
	table.Pause, cards.Pause = 0, 0
	for _, def := range registry() {
		g, err := def.New(json.RawMessage(`{}`), kit.Rand(1, 1))
		if err != nil {
			t.Fatalf("%s: %v", def.ID, err)
		}
		good, _ := g.Save()
		env := func(state string) string { return `{"v":1,"game":"` + def.ID + `","state":` + state + `}` }
		cases := map[string]func(p string){
			"empty":       func(p string) { os.WriteFile(p, nil, 0o600) },
			"truncated":   func(p string) { e := env(string(good)); os.WriteFile(p, []byte(e[:len(e)/2]), 0o600) },
			"state null":  func(p string) { os.WriteFile(p, []byte(env("null")), 0o600) },
			"state {}":    func(p string) { os.WriteFile(p, []byte(env("{}")), 0o600) },
			"state []":    func(p string) { os.WriteFile(p, []byte(env("[]")), 0o600) },
			"binary":      func(p string) { os.WriteFile(p, []byte{0, 1, 2, 0xff, 0xfe, '{'}, 0o600) },
			"huge":        func(p string) { os.WriteFile(p, []byte(env(`"`+strings.Repeat("x", kit.MaxSave+10)+`"`)), 0o600) },
			"deep":        func(p string) { os.WriteFile(p, []byte(env(strings.Repeat("[", 100000))), 0o600) },
			"a directory": func(p string) { os.Mkdir(p, 0o700) },
			"a symlink": func(p string) {
				q := p + ".target"
				os.WriteFile(q, []byte(env(string(good))), 0o600)
				os.Symlink(q, p)
			},
		}
		for name, mk := range cases {
			if def.ID == "pentest" && (name == "state null" || name == "state {}") {
				continue // the pen check page holds only a counter: an empty state is a fair save
			}
			dir := t.TempDir()
			p := filepath.Join(dir, def.ID+".json")
			mk(p)
			k := &sink{}
			s := newServer(registry(), dir, k.out)
			s.handle(inOpen, `{"game":"`+def.ID+`"}`)
			// Wait for the view, not for every job: a tablet that races on a clock (sudokurace) thinks for
			// minutes, and leave ends it.
			for end := time.Now().Add(5 * time.Second); k.lastView(def.ID) == nil && time.Now().Before(end); {
				time.Sleep(5 * time.Millisecond)
			}
			s.handle(inLeave, `{"game":"`+def.ID+`"}`)
			s.stop()
			if !k.has(def.ID + ".json.bad") {
				t.Errorf("%s, %s: no notice about the bad save", def.ID, name)
			}
			if _, err := os.Lstat(p + ".bad"); err != nil {
				t.Errorf("%s, %s: the bad file was not kept: %v", def.ID, name, err)
			}
			if k.lastView(def.ID) == nil {
				t.Errorf("%s, %s: no view of a new game", def.ID, name)
			}
			if data, err := (store{dir: dir}).load(def.ID); err != nil {
				t.Errorf("%s, %s: the new game was not saved: %v", def.ID, name, err)
			} else if _, err := def.Load(data); err != nil {
				t.Errorf("%s, %s: the new save does not load: %v", def.ID, name, err)
			}
		}
	}
}

// Leave in the middle and come back, also after the helper ended: the same game for every game.
func TestServerKeepsEveryGame(t *testing.T) {
	table.Pause, cards.Pause = 0, 0
	drs := drivers()
	for _, def := range driven() {
		dr := drs[def.ID]
		dir := t.TempDir()
		k := &sink{}
		s := newServer(registry(), dir, k.out)
		id := def.ID
		s.handle(inOpen, `{"game":"`+id+`"}`)
		s.wg.Wait()
		if len(dr.opts) > 0 {
			s.handle(inNew, `{"game":"`+id+`","opts":`+dr.opts[0]+`}`)
			s.wg.Wait()
		}
		r := rand.New(rand.NewPCG(5, 5))
		for range 12 {
			v := k.lastView(id)
			if v == nil || dr.over(v) {
				break
			}
			for _, c := range dr.cands(v, r, 10) {
				before := len(k.msgs)
				s.handle(inAct, `{"game":"`+id+`","act":`+c+`}`)
				s.wg.Wait() // the tablet's answer, if it moves now (card games wait cards.Pause, here 0)
				if !strings.Contains(strings.Join(k.msgs[before:], ""), `"error"`) {
					break
				}
			}
		}
		drop := func(v view) string {
			if dr.norm != nil {
				dr.norm(v)
			}
			for _, k := range dr.transient {
				delete(v, k)
			}
			return js(v)
		}
		s.wg.Wait()
		want := drop(k.lastView(id))
		// Leave and open again in the same helper.
		s.handle(inLeave, `{"game":"`+id+`"}`)
		s.handle(inOpen, `{"game":"`+id+`"}`)
		if got := drop(k.lastView(id)); got != want {
			t.Errorf("%s: after leave and open:\n got %.400s\nwant %.400s", id, got, want)
		}
		s.handle(inLeave, `{"game":"`+id+`"}`)
		s.stop()
		k2 := &sink{}
		s2 := newServer(registry(), dir, k2.out)
		s2.handle(inOpen, `{"game":"`+id+`"}`)
		s2.handle(inLeave, `{"game":"`+id+`"}`)
		s2.stop()
		if got := drop(k2.lastView(id)); got != want {
			t.Errorf("%s: after a restart of the helper:\n got %.400s\nwant %.400s", id, got, want)
		}
	}
}

// A data folder that can not be written (a full or read-only disk): the player gets a notice, the game goes on.
func TestServerReadOnlyFolder(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes into a read-only folder")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o700)
	k := &sink{}
	s := newServer(registry(), dir, k.out)
	s.handle(inOpen, `{"game":"fifteen"}`)
	s.wg.Wait()
	before := k.lastView("fifteen")
	for i := 0; i < 16; i++ {
		s.handle(inAct, fmt.Sprintf(`{"game":"fifteen","act":{"tap":%d}}`, i))
	}
	s.handle(inLeave, `{"game":"fifteen"}`)
	s.stop()
	if !k.has("The game was not saved") {
		t.Error("no notice that the game was not saved")
	}
	if js(k.lastView("fifteen")) == js(before) {
		t.Error("the game did not go on")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("files in the read-only folder: %v", entries)
	}
}

// Two games think, then the player leaves both: every job ends at once and no goroutine stays.
func TestNoGoroutineAfterLeave(t *testing.T) {
	table.Pause, cards.Pause = 0, 0
	base := runtime.NumGoroutine()
	k := &sink{}
	s := newServer(registry(), t.TempDir(), k.out)
	starts := map[string]string{
		"chess":   `{"mode":"tablet","side":"b","level":8}`,
		"fourrow": `{"mode":"tablet","level":5,"human":2}`,
		"fiverow": `{"mode":"tablet","level":4,"human":2}`,
	}
	for id, o := range starts {
		s.handle(inNew, `{"game":"`+id+`","opts":`+o+`}`)
	}
	// Wait until all three think.
	end := time.Now().Add(5 * time.Second)
	for {
		s.mu.Lock()
		n := 0
		for _, e := range s.games {
			if e.thinking {
				n++
			}
		}
		s.mu.Unlock()
		if n == len(starts) {
			break
		}
		if time.Now().After(end) {
			t.Fatalf("only %d games think", n)
		}
		time.Sleep(5 * time.Millisecond)
	}
	t0 := time.Now()
	for id := range starts {
		s.handle(inLeave, `{"game":"`+id+`"}`)
	}
	waitGoroutines(t, base, 2*time.Second, "after leave")
	t.Logf("all jobs ended %v after leave", time.Since(t0).Round(time.Millisecond))
	s.stop()
}

package main

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

// boom is a game that panics on purpose (test build only): on the action {"boom":"act"}, in its view after
// {"boom":"view"}, in the tablet's move after {"boom":"think"}, and in New with the option {"boom":true}.
type boom struct {
	N    int
	Mode string
}

func (b *boom) View() any {
	if b.Mode == "view" {
		panic("boom in View")
	}
	return map[string]int{"n": b.N}
}
func (b *boom) Act(raw json.RawMessage) error {
	var a struct {
		Add  int
		Boom string
	}
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	if a.Boom == "act" {
		panic("boom in Act")
	}
	b.N += a.Add
	b.Mode = a.Boom
	return nil
}
func (b *boom) Save() ([]byte, error) { return json.Marshal(map[string]int{"n": b.N}) }
func (b *boom) Think() func(context.Context) func() {
	if b.Mode != "think" {
		return nil
	}
	return func(context.Context) func() { panic("boom in Think") }
}

func boomDef() kit.Def {
	return kit.Def{ID: "boom", Title: "Boom",
		New: func(raw json.RawMessage, _ *rand.Rand) (kit.Game, error) {
			var o struct{ Boom bool }
			kit.Decode(raw, &o)
			if o.Boom {
				panic("boom in New")
			}
			return &boom{}, nil
		},
		Load: func(data []byte) (kit.Game, error) {
			var s struct{ N int }
			if err := kit.Decode(data, &s); err != nil {
				return nil, err
			}
			return &boom{N: s.N}, nil
		}}
}

// A game that panics stops alone (T's O3): its save goes aside as .bad, the player reads a notice, the
// helper lives on and every other game goes on; the next Open of that game starts fresh.
func TestPanicStopsOnlyThatGame(t *testing.T) {
	for _, how := range []string{"act", "view", "think", "new"} {
		t.Run(how, func(t *testing.T) {
			dir := t.TempDir()
			k := &sink{}
			s := newServer([]kit.Def{boomDef(), counterDef()}, dir, k.out)
			defer s.stop()
			s.handle(inOpen, `{"game":"counter"}`)
			waitFor(t, func() bool { return k.has(`"game":"counter","seq":2,"busy":false`) })
			s.handle(inAct, `{"game":"counter","act":{"add":3}}`)
			waitFor(t, func() bool { return k.has(`{"n":3}`) })
			s.handle(inOpen, `{"game":"boom"}`)
			waitFor(t, func() bool { return k.has(`"game":"boom","seq":2,"busy":false`) })
			s.handle(inAct, `{"game":"boom","act":{"add":5}}`)
			waitFor(t, func() bool { return fileHas(filepath.Join(dir, "boom.json"), `"n":5`) })
			switch how {
			case "new":
				s.handle(inNew, `{"game":"boom","opts":{"boom":true}}`)
			default:
				s.handle(inAct, `{"game":"boom","act":{"boom":"`+how+`"}}`)
			}
			waitFor(t, func() bool { return k.has("ran into a fault") })
			if !fileHas(filepath.Join(dir, "boom.json.bad"), `"n":5`) {
				t.Fatal("the save of the faulty game is not kept aside as boom.json.bad")
			}
			if _, err := os.Stat(filepath.Join(dir, "boom.json")); !os.IsNotExist(err) {
				t.Fatalf("boom.json is still there: %v", err)
			}
			s.mu.Lock()
			_, kept := s.games["boom"]
			s.mu.Unlock()
			if kept {
				t.Fatal("the faulty game is still in memory")
			}
			// The other game goes on.
			s.handle(inAct, `{"game":"counter","act":{"add":4}}`)
			waitFor(t, func() bool { return k.has(`{"n":7}`) })
			// The faulty game starts fresh on the next Open.
			k.mu.Lock()
			k.msgs = nil
			k.mu.Unlock()
			s.handle(inOpen, `{"game":"boom"}`)
			waitFor(t, func() bool { return k.has(`"game":"boom"`) && k.has(`{"n":0}`) })
		})
	}
}

func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatal("timed out")
}

func fileHas(p, part string) bool {
	b, err := os.ReadFile(p)
	return err == nil && strings.Contains(string(b), part)
}

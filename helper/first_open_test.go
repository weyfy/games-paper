package main

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gamespaper/kit"
)

// A fault before a game's first save: there is no file to keep aside, so nothing is held. The notice does not
// name a file that is not there, and the game is saved again after New.
func TestAFaultBeforeTheFirstSaveHoldsNothing(t *testing.T) {
	def := boomDef()
	calls := 0
	plain := def.New
	def.New = func(raw json.RawMessage, r *rand.Rand) (kit.Game, error) {
		calls++
		if calls == 1 {
			panic("a maker fault on the first open")
		}
		return plain(raw, r)
	}
	dir := t.TempDir()
	k := &sink{}
	s := newServer([]kit.Def{def}, dir, k.out)
	s.handle(inOpen, `{"game":"boom"}`)
	waitFor(t, func() bool { return k.has("ran into a fault") })
	for _, m := range k.msgs {
		if strings.Contains(m, "ran into a fault") && (strings.Contains(m, "stays as") || !strings.Contains(m, "It had no save yet.")) {
			t.Errorf("the notice names a save that is not there: %s", m)
		}
	}
	s.handle(inNew, `{"game":"boom"}`)
	s.wg.Wait()
	s.handle(inAct, `{"game":"boom","act":{"add":5}}`)
	s.wg.Wait()
	s.stop()
	b, err := os.ReadFile(filepath.Join(dir, "boom.json"))
	if err != nil || !strings.Contains(string(b), `"state"`) {
		t.Errorf("the game is not saved after New: %q, %v", b, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "boom.json.bad")); err == nil {
		t.Errorf("a .bad file stands for a save that never was")
	}
}

// The first New of a game fails (a maker at its bound): the page gets a view that is not busy, so it leaves
// "Making the game" and shows New.
func TestAFailedFirstNewLeavesThePageNotBusy(t *testing.T) {
	def := counterDef()
	def.ID = "maker"
	calls := 0
	plain := def.New
	def.New = func(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
		calls++
		if calls == 1 {
			return nil, errors.New("could not make a puzzle, try again")
		}
		return plain(raw, rnd)
	}
	k := &sink{}
	s := newServer([]kit.Def{def}, t.TempDir(), k.out)
	s.handle(inOpen, `{"game":"maker"}`)
	s.wg.Wait()
	last := ""
	for _, m := range k.msgs {
		if strings.Contains(m, `"game":"maker"`) {
			last = m
		}
	}
	if !k.has("could not make a puzzle") {
		t.Errorf("no notice about the failed New")
	}
	if last == "" || strings.Contains(last, `"busy":true`) {
		t.Errorf("the page keeps busy after the failed New: %s", last)
	}
	s.handle(inNew, `{"game":"maker"}`)
	s.wg.Wait()
	s.stop()
	if m := k.msgs[len(k.msgs)-1]; !strings.Contains(m, `"view":{`) {
		t.Errorf("the second New gives no game: %s", m)
	}
}

// A held save is not moved by the solo keep and is not written over by the solo way back.
func TestHeldSaveStaysThroughSoloKeepAndBack(t *testing.T) {
	dir := t.TempDir()
	st := newStore(dir)
	p, err := st.path("counter")
	if err != nil {
		t.Fatal(err)
	}
	q, _ := st.soloPath("counter")
	const broken, solo = `{"v":1,"game":"counter","state":{"n":"broken"}}`, `{"v":1,"game":"counter","state":{"n":3}}`
	if err := os.WriteFile(p, []byte(broken), 0o600); err != nil {
		t.Fatal(err)
	}
	st.hold(p)
	if err := st.keepSolo("counter"); !errors.Is(err, errHeld) {
		t.Errorf("keepSolo on a held save: %v", err)
	}
	if _, err := os.Stat(q); err == nil {
		t.Errorf("keepSolo moved a held save")
	}
	if err := os.WriteFile(q, []byte(solo), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := st.soloBack("counter"); !errors.Is(err, errHeld) {
		t.Errorf("soloBack over a held save: %v", err)
	}
	if b, _ := os.ReadFile(p); string(b) != broken {
		t.Errorf("the held save was written: %s", b)
	}
	if b, _ := os.ReadFile(q); string(b) != solo {
		t.Errorf("the solo save is gone: %s", b)
	}
}

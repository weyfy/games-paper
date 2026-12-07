package main

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"gamespaper/kit"
)

func TestStoreRoundTrip(t *testing.T) {
	s := store{dir: filepath.Join(t.TempDir(), "data")}
	if s.has("chess") {
		t.Fatal("has a save before any save")
	}
	if err := s.save("chess", []byte(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
	got, err := s.load("chess")
	if err != nil || string(got) != `{"a":1}` {
		t.Fatalf("load = %q, %v", got, err)
	}
	if !s.has("chess") {
		t.Fatal("has no save after a save")
	}
	fi, err := os.Stat(s.dir)
	if err != nil || fi.Mode().Perm() != 0o700 {
		t.Fatalf("data folder mode %v, %v", fi.Mode(), err)
	}
	// A second save replaces the first whole and leaves no temporary file behind.
	if err := s.save("chess", []byte(`{"a":2}`)); err != nil {
		t.Fatal(err)
	}
	names, _ := filepath.Glob(filepath.Join(s.dir, "*"))
	if len(names) != 1 || filepath.Base(names[0]) != "chess.json" {
		t.Fatalf("files after two saves: %v", names)
	}
	// A save of the same bytes writes nothing: the file stays the same file.
	before, _ := os.Stat(names[0])
	if err := s.save("chess", []byte(`{"a":2}`)); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(names[0])
	if err != nil || !os.SameFile(before, after) {
		t.Fatalf("an unchanged save rewrote the file: %v", err)
	}
	if err := s.save("chess", []byte(`{"a":3}`)); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.load("chess"); string(got) != `{"a":3}` {
		t.Fatalf("a changed save after an unchanged one: %q", got)
	}
}

func TestStoreRefusesHostileFiles(t *testing.T) {
	dir := t.TempDir()
	s := store{dir: dir}
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cases := map[string]string{
		"not json":      "chess.json:{{{",
		"other game":    `chess.json:{"v":1,"game":"sudoku","state":{}}`,
		"other version": `chess.json:{"v":2,"game":"chess","state":{}}`,
		"no state":      `chess.json:{"v":1,"game":"chess"}`,
		"extra field":   `chess.json:{"v":1,"game":"chess","state":{},"x":1}`,
		"trailing data": `chess.json:{"v":1,"game":"chess","state":{}} {}`,
		"oversize":      `chess.json:{"v":1,"game":"chess","state":"` + strings.Repeat("a", kit.MaxSave+5000) + `"}`,
	}
	for name, c := range cases {
		file, body, _ := strings.Cut(c, ":")
		write(file, body)
		if _, err := s.load("chess"); err == nil {
			t.Errorf("%s: loaded", name)
		}
	}
	// A symlink to a file outside the folder is refused, also when the target is a valid save.
	outside := filepath.Join(t.TempDir(), "elsewhere.json")
	os.WriteFile(outside, []byte(`{"v":1,"game":"chess","state":{}}`), 0o600)
	os.Remove(filepath.Join(dir, "chess.json"))
	if err := os.Symlink(outside, filepath.Join(dir, "chess.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.load("chess"); err == nil || !strings.Contains(err.Error(), "plain file") {
		t.Errorf("symlink: %v", err)
	}
	if s.has("chess") {
		t.Error("has() counts a symlink")
	}
	// A fifo must not block the helper.
	os.Remove(filepath.Join(dir, "chess.json"))
	if err := syscall.Mkfifo(filepath.Join(dir, "chess.json"), 0o600); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { _, err := s.load("chess"); done <- err }()
	select {
	case err := <-done:
		if err == nil {
			t.Error("fifo: loaded")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("fifo: load blocks")
	}
	// Ids that could leave the folder never reach the file system.
	for _, id := range []string{"../x", "a/b", "", "A", strings.Repeat("a", 30)} {
		if err := s.save(id, []byte("{}")); err == nil {
			t.Errorf("save accepted id %q", id)
		}
		if _, err := s.load(id); err == nil {
			t.Errorf("load accepted id %q", id)
		}
	}
	if err := s.save("chess", make([]byte, kit.MaxSave+1)); err == nil {
		t.Error("save accepted an oversize state")
	}
}

// counter is a tiny game for the server tests: {"n":k}; the act {"add":k} adds k.
type counter struct{ N int }

func (c *counter) View() any { return map[string]int{"n": c.N} }
func (c *counter) Act(raw json.RawMessage) error {
	var a struct{ Add int }
	if err := kit.Decode(raw, &a); err != nil {
		return err
	}
	c.N += a.Add
	return nil
}
func (c *counter) Save() ([]byte, error) { return json.Marshal(map[string]int{"n": c.N}) }

func counterDef() kit.Def {
	return kit.Def{ID: "counter", Title: "Counter",
		New: func(json.RawMessage, *rand.Rand) (kit.Game, error) { return &counter{}, nil },
		Load: func(data []byte) (kit.Game, error) {
			var s struct{ N int }
			if err := kit.Decode(data, &s); err != nil {
				return nil, err
			}
			return &counter{N: s.N}, nil
		}}
}

type sink struct {
	mu   sync.Mutex
	msgs []string
}

func (k *sink) out(typ uint32, v any) {
	b, _ := json.Marshal(v)
	k.mu.Lock()
	k.msgs = append(k.msgs, string(b))
	k.mu.Unlock()
}

func (k *sink) has(part string) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	for _, m := range k.msgs {
		if strings.Contains(m, part) {
			return true
		}
	}
	return false
}

// The game survives the helper's end (the tablet's sleep stops the app) and comes back on the next start.
func TestServerKeepsGameAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	k := &sink{}
	s := newServer([]kit.Def{counterDef()}, dir, k.out)
	s.handle(inOpen, `{"game":"counter"}`)
	s.wg.Wait()
	s.handle(inAct, `{"game":"counter","act":{"add":5}}`)
	s.handle(inLeave, `{"game":"counter"}`)
	s.stop()

	k2 := &sink{}
	s2 := newServer([]kit.Def{counterDef()}, dir, k2.out)
	s2.handle(inOpen, `{"game":"counter"}`)
	s2.stop()
	if !k2.has(`"view":{"n":5}`) {
		t.Fatalf("the restarted helper did not show the saved game: %v", k2.msgs)
	}
}

// A damaged save is set aside as <id>.json.bad, the player gets a notice, and a new game starts.
func TestServerSetsAsideBadSave(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "counter.json"), []byte(`{"v":1,"game":"counter","state":{"n":"x"}}`), 0o600)
	k := &sink{}
	s := newServer([]kit.Def{counterDef()}, dir, k.out)
	s.handle(inOpen, `{"game":"counter"}`)
	s.wg.Wait() // the new game is made in the background
	s.stop()
	if _, err := os.Stat(filepath.Join(dir, "counter.json.bad")); err != nil {
		t.Fatal("the bad save was not kept:", err)
	}
	if !k.has("counter.json.bad") {
		t.Error("no notice about the bad save")
	}
	if !k.has(`"view":{"n":0}`) {
		t.Errorf("no new game after the bad save: %v", k.msgs)
	}
	// Unknown games and garbled messages give a notice, not a crash.
	s3 := newServer([]kit.Def{counterDef()}, dir, k.out)
	s3.handle(inOpen, `{"game":"nothere"}`)
	s3.handle(inAct, `not json`)
	s3.stop()
	if !k.has("not in this build") || !k.has("does not read") {
		t.Error("missing notices for a bad message")
	}
}

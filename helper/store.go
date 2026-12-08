package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"syscall"

	"gamespaper/kit"
)

// store keeps one save file per game: <dir>/<id>.json, written whole through a temporary file.
// A file that does not load is moved aside to <id>.json.bad (never deleted; a second one to <id>.json.bad.2) and the
// game starts new.
type store struct {
	dir  string
	held *heldFiles // nil: nothing is held (a store that only reads, in tests)
}

// heldFiles are files that did not load and could not be moved aside. The helper writes none of them until it
// starts again, so a broken file is never written over.
type heldFiles struct {
	mu sync.Mutex
	m  map[string]bool
}

func newStore(dir string) store { return store{dir: dir, held: &heldFiles{m: map[string]bool{}}} }

func (s store) hold(p string) {
	if s.held != nil {
		s.held.mu.Lock()
		s.held.m[p] = true
		s.held.mu.Unlock()
	}
}

func (s store) isHeld(p string) bool {
	if s.held == nil {
		return false
	}
	s.held.mu.Lock()
	defer s.held.mu.Unlock()
	return s.held.m[p]
}

// errHeld: the file in this place did not load and could not be moved aside; the notice said so when it
// happened, so a save that meets it says nothing more.
var errHeld = errors.New("the broken file stays in its place until Games starts again")

var gameID = regexp.MustCompile(`^[a-z][a-z0-9]{0,23}$`)

type envelope struct {
	V     int             `json:"v"`
	Game  string          `json:"game"`
	State json.RawMessage `json:"state"`
}

func (s store) path(id string) (string, error) {
	if !gameID.MatchString(id) {
		return "", errors.New("bad game id")
	}
	return filepath.Join(s.dir, id+".json"), nil
}

func (s store) has(id string) bool {
	p, err := s.path(id)
	if err != nil {
		return false
	}
	fi, err := os.Lstat(p)
	return err == nil && fi.Mode().IsRegular()
}

func (s store) save(id string, state []byte) error {
	p, err := s.path(id)
	if err != nil {
		return err
	}
	if len(state) > kit.MaxSave {
		return errors.New("save too large")
	}
	if s.isHeld(p) {
		return errHeld
	}
	data, err := json.Marshal(envelope{V: 1, Game: id, State: state})
	if err != nil {
		return err
	}
	// The same bytes are already on disk (the player left without a change): write nothing.
	if fi, err := os.Lstat(p); err == nil && fi.Mode().IsRegular() && fi.Size() == int64(len(data)) {
		if old, err := os.ReadFile(p); err == nil && bytes.Equal(old, data) {
			return nil
		}
	}
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(s.dir, id+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), p)
}

// load returns the game's state bytes. Every check here assumes a hostile file.
func (s store) load(id string) ([]byte, error) {
	p, err := s.path(id)
	if err != nil {
		return nil, err
	}
	// O_NOFOLLOW refuses a symlink; the mode check on the open file refuses a fifo or a device without a wait.
	f, err := os.OpenFile(p, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		if errors.Is(err, syscall.ELOOP) {
			return nil, errors.New("save is not a plain file")
		}
		return nil, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, errors.New("save is not a plain file")
	}
	data, err := io.ReadAll(io.LimitReader(f, kit.MaxSave+4096))
	if err != nil {
		return nil, err
	}
	if len(data) > kit.MaxSave+4000 {
		return nil, errors.New("save too large")
	}
	var env envelope
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&env); err != nil {
		return nil, err
	}
	if d.More() {
		return nil, errors.New("trailing data")
	}
	if env.V != 1 || env.Game != id || len(env.State) == 0 {
		return nil, errors.New("save of another version or game")
	}
	return env.State, nil
}

// The tablet's own game, kept while a lobby game of the same kind uses <id>.json: <id>.solo.json. A game id has
// no dot, so the name never meets another game's save.
func (s store) soloPath(id string) (string, error) {
	p, err := s.path(id)
	if err != nil {
		return "", err
	}
	return p[:len(p)-len(".json")] + ".solo.json", nil
}

func (s store) hasSolo(id string) bool {
	p, err := s.soloPath(id)
	if err != nil {
		return false
	}
	fi, err := os.Lstat(p)
	return err == nil && fi.Mode().IsRegular()
}

// keepSolo moves the save to <id>.solo.json (one rename: the file is whole in one place or the other).
func (s store) keepSolo(id string) error {
	p, err := s.path(id)
	if err != nil {
		return err
	}
	q, _ := s.soloPath(id)
	if s.isHeld(p) {
		return errHeld
	}
	return os.Rename(p, q)
}

// soloBack moves <id>.solo.json back to <id>.json, over the save of the lobby game that is done.
func (s store) soloBack(id string) error {
	p, err := s.path(id)
	if err != nil {
		return err
	}
	q, _ := s.soloPath(id)
	if s.isHeld(p) {
		return errHeld
	}
	return os.Rename(q, p)
}

// setAside keeps a save that did not load, for a look later, and says the name it is kept as. ok is false when
// it could not be moved: then it stays in its place, under its own name, and this run does not write there.
func (s store) setAside(id string) (kept string, ok bool) {
	p, err := s.path(id)
	if err != nil {
		return id + ".json", false
	}
	return s.putAside(p)
}

// putAside moves a file that did not load to <name>.bad. The first .bad is never overwritten: a later file goes
// to <name>.bad.2, and only that second place is replaced by a third. It says the name the file is kept as. When
// the move fails, the file keeps its own name and is held: nothing in this run writes over it. When there is no
// file (a fault before the first save), there is nothing to keep and nothing to hold: kept is "" and ok is true.
func (s store) putAside(p string) (kept string, ok bool) {
	to := p + ".bad"
	if _, err := os.Lstat(to); err == nil {
		to = p + ".bad.2"
	}
	if err := os.Rename(p, to); err != nil {
		if os.IsNotExist(err) {
			return "", true
		}
		s.hold(p)
		return filepath.Base(p), false
	}
	return filepath.Base(to), true
}

// keptText ends the notice about a save that did not load: where it is kept, or that it could not be kept.
func keptText(kept string, ok bool) string {
	if ok && kept == "" {
		return "There was no file to keep."
	}
	if ok {
		return "It is kept as " + kept + "."
	}
	return "It could not be kept aside: it stays as " + kept + ", and this game is not saved until Games starts again."
}

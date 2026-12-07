package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"syscall"

	"gamespaper/kit"
)

// store keeps one save file per game: <dir>/<id>.json, written whole through a temporary file.
// A file that does not load is moved aside to <id>.json.bad (never deleted) and the game starts new.
type store struct{ dir string }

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
	return os.Rename(p, q)
}

// soloBack moves <id>.solo.json back to <id>.json, over the save of the lobby game that is done.
func (s store) soloBack(id string) error {
	p, err := s.path(id)
	if err != nil {
		return err
	}
	q, _ := s.soloPath(id)
	return os.Rename(q, p)
}

// setAside keeps a save that did not load, for a look later.
func (s store) setAside(id string) {
	if p, err := s.path(id); err == nil {
		os.Rename(p, p+".bad")
	}
}

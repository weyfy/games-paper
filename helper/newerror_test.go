package main

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"path/filepath"
	"testing"

	"gamespaper/kit"
)

// A puzzle maker that reaches its bound on tries makes New give an error (the four puzzles' errNoPuzzle). The page
// reads it as a notice in plain words, the game on the board stays as it was, and the helper goes on: the next
// New works.
func TestNewErrorIsANotice(t *testing.T) {
	def := counterDef()
	def.ID = "maker"
	plain := def.New
	def.New = func(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
		var o struct{ Fail bool }
		kit.Decode(raw, &o)
		if o.Fail {
			return nil, errors.New("could not make a puzzle, try again")
		}
		return plain(raw, rnd)
	}
	dir := t.TempDir()
	k := &sink{}
	s := newServer([]kit.Def{def}, dir, k.out)
	defer s.stop()
	s.handle(inOpen, `{"game":"maker"}`)
	waitFor(t, func() bool { return k.has(`"game":"maker","seq":2,"busy":false`) })
	s.handle(inAct, `{"game":"maker","act":{"add":3}}`)
	waitFor(t, func() bool { return fileHas(filepath.Join(dir, "maker.json"), `"n":3`) })
	s.handle(inNew, `{"game":"maker","opts":{"fail":true}}`)
	waitFor(t, func() bool { return k.has(`{"text":"could not make a puzzle, try again","error":true}`) })
	waitFor(t, func() bool { return k.has(`"busy":false`) && k.has(`{"n":3}`) })
	if !fileHas(filepath.Join(dir, "maker.json"), `"n":3`) {
		t.Fatal("the game on the board is lost")
	}
	if k.has("ran into a fault") {
		t.Fatal("the error is taken for a fault")
	}
	s.handle(inNew, `{"game":"maker"}`)
	waitFor(t, func() bool { return fileHas(filepath.Join(dir, "maker.json"), `"n":0`) })
}

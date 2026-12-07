package fourrow

import (
	"testing"

	"gamespaper/kit/duo/duotest"
)

// TestLinked plays two linked games through the adapter as the room does: Black wins down column 0, then the
// sides swap and the other seat wins.
func TestLinked(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	if m.Mover() != 0 {
		t.Fatal("the host moves first in the first game")
	}
	m.Play(`{"drop":0}`, `{"drop":1}`, `{"drop":0}`, `{"drop":1}`, `{"drop":0}`, `{"drop":1}`)
	m.Hostile()
	m.Play(`{"drop":0}`)
	if _, p := m.View(0); p.Result != "win" || p.Me != 1 {
		t.Fatalf("seat 0 won: %+v", p)
	}
	if _, p := m.View(1); p.Result != "loss" || p.They != 1 || p.Status != "They win." {
		t.Fatalf("seat 1 lost: %+v", p)
	}
	m.Again()
	if m.Mover() != 1 {
		t.Fatal("the other seat moves first in the second game")
	}
	m.Play(`{"drop":3}`, `{"drop":0}`, `{"drop":3}`, `{"drop":0}`, `{"drop":3}`, `{"drop":0}`, `{"drop":3}`)
	if _, p := m.View(1); p.Result != "win" || p.Me != 1 || p.They != 1 {
		t.Fatalf("seat 1 won the second game: %+v", p)
	}
}

// TestLinkedSave: a match's save loads again, and a game on one tablet still loads as before.
func TestLinkedSave(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Play(`{"drop":2}`, `{"drop":4}`)
	b, err := m.G.Save()
	if err != nil {
		t.Fatal(err)
	}
	g, err := Def().Load(b)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	c, _ := g.Save()
	if string(b) != string(c) {
		t.Fatalf("save, load, save differ:\n%s\n%s", b, c)
	}
	for _, bad := range []string{`{"duo":{},"game":{}}`, `{"duo":{"opts":{"mode":"two"},"wins":[-1,0]},"game":{"mode":"two","level":3,"human":1,"moves":[]}}`,
		`{"duo":{"opts":{"mode":"two"}},"game":{"duo":{"opts":{"mode":"two"}},"game":{}}}`, `{"mode":"linked"}`} {
		if _, err := Def().Load([]byte(bad)); err == nil {
			t.Errorf("load takes %s", bad)
		}
	}
	for _, bad := range []string{`{"mode":"linked","level":2}`, `{"mode":"linked","x":1}`} {
		if _, err := Def().New([]byte(bad), nil); err == nil {
			t.Errorf("new takes %s", bad)
		}
	}
}

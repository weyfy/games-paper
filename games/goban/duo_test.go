package goban

import (
	"encoding/json"
	"testing"

	"gamespaper/kit/duo/duotest"
)

// TestLinked: the count on two devices. Black (seat 0) passed first, so Black marks; Done offers the count;
// White changes a mark, which offers it back; Black's Done accepts. In the second game the sides swap, a
// Resume goes back to play from the count, and a resign ends the game.
func TestLinked(t *testing.T) {
	m := duotest.New(t, Def(), `{"mode":"linked","size":9}`)
	m.Play(`{"play":10}`, `{"play":20}`, `{"play":11}`, `{"play":21}`, `{"pass":true}`, `{"pass":true}`)
	if m.Mover() != 0 {
		t.Fatal("the player who passed first marks first")
	}
	m.Hostile()
	m.Play(`{"mark":20}`, `{"done":true}`)
	if m.Mover() != 1 {
		t.Fatal("after Done the other player answers")
	}
	m.Play(`{"mark":20}`)
	if m.Mover() != 1 {
		t.Fatal("after a mark the same player offers the count")
	}
	m.Play(`{"done":true}`)
	if m.Mover() != 0 {
		t.Fatal("the changed count goes back to the first player")
	}
	m.Hostile()
	m.Play(`{"done":true}`)
	b, p := m.View(0)
	var v struct {
		Black, White float64
		Phase        string
	}
	_ = json.Unmarshal(b, &v)
	want := "win"
	if v.White > v.Black {
		want = "loss"
	}
	if v.Phase != "over" || p.Result != want {
		t.Fatalf("the count decides: %+v %+v", v, p)
	}
	m.Reload()
	m.Again()
	if m.Mover() != 1 {
		t.Fatal("seat 1 plays black in the second game")
	}
	m.Play(`{"play":40}`, `{"play":41}`, `{"pass":true}`, `{"pass":true}`, `{"resume":true}`)
	if m.Mover() != 0 {
		t.Fatal("after Resume, White plays again")
	}
	m.Play(`{"play":42}`, `{"resign":true}`)
	if _, p := m.View(0); p.Result != "win" || p.Me != 1 {
		t.Fatalf("Black resigned, seat 0 wins: %+v", p)
	}
	m.Refuse(`{"mode":"linked","size":11}`, `{"mode":"linked","linked":true}`, `{"mode":"two"}`)
}

// TestLinkedFiles: the count turn in a save must fit the phase and the mode.
func TestLinkedFiles(t *testing.T) {
	head := `{"size":9,"moves":[-1,-1],"dead":[],"phase":"count","resigned":0`
	good := []string{head + `,"linked":true,"counter":1}`, head + `,"linked":true,"counter":2,"agree":1}`, head + `}`}
	bad := []string{head + `,"linked":true}`, head + `,"linked":true,"counter":3}`, head + `,"linked":true,"counter":1,"agree":1}`,
		head + `,"counter":1}`, `{"size":9,"moves":[],"dead":[],"phase":"play","resigned":0,"linked":true,"agree":2}`}
	for _, s := range good {
		if _, err := load([]byte(s)); err != nil {
			t.Errorf("load refuses %s: %v", s, err)
		}
	}
	for _, s := range bad {
		if _, err := load([]byte(s)); err == nil {
			t.Errorf("load takes %s", s)
		}
	}
}

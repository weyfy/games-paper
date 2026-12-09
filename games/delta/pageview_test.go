package delta

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"gamespaper/kit/cards"
)

// TestPageView keeps testdata/views.js, the views the page test (testdata/tst_page.qml) draws, equal to what the
// rules make: a game against the tablet in each season, a boat that opens a tile, offers made and received, an
// order delivered and the end; one tablet for two; both screens of two tablets. After a change of the view:
// GAMES_WRITE_VIEW=1 writes the file again.
//
//	tools/go.sh env GAMES_WRITE_VIEW=1 go test -count=1 -timeout 5m -run TestPageView ./games/delta/
func TestPageView(t *testing.T) {
	type named struct {
		name string
		v    any
	}
	var out []named // a linked view also passes the room's check (CheckView)
	add := func(name string, v any) { out = append(out, named{name, v}) }
	// until plays tablet steps (level 2 on both seats) until ok holds before a step.
	until := func(g *state, ok func() bool) {
		t.Helper()
		for n := 0; !ok(); n++ {
			if g.Over || n > 5000 {
				t.Fatalf("the position never came (round %d)", g.Round)
			}
			tabletStep(t, g, [2]int{2, 2})
		}
	}
	// at: the start of seat s's turn in round r.
	at := func(g *state, r, s int) func() bool {
		return func() bool {
			return g.Round == r && g.Turn == s && g.Offer == nil && g.Steps == 0 && g.Made == 0 && g.actsThisTurn(s) == 0
		}
	}
	step := func(g *state, s int, a action) {
		t.Helper()
		if err := g.step(s, a); err != nil {
			t.Fatalf("%s: %v", asJSON(a), err)
		}
		g.Moves++
	}

	g := mkMode(t, cards.Tablet, 2, 3, false)
	until(g, at(g, 1, 0))
	add("start", g.ViewFor(0))
	until(g, at(g, 2, 0))
	add("summer", g.ViewFor(0))
	summer := g.clone()
	until(g, at(g, 3, 0))
	add("autumn", g.ViewFor(0))
	autumn := g.clone()
	until(g, at(g, 4, 0))
	add("winter", g.ViewFor(0))

	// A boat beside a face-down tile opens it.
	b := summer.clone()
	b.Goods[0] = [4]int{4, 2, 2, 1}
	boat := -1
	for e, ab := range edges {
		if b.whyBoat(0, e) == "" && (!b.Tiles[ab[0]].Open || !b.Tiles[ab[1]].Open) {
			boat = e
			break
		}
	}
	if boat < 0 {
		t.Fatal("no channel for a boat beside a face-down tile")
	}
	step(b, 0, action{Boat: ptr(boat)})
	add("boat", b.ViewFor(0))

	// An offer made, and one received.
	o := summer.clone()
	o.Goods[0] = [4]int{3, 1, 0, 2}
	step(o, 0, action{Give: &[4]int{2, 0, 0, 0}, Want: &[4]int{0, 1, 0, 0}})
	add("offerOut", o.ViewFor(0))
	r := autumn.clone()
	until(r, func() bool {
		return r.Turn == 1 && r.Offer == nil && r.Made == 0 && r.Steps == 0 && r.actsThisTurn(1) == 0
	})
	r.Goods[0] = [4]int{1, 2, 1, 1}
	r.Goods[1] = [4]int{0, 0, 3, 2}
	step(r, 1, action{Give: &[4]int{0, 0, 2, 0}, Want: &[4]int{0, 1, 0, 0}})
	add("offerIn", r.ViewFor(0))

	// An order delivered.
	d := autumn.clone()
	d.Goods[0] = [4]int{5, 5, 5, 5}
	step(d, 0, action{Sell: ptr(3)})
	step(d, 0, action{Deliver: ptr(d.Open[0])})
	add("deliver", d.ViewFor(0))

	until(g, func() bool { return g.Over })
	add("end", g.ViewFor(0))

	// One tablet for two: a turn, and an offer that waits on the other seat (the hand-over).
	s := mkMode(t, cards.Same, 1, 5, false)
	until(s, at(s, 3, 0))
	add("same", s.ViewFor(0))
	s.Goods[0] = [4]int{2, 1, 1, 1}
	step(s, 0, action{Give: &[4]int{1, 0, 0, 0}, Want: &[4]int{0, 0, 1, 0}})
	add("sameOffer", s.ViewFor(0))
	until(s, func() bool { return s.Over })
	add("sameEnd", s.ViewFor(0))

	// Two tablets: both screens in the same position.
	l := mkMode(t, cards.Linked, 1, 9, false)
	until(l, at(l, 3, 0))
	add("linked0", l.ViewFor(0))
	add("linked1", l.ViewFor(1))

	var buf bytes.Buffer
	buf.WriteString("// The views of games/delta/pageview_test.go (TestPageView): do not edit; GAMES_WRITE_VIEW=1 writes them again.\n")
	for _, n := range out {
		raw, err := json.Marshal(n.v)
		if err != nil {
			t.Fatal(err)
		}
		if err := CheckView(raw); err != nil && n.name[:min(6, len(n.name))] == "linked" {
			t.Fatalf("%s: the view fails its own check: %v", n.name, err)
		}
		buf.WriteString("var " + n.name + " = ")
		buf.Write(raw)
		buf.WriteString("\n")
	}
	const path = "testdata/views.js"
	if os.Getenv("GAMES_WRITE_VIEW") != "" {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	old, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(old, buf.Bytes()) {
		t.Fatalf("%s is not what the rules make now (%v): write it again with GAMES_WRITE_VIEW=1", path, err)
	}
}

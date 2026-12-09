package doppelkopf

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"

	"gamespaper/kit/cards"
)

// allRules: an evening of 24 games with all four home rules, so the rules line is at its longest.
const allRules = `"level":2,"deals":24,"duty":true,"noNines":true,"poverty":true,"second":true`

// forcedDeal plays evenings from seed on until one reaches a deal that forces a compulsory solo whose asked place
// passes ok; nil when none does by seed+80.
func forcedDeal(t *testing.T, mode string, seed uint64, ok func(p int) bool) *state {
	t.Helper()
	lv := [places]int{2, 2, 2, 2}
	for s := seed; s < seed+80; s++ {
		g := mk(t, `{"mode":"`+mode+`",`+allRules+`}`, s)
		r := rand.New(rand.NewPCG(s, 7))
		for !g.Forced {
			if playDeal(t, g, r, lv); len(g.List) == g.Set.Deals {
				break
			}
			step(t, g, r, lv)
		}
		if g.Forced && g.Step == stepName && ok(g.Qs[0].P) {
			return g
		}
	}
	return nil
}

// TestForcedWaitingWords: in a deal that forces a compulsory solo, nobody said a reservation. A seat that waits
// while another names its solo reads that the list ends and who names a compulsory solo, never "reservation"; the
// asked seat reads its own question. Both at one tablet (the asked place not mine) and on two tablets.
func TestForcedWaitingWords(t *testing.T) {
	cases := []struct {
		mode string
		ok   func(p int) bool
	}{
		{cards.Tablet, func(p int) bool { return p != 0 }},
		{cards.Linked, func(p int) bool { return p == 2 }},           // seat 1 names, seat 0 waits
		{cards.Linked, func(p int) bool { return p == 1 || p == 3 }}, // a tablet names, both seats wait
	}
	for _, c := range cases {
		g := forcedDeal(t, c.mode, 1, c.ok)
		if g == nil {
			t.Fatalf("%s: no forced deal of the wanted place", c.mode)
		}
		asked := g.Qs[0].P
		for seat := range g.Seats() {
			raw, err := json.Marshal(g.ViewFor(seat))
			if err != nil {
				t.Fatal(err)
			}
			if err := CheckView(raw); err != nil {
				t.Fatalf("%s, asked place %d, seat %d: the view fails its check: %v", c.mode, asked, seat, err)
			}
			var v view
			if err := json.Unmarshal(raw, &v); err != nil {
				t.Fatal(err)
			}
			where := fmt.Sprintf("%s, asked place %d, seat %d", c.mode, asked, seat)
			if !v.Forced {
				t.Errorf("%s: the view does not say the deal is forced", where)
			}
			if place(seat) == asked {
				if v.Ask != askForced || v.Status != "The list ends: name your compulsory solo." {
					t.Errorf("%s: the asked seat reads ask %q, status %q", where, v.Ask, v.Status)
				}
				continue
			}
			low := strings.ToLower(v.Status)
			if strings.Contains(low, "reservation") || !strings.Contains(low, "must name a compulsory solo") ||
				!strings.Contains(low, "the list ends") {
				t.Errorf("%s: the waiting seat reads %q", where, v.Status)
			}
			if v.Ask != "" {
				t.Errorf("%s: the waiting seat is asked %q", where, v.Ask)
			}
		}
	}
}

// TestPageView keeps testdata/views.js, the views the page test (testdata/tst_forced.qml) draws, equal to what the
// rules make, in an evening of 24 games with all four home rules: my forced compulsory solo to name ("mine"),
// the forced solo of the tablet on my left while I wait ("waiting"), and my turn to say healthy or reservation
// in a deal that is not forced ("health"). After a change of the view: GAMES_WRITE_VIEW=1 writes the file again.
//
//	tools/go.sh env GAMES_WRITE_VIEW=1 go test -count=1 -timeout 5m -run TestPageView ./games/doppelkopf/
func TestPageView(t *testing.T) {
	var buf bytes.Buffer
	buf.WriteString("// The views of games/doppelkopf/pageview_test.go (TestPageView): do not edit; GAMES_WRITE_VIEW=1 writes them again.\n")
	add := func(name string, g *state) {
		t.Helper()
		if g == nil {
			t.Fatalf("%s: no such position", name)
		}
		raw, err := json.Marshal(g.ViewFor(0))
		if err != nil {
			t.Fatal(err)
		}
		if err := CheckView(raw); err != nil {
			t.Fatalf("%s: the view fails its own check: %v", name, err)
		}
		buf.WriteString("var " + name + " = ")
		buf.Write(raw)
		buf.WriteString("\n")
	}
	add("mine", forcedDeal(t, cards.Tablet, 1, func(p int) bool { return p == 0 }))
	add("waiting", forcedDeal(t, cards.Tablet, 1, func(p int) bool { return p == 1 }))
	h := mk(t, `{"mode":"tablet",`+allRules+`}`, 11)
	for h.turn() != 0 {
		do(t, h, h.turn(), `{"healthy":true}`)
	}
	add("health", h)

	const path = "testdata/views.js"
	if os.Getenv("GAMES_WRITE_VIEW") != "" {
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

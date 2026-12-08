package main

import (
	"encoding/json"
	"math/rand/v2"
	"strings"
	"testing"

	"gamespaper/kit"
)

// The solo plan on the patience pack (kit/solo) with fixed deals: a deal lost with no move left is an end of the
// game and a pass; a view that offers a move while no action is taken is still a failure ("stuck").
// The seeded deals are in actor_deals_test.go (not in the race run: they play thousands of moves).

var patiencePack = []string{"spider", "freecells", "golf", "pyramid", "yukon", "clock"}

// dealDefs: the registry, with each game of ids dealt from fixed deal numbers base+1, base+2, … in the order of
// its new games, and with wrap (if not nil) around each game they make.
func dealDefs(ids []string, base int, wrap func(kit.Game) kit.Game) []kit.Def {
	var out []kit.Def
	for _, d := range registry() {
		if !strings.Contains(","+strings.Join(ids, ",")+",", ","+d.ID+",") {
			out = append(out, d)
			continue
		}
		next, load := d.New, d.Load
		n := base
		d.New = func(opts json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
			o := map[string]any{}
			if err := json.Unmarshal(opts, &o); err != nil {
				return nil, err
			}
			n++
			o["deal"] = n
			g, err := next(json.RawMessage(js(o)), rnd)
			if err != nil || wrap == nil {
				return g, err
			}
			return wrap(g), nil
		}
		d.Load = func(b []byte) (kit.Game, error) {
			g, err := load(b)
			if err != nil || wrap == nil {
				return g, err
			}
			return wrap(g), nil
		}
		out = append(out, d)
	}
	return out
}

// refuseAll is a game that shows its moves and takes none.
type refuseAll struct{ kit.Game }

func (refuseAll) Act(json.RawMessage) error { return kit.Errorf("refused") }

// TestActorSoloStuckStillFails: when the view offers moves and no action is taken, the step fails, for each game.
func TestActorSoloStuckStillFails(t *testing.T) {
	r := newActorRun(t, "solo", t.TempDir(), patiencePack...)
	r.o.defs = dealDefs(patiencePack, 0, func(g kit.Game) kit.Game { return refuseAll{g} })
	r.o.realPace = false
	r.run()
	steps, last := r.lines(t)
	if r.code != actorFail || last["verdict"] != "fail" {
		t.Errorf("exit %d, verdict %v", r.code, last["verdict"])
	}
	dr := drivers()
	stuck := map[string]int{}
	for _, s := range steps {
		if s.Step == "game" {
			if s.OK || !strings.Contains(s.Detail, "stuck after 0 moves: no action was taken") {
				t.Errorf("%s: %v %s", s.Game, s.OK, s.Detail)
			}
			stuck[s.Game]++
		}
	}
	for _, id := range patiencePack {
		if stuck[id] != len(dr[id].opts) {
			t.Errorf("%s: %d stuck levels, want %d\n%s", id, stuck[id], len(dr[id].opts), r.out.String())
		}
	}
}

// TestSoloOver: the driver's end on views as kit/solo makes them.
func TestSoloOver(t *testing.T) {
	for in, want := range map[string]bool{
		`{"won":true,"over":false,"targets":{}}`:                              true,
		`{"won":false,"over":true,"dead":false,"targets":{},"canDeal":false}`: true,
		`{"won":false,"over":true,"dead":true,"targets":{},"canDeal":false}`:  true,
		`{"won":false,"over":true,"dead":true,"targets":{"t1:1":["t2"]}}`:     false, // proven dead, moves left
		`{"won":false,"over":true,"dead":true,"targets":{},"canDeal":true}`:   false,
		`{"won":false,"over":false,"targets":{},"canDeal":true}`:              false,
		`{"won":false,"over":false,"targets":{"t1:1":["t2"]}}`:                false,
	} {
		var v view
		if err := json.Unmarshal([]byte(in), &v); err != nil {
			t.Fatal(err)
		}
		if got := soloOver(v); got != want {
			t.Errorf("%s: %v, want %v", in, got, want)
		}
	}
}

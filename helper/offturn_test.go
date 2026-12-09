//go:build !race

package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"sort"
	"strings"
	"testing"

	"gamespaper/kit"
)

// At a table the actor tries its moves also while it is not its turn, once the other seat has been quiet for 3 s
// (playTable), and counts every action the game takes as a move. An action a game takes out of turn then uses up
// the actor's move budget while a slow second seat thinks: at Old maid a mix of the own fan (allowed at any time)
// was offered every step, and 450 mixes ended the table. Here the other seats are slow: before each of their
// moves, seat 0 tries every action its move maker offers, each on a copy of the game. None may go through.
// bothSeats: phases in which both seats act at once, though the view gives the turn to one of them, and why the
// actor may count them as moves.
var bothSeats = map[string]map[string]string{
	"seabattle": {"place": "both seats place their fleets at the same time; ready ends it (the turn only says who shoots first)"},
	"raid":      {"place": "both seats set up their boats at the same time; ready ends it (the turn only says who moves first)"},
}

func TestNoMoveOutOfTurn(t *testing.T) {
	fastTables(t)
	a := &actor{}
	for _, def := range registry() {
		gg, err := def.New(roomOpts(def.ID), kit.Rand(3, 9))
		if err != nil {
			continue
		}
		if g, ok := gg.(kit.Seated); !ok || g.Seats() < 2 {
			continue
		}
		m := a.mover(def.ID, true)
		if m.cands == nil {
			continue
		}
		t.Run(def.ID, func(t *testing.T) {
			for seed := uint64(1); seed <= 3; seed++ {
				if bad := offTurn(t, def, m, seed); len(bad) > 0 {
					t.Errorf("%s seed %d: the game takes these actions of the waiting seat, and the actor counts them as moves: %v", def.ID, seed, bad)
				}
			}
		})
	}
}

// offTurn plays one game with both seats from the actor's move maker and gives the actions seat 0 got through
// while it was not its turn (with the step).
func offTurn(t *testing.T, def kit.Def, m mover, seed uint64) []string {
	t.Helper()
	gg, err := def.New(roomOpts(def.ID), kit.Rand(seed, 9))
	if err != nil {
		t.Fatal(err)
	}
	g := gg.(kit.Seated)
	r := rand.New(rand.NewPCG(seed, 33))
	found := map[string]bool{}
	for step := 0; step < 400; step++ {
		vs := make([]view, g.Seats())
		anyMine := false
		for seat := range vs {
			vs[seat] = seatView(g, seat)
			anyMine = anyMine || mine(vs[seat])
		}
		v0 := vs[0]
		if m.over(v0) {
			break
		}
		if why, both := bothSeats[def.ID][fmt.Sprint(v0["phase"])]; both {
			if step == 0 {
				t.Logf("%s phase %v: not checked: %s", def.ID, v0["phase"], why)
			}
		} else if !mine(v0) {
			save, err := g.Save()
			if err != nil {
				t.Fatal(err)
			}
			for _, c := range m.cands(v0, r, step) {
				cp, err := def.Load(save)
				if err != nil { // the game's own limits on a saved file (goban: 4 x size x size moves); not this test's matter
					t.Logf("%s seed %d step %d: stopped, the saved game does not load: %v", def.ID, seed, step, err)
					return sorted(found)
				}
				if cp.(kit.Seated).ActFor(0, json.RawMessage(c)) == nil {
					k := strings.SplitN(strings.TrimPrefix(c, `{"`), `"`, 2)[0]
					found[fmt.Sprintf("%s (phase %v)", k, v0["phase"])] = true
				}
			}
		}
		// Go on: a seat whose turn it is moves; when the views give it to none, the last seat first.
		moved := false
		for seat := len(vs) - 1; seat >= 0; seat-- {
			v := vs[seat]
			if !mine(v) && anyMine {
				continue
			}
			for _, c := range m.cands(v, r, step) {
				if g.ActFor(seat, json.RawMessage(c)) == nil {
					moved = true
					break
				}
			}
			if moved {
				break
			}
		}
		if !moved {
			break
		}
	}
	return sorted(found)
}

func sorted(set map[string]bool) []string {
	var out []string
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

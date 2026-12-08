package conquest

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"gamespaper/kit"
)

// edit changes fields of a save as a hand-made file could.
func edit(t *testing.T, b []byte, f func(m map[string]any)) []byte {
	t.Helper()
	d := json.NewDecoder(strings.NewReader(string(b)))
	d.UseNumber()
	var m map[string]any
	if err := d.Decode(&m); err != nil {
		t.Fatal(err)
	}
	f(m)
	out, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func ownRegion(g *state) int {
	for r := range N {
		if g.Owner[r] == g.Turn {
			return r
		}
	}
	return -1
}

// A save cannot place past the limit of a region, and the move counter stops at its bound: each hand-made save
// is refused by Load, or survives one place and loads again as its own save.
func TestSavesAtTheLimits(t *testing.T) {
	g0, err := newGame(json.RawMessage(`{"mode":"here","players":[{"colour":0},{"colour":1}]}`), kit.Rand(1, 99))
	if err != nil {
		t.Fatal(err)
	}
	base, _ := g0.Save()
	at := ownRegion(g0.(*state))
	cases := map[string]func(m map[string]any){
		"placed and left at 999": func(m map[string]any) { m["left"] = 999; m["placed"].([]any)[at] = 999 },
		"moves at the top of int": func(m map[string]any) {
			m["moves"] = json.Number("9223372036854775807")
		},
		"moves above the bound": func(m map[string]any) { m["moves"] = json.Number(fmt.Sprint(maxMoves + 1)) },
		"moves at the bound":    func(m map[string]any) { m["moves"] = json.Number(fmt.Sprint(maxMoves)) },
	}
	for name, f := range cases {
		g, err := load(edit(t, base, f))
		if err != nil {
			if name == "moves at the bound" {
				t.Errorf("%s: refused: %v", name, err)
			}
			continue
		}
		if name != "moves at the bound" {
			t.Errorf("%s: loaded", name)
		}
		if err := g.Act(json.RawMessage(fmt.Sprintf(`{"place":{"at":%d,"n":1}}`, at))); err != nil {
			continue
		}
		b, _ := g.Save()
		h, err := load(b)
		if err != nil {
			t.Errorf("%s: one place later the own save is refused: %v", name, err)
			continue
		}
		if m := h.(*state).Moves; name == "moves at the bound" && m != maxMoves {
			t.Errorf("%s: moves %d after one place, want %d", name, m, maxMoves)
		}
	}
}

// A place the region cannot hold is refused with a message, and the game stays as it was.
func TestPlaceIntoAFullRegion(t *testing.T) {
	g0, _ := newGame(json.RawMessage(`{"mode":"here","players":[{"colour":0},{"colour":1}]}`), kit.Rand(1, 99))
	base, _ := g0.Save()
	at := ownRegion(g0.(*state))
	for _, c := range []struct {
		armies int
		want   string
	}{{maxArmies, "it is full"}, {maxArmies - 1, "it can take 1 more army"}} {
		g, err := load(edit(t, base, func(m map[string]any) { m["armies"].([]any)[at] = c.armies }))
		if err != nil {
			t.Fatal(err)
		}
		before, _ := g.Save()
		err = g.Act(json.RawMessage(fmt.Sprintf(`{"place":{"at":%d,"n":2}}`, at)))
		if err == nil || !strings.Contains(err.Error(), Regions[at].Name) || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%d armies, place 2: %v", c.armies, err)
		}
		if after, _ := g.Save(); string(after) != string(before) {
			t.Errorf("%d armies: a refused place changed the game", c.armies)
		}
	}
}

// The tablet's seat never places more than a region can hold: beside full regions it takes one with room, and
// where each region has room for one army it places one at a time.
func TestTabletPlacesBesideAFullRegion(t *testing.T) {
	for _, roomy := range []bool{false, true} {
		g0, _ := newGame(json.RawMessage(`{"mode":"here","dice":"tablet"}`), kit.Rand(1, 99))
		s := g0.(*state)
		for s.due() == 0 {
			if s.Phase == phPlace {
				if err := s.Act(json.RawMessage(fmt.Sprintf(`{"place":{"at":%d,"n":%d}}`, ownRegion(s), s.Left))); err != nil {
					t.Fatal(err)
				}
				continue
			}
			if err := s.Act(json.RawMessage(`{"end":true}`)); err != nil {
				t.Fatal(err)
			}
		}
		last, total := -1, 0
		for r := range N {
			if s.Owner[r] == 1 {
				s.Armies[r] = maxArmies // full
				if roomy {
					s.Armies[r] = maxArmies - 1 // room for one
				}
				last = r
			}
		}
		if !roomy {
			s.Armies[last] = 2 // the one region with room
		}
		for r := range N {
			total += s.Armies[r]
		}
		left := s.Left
		for range left + 5 {
			if s.Phase != phPlace {
				break
			}
			if err := s.act(1, s.decide(1, 0)); err != nil {
				t.Fatalf("roomy %v: the tablet's place: %v", roomy, err)
			}
		}
		if s.Phase == phPlace {
			t.Fatalf("roomy %v: the tablet's seat is stuck at placing: %d left", roomy, s.Left)
		}
		after := 0
		for r := range N {
			after += s.Armies[r]
		}
		if after != total+left || !roomy && s.Armies[last] != 2+left {
			t.Errorf("roomy %v: %d armies after placing %d, want %d", roomy, after, left, total+left)
		}
		if err := s.checkState(); err != nil {
			t.Error(err)
		}
		s.Moves = maxMoves
		s.play() // and the rest of its turn goes on; its move counter stops at the bound
		if err := s.checkState(); err != nil || s.Moves != maxMoves {
			t.Errorf("roomy %v: after the tablet's turn: moves %d, %v", roomy, s.Moves, err)
		}
	}
}

// Every region of the seat to move is full and armies are left to place: no place is possible and the turn
// could never end, so Load refuses the save. One free place is enough for one army.
func TestSaveWithNoRoomForTheArmiesLeftIsRefused(t *testing.T) {
	g0, err := newGame(json.RawMessage(`{"mode":"here","players":[{"colour":0},{"colour":1}]}`), kit.Rand(1, 99))
	if err != nil {
		t.Fatal(err)
	}
	s := g0.(*state)
	for r := range N {
		if s.Owner[r] == s.Turn {
			s.Armies[r] = maxArmies
		}
	}
	at := ownRegion(s)
	s.Left = 8
	b, _ := s.Save()
	if _, err := load(b); err == nil {
		t.Errorf("every own region full, 8 armies left: loaded")
	}
	s.Armies[at], s.Left = maxArmies-1, 1
	b, _ = s.Save()
	g, err := load(b)
	if err != nil {
		t.Fatalf("room for 1, 1 army left: refused: %v", err)
	}
	if err := g.Act(json.RawMessage(fmt.Sprintf(`{"place":{"at":%d,"n":1}}`, at))); err != nil {
		t.Errorf("the last army is not placed: %v", err)
	}
	s.Left = 2
	b, _ = s.Save()
	if _, err := load(b); err == nil {
		t.Errorf("room for 1, 2 armies left: loaded")
	}
}

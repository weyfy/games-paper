package seabattle

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

func mk(t *testing.T, opts string, seed uint64) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(seed, 1))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

func act(t *testing.T, g *state, seat int, a string) {
	t.Helper()
	if err := g.ActFor(seat, json.RawMessage(a)); err != nil {
		t.Fatalf("seat %d %s: %v", seat, a, err)
	}
}

func refused(t *testing.T, g *state, seat int, a, want string) {
	t.Helper()
	before, _ := g.Save()
	err := g.ActFor(seat, json.RawMessage(a))
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("seat %d %s: got %v, want an error with %q", seat, a, err, want)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("%s changed the game although it was refused", a)
	}
}

// A fixed fleet: rows 0, 2, 4, 6, 8 hold the ships, always one empty row and a gap between.
var fixed = []string{
	`{"place":{"ship":0,"at":0,"dir":0}}`,  // 4: cells 0-3
	`{"place":{"ship":1,"at":5,"dir":0}}`,  // 3: 5-7
	`{"place":{"ship":2,"at":20,"dir":0}}`, // 3: 20-22
	`{"place":{"ship":3,"at":24,"dir":0}}`, // 2: 24-25
	`{"place":{"ship":4,"at":27,"dir":0}}`, // 2: 27-28
	`{"place":{"ship":5,"at":40,"dir":0}}`, // 2: 40-41
	`{"place":{"ship":6,"at":43,"dir":0}}`, // 1: 43
	`{"place":{"ship":7,"at":45,"dir":0}}`, // 1: 45
	`{"place":{"ship":8,"at":47,"dir":0}}`, // 1: 47
	`{"place":{"ship":9,"at":49,"dir":0}}`, // 1: 49
}

var fixedCells = []int{0, 1, 2, 3, 5, 6, 7, 20, 21, 22, 24, 25, 27, 28, 40, 41, 43, 45, 47, 49}

func placeFixed(t *testing.T, g *state, seat int) {
	t.Helper()
	for _, a := range fixed {
		act(t, g, seat, a)
	}
}

func TestPlacingRules(t *testing.T) {
	g := mk(t, `{"mode":"linked"}`, 1)
	refused(t, g, 0, `{"ready":true}`, "place every ship")
	act(t, g, 0, fixed[0])
	refused(t, g, 0, `{"place":{"ship":1,"at":4,"dir":0}}`, "may not touch")  // beside the end
	refused(t, g, 0, `{"place":{"ship":1,"at":14,"dir":1}}`, "may not touch") // at the corner
	refused(t, g, 0, `{"place":{"ship":1,"at":2,"dir":1}}`, "may not touch")  // across it
	refused(t, g, 0, `{"place":{"ship":1,"at":8,"dir":0}}`, "may not touch")  // off the right edge
	refused(t, g, 0, `{"place":{"ship":1,"at":80,"dir":1}}`, "may not touch") // off the bottom
	refused(t, g, 0, `{"place":{"ship":10,"at":50,"dir":0}}`, "no such ship")
	refused(t, g, 0, `{"place":{"ship":1,"at":100,"dir":0}}`, "no such cell")
	refused(t, g, 0, `{"place":{"ship":1,"at":50,"dir":2}}`, "no such cell")
	refused(t, g, 0, `{"turn":1}`, "place the ship first")
	act(t, g, 0, `{"place":{"ship":1,"at":20,"dir":0}}`) // 3: cells 20-22
	refused(t, g, 0, `{"turn":0}`, "no room to turn")    // 0 down would reach 10 and 20
	act(t, g, 0, `{"lift":1}`)
	act(t, g, 0, `{"turn":0}`) // now it fits: 0, 10, 20, 30
	if g.Fleets[0][0].Dir != 1 {
		t.Fatal("the ship did not turn")
	}
	act(t, g, 0, `{"place":{"ship":0,"at":0,"dir":0}}`) // move it back across
	refused(t, g, 0, `{"shot":5}`, "not ready")
	refused(t, g, 0, `{"random":true,"ready":true}`, "unknown action")
	refused(t, g, 0, `{}`, "unknown action")
	refused(t, g, 0, `{"fire":1}`, "unknown action")
	refused(t, g, 2, `{"random":true}`, "no such seat")
	act(t, g, 0, `{"random":true}`)
	act(t, g, 0, `{"ready":true}`)
	refused(t, g, 0, `{"random":true}`, "wait for the other player")
	if v := g.ViewFor(0).(view); v.Phase != "wait" || !v.Ready || v.TheyReady {
		t.Fatalf("after ready: %+v", v.Phase)
	}
	if v := g.ViewFor(1).(view); v.Phase != "place" || !v.TheyReady {
		t.Fatalf("seat 1: %s", v.Phase)
	}
}

func TestRandomFleetsAreLegal(t *testing.T) {
	rnd := kit.Rand(5, 5)
	for k := 0; k < 2000; k++ {
		f := randomFleet(rnd)
		for i, sh := range f {
			if sh.At < 0 || !fits(f, i, sh.At, sh.Dir) {
				t.Fatalf("fleet %d, ship %d: %+v", k, i, f)
			}
		}
	}
}

func TestShootingRules(t *testing.T) {
	g := mk(t, `{"mode":"linked"}`, 3)
	placeFixed(t, g, 0)
	placeFixed(t, g, 1)
	act(t, g, 0, `{"ready":true}`)
	act(t, g, 1, `{"ready":true}`)
	s := g.First
	o := 1 - s
	refused(t, g, o, `{"shot":0}`, "wait for your turn")
	refused(t, g, s, `{"place":{"ship":0,"at":60,"dir":0}}`, "the fleets are set")
	act(t, g, s, `{"shot":43}`) // sinks the one-cell ship at 43
	v := g.ViewFor(s).(view)
	if v.Theirs[43] != sunk || v.Theirs[42] != water || v.Theirs[53] != water || v.Theirs[33] != water || !v.MyTurn {
		t.Fatalf("after a sinking shot: %v", v.Theirs[30:56])
	}
	if v.Status != "Sunk! Shoot again." {
		t.Fatalf("status %q", v.Status)
	}
	if w := g.ViewFor(o).(view); w.Mine[43] != ownSunk || len(w.LastIn) != 1 || w.MyTurn {
		t.Fatalf("the other side's view: %v %v", w.Mine[43], w.LastIn)
	}
	refused(t, g, s, `{"shot":43}`, "shot there already")
	refused(t, g, s, `{"shot":44}`, "next to a sunk ship")
	refused(t, g, s, `{"shot":-1}`, "no such cell")
	refused(t, g, s, `{"shot":100}`, "no such cell")
	act(t, g, s, `{"shot":0}`) // a hit
	if v := g.ViewFor(s).(view); v.Theirs[0] != hit || !v.MyTurn || v.Status != "A hit! Shoot again." {
		t.Fatalf("after a hit: %d %v %q", v.Theirs[0], v.MyTurn, v.Status)
	}
	act(t, g, s, `{"shot":99}`) // a miss: the turn passes
	if v := g.ViewFor(s).(view); v.Theirs[99] != miss || v.MyTurn {
		t.Fatal("the turn did not pass after a miss")
	}
	if v := g.ViewFor(o).(view); !v.MyTurn || v.Mine[99] != ownMiss || len(v.LastIn) != 3 {
		t.Fatalf("the other side after the miss: %v %v", v.MyTurn, v.LastIn)
	}
}

// The other seat's fleet never shows before the end, and only the hit cells show then.
func TestViewsHideTheOtherFleet(t *testing.T) {
	g := mk(t, `{"mode":"linked"}`, 4)
	act(t, g, 0, `{"random":true}`)
	act(t, g, 1, `{"random":true}`)
	for seat := range 2 {
		b, _ := json.Marshal(g.ViewFor(seat))
		var v view
		json.Unmarshal(b, &v)
		for n, c := range v.Theirs {
			if c != unknown {
				t.Fatalf("seat %d sees cell %d of the other grid as %d before a shot", seat, n, c)
			}
		}
		if strings.Contains(string(b), "fleets") || strings.Contains(string(b), "occ") {
			t.Fatal("a view holds the raw state")
		}
	}
}

// playOut plays until the end, each seat shooting the first open cell it may shoot.
func playOut(t *testing.T, g *state) {
	t.Helper()
	for k := 0; g.winner < 0; k++ {
		if k > 400 {
			t.Fatal("the game did not end")
		}
		s := g.turn
		v := g.ViewFor(s).(view)
		for n := range Cells {
			if v.Theirs[n] == unknown {
				act(t, g, s, fmt.Sprintf(`{"shot":%d}`, n))
				break
			}
		}
	}
}

// A scripted full game between two seats: place, shoot to the end, check the end views, play again.
func TestScriptedFullGame(t *testing.T) {
	g := mk(t, `{"mode":"linked"}`, 7)
	placeFixed(t, g, 0)
	act(t, g, 1, `{"random":true}`)
	act(t, g, 1, `{"ready":true}`)
	act(t, g, 0, `{"ready":true}`)
	first := g.First
	playOut(t, g)
	w := g.winner
	vw, vl := g.ViewFor(w).(view), g.ViewFor(1-w).(view)
	if vw.Result != "win" || vl.Result != "loss" || vw.Phase != "over" || len(vl.MyLeft) != 0 {
		t.Fatalf("end: %s %s %s %v", vw.Result, vl.Result, vw.Phase, vl.MyLeft)
	}
	revealedAny := false
	for _, c := range vl.Theirs {
		revealedAny = revealedAny || c == revealed
	}
	if !revealedAny && len(vw.MyLeft) > 0 {
		t.Fatal("the loser does not see the ships it never found")
	}
	refused(t, g, w, fmt.Sprintf(`{"shot":%d}`, 99), "the game is over")
	// Save and load at the end gives the same views.
	b, _ := g.Save()
	h, err := load(b)
	if err != nil {
		t.Fatal(err)
	}
	for s := range 2 {
		x, _ := json.Marshal(g.ViewFor(s))
		y, _ := json.Marshal(h.(*state).ViewFor(s))
		if string(x) != string(y) {
			t.Fatalf("seat %d: the loaded game shows otherwise", s)
		}
	}
	act(t, g, w, `{"again":true}`)
	if v := g.ViewFor(1 - w).(view); !v.TheyAgain || v.Phase != "over" {
		t.Fatal("again of one seat started a round")
	}
	act(t, g, 1-w, `{"again":true}`)
	v := g.ViewFor(w).(view)
	if v.Phase != "place" || v.Score != [2]int{1, 0} || g.First == first || len(g.Shots) != 0 {
		t.Fatalf("the next round: %s %v first %d", v.Phase, v.Score, g.First)
	}
	for _, sh := range v.Ships {
		if sh.At < 0 && w == 0 {
			t.Fatal("the fleet did not keep its places")
		}
	}
}

func TestAgainstTheTablet(t *testing.T) {
	defer func(p time.Duration) { shotPause = p }(shotPause)
	shotPause = 0
	for lv := 1; lv <= levels; lv++ {
		g := mk(t, fmt.Sprintf(`{"mode":"tablet","level":%d}`, lv), uint64(lv))
		if g.Seats() != 1 || !g.Ready[1] {
			t.Fatal("the tablet's fleet is not ready")
		}
		refused(t, g, 1, `{"shot":1}`, "no such seat")
		act(t, g, 0, `{"random":true}`)
		act(t, g, 0, `{"ready":true}`)
		if g.Think() != nil {
			t.Fatal("the tablet thinks in the player's turn")
		}
		for k := 0; g.winner < 0; k++ {
			if k > 300 {
				t.Fatal("no end")
			}
			if g.turn == 0 {
				v := g.View().(view)
				for n := range Cells {
					if v.Theirs[n] == unknown {
						act(t, g, 0, fmt.Sprintf(`{"shot":%d}`, n))
						break
					}
				}
				continue
			}
			refused(t, g, 0, `{"shot":0}`, "")
			job := g.Think()
			if job == nil {
				t.Fatal("the tablet does not think in its turn")
			}
			apply := job(context.Background())
			if apply == nil {
				t.Fatal("no shot")
			}
			apply()
		}
	}
}

func TestThinkStopsWhenThePlayerLeaves(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":3}`, 2)
	act(t, g, 0, `{"random":true}`)
	act(t, g, 0, `{"ready":true}`)
	for g.turn == 0 {
		v := g.View().(view)
		for n := range Cells {
			if v.Theirs[n] == unknown && g.occ[1][n] == 0 {
				act(t, g, 0, fmt.Sprintf(`{"shot":%d}`, n))
				break
			}
		}
	}
	job := g.Think()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	t0 := time.Now()
	if job(ctx) != nil {
		t.Fatal("a cancelled job gave a shot")
	}
	if time.Since(t0) > 100*time.Millisecond {
		t.Fatal("a cancelled job took long")
	}
}

// Over many games, level 3 needs fewer shots than level 1 and level 2.
func TestLevelsGetStronger(t *testing.T) {
	avg := func(lv int) float64 {
		total := 0
		for k := 0; k < 60; k++ {
			rnd := kit.Rand(uint64(k), uint64(lv))
			f := randomFleet(rnd)
			var occ [Cells]int8
			for i, sh := range f {
				for _, n := range cellsOf(sh.At, sh.Dir, fleet[i]) {
					occ[n] = int8(i + 1)
				}
			}
			g := &state{Mode: "linked", Level: 1, Fleets: [2][]ship{unplaced(), f}, Ready: [2]bool{true, true}, rnd: rnd}
			g.rebuild()
			for g.winner < 0 {
				g.turn = 0 // only seat 0 shoots
				know, left := g.knowledge(0)
				n := Aim(context.Background(), know, left, lv, rnd)
				if n < 0 {
					t.Fatal("no aim")
				}
				if err := g.fire(0, n); err != nil {
					t.Fatalf("level %d aimed at a cell it may not shoot: %v", lv, err)
				}
				total++
			}
		}
		return float64(total) / 60
	}
	a1, a2, a3 := avg(1), avg(2), avg(3)
	t.Logf("average shots to sink a fleet: level 1 %.1f, level 2 %.1f, level 3 %.1f", a1, a2, a3)
	if !(a3 < a2 && a2 < a1) {
		t.Fatalf("levels are not in order: %.1f %.1f %.1f", a1, a2, a3)
	}
}

func TestHostileSaves(t *testing.T) {
	g := mk(t, `{"mode":"linked"}`, 9)
	placeFixed(t, g, 0)
	placeFixed(t, g, 1)
	act(t, g, 0, `{"ready":true}`)
	act(t, g, 1, `{"ready":true}`)
	act(t, g, g.First, `{"shot":0}`)
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatal(err)
	}
	s := string(good)
	bad := []string{
		``, `[]`, `{"mode":"x"}`, s + `{}`,
		strings.Replace(s, `"level":2`, `"level":9`, 1),
		strings.Replace(s, `"first":`+fmt.Sprint(g.First), `"first":2`, 1),
		strings.Replace(s, `{"at":5,"dir":0}`, `{"at":4,"dir":0}`, 1),  // touches ship 0
		strings.Replace(s, `{"at":5,"dir":0}`, `{"at":-2,"dir":0}`, 1), // off the grid
		strings.Replace(s, `{"at":5,"dir":0}`, `{"at":5,"dir":3}`, 1),
		strings.Replace(s, `{"at":5,"dir":0}`, `{"at":-1,"dir":0}`, 1), // a ready fleet with a ship missing
		strings.Replace(s, `"shots":[`, `"shots":[{"s":0,"n":100},`, 1),
		strings.Replace(s, `"shots":[`, fmt.Sprintf(`"shots":[{"s":%d,"n":5},`, 1-g.First), 1), // out of turn
		strings.Replace(s, `"wins":[0,0]`, `"wins":[-1,0]`, 1),
		strings.Replace(s, `"again":[false,false]`, `"again":[true,false]`, 1), // again before the end
		strings.Replace(s, `"mode":"linked"`, `"mode":"linked","extra":1`, 1),
	}
	for i, b := range bad {
		if b == s {
			t.Fatalf("case %d did not change the save", i)
		}
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("case %d loaded: %.120s", i, b)
		}
	}
	// A shot twice at the same cell.
	twice := strings.Replace(s, `"shots":[{"s":`+fmt.Sprint(g.First)+`,"n":0}]`,
		`"shots":[{"s":`+fmt.Sprint(g.First)+`,"n":0},{"s":`+fmt.Sprint(g.First)+`,"n":0}]`, 1)
	if twice == s {
		t.Fatal("the twice case did not change the save")
	}
	if _, err := load([]byte(twice)); err == nil {
		t.Error("a save with the same shot twice loaded")
	}
}

func TestNewGameSettings(t *testing.T) {
	for _, o := range []string{`{"mode":"two"}`, `{"level":0}`, `{"level":4}`, `{"mode":"tablet","x":1}`, `[1]`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("%s was accepted", o)
		}
	}
	if _, err := newGame(json.RawMessage(`{}`), kit.Rand(1, 1)); err != nil {
		t.Fatal(err)
	}
}

var _ kit.Seated = (*state)(nil)
var _ kit.Thinker = (*state)(nil)

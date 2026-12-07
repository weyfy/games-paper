package mill

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"gamespaper/kit"
)

func two(t *testing.T, opts string, plies ...[2]int) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	s := g.(*state)
	for i, pl := range plies {
		if err := s.Act(actOf(pl)); err != nil {
			t.Fatalf("ply %d %v: %v", i, pl, err)
		}
	}
	return s
}

func actOf(pl [2]int) json.RawMessage {
	switch pl[0] {
	case -1:
		return json.RawMessage(fmt.Sprintf(`{"place":%d}`, pl[1]))
	case -2:
		return json.RawMessage(fmt.Sprintf(`{"take":%d}`, pl[1]))
	}
	return json.RawMessage(fmt.Sprintf(`{"move":[%d,%d]}`, pl[0], pl[1]))
}

func P(q int) [2]int    { return [2]int{-1, q} }
func T(q int) [2]int    { return [2]int{-2, q} }
func M(f, t int) [2]int { return [2]int{f, t} }

func TestGeometry(t *testing.T) {
	n := 0
	for q := 0; q < N; q++ {
		n += len(adj[q])
		if len(millsOf[q]) != 2 {
			t.Errorf("point %d lies on %d lines", q, len(millsOf[q]))
		}
	}
	if n != 64 { // 32 joins, each counted twice
		t.Fatalf("%d joins", n/2)
	}
}

func TestPlaceMillAndTake(t *testing.T) {
	s := two(t, `{"mode":"two"}`, P(0), P(4), P(1), P(7))
	if s.Act(actOf(P(0))) == nil || s.Act(actOf(P(24))) == nil || s.Act(actOf(P(-1))) == nil {
		t.Fatal("a placement on a taken or missing point passed")
	}
	if s.Act(actOf(M(0, 9))) == nil {
		t.Fatal("a move while pieces are in hand passed")
	}
	s.Act(actOf(P(2))) // black closes 0-1-2
	v := s.View().(view)
	if v.Phase != "take" || v.Turn != 1 || len(v.Takes) != 2 || len(v.Mill) != 3 {
		t.Fatalf("after the mill: %+v", v)
	}
	if s.Act(actOf(P(5))) == nil || s.Act(actOf(T(0))) == nil || s.Act(actOf(T(3))) == nil {
		t.Fatal("a placement, an own piece or an empty point passed as the take")
	}
	if err := s.Act(actOf(T(4))); err != nil {
		t.Fatal(err)
	}
	v = s.View().(view)
	if v.Turn != 2 || v.On != [2]int8{3, 1} || v.Hand != [2]int8{6, 7} || v.Taken != 4 {
		t.Fatalf("after the take: %+v", v)
	}
}

func TestMillPiecesAreSafeUnlessAllAre(t *testing.T) {
	p := newPos(true)
	for _, q := range []int{0, 1, 2} {
		p.b[q] = 2
	}
	p.b[9] = 2
	p.turn = 1
	if got := p.takeable(); len(got) != 1 || got[0] != 9 {
		t.Fatalf("takeable %v", got)
	}
	p.b[9] = 0
	if got := p.takeable(); len(got) != 3 {
		t.Fatalf("all in a mill: takeable %v", got)
	}
}

// A position after placing: black 0 1 2 9 14 21 22 23, white 6 7 8 13 19.
func moving(t *testing.T, flying bool) *state {
	return two(t, fmt.Sprintf(`{"mode":"two","flying":%v}`, flying),
		P(0), P(4), P(1), P(7), P(2), T(4), P(5), P(21), P(13), P(22), P(19), P(23), T(5), P(3), P(9), T(3), P(10),
		P(14), T(10), P(6), P(18), P(8), T(18))
}

func TestMovingAndFlying(t *testing.T) {
	for _, fly := range []bool{true, false} {
		s := moving(t, fly)
		v := s.View().(view)
		if v.Phase != "move" || v.Turn != 1 || v.Hand != [2]int8{0, 0} || v.On != [2]int8{8, 5} {
			t.Fatalf("after placing: %+v", v)
		}
		if s.Act(actOf(M(9, 11))) == nil || s.Act(actOf(M(6, 11))) == nil || s.Act(actOf(P(10))) == nil {
			t.Fatal("a jump, a move of the other side or a placement passed")
		}
		for _, pl := range [][2]int{M(9, 10), M(19, 20), M(10, 9), T(13), M(20, 19), M(9, 10), M(19, 20), M(10, 9), T(20)} {
			if err := s.Act(actOf(pl)); err != nil {
				t.Fatalf("%v: %v", pl, err)
			}
		}
		v = s.View().(view)
		if v.On[1] != 3 {
			t.Fatalf("white has %d", v.On[1])
		}
		if fly && v.Phase != "fly" || !fly && v.Phase != "move" {
			t.Fatalf("flying %v: phase %s", fly, v.Phase)
		}
		err := s.Act(actOf(M(6, 18)))
		if fly != (err == nil) {
			t.Fatalf("flying %v: a jump across the board gave %v", fly, err)
		}
	}
}

func TestTwoPiecesLose(t *testing.T) {
	s := moving(t, true)
	for _, pl := range [][2]int{M(9, 10), M(19, 20), M(10, 9), T(13), M(20, 19), M(9, 10), M(19, 20), M(10, 9), T(20),
		M(6, 10), M(22, 19), M(10, 11), M(19, 22), T(7)} {
		if err := s.Act(actOf(pl)); err != nil {
			t.Fatalf("%v: %v", pl, err)
		}
	}
	v := s.View().(view)
	if !v.Over || v.Winner != 1 || v.End != "pieces" || v.Status != "Black wins: White has two pieces left." {
		t.Fatalf("end: %+v", v)
	}
	if s.Act(actOf(M(8, 7))) == nil {
		t.Fatal("a move after the end passed")
	}
}

func TestBlockedLoses(t *testing.T) {
	p := newPos(true)
	p.hand = [3]int8{0, 0, 0}
	// White's four pieces on the outer square's corners, each hemmed in by black.
	for _, q := range []int{0, 2, 21, 23} {
		p.b[q] = 2
	}
	for _, q := range []int{1, 9, 14, 22, 4} {
		p.b[q] = 1
	}
	p.on = [3]int8{0, 5, 4}
	p.turn = 2
	if r := p.lost(); r != "blocked" {
		t.Fatalf("lost %q", r)
	}
	p.turn = 1
	if p.lost() != "" {
		t.Fatal("black is blocked")
	}
	// With three pieces and flying on, nobody is blocked.
	p.b[23], p.on[2], p.turn = 0, 3, 2
	if p.lost() != "" {
		t.Fatal("a flying side is blocked")
	}
}

func TestRepeatAndQuietDraws(t *testing.T) {
	s := moving(t, true)
	loop := [][2]int{M(9, 10), M(19, 20), M(10, 9), T(13)}
	for _, pl := range loop {
		s.Act(actOf(pl))
	}
	// Now both shuffle back and forth without a mill until the position comes three times.
	s.Act(actOf(M(20, 19)))
	s.Act(actOf(M(14, 13)))
	for k := 0; k < 4 && !s.over(); k++ {
		for _, pl := range [][2]int{M(19, 20), M(13, 12), M(20, 19), M(12, 13)} {
			if s.over() {
				break
			}
			if err := s.Act(actOf(pl)); err != nil {
				t.Fatalf("%v: %v", pl, err)
			}
		}
	}
	if v := s.View().(view); v.End != "repeat" || v.Winner != 0 || !v.Over {
		t.Fatalf("repeat: %+v", v)
	}
	g := moving(t, true)
	g.quiet = quietLimit - 1
	g.Act(actOf(M(9, 10)))
	if g.end != "quiet" {
		t.Fatalf("quiet: %q", g.end)
	}
}

func TestUndo(t *testing.T) {
	s := two(t, `{"mode":"two"}`, P(0), P(4), P(1), P(7), P(2), T(4))
	s.Act(json.RawMessage(`{"undo":true}`))
	if len(s.Plies) != 4 || s.p.b[2] != 0 || s.p.b[4] != 2 {
		t.Fatalf("undo of a mill and its take: %v", s.Plies)
	}
	g, _ := newGame(json.RawMessage(`{"mode":"tablet","level":1,"human":1}`), kit.Rand(5, 5))
	s = g.(*state)
	if s.Think() != nil {
		t.Fatal("the tablet thinks on the player's turn")
	}
	s.Act(actOf(P(0)))
	if s.Act(actOf(P(1))) == nil {
		t.Fatal("the player moved on the tablet's turn")
	}
	s.Think()(context.Background())()
	if len(s.Plies) != 2 {
		t.Fatalf("plies %v", s.Plies)
	}
	s.Act(json.RawMessage(`{"undo":true}`))
	if len(s.Plies) != 0 {
		t.Fatalf("undo left %v", s.Plies)
	}
	if s.Act(json.RawMessage(`{"undo":true}`)) == nil {
		t.Fatal("undo at the start passed")
	}
	g, _ = newGame(json.RawMessage(`{"mode":"tablet","level":1,"human":2}`), kit.Rand(5, 5))
	if g.(*state).Think() == nil {
		t.Fatal("the tablet does not open")
	}
}

func TestHint(t *testing.T) {
	// Black can close 0-1-2.
	s := two(t, `{"mode":"two"}`, P(0), P(4), P(1), P(7))
	if err := s.Act(json.RawMessage(`{"hint":true}`)); err != nil {
		t.Fatal(err)
	}
	if v := s.View().(view); len(v.Hint) != 3 || v.Hint[1] != 2 {
		t.Fatalf("hint %v", v.Hint)
	}
}

func TestTabletBlocksAMill(t *testing.T) {
	old := budget
	defer func() { budget = old }()
	budget[levels] = 300 * time.Millisecond
	for lv := 3; lv <= levels; lv++ {
		// Black threatens 0-1-2; white must place on 2.
		s := two(t, `{"mode":"two"}`, P(0), P(4), P(1))
		if m := bestMove(context.Background(), s.p, lv, budget[lv], kit.Rand(3, 3)); m.t != 2 {
			t.Errorf("level %d: no block, played %+v", lv, m)
		}
		// In the take phase the tablet's turn is a take.
		s = two(t, `{"mode":"two"}`, P(0), P(4), P(1), P(7), P(2))
		if m := bestMove(context.Background(), s.p, lv, budget[lv], kit.Rand(3, 3)); m.t != -1 || (m.x != 4 && m.x != 7) {
			t.Errorf("level %d: take %+v", lv, m)
		}
	}
}

func TestSaveAndHostileFiles(t *testing.T) {
	s := moving(t, false)
	data, _ := s.Save()
	h, err := load(data)
	if err != nil || h.(*state).p != s.p || len(h.(*state).Plies) != len(s.Plies) {
		t.Fatalf("load: %v", err)
	}
	for k, b := range []string{
		`{"mode":"two","level":2,"human":1,"flying":true,"plies":[[-1,0],[-1,0]]}`,
		`{"mode":"two","level":2,"human":1,"flying":true,"plies":[[-1,24]]}`,
		`{"mode":"two","level":2,"human":1,"flying":true,"plies":[[0,1]]}`,
		`{"mode":"two","level":2,"human":1,"flying":true,"plies":[[-2,0]]}`,
		`{"mode":"two","level":2,"human":1,"flying":true,"plies":[[-1,0],[-1,4],[-1,1],[-1,7],[-1,2],[-1,5]]}`,
		`{"mode":"x","level":2,"human":1,"flying":true,"plies":[]}`,
		`{"mode":"tablet","level":5,"human":1,"flying":true,"plies":[]}`,
		`{"mode":"tablet","level":2,"human":0,"flying":true,"plies":[]}`,
		`{"mode":"two","level":2,"human":1,"flying":true,"plies":[],"extra":1}`,
		`{"mode":"two","level":2,"human":1,"flying":true,"plies":null} x`,
	} {
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("hostile file %d loaded", k)
		}
	}
	// Plies after the end of the game.
	end := moving(t, true)
	for _, pl := range [][2]int{M(9, 10), M(19, 20), M(10, 9), T(13), M(20, 19), M(9, 10), M(19, 20), M(10, 9), T(20),
		M(6, 10), M(22, 19), M(10, 11), M(19, 22), T(7)} {
		end.Act(actOf(pl))
	}
	end.Plies = append(end.Plies, M(8, 7))
	data, _ = json.Marshal(end)
	if _, err := load(data); err == nil {
		t.Error("a move after the end loaded")
	}
}

// playOut plays one game between two levels; it returns the winner (0 a draw).
func playOut(lvA, lvB int, seed uint64) int8 {
	g, _ := newGame(json.RawMessage(`{"mode":"two"}`), kit.Rand(seed, 2))
	s := g.(*state)
	rnd := kit.Rand(seed, 3)
	for !s.over() && len(s.Plies) < 600 {
		lv := lvA
		if s.p.turn == 2 {
			lv = lvB
		}
		m := bestMove(context.Background(), s.p, lv, budget[lv], rnd)
		if m.t >= 0 {
			s.play([2]int{m.f, m.t})
		}
		if m.x >= 0 && s.p.take {
			s.play([2]int{-2, m.x})
		}
	}
	return s.winner
}

// The top level beats the lowest in most games, from both sides. The time is cut to keep the test short;
// on the tablet (several times slower) the full time gives about the same depth.
func TestTopBeatsLowest(t *testing.T) {
	old := budget
	defer func() { budget = old }()
	budget[levels] = 150 * time.Millisecond
	wins, games := 0, 8
	for k := 0; k < games; k++ {
		top := int8(k%2 + 1)
		var w int8
		if top == 1 {
			w = playOut(levels, 1, uint64(k))
		} else {
			w = playOut(1, levels, uint64(k))
		}
		if w == top {
			wins++
		}
	}
	t.Logf("level %d beat level 1 in %d of %d games", levels, wins, games)
	if wins < games*3/4 {
		t.Fatalf("level %d won only %d of %d", levels, wins, games)
	}
}

// TestSpeed shows the time of each level's move in the opening and the moving phase, on this machine.
func TestSpeed(t *testing.T) {
	mid := moving(t, true)
	for lv := 1; lv <= levels; lv++ {
		for name, p := range map[string]pos{"start": newPos(true), "moving": mid.p} {
			start := time.Now()
			m := bestMove(context.Background(), p, lv, budget[lv], kit.Rand(1, 1))
			t.Logf("level %d, %s: %+v in %v", lv, name, m, time.Since(start).Round(time.Millisecond))
			if m.t < 0 {
				t.Fatal("no move")
			}
		}
	}
}

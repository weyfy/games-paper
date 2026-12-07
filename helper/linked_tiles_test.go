package main

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"gamespaper/games/dominoes"
	"gamespaper/games/liarsdice"
	"gamespaper/games/sudoku"
	"gamespaper/games/sudokurace"
	"gamespaper/kit"
	"gamespaper/link"
	"gamespaper/room"
)

// The two-tablet games of helper P3 (dominoes and the games after it), each played whole by two helpers
// through a real room on the loopback address. Every view a screen gets has passed the game's CheckView.

func startRoomWith(t *testing.T, defs []kit.Def) string {
	t.Helper()
	r := room.New(room.Config{Games: defs})
	ln, err := room.Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := r.Server()
	go srv.Serve(ln)
	t.Cleanup(func() { r.Close(); srv.Close() })
	return ln.Addr().String()
}

// pad is one tablet's helper for one game, with the screen's messages kept.
type pad struct {
	t    *testing.T
	s    *server
	k    *sink
	game string
}

type anyView map[string]any

func (v anyView) str(k string) string { s, _ := v[k].(string); return s }
func (v anyView) yes(k string) bool   { b, _ := v[k].(bool); return b }
func (v anyView) link() anyView       { m, _ := v["link"].(map[string]any); return m }

func newPad(t *testing.T, addr string, def kit.Def) *pad {
	t.Helper()
	k := &sink{}
	s := newServer([]kit.Def{def}, t.TempDir(), k.out)
	s.room = link.Settings{Address: addr}
	t.Cleanup(s.stop)
	return &pad{t, s, k, def.ID}
}

// raw is the newest view of the game on the screen.
func (p *pad) raw() (anyView, json.RawMessage) {
	p.k.mu.Lock()
	defer p.k.mu.Unlock()
	for i := len(p.k.msgs) - 1; i >= 0; i-- {
		var m struct {
			Game string          `json:"game"`
			View json.RawMessage `json:"view"`
		}
		if json.Unmarshal([]byte(p.k.msgs[i]), &m) == nil && m.Game == p.game && len(m.View) > 0 {
			var v anyView
			json.Unmarshal(m.View, &v)
			return v, m.View
		}
	}
	return anyView{}, nil
}

func (p *pad) wait(what string, ok func(anyView) bool) anyView {
	p.t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if v, _ := p.raw(); ok(v) {
			return v
		}
		time.Sleep(5 * time.Millisecond)
	}
	v, _ := p.raw()
	p.t.Fatalf("the screen never showed %s: %v", what, v)
	return nil
}

func (p *pad) act(a string) {
	p.t.Helper()
	p.s.handle(inAct, `{"game":"`+p.game+`","act":`+a+`}`)
	p.wait("the move taken", func(v anyView) bool { return !v.link().yes("pending") })
}

// pairPads hosts on one helper and joins with the other; both screens show play.
func pairPads(t *testing.T, def kit.Def, hostOpts string) (a, b *pad) {
	addr := startRoomWith(t, []kit.Def{def})
	a, b = newPad(t, addr, def), newPad(t, addr, def)
	a.s.handle(inNew, `{"game":"`+def.ID+`","opts":{"link":"host","opts":`+hostOpts+`}}`)
	v := a.wait("a code", func(v anyView) bool { return v.link().str("state") == "waiting" && v.link().str("code") != "" })
	b.s.handle(inNew, `{"game":"`+def.ID+`","opts":{"link":"join","code":"`+v.link().str("code")+`"}}`)
	for _, p := range []*pad{a, b} {
		p.wait("play", func(v anyView) bool { return v.link().str("state") == "play" })
	}
	return a, b
}

// checkScreen: every view of the game on this screen passes the game's own check.
func checkScreen(t *testing.T, p *pad, check func(json.RawMessage) error) int {
	t.Helper()
	p.k.mu.Lock()
	defer p.k.mu.Unlock()
	n := 0
	for _, m := range p.k.msgs {
		var x struct {
			Game string                     `json:"game"`
			View map[string]json.RawMessage `json:"view"`
		}
		if json.Unmarshal([]byte(m), &x) != nil || x.Game != p.game || x.View["phase"] == nil {
			continue
		}
		delete(x.View, "link")
		b, _ := json.Marshal(x.View)
		if err := check(b); err != nil {
			t.Fatalf("a screen got a view that fails its check: %v: %s", err, b)
		}
		n++
	}
	return n
}

// Two helpers play one round of dominoes through the room, to the open hands of the round's end.
// Each move waits a little over a second, as a person does: the link treats quicker answers in a row
// as a broken room and slows down (link/remote.go, pace), so a bot at full speed would crawl.
// The test runs in parallel with the others, so the wait costs little. The deadline only catches a hang:
// under load a round with many draws takes minutes.
func TestTwoHelpersPlayDominoes(t *testing.T) {
	t.Parallel() // mostly waiting: it runs beside the other tests
	a, b := pairPads(t, dominoes.Def(), `{"mode":"linked","target":50}`)
	pads := []*pad{a, b}
	deadline := time.Now().Add(360 * time.Second)
	moves := 0
	for time.Now().Before(deadline) {
		va, _ := a.raw()
		vb, _ := b.raw()
		if ph := va.str("phase"); (ph == "round" || ph == "over") && vb.str("phase") == ph {
			// A blocked round with equal pips is a draw on both sides (rules.md); otherwise one wins, one loses.
			ra, rb := va.str("result"), vb.str("result")
			if pair := ra + "/" + rb; pair != "win/loss" && pair != "loss/win" && pair != "draw/draw" {
				t.Fatalf("results %q and %q", ra, rb)
			}
			t.Logf("moves %d, result %s; views checked: %d and %d", moves, ra, checkScreen(t, a, dominoes.CheckView), checkScreen(t, b, dominoes.CheckView))
			return
		}
		moved := false
		for _, p := range pads {
			v, _ := p.raw()
			if v.link().yes("pending") || v.str("phase") != "play" || !v.yes("myTurn") {
				continue
			}
			time.Sleep(1100 * time.Millisecond)
			moved = true
			moves++
			switch {
			case v.yes("canDraw"):
				p.act(`{"draw":true}`)
			case v.yes("canPass"):
				p.act(`{"pass":true}`)
			default:
				played := false
			hand:
				for _, h := range v["hand"].([]any) {
					h := h.(map[string]any)
					id := int(h["id"].(float64))
					line, _ := v["line"].([]any)
					switch {
					case len(line) == 0 && h["t"] == v["opener"], h["l"] == true:
						p.act(fmt.Sprintf(`{"play":{"t":%d,"end":0}}`, id))
					case h["r"] == true:
						p.act(fmt.Sprintf(`{"play":{"t":%d,"end":1}}`, id))
					default:
						continue
					}
					played = true
					break hand
				}
				if !played {
					t.Fatalf("my turn and nothing to do: %v", v)
				}
			}
		}
		if !moved {
			time.Sleep(5 * time.Millisecond)
		}
	}
	t.Fatalf("the round did not end after %d moves", moves)
}

// Two helpers play one round of liar's dice through the room: three bids, then a call lifts both cups.
// Every view on each screen passes the game's check, and no view before the call shows the other cup;
// after the call each screen shows the other's roll as the other screen showed it as its own.
func TestTwoHelpersPlayLiarsDice(t *testing.T) {
	t.Parallel() // mostly waiting: it runs beside the other tests
	a, b := pairPads(t, liarsdice.Def(), `{"mode":"linked"}`)
	pads := []*pad{a, b}
	deadline := time.Now().Add(120 * time.Second)
	moves := 0
	for time.Now().Before(deadline) {
		va, _ := a.raw()
		vb, _ := b.raw()
		if va.str("phase") == "round" && vb.str("phase") == "round" {
			if va.str("result") == vb.str("result") || va.str("result") == "" {
				t.Fatalf("results %q and %q", va.str("result"), vb.str("result"))
			}
			if fmt.Sprint(va["theirDice"]) != fmt.Sprint(vb["myDice"]) || fmt.Sprint(vb["theirDice"]) != fmt.Sprint(va["myDice"]) {
				t.Fatalf("the lifted cups differ: %v %v / %v %v", va["myDice"], va["theirDice"], vb["myDice"], vb["theirDice"])
			}
			for _, p := range pads {
				closedCups(t, p)
			}
			t.Logf("moves %d; views checked: %d and %d", moves, checkScreen(t, a, liarsdice.CheckView), checkScreen(t, b, liarsdice.CheckView))
			return
		}
		moved := false
		for _, p := range pads {
			v, _ := p.raw()
			if v.link().yes("pending") || v.str("phase") != "play" || !v.yes("myTurn") {
				continue
			}
			time.Sleep(1100 * time.Millisecond)
			moved = true
			moves++
			bids, _ := v["bids"].([]any)
			if len(bids) >= 3 {
				p.act(`{"call":true}`)
				continue
			}
			minQ, _ := v["minQ"].([]any)
			p.act(fmt.Sprintf(`{"bid":{"q":%d,"f":6}}`, int(minQ[5].(float64))))
		}
		if !moved {
			time.Sleep(5 * time.Millisecond)
		}
	}
	t.Fatalf("the round did not end after %d moves", moves)
}

// closedCups: every view of the round's play on this screen holds no die of the other cup.
func closedCups(t *testing.T, p *pad) {
	t.Helper()
	p.k.mu.Lock()
	defer p.k.mu.Unlock()
	for _, m := range p.k.msgs {
		var x struct {
			Game string `json:"game"`
			View struct {
				Phase     string `json:"phase"`
				TheirDice []int  `json:"theirDice"`
			} `json:"view"`
		}
		if json.Unmarshal([]byte(m), &x) == nil && x.Game == p.game && x.View.Phase == "play" && len(x.View.TheirDice) > 0 {
			t.Fatalf("a screen showed the other cup before the call: %s", m)
		}
	}
}

// Two helpers race on one easy sudoku through the room. The host fills its grid right, one cell a little
// over a second apart (the link's pace, see dominoes); the other writes two numbers and a note. At the end
// the host wins on both screens, each screen saw the other's count, and no screen ever showed a number or
// note of the other grid.
func TestTwoHelpersRaceSudoku(t *testing.T) {
	t.Parallel() // mostly waiting: it runs beside the other tests
	a, b := pairPads(t, sudokurace.Def(), `{"mode":"linked","level":"easy"}`)
	grid := func(v anyView, k string) [81]int {
		var g [81]int
		xs, _ := v[k].([]any)
		for i := range min(len(xs), 81) {
			g[i] = int(xs[i].(float64))
		}
		return g
	}
	va := a.wait("the puzzle", func(v anyView) bool { return v.str("phase") == "race" })
	vb := b.wait("the puzzle", func(v anyView) bool { return v.str("phase") == "race" })
	givens := grid(va, "givens")
	if givens != grid(vb, "givens") {
		t.Fatal("the two tablets got different puzzles")
	}
	var g8 [81]int8
	for i, x := range givens {
		g8[i] = int8(x)
	}
	sol, n := sudoku.Solve(g8, 2)
	if n != 1 {
		t.Fatal("the puzzle has no single solution")
	}
	empties := []int{}
	for i, x := range givens {
		if x == 0 {
			empties = append(empties, i)
		}
	}
	step := func(p *pad, a string) {
		time.Sleep(1200 * time.Millisecond)
		p.act(a)
	}
	// The other player: two right numbers at the end of the list, and a note.
	bCells := map[int]bool{}
	for _, i := range empties[len(empties)-2:] {
		step(b, fmt.Sprintf(`{"set":{"i":%d,"n":%d}}`, i, sol[i]))
		bCells[i] = true
	}
	step(b, fmt.Sprintf(`{"note":{"i":%d,"n":%d}}`, empties[0], sol[empties[0]]))
	a.wait("the other count", func(v anyView) bool { return v["theirs"] == 2.0 })
	// The host fills every cell right.
	for _, i := range empties {
		step(a, fmt.Sprintf(`{"set":{"i":%d,"n":%d}}`, i, sol[i]))
	}
	va = a.wait("the win", func(v anyView) bool { return v.str("phase") == "over" })
	vb = b.wait("the loss", func(v anyView) bool { return v.str("phase") == "over" })
	if va.str("result") != "win" || vb.str("result") != "loss" || vb["theirs"] != float64(len(empties)) || va["theirs"] != 2.0 {
		t.Fatalf("the end: %s %v / %s %v", va.str("result"), va["theirs"], vb.str("result"), vb["theirs"])
	}
	// No screen ever showed the other grid: the host's screen no note and no cell beyond its own, the
	// other screen no number beyond its own two.
	for _, p := range []*pad{a, b} {
		p.k.mu.Lock()
		for _, m := range p.k.msgs {
			var x struct {
				Game string  `json:"game"`
				View anyView `json:"view"`
			}
			if json.Unmarshal([]byte(m), &x) != nil || x.Game != p.game || x.View.str("phase") == "" {
				continue
			}
			cells, notes := grid(x.View, "cells"), grid(x.View, "notes")
			for i := range 81 {
				if (p == a && notes[i] != 0) || (p == b && cells[i] != 0 && !bCells[i]) {
					p.k.mu.Unlock()
					t.Fatalf("a screen showed the other grid: %s", m)
				}
			}
		}
		p.k.mu.Unlock()
	}
	t.Logf("cells %d; views checked: %d and %d", len(empties), checkScreen(t, a, sudokurace.CheckView), checkScreen(t, b, sudokurace.CheckView))
}

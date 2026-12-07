package main

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"

	"gamespaper/games/categories"
	"gamespaper/games/drawguess"
	"gamespaper/kit"
	"gamespaper/link"
	"gamespaper/room"
)

// The pen games (games/pen) between two tablet helpers and a real room over loopback.

func startPenRoom(t *testing.T, defs ...kit.Def) string {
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

type penTablet struct {
	t    *testing.T
	game string
	s    *server
	k    *sink
}

func newPenTablet(t *testing.T, addr string, def kit.Def) *penTablet {
	t.Helper()
	k := &sink{}
	s := newServer([]kit.Def{def}, t.TempDir(), k.out)
	s.room = link.Settings{Address: addr}
	t.Cleanup(s.stop)
	return &penTablet{t, def.ID, s, k}
}

// raw is the screen's last view of the game, as the screen gets it.
func (tb *penTablet) raw() string {
	tb.k.mu.Lock()
	defer tb.k.mu.Unlock()
	for i := len(tb.k.msgs) - 1; i >= 0; i-- {
		var m struct {
			Game string          `json:"game"`
			View json.RawMessage `json:"view"`
		}
		if json.Unmarshal([]byte(tb.k.msgs[i]), &m) == nil && m.Game == tb.game && m.View != nil {
			return string(m.View)
		}
	}
	return "{}"
}

func (tb *penTablet) wait(what string, v any, ok func() bool) {
	tb.t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		json.Unmarshal([]byte(tb.raw()), v)
		if ok() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	tb.t.Fatalf("%s: the screen never showed %s: %s", tb.game, what, tb.raw())
}

type penLink struct {
	State   string `json:"state"`
	Code    string `json:"code"`
	Pending bool   `json:"pending"`
	Note    string `json:"note"`
}

func (tb *penTablet) act(a string) {
	tb.t.Helper()
	tb.s.handle(inAct, `{"game":"`+tb.game+`","act":`+a+`}`)
	var v struct {
		Link penLink `json:"link"`
	}
	tb.wait("the move taken", &v, func() bool { return !v.Link.Pending })
	if v.Link.Note != "" {
		tb.t.Fatalf("%s: the room refused %s: %s", tb.game, a, v.Link.Note)
	}
}

func pairPen(t *testing.T, def kit.Def, opts string) (a, b *penTablet) {
	t.Helper()
	addr := startPenRoom(t, def)
	a, b = newPenTablet(t, addr, def), newPenTablet(t, addr, def)
	a.s.handle(inNew, `{"game":"`+def.ID+`","opts":{"link":"host","opts":`+opts+`}}`)
	var v struct {
		Link penLink `json:"link"`
	}
	a.wait("a code", &v, func() bool { return v.Link.State == "waiting" && v.Link.Code != "" })
	b.s.handle(inNew, `{"game":"`+def.ID+`","opts":{"link":"join","code":"`+v.Link.Code+`"}}`)
	for _, tb := range []*penTablet{a, b} {
		tb.wait("the table", &v, func() bool { return v.Link.State == "play" })
	}
	return a, b
}

type dgView struct {
	Draw    bool     `json:"draw"`
	Phase   string   `json:"phase"`
	Offer   []string `json:"offer"`
	Word    string   `json:"word"`
	Letters int      `json:"letters"`
	Pic     struct {
		Strokes []json.RawMessage `json:"strokes"`
	} `json:"pic"`
	Round  int    `json:"round"`
	Result string `json:"result"`
	Score  [2]int `json:"score"`
	Link   penLink
}

// Two helpers play a whole match of Draw and guess; the guesser's screen never gets the word early.
func TestTwoHelpersDrawAndGuess(t *testing.T) {
	a, b := pairPen(t, drawguess.Def(), `{"mode":"linked","rounds":2,"own":true}`)
	tbs := []*penTablet{a, b}
	for round := 1; round <= 2; round++ {
		var va, vb dgView
		a.wait("round", &va, func() bool { return va.Round == round && va.Phase == "pick" })
		b.wait("round", &vb, func() bool { return vb.Round == round && vb.Phase == "pick" })
		d, g := a, b
		if vb.Draw {
			d, g = b, a
		}
		word := []string{"zqxlantern", "zqxwhistle"}[round-1]
		d.act(`{"word":"` + word + `"}`)
		for i := range 5 {
			p := []int{100 * i, 100, 100 * i, 800}
			s, _ := json.Marshal(map[string]any{"stroke": map[string]any{"c": i % 4, "w": i % 2, "p": p}})
			d.act(string(s))
			var vg dgView
			g.wait("the line", &vg, func() bool { return len(vg.Pic.Strokes) == i+1 })
			if strings.Contains(g.raw(), word) {
				t.Fatalf("the guesser's screen holds the word: %s", g.raw())
			}
		}
		g.act(`{"guess":"qqnope"}`)
		if strings.Contains(g.raw(), word) {
			t.Fatalf("the guesser's screen holds the word after a guess: %s", g.raw())
		}
		g.act(`{"guess":"` + word + `"}`)
		var vg dgView
		g.wait("the word", &vg, func() bool { return vg.Phase == "done" && vg.Word == word })
		g.act(`{"next":true}`)
	}
	for _, tb := range tbs {
		var v dgView
		tb.wait("the end", &v, func() bool { return v.Phase == "end" && v.Result == "draw" && v.Score == [2]int{8, 8} })
	}
}

type catView struct {
	Phase   string `json:"phase"`
	Round   int    `json:"round"`
	Stopped string `json:"stopped"`
	Grace   int    `json:"grace"`
	Theirs  []struct {
		Strokes []json.RawMessage `json:"strokes"`
	} `json:"theirs"`
	TheirLines int     `json:"theirLines"`
	MyRight    [5]bool `json:"myRight"`
	Points     [2]int  `json:"points"`
	Score      [2]int  `json:"score"`
	Result     string  `json:"result"`
	Link       penLink
}

// Two helpers play a match of Categories: no screen holds the other's handwriting before the round ends.
func TestTwoHelpersCategories(t *testing.T) {
	a, b := pairPen(t, categories.Def(), `{"mode":"linked","rounds":2}`)
	tbs := []*penTablet{a, b}
	signs := []string{"917,183", "613,127"}
	for round := 1; round <= 2; round++ {
		for _, tb := range tbs {
			var v catView
			tb.wait("the round", &v, func() bool { return v.Round == round && v.Phase == "write" })
		}
		// Three lines in each of boxes 0 to 2: an answer. A box of one or two lines starts as wrong (O8).
		for box := range 3 {
			for range 3 {
				for i, tb := range tbs {
					x := strings.Split(signs[i], ",")
					tb.act(`{"box":` + strconv.Itoa(box) + `,"stroke":{"c":0,"w":0,"p":[` + x[0] + `,` + x[1] + `,20,20]}}`)
				}
			}
		}
		var v catView
		a.wait("b's lines", &v, func() bool { return v.TheirLines == 9 })
		for i, tb := range tbs {
			if strings.Contains(tb.raw(), signs[1-i]) {
				t.Fatalf("round %d: a screen holds the other's handwriting while both write: %s", round, tb.raw())
			}
		}
		stopper, late := tbs[round-1], tbs[2-round]
		stopper.act(`{"stop":true}`)
		late.wait("the stop", &v, func() bool { return v.Stopped == "other" && v.Grace == 15 })
		late.act(`{"box":4,"stroke":{"c":0,"w":0,"p":[1,1,30,30]}}`)
		late.wait("one line used", &v, func() bool { return v.Grace == 14 })
		if strings.Contains(late.raw(), signs[round-1]) || strings.Contains(stopper.raw(), signs[2-round]) {
			t.Fatalf("round %d: a screen holds the other's handwriting in the grace", round)
		}
		late.act(`{"stop":true}`)
		for i, tb := range tbs {
			tb.wait("the marking", &v, func() bool { return v.Phase == "mark" && len(v.Theirs) == 5 && len(v.Theirs[0].Strokes) == 3 })
			if !strings.Contains(tb.raw(), signs[1-i]) {
				t.Fatalf("round %d: the marking does not show the other's handwriting", round)
			}
			if v.MyRight != [5]bool{true, true, true, false, false} {
				t.Fatalf("round %d: the marks start as %v; three lines are an answer, one line in box 4 is not", round, v.MyRight)
			}
		}
		a.act(`{"mark":0,"right":false}`)
		a.act(`{"done":true}`)
		b.act(`{"done":true}`)
		b.wait("the points", &v, func() bool { return v.Phase == "done" })
		b.act(`{"next":true}`)
	}
	var va, vb catView
	a.wait("the end", &va, func() bool { return va.Phase == "end" && va.Result == "win" && va.Score == [2]int{60, 40} })
	b.wait("the end", &vb, func() bool { return vb.Phase == "end" && vb.Result == "loss" })
}

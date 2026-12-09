package mystery

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"gamespaper/kit"
)

// TestHostileNamed: the four moves a second tablet could send against the rules are refused and change nothing.
func TestHostileNamed(t *testing.T) {
	t.Run("asking out of turn", func(t *testing.T) {
		g := fixed(t, linked4)
		refuse(t, g, 1, `{"ask":[0,1],"to":1}`)
		refuse(t, g, 1, `{"ask":[0,1],"to":2,"lantern":true}`)
	})
	t.Run("answering for another seat", func(t *testing.T) {
		g2 := fixed(t, linked4)
		act(t, g2, 0, fmt.Sprintf(`{"ask":[%d,%d],"to":2,"lantern":true}`, deckhand, cargo))
		if g2.d.step != stepShow {
			t.Fatal("no show step")
		}
		refuse(t, g2, 0, fmt.Sprintf(`{"show":%d}`, deckhand))
		refuse(t, g2, 0, fmt.Sprintf(`{"show":%d}`, cargo))
		act(t, g2, 1, fmt.Sprintf(`{"show":%d}`, cargo))
	})
	t.Run("showing a card not held", func(t *testing.T) {
		g := fixed(t, linked4)
		act(t, g, 0, fmt.Sprintf(`{"ask":[%d,%d,%d],"to":2,"lantern":true}`, deckhand, cargo, cook))
		refuse(t, g, 1, fmt.Sprintf(`{"show":%d}`, cook))
		refuse(t, g, 1, fmt.Sprintf(`{"show":%d}`, toolbox))
		refuse(t, g, 1, `{"show":99}`)
		refuse(t, g, 1, `{"show":-1}`)
	})
	t.Run("a final answer in another's turn", func(t *testing.T) {
		g := fixed(t, linked4)
		refuse(t, g, 1, fmt.Sprintf(`{"answer":[%d,%d,%d]}`, cook, galley, kettle))
		g3 := fixed(t, linked3)
		refuse(t, g3, 1, fmt.Sprintf(`{"answer":[%d,%d,%d]}`, cook, galley, kettle))
	})
	t.Run("a tablet's move from a person", func(t *testing.T) {
		g := fixed(t, tab4)
		pass(t, g)
		refuse(t, g, 0, `{"ask":[0,1],"to":1}`)
		refuse(t, g, 1, `{"ask":[0,1],"to":1}`)
	})
}

// junk: an action as a second tablet or a broken screen might send it, sometimes a good one.
func junk(r *rand.Rand, g *state) string {
	c := func() int { return r.IntN(nCards+4) - 2 }
	if r.IntN(3) == 0 {
		var cs []string
		for range 2 + r.IntN(2) {
			cs = append(cs, fmt.Sprint(c()))
		}
		return fmt.Sprintf(`{"ask":[%s],"to":%d,"lantern":%t}`, strings.Join(cs, ","), r.IntN(6)-1, r.IntN(2) == 0)
	}
	switch r.IntN(12) {
	case 0:
		return fmt.Sprintf(`{"show":%d}`, c())
	case 1:
		if len(g.Log) > 0 {
			e := g.Log[len(g.Log)-1]
			if len(e.Ask) > 0 {
				return fmt.Sprintf(`{"show":%d}`, e.Ask[r.IntN(len(e.Ask))])
			}
		}
		return `{"show":0}`
	case 2:
		return fmt.Sprintf(`{"answer":[%d,%d,%d]}`, r.IntN(5), 5+r.IntN(6), 11+r.IntN(8))
	case 3:
		return fmt.Sprintf(`{"answer":[%d,%d,%d]}`, c(), c(), c())
	case 4:
		return fmt.Sprintf(`{"mark":[%d,%d,%d]}`, c(), r.IntN(6)-1, r.IntN(6)-1)
	case 5:
		return fmt.Sprintf(`{"fill":%t}`, r.IntN(2) == 0)
	case 6:
		return `{"taught":true}`
	case 7:
		return `{"again":true}`
	case 8:
		return `{"ask":[1,2],"show":1}`
	case 9:
		return `{"lantern":true}`
	case 10:
		return `{"answer":[0,5,11],"to":1}`
	}
	return `{"what":1}`
}

// TestHostileRandom: random actions from both tablets and the tablet seats' moves in between. A refused action
// changes nothing; every state saves, loads to the same views, and passes the view check.
func TestHostileRandom(t *testing.T) {
	steps := 4000
	if testing.Short() {
		steps = 800
	}
	taken := 0
	for _, opts := range []string{linked4, linked3, tab4, tab3} {
		g := newRandom(t, opts, 7)
		r := kit.Rand(11, uint64(len(opts)))
		for range steps {
			if r.IntN(3) == 0 {
				think(g)
			}
			seat := r.IntN(g.Seats() + 1)
			a := junk(r, g)
			before, _ := g.Save()
			if err := g.ActFor(seat, json.RawMessage(a)); err != nil {
				if after, _ := g.Save(); string(after) != string(before) {
					t.Fatalf("%s by %d: refused (%v), yet the game changed", a, seat, err)
				}
				continue
			}
			taken++
			b, _ := g.Save()
			gg, err := load(b)
			if err != nil {
				t.Fatalf("%s: the save does not load: %v", a, err)
			}
			for s := range g.Seats() {
				x, _ := json.Marshal(g.ViewFor(s))
				y, _ := json.Marshal(gg.(kit.Seated).ViewFor(s))
				if string(x) != string(y) {
					t.Fatalf("a loaded save shows another view:\n%s\n%s", x, y)
				}
				if err := CheckView(x); err != nil {
					t.Fatalf("CheckView: %v\n%s", err, x)
				}
			}
		}
	}
	t.Logf("%d actions taken", taken)
}

// mutate changes one value of a save: a number, a list, a word or a cut.
func mutate(r *rand.Rand, b []byte) []byte {
	s := []byte(string(b))
	switch r.IntN(6) {
	case 0, 1:
		var idx []int
		for i, ch := range s {
			if ch >= '0' && ch <= '9' {
				idx = append(idx, i)
			}
		}
		if len(idx) > 0 {
			s[idx[r.IntN(len(idx))]] = byte('0' + r.IntN(10))
		}
	case 2:
		return []byte(strings.Replace(string(s), "true", "false", 1))
	case 3:
		i := r.IntN(len(s))
		return append(s[:i:i], s[min(len(s), i+1+r.IntN(8)):]...)
	case 4:
		return []byte(strings.Replace(string(s), "[", "[0,", 1+r.IntN(3)))
	case 5:
		i := r.IntN(len(s))
		s[i] = "{}[],:-0\"x"[r.IntN(10)]
	}
	return s
}

// TestHostileSaves: changed saves load or are refused, never panic, and a loaded one plays on by the rules.
func TestHostileSaves(t *testing.T) {
	n := 6000
	if testing.Short() {
		n = 1000
	}
	r := kit.Rand(3, 4)
	var saves [][]byte
	for _, opts := range []string{linked4, linked3, tab4, tab3} {
		g := newRandom(t, opts, 9)
		for i := 0; i < 60 && !g.over(); i++ {
			think(g)
			if i%4 == 0 {
				b, _ := g.Save()
				saves = append(saves, b)
			}
			if g.d.step == stepShow || (g.d.step == stepAsk && g.person(g.d.turn)) {
				// a person's move: the tablet seats' choice for that place
				p := g.d.turn
				if g.d.step == stepShow {
					e := g.Log[len(g.Log)-1]
					_ = g.show(e.To, g.heldOf(e)[0])
					continue
				}
				m := decide(g.knowFor(p), 2, r, nil)
				if m.guess != nil {
					_ = g.guess(p, m.guess)
				} else {
					_ = g.ask(p, m.ask, m.to, m.lantern)
				}
			}
		}
	}
	loaded := 0
	for i := range n {
		b := saves[i%len(saves)]
		for range 1 + r.IntN(3) {
			b = mutate(r, b)
		}
		gg, err := load(b)
		if err != nil {
			continue
		}
		loaded++
		g := gg.(*state)
		for s := range g.Seats() {
			x, _ := json.Marshal(g.ViewFor(s))
			if err := CheckView(x); err != nil {
				t.Fatalf("a loaded save gives a bad view: %v\n%s", err, b)
			}
		}
		for range 3 {
			think(g)
		}
		if err := g.valid(); err != nil {
			t.Fatalf("a loaded save plays into a bad state: %v", err)
		}
	}
	t.Logf("%d of %d changed saves loaded", loaded, n)
}

// FuzzLoad: any bytes load or are refused; what loads gives good views and saves to itself.
func FuzzLoad(f *testing.F) {
	for _, opts := range []string{linked4, tab3} {
		gg, _ := newGame(json.RawMessage(opts), kit.Rand(1, 1))
		g := gg.(*state)
		for range 5 {
			think(g)
		}
		b, _ := g.Save()
		f.Add(b)
	}
	f.Add([]byte(`{}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		gg, err := load(b)
		if err != nil {
			return
		}
		g := gg.(*state)
		for s := range g.Seats() {
			x, _ := json.Marshal(g.ViewFor(s))
			if err := CheckView(x); err != nil {
				t.Fatalf("bad view: %v", err)
			}
		}
		b2, _ := g.Save()
		if _, err := load(b2); err != nil {
			t.Fatalf("a loaded save does not load again: %v", err)
		}
		think(g) // the tablet seat's choice runs on what loaded; it must not panic
	})
}

// TestHostilePendingShow: a save may end with a lantern question whose card is still to pick only when a person
// in the game picks it. For a tablet seat the tablet picks at once, so such a save is refused.
func TestHostilePendingShow(t *testing.T) {
	withLast := func(g *state, e map[string]any) []byte {
		b, _ := g.Save()
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		log, _ := m["log"].([]any)
		m["log"] = append(log, e)
		out, _ := json.Marshal(m)
		return out
	}
	// two people: the first asks the second about two cards it holds; the show waits for that person
	g := fixed(t, linked4)
	if err := g.ask(0, []int{deckhand, cargo}, 2, true); err != nil {
		t.Fatal(err)
	}
	if e := g.Log[len(g.Log)-1]; e.Shown != -1 || g.d.step != stepShow {
		t.Fatalf("a person's show does not wait: shown %d, step %v", e.Shown, g.d.step)
	}
	b, _ := g.Save()
	if _, err := load(b); err != nil {
		t.Fatalf("a save that waits for a person's show is refused: %v", err)
	}
	// alone: the same question to a tablet seat, written into a save without its card
	g = fixed(t, tab4)
	pending := map[string]any{"by": 0, "ask": []int{stoker, engine}, "to": 1, "lantern": true, "count": 2, "shown": -1}
	if _, err := load(withLast(g, pending)); err == nil {
		t.Error("a save that waits for a tablet seat's show loads")
	}
	pending["shown"] = stoker
	if _, err := load(withLast(g, pending)); err != nil {
		t.Errorf("the same question with its card shown is refused: %v", err)
	}
}

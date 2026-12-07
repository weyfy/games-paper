package patience

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"gamespaper/kit"
)

func act(t *testing.T, g *state, s string) error {
	t.Helper()
	return g.Act(json.RawMessage(s))
}

func TestDeal(t *testing.T) {
	g0, err := newGame(json.RawMessage(`{"draw":3}`), kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	g := g0.(*state)
	if !valid(g.Deal) || len(g.Deal.Stock) != 24 || len(g.Deal.Tab[6]) != 7 || g.Deal.Down[6] != 6 {
		t.Fatalf("bad deal %+v", g.Deal)
	}
	if err := act(t, g, `{"draw":true}`); err != nil || len(g.Deal.Waste) != 3 || len(g.Deal.Stock) != 21 {
		t.Fatal("draw three failed", err)
	}
	for i := 0; i < 7; i++ {
		act(t, g, `{"draw":true}`)
	}
	if len(g.Deal.Stock) != 0 || len(g.Deal.Waste) != 24 {
		t.Fatal("stock not drawn out")
	}
	top := g.Deal.Waste[23]
	act(t, g, `{"draw":true}`)
	if len(g.Deal.Waste) != 0 || g.Deal.Stock[0] != top {
		t.Fatal("the waste did not turn back over in order")
	}
	if _, err := newGame(json.RawMessage(`{"draw":2}`), kit.Rand(1, 1)); err == nil {
		t.Fatal("draw two passed")
	}
}

// A small fixed position: every rule on known cards. Card numbers: spades 0-12, hearts 13-25, diamonds 26-38, clubs 39-51.
func fixed() *state {
	d := deal{Stock: []int{}, Waste: []int{}}
	for i := range d.Found {
		d.Found[i] = []int{}
	}
	used := map[int]bool{}
	put := func(i int, down int, cs ...int) {
		d.Tab[i] = cs
		d.Down[i] = down
		for _, c := range cs {
			used[c] = true
		}
	}
	put(0, 1, 5, 0)   // 6♠ face down, A♠ up
	put(1, 0, 12)     // K♠
	put(2, 0, 24, 10) // Q♥, J♠
	put(3, 0, 13)     // A♥
	put(4, 0, 36)     // J♦
	put(5, 0)         // empty
	put(6, 0, 51)     // K♣
	for c := 51; c >= 0; c-- {
		if !used[c] {
			d.Stock = append(d.Stock, c)
		}
	}
	return &state{Draw: 1, Deal: d, History: []deal{}}
}

func TestMoves(t *testing.T) {
	g := fixed()
	if !valid(g.Deal) {
		t.Fatal("fixed position not valid")
	}
	// The ace goes home by a tap; the six under it turns up.
	if err := act(t, g, `{"from":"t0"}`); err != nil || len(g.Deal.Found[0]) != 1 || g.Deal.Down[0] != 0 {
		t.Fatalf("ace not home: %v %+v", err, g.Deal)
	}
	// Q♥ cannot go on K♣ alone: it carries J♠ along (n=2) onto K♣ (black): fits.
	if act(t, g, `{"from":"t2","n":1,"to":"t6"}`) == nil {
		t.Fatal("J♠ on K♣ passed")
	}
	if err := act(t, g, `{"from":"t2","n":2,"to":"t6"}`); err != nil {
		t.Fatal(err)
	}
	// J♦ (red) on Q♥ (red): no.
	if act(t, g, `{"from":"t4","to":"t6"}`) == nil {
		t.Fatal("red on red passed")
	}
	// Only a king goes to an empty pile.
	if act(t, g, `{"from":"t4","to":"t5"}`) == nil {
		t.Fatal("a jack on an empty pile passed")
	}
	if err := act(t, g, `{"from":"t1","to":"t5"}`); err != nil {
		t.Fatal(err)
	}
	// A face-down card never moves; a tap on a king alone on its pile finds no new empty pile.
	if act(t, g, `{"from":"t5"}`) == nil {
		t.Fatal("a lone king moved to another empty pile")
	}
	if act(t, g, `{"from":"t0","n":2,"to":"t5"}`) == nil || act(t, g, `{"from":"x9","to":"t1"}`) == nil || act(t, g, `{"from":"t0","to":"s"}`) == nil {
		t.Fatal("a bad move passed")
	}
	// Undo goes back step by step to the start.
	for len(g.History) > 0 {
		if err := act(t, g, `{"undo":true}`); err != nil {
			t.Fatal(err)
		}
	}
	if g.Deal.Down[0] != 1 || len(g.Deal.Tab[2]) != 2 {
		t.Fatal("undo did not restore the start")
	}
	if act(t, g, `{"undo":true}`) == nil {
		t.Fatal("undo past the start passed")
	}
}

func TestWin(t *testing.T) {
	d := deal{Stock: []int{}, Waste: []int{}}
	for s := range d.Found {
		d.Found[s] = []int{}
		for r := 0; r < 12; r++ {
			d.Found[s] = append(d.Found[s], s*13+r)
		}
	}
	d.Tab[0], d.Tab[1], d.Tab[2] = []int{12, 25}, []int{38}, []int{51} // K♠ with K♥ on it: not a legal pile
	if valid(d) {
		t.Fatal("king on king is valid")
	}
	d.Tab[0], d.Tab[3] = []int{12}, []int{25}
	g := &state{Draw: 1, Deal: d, History: []deal{}}
	if !valid(d) || !g.View().(view).CanEnd {
		t.Fatal("finish not offered")
	}
	if err := act(t, g, `{"finish":true}`); err != nil {
		t.Fatal(err)
	}
	if v := g.View().(view); !v.Won || !strings.HasPrefix(v.Status, "Won") {
		t.Fatalf("not won: %+v", v)
	}
}

func TestSaveAndHostileFiles(t *testing.T) {
	g0, _ := newGame(json.RawMessage(`{}`), kit.Rand(4, 4))
	g := g0.(*state)
	act(t, g, `{"draw":true}`)
	data, _ := g.Save()
	h, err := load(data)
	if err != nil || len(h.(*state).History) != 1 {
		t.Fatal(err)
	}
	good := string(data)
	for k, b := range []string{
		strings.Replace(good, `"draw":1`, `"draw":2`, 1),
		strings.Replace(good, `"stock":[`, `"stock":[0,`, 1),                         // a card twice
		strings.Replace(good, `"down":[0,1,2,3,4,5,6]`, `"down":[1,1,2,3,4,5,6]`, 1), // a pile with no card up
		strings.Replace(good, `"down":[0,1,2,3,4,5,6]`, `"down":[0,1,2,3,4,5,-1]`, 1),
		strings.Replace(good, `"found":[[]`, `"found":[[5]`, 1),
		`{"draw":1,"moves":0,"deal":{},"history":[]}`,
		`[]`,
	} {
		if k < 5 && b == good {
			t.Fatalf("case %d did not change the file", k)
		}
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("hostile file %d loaded", k)
		}
	}
}

// Random play never breaks the rules or loses a card.
func TestRandomPlayKeepsRules(t *testing.T) {
	for seed := uint64(1); seed <= 30; seed++ {
		g0, _ := newGame(json.RawMessage(`{"draw":3}`), kit.Rand(seed, 9))
		g := g0.(*state)
		rnd := kit.Rand(seed, 7)
		places := []string{"w", "f0", "f1", "f2", "f3", "t0", "t1", "t2", "t3", "t4", "t5", "t6"}
		for i := 0; i < 400; i++ {
			switch rnd.IntN(4) {
			case 0:
				act(t, g, `{"draw":true}`)
			case 1:
				act(t, g, `{"from":"`+places[rnd.IntN(len(places))]+`","n":`+string(rune('1'+rnd.IntN(3)))+`}`)
			case 2:
				act(t, g, `{"finish":true}`)
			default:
				if rnd.IntN(10) == 0 {
					act(t, g, `{"undo":true}`)
				}
			}
			if !valid(g.Deal) {
				t.Fatalf("seed %d step %d: broken deal %+v", seed, i, g.Deal)
			}
		}
	}
}

// Following the hints only makes legal moves, and the targets list matches what a move accepts.
func TestHintsAndTargets(t *testing.T) {
	for seed := uint64(1); seed <= 20; seed++ {
		g0, _ := newGame(json.RawMessage(`{"draw":1}`), kit.Rand(seed, 9))
		g := g0.(*state)
		for k := 0; k < 300; k++ {
			v := g.View().(view)
			for key, tos := range v.Targets {
				var from string
				var n int
				fmt.Sscanf(strings.Replace(key, ":", " ", 1), "%s %d", &from, &n)
				for _, to := range tos {
					c := clone(g.Deal)
					if err := g.move(from, n, to); err != nil {
						t.Fatalf("seed %d: target %s -> %s refused: %v", seed, key, to, err)
					}
					g.Deal = c
					g.History = g.History[:len(g.History)-1]
					g.Moves--
				}
			}
			if err := act(t, g, `{"hint":true}`); err != nil {
				break // no move helps: the deal is stuck or won
			}
			h := g.View().(view).Hint
			if h == nil {
				t.Fatal("a hint without a move")
			}
			var err error
			if h.From == "s" {
				err = act(t, g, `{"draw":true}`)
			} else {
				err = g.move(h.From, h.N, h.To)
			}
			if err != nil {
				t.Fatalf("seed %d: hint %+v refused: %v", seed, *h, err)
			}
			if g.won() {
				break
			}
		}
		if g.Hints == 0 {
			t.Fatalf("seed %d: no hint counted", seed)
		}
	}
}

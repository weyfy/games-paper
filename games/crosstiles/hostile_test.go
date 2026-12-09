package crosstiles

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// playSome: a game in mode after n turns of the tablet seat's level-2 moves for both seats, with tiles put
// for the seat on turn when put is set.
func playSome(t testing.TB, opts string, seed uint64, n int, putSome bool) *state {
	t.Helper()
	g := mk(t, opts, seed)
	rnd := rand.New(rand.NewPCG(seed, 1))
	for i := 0; i < n && !g.Over; i++ {
		g.apply(g.Turn, choose(g.knowFor(g.Turn), 2, rnd))
	}
	if putSome && !g.Over {
		s := g.Turn
		if g.Mode == cards.Same {
			g.Cover = false
		}
		dec := choose(g.knowFor(s), 1, rnd)
		for _, p := range dec.Lay[:len(dec.Lay)/2] {
			for j, x := range g.Racks[s] {
				want := int(p.L)
				if p.Blank {
					want = blankTile
				}
				if x == want && !slices.ContainsFunc(g.Pend[s], func(q pend) bool { return q.Tile == j }) {
					g.Pend[s] = append(g.Pend[s], pend{Tile: j, Sq: p.Sq, L: int(p.L)})
					break
				}
			}
		}
	}
	return g
}

func saveMap(t testing.TB, g *state) map[string]any {
	t.Helper()
	b, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// A save goes through load unchanged, in every mode, mid-game and at the end.
func TestSaveRoundTrip(t *testing.T) {
	for i, opts := range []string{`{"mode":"tablet","level":3,"lang":"de"}`, `{"mode":"same","lang":"en","short":true}`,
		`{"mode":"linked","level":1,"lang":"en"}`} {
		for _, n := range []int{0, 1, 7, 400} {
			g := playSome(t, opts, uint64(10*i+n), n, n == 7)
			b, _ := g.Save()
			h, err := load(b)
			if err != nil {
				t.Fatalf("%s after %d turns: %v", opts, n, err)
			}
			b2, _ := h.Save()
			if !bytes.Equal(b, b2) || !bytes.Equal([]byte(js(g.ViewFor(0))), []byte(js(h.(*state).ViewFor(0)))) {
				t.Fatalf("%s after %d turns: the save changed in load", opts, n)
			}
		}
	}
}

func js(x any) string {
	b, err := json.Marshal(x)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// Hostile saves: each is refused, and load says why when the reason is one a person can act on.
func TestHostileSave(t *testing.T) {
	base := func() map[string]any {
		return saveMap(t, playSome(t, `{"mode":"tablet","level":2,"lang":"en"}`, 4, 6, true))
	}
	board := func(m map[string]any) []any { return m["board"].([]any) }
	firstEmpty := func(m map[string]any) int {
		for i, x := range board(m) {
			if x.(float64) == 0 && i != centre {
				return i
			}
		}
		return -1
	}
	firstTile := func(m map[string]any) int {
		for i, x := range board(m) {
			if x.(float64) != 0 {
				return i
			}
		}
		return -1
	}
	rack0 := func(m map[string]any) []any { return m["racks"].([]any)[0].([]any) }
	cases := []struct {
		name string
		edit func(m map[string]any)
		why  string
	}{
		{"a rack letter outside the set", func(m map[string]any) { rack0(m)[0] = 26 }, ""},
		{"a rack tile below the blank", func(m map[string]any) { rack0(m)[0] = -2 }, ""},
		{"a board letter outside the set", func(m map[string]any) { board(m)[firstTile(m)] = 40 }, ""},
		{"a board blank outside the set", func(m map[string]any) { board(m)[firstTile(m)] = -27 }, ""},
		{"a bag letter outside the set", func(m map[string]any) { bag := m["bag"].([]any); bag[0] = 99 }, ""},
		{"500 tiles in the bag", func(m map[string]any) {
			bag := []any{}
			for range 500 {
				bag = append(bag, 4)
			}
			m["bag"] = bag
		}, ""},
		{"one tile more in the bag", func(m map[string]any) { m["bag"] = append(m["bag"].([]any), 4) }, ""},
		{"one tile less in the bag", func(m map[string]any) { m["bag"] = m["bag"].([]any)[1:] }, ""},
		{"a blank more", func(m map[string]any) {
			m["bag"].([]any)[0] = -1
			m["bag"].([]any)[1] = -1
			m["bag"].([]any)[2] = -1
			m["bag"].([]any)[3] = -1
		}, ""},
		{"a rack of nine tiles", func(m map[string]any) {
			r := m["racks"].([]any)
			r[0] = append(rack0(m), m["bag"].([]any)[0])
			m["bag"] = m["bag"].([]any)[1:]
		}, ""},
		{"a short rack while the bag holds tiles", func(m map[string]any) {
			r := m["racks"].([]any)
			m["bag"] = append(m["bag"].([]any), rack0(m)[0])
			r[0] = rack0(m)[1:]
			m["pend"] = []any{[]any{}, []any{}}
		}, ""},
		{"a board of 15 by 15", func(m map[string]any) {
			b := make([]any, 225)
			for i := range b {
				b[i] = 0
			}
			m["board"] = b
		}, ""},
		{"a board one square short", func(m map[string]any) { m["board"] = board(m)[:N-1] }, ""},
		{"a board one square long", func(m map[string]any) { m["board"] = append(board(m), 0) }, ""},
		{"a board of text", func(m map[string]any) { m["board"] = "tone" }, ""},
		{"two tiles apart from the rest", func(m map[string]any) {
			b := board(m)
			bag := m["bag"].([]any)
			b[0], b[1] = bag[0].(float64)+1, bag[1].(float64)+1
			m["bag"] = bag[2:]
		}, ""},
		{"a board word not in the list, joined to the rest", func(m map[string]any) {
			// A tile of the bag moves to a free square beside a board tile where its run is no word of the list.
			var g state
			b, _ := json.Marshal(m)
			json.Unmarshal(b, &g)
			for i, t := range g.Bag {
				for sq := 0; sq < N; sq++ {
					if !g.Board.filled(sq) {
						continue
					}
					for _, n := range []int{inLine(sq, 0, 1), inLine(sq, 1, 1), inLine(sq, 0, -1), inLine(sq, 1, -1)} {
						if n < 0 || g.Board.filled(n) || t == blankTile {
							continue
						}
						h := g
						h.Board[n] = t + 1
						if err := h.boardOK(); err != nil && err.Error() != errSave.Error() {
							m["board"] = h.Board[:]
							m["bag"] = append(slices.Clone(g.Bag[:i]), g.Bag[i+1:]...)
							return
						}
					}
				}
			}
			panic("no such tile")
		}, "bad save: a word on the board is not in the word list"},
		{"the board misses the middle", func(m map[string]any) {
			b := board(m)
			b[centre] = 0
		}, ""},
		{"a tile put on a taken square", func(m map[string]any) {
			p := m["pend"].([]any)[num(m["turn"])].([]any)
			p[0].(map[string]any)["sq"] = float64(firstTile(m))
		}, ""},
		{"a tile put by the seat not on turn", func(m map[string]any) {
			ps := m["pend"].([]any)
			tn := int(m["turn"].(float64))
			ps[1-tn], ps[tn] = ps[tn], []any{}
		}, ""},
		{"a tile put twice", func(m map[string]any) {
			p := m["pend"].([]any)[num(m["turn"])].([]any)
			q := map[string]any{"tile": p[0].(map[string]any)["tile"], "sq": float64(firstEmpty(m)), "l": p[0].(map[string]any)["l"]}
			m["pend"].([]any)[num(m["turn"])] = append(p, q)
		}, ""},
		{"a tile put with another letter", func(m map[string]any) {
			p := m["pend"].([]any)[num(m["turn"])].([]any)
			x := p[0].(map[string]any)
			tn := int(m["turn"].(float64))
			if m["racks"].([]any)[tn].([]any)[int(x["tile"].(float64))].(float64) != -1 {
				x["l"] = float64((int(x["l"].(float64)) + 1) % 26)
			} else {
				x["l"] = float64(40)
			}
		}, ""},
		{"a level of 9", func(m map[string]any) { m["level"] = 9 }, ""},
		{"a mode of three", func(m map[string]any) { m["mode"] = "three" }, ""},
		{"a language of French", func(m map[string]any) { m["lang"] = "fr" }, ""},
		{"a turn of 2", func(m map[string]any) { m["turn"] = 2 }, ""},
		{"idle turns past the end", func(m map[string]any) { m["idle"] = R.Passes + 1 }, ""},
		{"last turns while the bag holds tiles", func(m map[string]any) { m["final"] = 2 }, ""},
		{"a score past the bound", func(m map[string]any) { m["scores"] = []any{9999, 0} }, ""},
		{"four idle turns, not over", func(m map[string]any) { m["idle"] = R.Passes }, ""},
		{"a score below zero before the end", func(m map[string]any) { m["scores"] = []any{-5, 0} }, ""},
		{"scores below the points of the tiles on the board", func(m map[string]any) { m["scores"] = []any{0, 1} }, ""},
		{"a winner while not over", func(m map[string]any) { m["winner"] = 0 }, ""},
		{"the cover with two tablets", func(m map[string]any) { m["cover"] = true }, ""},
		{"a line with a word of signs", func(m map[string]any) {
			m["lines"] = []any{map[string]any{"seat": 0, "kind": "lay", "words": []any{"a<b"}, "points": []any{3}, "tiles": 1, "many": 0, "cross": 0, "total": 3, "sqs": []any{1}}}
		}, ""},
		{"a line of another kind", func(m map[string]any) {
			m["lines"] = []any{map[string]any{"seat": 0, "kind": "steal", "words": []any{}, "points": []any{}, "tiles": 0, "many": 0, "cross": 0, "total": 0}}
		}, ""},
		{"an unknown field", func(m map[string]any) { m["cheat"] = true }, ""},
		{"a huge text", func(m map[string]any) { m["lang"] = strings.Repeat("de", 1<<20) }, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := base()
			c.edit(m)
			b, _ := json.Marshal(m)
			_, err := load(b)
			if err == nil {
				t.Fatal("the save loads")
			}
			if c.why != "" && !strings.Contains(err.Error(), c.why) {
				t.Fatalf("error %v, want %q", err, c.why)
			}
		})
	}
	if _, err := load([]byte(js(base()))); err != nil {
		t.Fatalf("the base save: %v", err)
	}
}

// Hostile views from the room: each is refused by CheckView; the real views of a linked game pass.
func TestCheckView(t *testing.T) {
	g := playSome(t, `{"mode":"linked","level":1,"lang":"de"}`, 9, 5, true)
	for s := 0; s < 2; s++ {
		if err := CheckView(json.RawMessage(js(g.ViewFor(s)))); err != nil {
			t.Fatalf("seat %d: %v", s, err)
		}
	}
	vm := func() map[string]any {
		var m map[string]any
		json.Unmarshal([]byte(js(g.ViewFor(g.Turn))), &m)
		return m
	}
	for name, edit := range map[string]func(m map[string]any){
		"a board of 15":        func(m map[string]any) { m["board"] = make([]int, 225) },
		"a letter outside":     func(m map[string]any) { m["board"].([]any)[0] = 77 },
		"a rack of nine":       func(m map[string]any) { m["rack"] = []int{1, 1, 1, 1, 1, 1, 1, 1, 1} },
		"other values":         func(m map[string]any) { m["values"].([]any)[0] = 9 },
		"another pattern":      func(m map[string]any) { m["squares"].([]any)[0] = 2 },
		"a cover":              func(m map[string]any) { m["cover"] = true },
		"a check word of text": func(m map[string]any) { m["check"] = map[string]any{"words": []any{"<b>"}, "points": []any{1}} },
		"the mode same":        func(m map[string]any) { m["mode"] = "same" },
		"a bag past the set":   func(m map[string]any) { m["bag"] = 300 },
		"another seat's eyes":  func(m map[string]any) { m["you"] = 1 - num(m["seat"]) },
	} {
		m := vm()
		edit(m)
		if CheckView(json.RawMessage(js(m))) == nil {
			t.Errorf("%s: the view passes", name)
		}
	}
}

func num(x any) int { f, _ := x.(float64); return int(f) }

// Hostile actions from the other tablet: each is refused and changes nothing.
func TestHostileActions(t *testing.T) {
	// A game a few moves in with a blank still in the bag (the blank test below trades it onto the rack).
	var g *state
	for seed := uint64(21); g == nil || !slices.Contains(g.Bag, blankTile); seed++ {
		g = playSome(t, `{"mode":"linked","level":1,"lang":"en"}`, seed, 4, false)
	}
	s := g.Turn
	empty, taken := -1, -1
	for sq := 0; sq < N; sq++ {
		if g.Board.filled(sq) && taken < 0 {
			taken = sq
		}
		if !g.Board.filled(sq) && empty < 0 {
			empty = sq
		}
	}
	// A corner whose block of three by three squares is free: tiles put there touch nothing. The games are dealt
	// by chance, and four moves can reach one corner, never all four.
	far, diag, side := -1, -1, -1
	for _, c := range [][2]int{{0, 0}, {0, 12}, {12, 0}, {12, 12}} {
		dr, dc := 1-c[0]/6, 1-c[1]/6
		free := true
		for i := range 3 {
			for j := range 3 {
				free = free && !g.Board.filled(at(c[0]+i*dr, c[1]+j*dc))
			}
		}
		if free {
			far, diag, side = at(c[0], c[1]), at(c[0]+dr, c[1]+dc), at(c[0], c[1]+dc)
			break
		}
	}
	if far < 0 {
		t.Fatal("no free corner after four moves")
	}
	acts := []struct {
		seat int
		js   string
		want string
	}{
		{s, putA(R.Rack, empty), "That tile is not on your rack."},
		{s, putA(0, taken), "That square is taken."},
		{s, putA(0, 9999), "There is no such square."},
		{s, putL(0, empty, "ß"), ""}, // a blank's letter outside the alphabet, or a letter on a letter tile
		{s, putL(0, empty, strings.Repeat("a", 2<<20)), ""},
		{1 - s, putA(0, empty), "Wait for your turn."},
		{1 - s, `{"lay":true}`, "Wait for your turn."},
		{1 - s, `{"pass":true}`, "Wait for your turn."},
		{1 - s, `{"swap":[0]}`, "Wait for your turn."},
		{s, `{"swap":[0,0]}`, "Choose tiles of your rack, each once."},
		{2, `{"pass":true}`, ""},
		{-1, `{"pass":true}`, ""},
		{s, `{"put":{"tile":0,"sq":0},"lay":true}`, "unknown action"},
		{s, `{"put":{"tile":"a","sq":0}}`, "unknown action"},
		{s, `{"lay":true,"pass":false,"x":1}`, "unknown action"},
		{s, strings.Repeat(" ", 2<<20) + `{"pass":true}`, ""},
	}
	before, _ := g.Save()
	for _, a := range acts {
		err := g.ActFor(a.seat, json.RawMessage(a.js))
		if err == nil {
			t.Fatalf("seat %d %.60s: taken", a.seat, a.js)
		}
		if a.want != "" && err.Error() != a.want {
			t.Fatalf("seat %d %.60s: %v, want %q", a.seat, a.js, err, a.want)
		}
		if after, _ := g.Save(); !bytes.Equal(before, after) {
			t.Fatalf("seat %d %.60s: the refused action changed the game", a.seat, a.js)
		}
	}
	// A blank's letter outside the alphabet: a blank on the rack of the seat on turn (traded with a letter of the
	// bag), then letters it can not stand for.
	h, _ := load(before)
	gb := h.(*state)
	if i := slices.Index(gb.Bag, blankTile); i >= 0 && gb.Racks[s][0] != blankTile {
		gb.Bag[i], gb.Racks[s][0] = gb.Racks[s][0], blankTile
	} else if j := slices.Index(gb.Racks[1-s], blankTile); j >= 0 && gb.Racks[s][0] != blankTile {
		gb.Racks[1-s][j], gb.Racks[s][0] = gb.Racks[s][0], blankTile
	} else if gb.Racks[s][0] != blankTile {
		t.Fatal("no blank in the bag or on a rack")
	}
	bb, _ := gb.Save()
	for _, l := range []string{"ß", "é", "1", "", "ab", "A", strings.Repeat("z", 1<<16), "\u0000"} {
		if err := gb.ActFor(s, json.RawMessage(putL(0, empty, l))); err == nil || err.Error() != "Choose a letter of the alphabet for the blank." {
			t.Fatalf("blank as %.20q: %v", l, err)
		}
		if after, _ := gb.Save(); !bytes.Equal(bb, after) {
			t.Fatalf("blank as %.20q: the refused action changed the game", l)
		}
	}
	// Tiles not in one line, a move that touches nothing: put, then refused at Lay; nothing laid, the turn stays.
	plain := []int{}
	for i, x := range g.Racks[s] {
		if x != blankTile {
			plain = append(plain, i)
		}
	}
	if len(plain) < 2 {
		t.Skip("fewer than two letter tiles")
	}
	for _, ps := range [][]string{
		{putA(plain[0], far), putA(plain[1], diag)},
		{putA(plain[0], far), putA(plain[1], side)},
	} {
		h, _ := load(before)
		g := h.(*state)
		for _, x := range ps {
			if err := g.ActFor(s, json.RawMessage(x)); err != nil {
				t.Fatal(err)
			}
		}
		bd, scores, turns := g.Board, g.Scores, g.Turns
		if err := g.ActFor(s, json.RawMessage(`{"lay":true}`)); err == nil || g.Turn != s || g.Turns != turns ||
			g.Board != bd || g.Scores != scores || len(g.Pend[s]) != 2 {
			t.Fatalf("%v: laid (%v)", ps, err)
		}
	}
	// A word not in the list, on the first move: refused with the line that says so; the tiles stay put, the turn
	// stays, nothing counts.
	f := mk(t, `{"mode":"linked","level":1,"lang":"en"}`, 77)
	fs := f.Turn
	d := dictFor("en")
	found := false
	for i, a := range f.Racks[fs] {
		for j, b := range f.Racks[fs] {
			if found || i == j || a == blankTile || b == blankTile || d.has([]uint8{uint8(a), uint8(b)}) {
				continue
			}
			found = true
			for _, x := range []string{putA(i, centre), putA(j, centre+1)} {
				if err := f.ActFor(fs, json.RawMessage(x)); err != nil {
					t.Fatal(err)
				}
			}
			err := f.ActFor(fs, json.RawMessage(`{"lay":true}`))
			if err == nil || !strings.Contains(err.Error(), "is not in the word list") || f.Turn != fs || f.Turns != 0 ||
				f.Scores != [2]int{} || f.Board != (board{}) || len(f.Pend[fs]) != 2 {
				t.Fatalf("a word not in the list: %v", err)
			}
		}
	}
	if !found {
		t.Fatal("no pair of tiles makes a word not in the list")
	}
}

// The secret: a seat's view is the same, byte for byte, whatever the other rack and the order of the bag. The
// hidden tiles of many random games are dealt again between the other rack and the bag, and every view of the
// seat compared (in all three modes; on one tablet for two the view under the cover hides both racks).
func TestSecrecy(t *testing.T) {
	n := 0
	for i := 0; i < 60; i++ {
		mode := []string{"linked", "tablet", "same"}[i%3]
		lang := []string{"de", "en"}[i%2]
		g := playSome(t, fmt.Sprintf(`{"mode":%q,"level":1,"lang":%q,"short":%v}`, mode, lang, i%4 == 0), uint64(i), i%25, i%2 == 0)
		r := rand.New(rand.NewPCG(uint64(i), 99))
		for seat := 0; seat < 2; seat++ {
			eyes := g.eyes(seat)
			if mode == "tablet" && seat == 1 {
				continue // the tablet seat has no screen
			}
			want := js(g.ViewFor(seat))
			other := 1 - eyes
			if len(g.Pend[other]) > 0 {
				continue
			}
			for k := 0; k < 5; k++ {
				h := *g
				h.Racks = [2][]int{slices.Clone(g.Racks[0]), slices.Clone(g.Racks[1])}
				hidden := append(slices.Clone(h.Racks[other]), h.Bag...)
				r.Shuffle(len(hidden), func(a, b int) { hidden[a], hidden[b] = hidden[b], hidden[a] })
				h.Racks[other] = hidden[:len(g.Racks[other])]
				h.Bag = hidden[len(g.Racks[other]):]
				if got := js(h.ViewFor(seat)); got != want {
					t.Fatalf("game %d seat %d: the view changes with the hidden tiles", i, seat)
				}
				n++
			}
		}
		// Under the cover (one tablet for two) the view holds no rack at all.
		if mode == "same" && !g.Over {
			g.Cover = true
			v := g.ViewFor(0).(view)
			if len(v.Rack) != 0 || len(v.Pend) != 0 || v.Check != nil {
				t.Fatalf("game %d: a rack under the cover", i)
			}
		}
	}
	if n < 300 {
		t.Fatalf("only %d views compared", n)
	}
}

// The tablet seat decides from what it may know: its rack, the board and the number of tiles in the bag.
func TestTabletKnowsOnlyItsOwn(t *testing.T) {
	for i := 0; i < 30; i++ {
		g := playSome(t, `{"mode":"tablet","level":3,"lang":"en"}`, uint64(i), i%20, false)
		if g.Over {
			continue
		}
		k := g.knowFor(1)
		h := *g
		h.Racks = [2][]int{slices.Clone(g.Racks[0]), slices.Clone(g.Racks[1])}
		hidden := append(slices.Clone(h.Racks[0]), h.Bag...)
		slices.Reverse(hidden)
		h.Racks[0], h.Bag = hidden[:len(g.Racks[0])], hidden[len(g.Racks[0]):]
		if js(k) != js(h.knowFor(1)) {
			t.Fatal("know changes with the other rack")
		}
		a := choose(k, 3, rand.New(rand.NewPCG(1, 1)))
		b := choose(h.knowFor(1), 3, rand.New(rand.NewPCG(1, 1)))
		if js(a) != js(b) {
			t.Fatal("the decision changes with the other rack")
		}
	}
}

// The word list loads only when a game in its language starts: a fresh process holds no tree; an English game
// loads English only; the memory it takes is logged (the limit: 64 MB more with the game open).
// Before each reading the child hands freed memory back to the system: without that the reading holds
// what the collector has not yet returned, and on a busy machine that was 78 MB once.
func TestLazyLoad(t *testing.T) {
	if os.Getenv("CROSSTILES_CHILD") == "1" {
		t.Skip("in the child")
	}
	out, err := exec.Command(os.Args[0], "-test.run=^TestLazyChild$", "-test.v").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "--- PASS: TestLazyChild") {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, l := range strings.Split(string(out), "\n") {
		if strings.Contains(l, "lazy:") {
			t.Log(strings.TrimSpace(l))
		}
	}
}

func rss() int {
	b, _ := os.ReadFile("/proc/self/status")
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "VmRSS:") {
			n, _ := strconv.Atoi(strings.Fields(l)[1])
			return n * 1024
		}
	}
	return 0
}

func TestLazyChild(t *testing.T) {
	if os.Getenv("CROSSTILES_CHILD") != "1" && !strings.Contains(strings.Join(os.Args, " "), "TestLazyChild") {
		t.Skip("runs in a child process of TestLazyLoad")
	}
	if loaded("de") || loaded("en") {
		t.Fatal("a list is loaded before any game")
	}
	debug.FreeOSMemory()
	r0 := rss()
	start := time.Now()
	g, err := Def().New(json.RawMessage(`{"mode":"tablet","level":3,"lang":"en"}`), kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	en := time.Since(start)
	if !loaded("en") || loaded("de") {
		t.Fatal("an English game loads more than English")
	}
	debug.FreeOSMemory()
	r1 := rss()
	start = time.Now()
	g2, _ := Def().New(json.RawMessage(`{"mode":"tablet","level":3,"lang":"de"}`), kit.Rand(1, 1))
	de := time.Since(start)
	// One hard move in German: the search's own memory too.
	h := g2.(*state)
	h.Turn = 1
	choose(h.knowFor(1), 3, rand.New(rand.NewPCG(1, 2)))
	debug.FreeOSMemory()
	r2 := rss()
	t.Logf("lazy: start %d MB; English game +%.1f MB in %v; German game and a hard move +%.1f MB in %v; both %.1f MB more",
		r0>>20, float64(r1-r0)/(1<<20), en.Round(time.Millisecond), float64(r2-r1)/(1<<20), de.Round(time.Millisecond), float64(r2-r0)/(1<<20))
	if r2-r0 > 64<<20 {
		t.Fatalf("%d MB more", (r2-r0)>>20)
	}
	_ = g
}

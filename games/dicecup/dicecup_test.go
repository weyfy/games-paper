package dicecup

import (
	"bytes"
	"encoding/json"
	"math"
	"strings"
	"testing"

	"gamespaper/kit"
)

func mk(t *testing.T, opts string) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(1, 2))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

func do(t *testing.T, g *state, a string) {
	t.Helper()
	if err := g.Act(json.RawMessage(a)); err != nil {
		t.Fatalf("%s: %v", a, err)
	}
}

func TestThrowHoldCount(t *testing.T) {
	g := mk(t, `{}`)
	if len(g.Dice) != 2 || g.Dice[0] != 0 {
		t.Fatalf("a new cup: %v", g.Dice)
	}
	if err := g.Act(json.RawMessage(`{"hold":0}`)); err == nil {
		t.Error("held an empty die")
	}
	do(t, g, `{"count":4}`)
	do(t, g, `{"throw":true}`)
	if len(g.Dice) != 4 || len(g.Last) != 1 || g.Throws != 1 {
		t.Fatalf("after a throw: %v, last %v", g.Dice, g.Last)
	}
	for _, x := range g.Dice {
		if x < 1 || x > 6 {
			t.Fatalf("a face %d", x)
		}
	}
	v := g.View().(view)
	if v.Sum != g.Dice[0]+g.Dice[1]+g.Dice[2]+g.Dice[3] || v.Last[0].Sum != v.Sum {
		t.Errorf("sum %d of %v", v.Sum, g.Dice)
	}
	// A held die stays through many throws; the others change now and then.
	do(t, g, `{"hold":2}`)
	kept, changed := g.Dice[2], false
	for range 50 {
		before := append([]int{}, g.Dice...)
		do(t, g, `{"throw":true}`)
		if g.Dice[2] != kept {
			t.Fatal("a held die changed")
		}
		changed = changed || g.Dice[0] != before[0]
	}
	if !changed {
		t.Error("the free dice never changed")
	}
	do(t, g, `{"hold":2}`)
	if g.Held[2] {
		t.Error("a second tap does not let the die go")
	}
	// All held: one tap lets them go and throws them all.
	for i := range 4 {
		do(t, g, `{"hold":`+string(rune('0'+i))+`}`)
	}
	do(t, g, `{"throw":true}`)
	for _, h := range g.Held {
		if h {
			t.Fatal("all held, thrown: a die is still held")
		}
	}
	// Five throws stay in the list, the newest first.
	if len(g.Last) != keep || !equal(g.Last[0], g.Dice) {
		t.Errorf("the list: %v", g.Last)
	}
	// Fewer dice keep the first faces and holds; more add empty dice.
	do(t, g, `{"hold":0}`)
	first := g.Dice[0]
	do(t, g, `{"count":1}`)
	do(t, g, `{"count":6}`)
	if g.Dice[0] != first || !g.Held[0] || g.Dice[5] != 0 || g.Held[5] {
		t.Errorf("after 1 then 6 dice: %v %v", g.Dice, g.Held)
	}
	for _, a := range []string{`{"count":0}`, `{"count":7}`, `{"hold":6}`, `{"hold":-1}`, `{"hold":5}`, `{}`, `{"throw":false}`,
		`{"throw":true,"hold":0}`, `{"roll":true}`, `[]`, `{"count":"` + strings.Repeat("9", kit.MaxSave) + `"}`} {
		before, _ := g.Save()
		if err := g.Act(json.RawMessage(a)); err == nil {
			t.Errorf("%.40s: taken", a)
		}
		if after, _ := g.Save(); !bytes.Equal(before, after) {
			t.Errorf("%.40s: refused, but changed the cup", a)
		}
	}
	for _, o := range []string{`{"dice":0}`, `{"dice":7}`, `{"size":3}`} {
		if _, err := newGame(json.RawMessage(o), kit.Rand(1, 1)); err == nil {
			t.Errorf("a new cup with %s", o)
		}
	}
}

func equal(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Each face comes about 1 time in 6: 60 000 throws of six dice, every face within 2 % of a sixth, and a
// chi-square test over the six faces (5 degrees of freedom: 20.5 is the 0.1 % bound).
func TestFair(t *testing.T) {
	g := mk(t, `{"dice":6}`)
	g.rnd = kit.Rand(77, 78)
	var count [7]float64
	const n = 60000
	for range n {
		g.throw()
		for _, x := range g.Dice {
			count[x]++
		}
	}
	all := float64(n * 6)
	chi := 0.0
	for f := 1; f <= 6; f++ {
		share := count[f] / all
		if math.Abs(share-1.0/6) > 0.02/6 {
			t.Errorf("face %d comes %.4f of the time; want 1/6", f, share)
		}
		d := count[f] - all/6
		chi += d * d / (all / 6)
	}
	if chi > 20.5 {
		t.Errorf("chi-square %.1f over the six faces", chi)
	}
	t.Logf("faces 1 to 6: %v, chi-square %.2f", count[1:], chi)
}

// Nothing runs while nobody taps: the cup has no Think, so the helper starts no work for it.
func TestNothingRuns(t *testing.T) {
	var g kit.Game = mk(t, `{}`)
	if _, ok := g.(kit.Thinker); ok {
		t.Error("the cup thinks on its own")
	}
	if _, ok := g.(kit.Ender); ok {
		t.Error("the cup has an end")
	}
}

func TestSaveLoad(t *testing.T) {
	g := mk(t, `{"dice":3}`)
	do(t, g, `{"throw":true}`)
	do(t, g, `{"hold":1}`)
	data, _ := g.Save()
	h, err := load(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := h.Save()
	if !bytes.Equal(data, again) {
		t.Fatal("a loaded cup differs")
	}
	if err := h.Act(json.RawMessage(`{"throw":true}`)); err != nil {
		t.Fatal(err)
	}
	for name, raw := range map[string]string{
		"no dice":   `{"dice":[],"held":[],"last":[],"throws":0}`,
		"7 dice":    `{"dice":[1,1,1,1,1,1,1],"held":[false,false,false,false,false,false,false],"last":[],"throws":0}`,
		"face 7":    `{"dice":[7],"held":[false],"last":[],"throws":0}`,
		"face -1":   `{"dice":[-1],"held":[false],"last":[],"throws":0}`,
		"held 0":    `{"dice":[0],"held":[true],"last":[],"throws":0}`,
		"held long": `{"dice":[1],"held":[false,true],"last":[],"throws":0}`,
		"last 6":    `{"dice":[1],"held":[false],"last":[[1],[1],[1],[1],[1],[1]],"throws":0}`,
		"last 0":    `{"dice":[1],"held":[false],"last":[[0]],"throws":0}`,
		"last none": `{"dice":[1],"held":[false],"last":[[]],"throws":0}`,
		"no last":   `{"dice":[1],"held":[false],"throws":0}`,
		"throws -1": `{"dice":[1],"held":[false],"last":[],"throws":-1}`,
		"unknown":   `{"dice":[1],"held":[false],"last":[],"throws":0,"x":1}`,
		"trailing":  `{"dice":[1],"held":[false],"last":[],"throws":0}{}`,
		"text":      `{"dice":["1"],"held":[false],"last":[],"throws":0}`,
		"null":      `null`, "empty": ``, "huge": `{"dice":[` + strings.Repeat("1,", kit.MaxSave) + `1]}`,
	} {
		if _, err := load([]byte(raw)); err == nil {
			t.Errorf("%s: a broken save loads", name)
		}
	}
	rnd := kit.Rand(3, 3)
	for range 2000 {
		b := bytes.Clone(data)
		b[rnd.IntN(len(b))] = "0123456789-[]{},:tf"[rnd.IntN(19)]
		if h, err := load(b); err == nil {
			_ = h.Act(json.RawMessage(`{"throw":true}`))
			_ = h.View()
		}
	}
}

package shutbox

import (
	"encoding/json"
	"math"
	"math/bits"
	"math/rand/v2"
	"testing"
	"time"

	"gamespaper/games/dicecore/dicetest"
	"gamespaper/kit/duo/duotest"
)

// brute walks every sequence of throws (each pair of dice in order, 1/36 each) and every choice of tiles,
// without any table: the value of open set a for aim f.
func brute(a int, f aim) float64 {
	if a == 0 {
		return f(0)
	}
	after := func(t int) float64 {
		best, any := 0.0, false
		for s := a; s > 0; s = (s - 1) & a { // every subset of a
			if sumOf(s) == t {
				if v := brute(a&^s, f); !any || v > best {
					best, any = v, true
				}
			}
		}
		if !any {
			return f(sumOf(a))
		}
		return best
	}
	two := 0.0
	for x := 1; x <= 6; x++ {
		for y := 1; y <= 6; y++ {
			two += after(x+y) / 36
		}
	}
	if !oneAllowed(a) {
		return two
	}
	one := 0.0
	for x := 1; x <= 6; x++ {
		one += after(x) / 6
	}
	return max(one, two)
}

// Level 3 against the brute force on every set of up to four tiles and some larger ones, for both aims.
func TestPlanMatchesBruteForce(t *testing.T) {
	aims := map[string]aim{"low": lowAim, "beat 5": beatAim(5), "beat 12": beatAim(12)}
	for name, f := range aims {
		p := makePlan(f)
		n := 0
		for a := 1; a <= all; a++ {
			k := bits.OnesCount(uint(a))
			if k > 4 && a != 0b11111 && a != 0b100011111 && a != 0b11100 {
				continue
			}
			if b := brute(a, f); math.Abs(b-p.v[a]) > 1e-9 {
				t.Fatalf("%s, tiles %s: plan %.6f, brute force %.6f", name, tileText(a), p.v[a], b)
			}
			n++
		}
		t.Logf("%s: %d sets agree", name, n)
	}
	t.Logf("all nine open, low aim: %.3f points on average", -planFor(0).v[all])
}

// The slowest choice of the tablet: a new plan for a target (512 sets) plus the choice.
func TestThinkTime(t *testing.T) {
	slow := time.Duration(0)
	for target := 1; target <= 45; target++ {
		t0 := time.Now()
		shutSet(3, all, 7, target)
		slow = max(slow, time.Since(t0))
	}
	t.Logf("slowest choice (a new plan): %v", slow)
}

const two = `{"players":[{"colour":0},{"colour":1}]`

// Known throws with real dice: a fitting set shuts, a wrong set is refused, a throw that fits nothing ends the
// turn with the open tiles as the score; save and load in the middle of a turn; undo.
func TestKnownThrows(t *testing.T) {
	g := dicetest.New(t, Def(), two+`}`, 1)
	dicetest.Refuse(t, g, `{"enter":[3]}`) // 7, 8, 9 are open: two dice
	dicetest.Refuse(t, g, `{"shut":[3]}`)
	dicetest.Act(t, g, `{"enter":[3,6]}`)
	dicetest.Refuse(t, g, `{"shut":[8]}`)
	dicetest.Refuse(t, g, `{"shut":[4,4]}`)
	dicetest.Refuse(t, g, `{"enter":[1,1]}`)
	dicetest.Act(t, g, `{"shut":[9]}`)
	g = dicetest.Reload(t, Def(), g)
	v := dicetest.View(t, g)
	if v.Total != 36 || len(v.Ints("open")) != 8 || !v.CanUndo {
		t.Fatalf("after shutting 9: %+v", v.View)
	}
	dicetest.Act(t, g, `{"undo":true}`)
	dicetest.Act(t, g, `{"shut":[2,7]}`)
	dicetest.Act(t, g, `{"enter":[6,6]}`)
	dicetest.Act(t, g, `{"shut":[3,9]}`)
	dicetest.Act(t, g, `{"enter":[5,6]}`)
	dicetest.Act(t, g, `{"shut":[1,4,6]}`)
	dicetest.Act(t, g, `{"enter":[6,6]}`) // open 5, 8: 13 > 12, nothing adds up to 12
	v = dicetest.View(t, g)
	if v.Turn != 1 || v.Players[0].Last != 13 || len(v.Ints("open")) != 9 || v.Int("target") != 13 {
		t.Fatalf("after the first turn: %+v %s", v.View, v.Raw["open"])
	}
	dicetest.Act(t, g, `{"enter":[4,4]}`)
	dicetest.Act(t, g, `{"shut":[8]}`)
	dicetest.Act(t, g, `{"enter":[1,1]}`)
	dicetest.Act(t, g, `{"shut":[2]}`)
	dicetest.Act(t, g, `{"enter":[3,4]}`)
	dicetest.Act(t, g, `{"shut":[7]}`)
	dicetest.Act(t, g, `{"enter":[5,4]}`)
	dicetest.Act(t, g, `{"shut":[9]}`)
	v = dicetest.View(t, g) // 7, 8, 9 shut: one die may be thrown
	if !v.CanOne {
		t.Fatalf("one die: %+v", v.View)
	}
	dicetest.Act(t, g, `{"enter":[6]}`)
	dicetest.Act(t, g, `{"shut":[6]}`)
	dicetest.Act(t, g, `{"enter":[1,1]}`) // open 1, 3, 4, 5: no 2, 13 left
	if v := dicetest.View(t, g); !v.Over || v.Won != -1 || v.Players[1].Last != 13 {
		t.Fatalf("a tie: %+v", v.View)
	}
}

// Alone: one turn; shutting the box ends the game at once with a win.
func TestAlone(t *testing.T) {
	g := dicetest.New(t, Def(), `{"players":[{"colour":2}]}`, 1)
	for _, d := range [][2]string{{"[4,5]", "[9]"}, {"[4,4]", "[8]"}, {"[3,4]", "[7]"}, {"[3,3]", "[6]"}, {"[5]", "[5]"},
		{"[4]", "[4]"}, {"[3]", "[3]"}, {"[1,2]", "[1,2]"}} {
		dicetest.Act(t, g, `{"enter":`+d[0]+`}`)
		dicetest.Act(t, g, `{"shut":`+d[1]+`}`)
	}
	if v := dicetest.View(t, g); !v.Over || v.Won != 0 || v.Players[0].Last != 0 {
		t.Fatalf("shut: %+v", v.View)
	}
	if _, err := Def().New(json.RawMessage(`{"players":[]}`), nil); err == nil {
		t.Fatal("no players")
	}
}

// The tablet with real dice says how many dice to throw for it.
func TestTabletAsks(t *testing.T) {
	g := dicetest.New(t, Def(), `{"players":[{"colour":0,"tablet":true,"level":3},{"colour":1}]}`, 1)
	if !dicetest.Step(g) {
		t.Fatal("the tablet does not act")
	}
	v := dicetest.View(t, g)
	if !v.Ask || v.Need != 2 || v.CanOne {
		t.Fatalf("ask: %+v", v.View)
	}
	dicetest.Refuse(t, g, `{"enter":[3]}`)
	dicetest.Refuse(t, g, `{"shut":[3]}`)
	dicetest.Act(t, g, `{"enter":[3,4]}`)
	if !dicetest.Step(g) {
		t.Fatal("the tablet does not shut")
	}
	if v := dicetest.View(t, g); v.Total != 38 || v.CanUndo {
		t.Fatalf("after the tablet shut 7: %+v", v.View)
	}
}

// child: a child's play: any tiles that fit, one die or two at random.
func child(v dicetest.V, r *rand.Rand) string {
	if v.Choose {
		open := 0
		for _, f := range v.Ints("open") {
			open |= 1 << (f - 1)
		}
		fs := fits(open, v.Int("sum"))
		s := fs[r.IntN(len(fs))]
		b, _ := json.Marshal(tilesOf(s))
		return `{"shut":` + string(b) + `}`
	}
	n := v.Need
	if v.CanOne && r.IntN(2) == 0 {
		n = 1
	}
	if v.Enter {
		return dicetest.Enter(r, n)
	}
	if n == 1 {
		return `{"one":true}`
	}
	return `{"roll":true}`
}

func tilesOf(s int) []int {
	var xs []int
	for f := 1; f <= 9; f++ {
		if s&(1<<(f-1)) != 0 {
			xs = append(xs, f)
		}
	}
	return xs
}

func TestRandomGames(t *testing.T) {
	for seed := uint64(1); seed <= 30; seed++ {
		dicetest.Play(t, Def(), `{"players":[{"colour":0},{"colour":1,"tablet":true,"level":3},{"colour":2,"tablet":true,"level":2},{"colour":3,"tablet":true,"level":1}],"dice":"tablet"}`, seed, child, nil)
		dicetest.Play(t, Def(), `{"players":[{"colour":0},{"colour":3,"tablet":true,"level":3}],"dice":"real"}`, seed, child, nil)
		dicetest.Play(t, Def(), `{"players":[{"colour":4}],"dice":"real"}`, seed, child, nil)
	}
}

// Average scores alone by level, and the win rates.
func TestLevels(t *testing.T) {
	const n = 1000
	p := `{"colour":0}`
	l1 := `{"colour":1,"tablet":true,"level":1}`
	l2 := `{"colour":1,"tablet":true,"level":2}`
	l3 := `{"colour":0,"tablet":true,"level":3}`
	kid := dicetest.WinRate(t, Def(), "", p, l1, n, child)
	vs1 := dicetest.WinRate(t, Def(), "", l3, l1, n, child)
	vs2 := dicetest.WinRate(t, Def(), "", l3, l2, n, child)
	t.Logf("child vs level 1: %.2f; level 3 vs level 1: %.2f; level 3 vs level 2: %.2f", kid, vs1, vs2)
	if kid < 0.2 || vs1 < 0.6 || vs2 < 0.51 {
		t.Errorf("levels out of order")
	}
}

func TestLinked(t *testing.T) {
	pick := func(v map[string]json.RawMessage, r *rand.Rand) string {
		var x dicetest.V
		b, _ := json.Marshal(v)
		_ = json.Unmarshal(b, &x.View)
		x.Raw = v
		return child(x, r)
	}
	for _, dice := range []string{"tablet", "real"} {
		m := duotest.New(t, Def(), `{"mode":"linked","dice":"`+dice+`"}`)
		m.Hostile()
		m.Auto(pick, 1, 500)
		m.Reload()
		m.Again()
		m.Auto(pick, 2, 500)
	}
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Refuse(`{"mode":"linked","goal":100}`, `{"mode":"linked","players":[{}]}`, `{"mode":"linked","level":2}`)
}

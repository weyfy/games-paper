package ship

import (
	"encoding/json"
	"math"
	"math/rand/v2"
	"testing"
	"time"

	"gamespaper/games/dicecore/dicetest"
	"gamespaper/kit/duo/duotest"
)

// Known throws: ship, captain and crew come in order, several at once; the cargo is the two dice left.
func TestAboard(t *testing.T) {
	cases := []struct {
		k     int
		d     []int
		wantK int
		cargo int
	}{
		{0, []int{5, 4, 3, 2, 1}, 0, 0}, // no ship: the 5 and the 4 do not count
		{0, []int{6, 4, 3, 2, 1}, 1, 0},
		{0, []int{6, 5, 3, 2, 1}, 2, 0},
		{0, []int{6, 5, 4, 2, 1}, 3, 3},
		{0, []int{6, 6, 5, 4, 6}, 3, 12},
		{0, []int{4, 5, 6, 3, 3}, 3, 6}, // order in the throw does not matter
		{1, []int{4, 4, 4, 4}, 1, 0},    // the crew waits for the captain
		{1, []int{5, 4, 6, 6}, 3, 12},
		{2, []int{4, 1, 1}, 3, 2},
		{2, []int{5, 5, 5}, 2, 0},
	}
	for _, x := range cases {
		k, cargo := aboard(x.k, x.d)
		if k != x.wantK || cargo != x.cargo {
			t.Errorf("%d aboard, throw %v: %d aboard, cargo %d; want %d, %d", x.k, x.d, k, cargo, x.wantK, x.cargo)
		}
	}
}

// brute walks every throw of every die in order, without tables: the value of k aboard with r throws left.
func bruteV(k, r int, f aim) float64 {
	if r == 0 {
		return f(0)
	}
	n := 5 - k
	total, count := 0.0, 0
	d := make([]int, n)
	var walk func(i int)
	walk = func(i int) {
		if i == n {
			kk, cargo := aboard(k, d)
			if kk == 3 {
				total += bruteD(cargo, r-1, f)
			} else {
				total += bruteV(kk, r-1, f)
			}
			count++
			return
		}
		for x := 1; x <= 6; x++ {
			d[i] = x
			walk(i + 1)
		}
	}
	walk(0)
	return total / float64(count)
}

func bruteD(c, r int, f aim) float64 {
	if r == 0 {
		return f(c)
	}
	again := 0.0
	for x := 1; x <= 6; x++ {
		for y := 1; y <= 6; y++ {
			again += bruteD(x+y, r-1, f) / 36
		}
	}
	return max(f(c), again)
}

// Level 3 against the brute force, for the most cargo and for beating cargos 5 and 9: every cargo with 0 to 3
// throws left, and every count aboard k with up to k + 1 throws left (the rest of the table is the same sums).
func TestPlanMatchesBruteForce(t *testing.T) {
	for name, f := range map[string]aim{"most": mostAim, "beat 5": beatAim(5), "beat 9": beatAim(9)} {
		p := makePlan(f)
		for c := 2; c <= 12; c++ {
			for r := 0; r <= 3; r++ {
				if b := bruteD(c, r, f); math.Abs(b-p.d[c][r]) > 1e-9 {
					t.Fatalf("%s: cargo %d, %d throws left: %.6f, brute force %.6f", name, c, r, p.d[c][r], b)
				}
			}
		}
		for k := 0; k < 3; k++ {
			for r := 0; r <= 3; r++ {
				if r > k+1 {
					continue // five dice twice in a row: 7776 * 7776 throws, too slow for a brute force
				}
				if b := bruteV(k, r, f); math.Abs(b-p.v[k][r]) > 1e-9 {
					t.Fatalf("%s: %d aboard, %d throws left: %.6f, brute force %.6f", name, k, r, p.v[k][r], b)
				}
			}
		}
		t.Logf("%s: a whole turn is worth %.4f", name, p.v[0][3])
	}
	// The known rule for the most cargo: with two throws left keep 8 or more, with one throw keep 7 or more.
	for c := 2; c <= 12; c++ {
		if again(3, c, 2, -1) != (c < 8) || again(3, c, 1, -1) != (c < 7) {
			t.Errorf("cargo %d: again with 2 throws %v, with 1 %v", c, again(3, c, 2, -1), again(3, c, 1, -1))
		}
	}
}

func TestThinkTime(t *testing.T) {
	slow := time.Duration(0)
	for b := -1; b <= 12; b++ {
		t0 := time.Now()
		again(3, 6, 2, b)
		slow = max(slow, time.Since(t0))
	}
	t.Logf("slowest choice (a new plan): %v", slow)
}

const two = `{"players":[{"colour":0},{"colour":1}]`

// A round with real dice: save and load in the middle of a turn, undo, keeping cargo, a turn without crew.
func TestRound(t *testing.T) {
	g := dicetest.New(t, Def(), two+`,"goal":3}`, 1)
	dicetest.Refuse(t, g, `{"bank":true}`)
	dicetest.Refuse(t, g, `{"enter":[6,5]}`)
	dicetest.Act(t, g, `{"enter":[6,2,2,3,1]}`)
	g = dicetest.Reload(t, Def(), g)
	v := dicetest.View(t, g)
	if v.Int("kept") != 1 || v.Need != 4 || v.CanBank {
		t.Fatalf("the ship: %+v", v.View)
	}
	dicetest.Refuse(t, g, `{"enter":[6,2,2,3,1]}`)
	dicetest.Act(t, g, `{"enter":[5,4,3,3]}`)
	if v := dicetest.View(t, g); v.Total != 6 || !v.CanBank || v.Need != 2 {
		t.Fatalf("all aboard: %+v", v.View)
	}
	dicetest.Act(t, g, `{"undo":true}`)
	dicetest.Act(t, g, `{"enter":[5,4,6,5]}`) // cargo 11
	dicetest.Act(t, g, `{"bank":true}`)
	v = dicetest.View(t, g)
	if v.Turn != 1 || v.Ints("cargo")[0] != 11 || v.Int("best") != 11 {
		t.Fatalf("after the first turn: %+v", v.View)
	}
	for range 3 {
		dicetest.Act(t, g, `{"enter":[5,4,3,2,1]}`)
	}
	v = dicetest.View(t, g)
	if v.Players[0].Score != 1 || v.Int("round") != 2 || v.Turn != 1 {
		t.Fatalf("after round 1: %+v", v.View)
	}
	// Round 2 begins with seat 1; a tie wins nothing.
	dicetest.Act(t, g, `{"enter":[6,5,4,3,3]}`)
	dicetest.Act(t, g, `{"bank":true}`)
	dicetest.Act(t, g, `{"enter":[1,1,1,1,1]}`)
	dicetest.Act(t, g, `{"enter":[6,5,4,2,2]}`)
	dicetest.Act(t, g, `{"enter":[3,3]}`) // the last throw: cargo 6
	v = dicetest.View(t, g)
	if v.Players[0].Score != 1 || v.Players[1].Score != 0 || v.Int("round") != 3 {
		t.Fatalf("after round 2: %+v", v.View)
	}
	// Round 3 begins with seat 0 again (two seats).
	dicetest.Act(t, g, `{"enter":[6,5,4,6,6]}`)
	dicetest.Act(t, g, `{"bank":true}`)
	for range 3 {
		dicetest.Act(t, g, `{"enter":[1,2,3,4,5]}`)
	}
	if v := dicetest.View(t, g); !v.Over || v.Won != 0 {
		t.Fatalf("seat 0 has 2 of 3 rounds: %+v", v.View)
	}
}

// child: keeps a cargo when it likes it (5 to 10).
func child(v dicetest.V, r *rand.Rand) string {
	if v.CanBank && v.Total >= 5+r.IntN(6) {
		return `{"bank":true}`
	}
	if v.Enter {
		return dicetest.Enter(r, v.Need)
	}
	return `{"roll":true}`
}

func TestRandomGames(t *testing.T) {
	for seed := uint64(1); seed <= 30; seed++ {
		dicetest.Play(t, Def(), `{"players":[{"colour":0},{"colour":1,"tablet":true,"level":3},{"colour":2,"tablet":true,"level":2},{"colour":3,"tablet":true,"level":1}],"dice":"tablet","goal":9}`, seed, child, nil)
		dicetest.Play(t, Def(), `{"players":[{"colour":0},{"colour":3,"tablet":true,"level":3}],"dice":"real","goal":3}`, seed, child, nil)
	}
}

func TestLevels(t *testing.T) {
	const n = 1200
	p := `{"colour":0}`
	l1 := `{"colour":1,"tablet":true,"level":1}`
	l2 := `{"colour":1,"tablet":true,"level":2}`
	l3 := `{"colour":0,"tablet":true,"level":3}`
	kid := dicetest.WinRate(t, Def(), "", p, l1, n, child)
	vs1 := dicetest.WinRate(t, Def(), "", l3, l1, n, child)
	vs2 := dicetest.WinRate(t, Def(), "", l3, l2, n, child)
	t.Logf("child vs level 1: %.2f; level 3 vs level 1: %.2f; level 3 vs level 2: %.2f", kid, vs1, vs2)
	if kid < 0.2 || vs1 < 0.55 || vs2 < 0.51 {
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
		m := duotest.New(t, Def(), `{"mode":"linked","dice":"`+dice+`","goal":3}`)
		m.Hostile()
		m.Auto(pick, 1, 500)
		m.Reload()
		m.Again()
		m.Auto(pick, 2, 500)
	}
	m := duotest.New(t, Def(), `{"mode":"linked"}`)
	m.Refuse(`{"mode":"linked","goal":4}`, `{"mode":"linked","level":2}`)
}

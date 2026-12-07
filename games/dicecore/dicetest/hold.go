package dicetest

import (
	"encoding/json"
	"math"
	"math/rand/v2"
	"testing"
	"time"

	"gamespaper/games/dicecore"
	"gamespaper/kit"
	"gamespaper/kit/duo/duotest"
)

// BruteHold checks the level-3 rule of dicecore.Hold against a brute force for a turn with score s and goal:
// it tries every stop rule (every set of turn totals at which to hold), computes each one's average points
// exactly by recursion over the throws, and compares the best with the plan's W(0). The plan's choices must
// reach that best value.
func BruteHold(t *testing.T, dice, s, goal int) {
	t.Helper()
	top := goal - s
	if top > 18 {
		t.Fatal("too large for a brute force")
	}
	// value of a policy (bit k set: hold at k) from turn total k
	var eval func(pol, k int, memo map[int]float64) float64
	eval = func(pol, k int, memo map[int]float64) float64 {
		if k >= top {
			return float64(k)
		}
		if k > 0 && pol&(1<<k) != 0 {
			return float64(k)
		}
		if v, ok := memo[k]; ok {
			return v
		}
		r := 0.0
		if dice == 1 {
			for f := 2; f <= 6; f++ {
				r += eval(pol, k+f, memo) / 6
			}
		} else {
			r = -float64(s) / 36
			for a := 2; a <= 6; a++ {
				for b := 2; b <= 6; b++ {
					r += eval(pol, k+a+b, memo) / 36
				}
			}
		}
		memo[k] = r
		return r
	}
	best := math.Inf(-1)
	for pol := 0; pol < 1<<top; pol += 2 { // bit 0 unused: a turn may not hold at 0
		best = max(best, eval(pol, 0, map[int]float64{}))
	}
	w := dicecore.HoldPlan(dice, s, goal)
	if math.Abs(w[0]-best) > 1e-9 {
		t.Fatalf("dice %d, score %d, goal %d: the plan gives %.6f, the best rule %.6f", dice, s, goal, w[0], best)
	}
	pol := 0
	h := dicecore.Hold{Dice: dice}
	for k := 1; k < top; k++ {
		if dicecore.HoldNow(h, 3, s, k, goal) {
			pol |= 1 << k
		}
	}
	if got := eval(pol, 0, map[int]float64{}); math.Abs(got-best) > 1e-9 {
		t.Fatalf("dice %d, score %d, goal %d: the tablet's rule gives %.6f, the best %.6f", dice, s, goal, got, best)
	}
}

// HoldThinkTime measures the slowest level-3 choice over every score and turn total for the goal.
func HoldThinkTime(t *testing.T, h dicecore.Hold, goal int) time.Duration {
	slow := time.Duration(0)
	for s := 0; s < goal; s += 5 {
		t0 := time.Now()
		for k := 1; s+k < goal; k += 7 {
			dicecore.HoldNow(h, 3, s, k, goal)
		}
		slow = max(slow, time.Since(t0))
	}
	return slow
}

// HoldChild is a child's play of a hold game: it holds at a turn total it picks at random each time (8 to 25).
func HoldChild(v V, r *rand.Rand) string {
	if v.CanBank && v.Total >= 8+r.IntN(18) {
		return `{"bank":true}`
	}
	if v.Enter {
		return Enter(r, v.Need)
	}
	return `{"roll":true}`
}

// HoldLinked plays linked games: the room's view of each seat, every wrong-seat action refused, a reload,
// another game with the sides swapped.
func HoldLinked(t *testing.T, def kit.Def) {
	pick := func(v map[string]json.RawMessage, r *rand.Rand) string {
		var x V
		b, _ := json.Marshal(v)
		_ = json.Unmarshal(b, &x.View)
		x.Raw = v
		return HoldChild(x, r)
	}
	for _, dice := range []string{"tablet", "real"} {
		m := duotest.New(t, def, `{"mode":"linked","dice":"`+dice+`","goal":50}`)
		m.Hostile()
		n := m.Auto(pick, 1, 5000)
		_, p := m.View(0)
		t.Logf("%s dice: %d actions, seat 0 %s", dice, n, p.Result)
		m.Reload()
		m.Again()
		m.Auto(pick, 2, 5000)
	}
	m := duotest.New(t, def, `{"mode":"linked"}`)
	m.Refuse(`{"mode":"linked","level":1}`, `{"mode":"linked","goal":7}`, `{"mode":"linked","players":[{},{}]}`,
		`{"mode":"linked","dice":"loaded"}`)
}

package conquest

import (
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
)

// throws calls f for every throw of a attack dice and d defence dice, each face 1 to 6.
func throws(a, d int, f func(att, def []int)) {
	n := a + d
	x := make([]int, n)
	total := 1
	for range n {
		total *= 6
	}
	for k := range total {
		v := k
		for i := range x {
			x[i] = v%6 + 1
			v /= 6
		}
		f(x[:a], x[a:])
	}
}

type odds struct {
	taken  float64
	attOff [MaxDefence + 1]float64 // the attacker loses k armies (region not taken)
	defOff [MaxAttack + 1]float64  // the defence loses k armies (region not taken)
}

// counted is the chance of each outcome of one throw, counted over all 6^(a+d) throws.
func counted(a, armies int) odds {
	var o odds
	d := defenceDice(a, armies)
	all := 0.0
	throws(a, d, func(att, def []int) {
		all++
		al, dl, taken := outcome(att, def, armies)
		switch {
		case taken:
			o.taken++
			if al != 0 || dl != armies {
				panic("a taken region: the attacker loses nothing and the defence all")
			}
		default:
			o.attOff[al]++
			o.defOff[dl]++
		}
	})
	o.taken /= all
	for i := range o.attOff {
		o.attOff[i] /= all
	}
	for i := range o.defOff {
		o.defOff[i] /= all
	}
	return o
}

func choose(n, k int) float64 {
	c := 1.0
	for i := range k {
		c = c * float64(n-i) / float64(i+1)
	}
	return c
}

// said is the rule of rules.md in numbers: each die hits on 4, 5 or 6, so 1 time in 2. The region falls when the
// attack hits at least as often as it has armies; else each side loses one army for each hit of the other side.
func said(a, armies int) odds {
	var o odds
	d := min(a, armies, 2)
	half := func(n, k int) float64 { return choose(n, k) / math.Pow(2, float64(n)) }
	for ha := 0; ha <= a; ha++ {
		for hd := 0; hd <= d; hd++ {
			p := half(a, ha) * half(d, hd)
			if ha >= armies {
				o.taken += p
				continue
			}
			o.attOff[hd] += p
			o.defOff[ha] += p
		}
	}
	return o
}

// The battle rule: the chance of each outcome, counted over all throws, equals the rule in rules.md.
func TestBattleChances(t *testing.T) {
	for a := 1; a <= MaxAttack; a++ {
		for armies := 1; armies <= 4; armies++ {
			got, want := counted(a, armies), said(a, armies)
			if !near(got.taken, want.taken) {
				t.Errorf("%d dice against %d armies: taken %.4f, rules say %.4f", a, armies, got.taken, want.taken)
			}
			for k := range got.attOff {
				if !near(got.attOff[k], want.attOff[k]) {
					t.Errorf("%d dice against %d armies: attacker loses %d at %.4f, rules say %.4f", a, armies, k, got.attOff[k], want.attOff[k])
				}
			}
			for k := range got.defOff {
				if !near(got.defOff[k], want.defOff[k]) {
					t.Errorf("%d dice against %d armies: defence loses %d at %.4f, rules say %.4f", a, armies, k, got.defOff[k], want.defOff[k])
				}
			}
		}
	}
	// The two chances that rules.md names.
	if p := counted(3, 2).taken; !near(p, 0.5) {
		t.Errorf("three dice against 2 armies: the region falls at %.4f; rules.md says 1 in 2", p)
	}
	if p := counted(1, 1).taken; !near(p, 0.5) {
		t.Errorf("one die against 1 army: the region falls at %.4f; rules.md says 1 in 2", p)
	}
	data, err := os.ReadFile("rules.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Every die that shows 4, 5 or 6 is a hit. Each hit takes one army from the other side.",
		"Three dice against 2 armies: the region falls in 1 of 2 throws.", "One die against 1 army: the region falls in 1 of 2 throws."} {
		if !strings.Contains(string(data), s) {
			t.Errorf("rules.md does not say %q", s)
		}
	}
}

// The defence throws as many dice as the attack, at most 2 and at most its armies.
func TestDefenceDice(t *testing.T) {
	for a := 1; a <= 3; a++ {
		for d := 1; d <= 5; d++ {
			want := a
			if want > 2 {
				want = 2
			}
			if want > d {
				want = d
			}
			if got := defenceDice(a, d); got != want {
				t.Errorf("defenceDice(%d, %d) = %d; want %d", a, d, got, want)
			}
		}
	}
}

// winChance: a whole battle, thrown until the region falls or no army is free, as the tablet players weigh it.
func TestWinChance(t *testing.T) {
	// One free army against one: it takes the region (1/2), or it is beaten (1/4), or nobody hits (1/4, again).
	if p := winChance(2, 1); !near(p, 2.0/3) {
		t.Errorf("2 against 1: %.4f; want 2/3", p)
	}
	if winChance(1, 1) != 0 || winChance(5, 0) != 1 {
		t.Error("a region of one army cannot attack; an empty region falls")
	}
	for a := 2; a < 30; a++ {
		for d := 1; d < 30; d++ {
			if winChance(a+1, d) < winChance(a, d)-1e-12 || winChance(a, d+1) > winChance(a, d)+1e-12 {
				t.Fatalf("winChance is not monotone at %d against %d", a, d)
			}
		}
	}
	if winChance(999, 999) < 0 || winChance(-3, -3) > 1 {
		t.Error("winChance out of range for large or small numbers")
	}
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// TestBattleTable prints the chance table of the report (go test -timeout 5m -run TestBattleTable -v).
func TestBattleTable(t *testing.T) {
	var b strings.Builder
	b.WriteString("| attack dice | defence armies | defence dice | region falls | attacker loses 0 / 1 / 2 | defence loses 0 / 1 / 2 / 3 |\n")
	for a := 1; a <= 3; a++ {
		for armies := 1; armies <= 3; armies++ {
			o := counted(a, armies)
			fmt.Fprintf(&b, "| %d | %d | %d | %.3f | %.3f / %.3f / %.3f | %.3f / %.3f / %.3f / %.3f |\n", a, armies, defenceDice(a, armies), o.taken,
				o.attOff[0], o.attOff[1], o.attOff[2], o.defOff[0], o.defOff[1], o.defOff[2], o.defOff[3])
		}
	}
	t.Log("\n" + b.String())
}

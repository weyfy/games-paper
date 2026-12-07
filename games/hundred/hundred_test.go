package hundred

import (
	"testing"

	"gamespaper/games/dicecore/dicetest"
)

const two = `{"players":[{"colour":0},{"colour":1}]`

// Known throws with real dice: both dice add up, one 1 loses the turn, two 1s lose the whole score.
func TestKnownThrows(t *testing.T) {
	g := dicetest.New(t, Def(), two+`,"goal":50}`, 1)
	dicetest.Refuse(t, g, `{"enter":[3]}`)
	dicetest.Act(t, g, `{"enter":[3,4]}`)
	dicetest.Act(t, g, `{"enter":[6,6]}`) // doubles are not special
	g = dicetest.Reload(t, Def(), g)
	if v := dicetest.View(t, g); v.Total != 19 || !v.CanBank {
		t.Fatalf("after 3+4 and 6+6: %+v", v.View)
	}
	dicetest.Act(t, g, `{"bank":true}`)
	dicetest.Act(t, g, `{"enter":[2,2]}`)
	dicetest.Act(t, g, `{"enter":[1,5]}`) // one 1: the turn is lost
	if v := dicetest.View(t, g); v.Turn != 0 || v.Players[1].Score != 0 || v.Players[0].Score != 19 {
		t.Fatalf("after one 1: %+v", v.View)
	}
	dicetest.Act(t, g, `{"enter":[5,5]}`)
	dicetest.Act(t, g, `{"enter":[1,1]}`) // two 1s: the whole score is lost
	if v := dicetest.View(t, g); v.Turn != 1 || v.Players[0].Score != 0 || v.Players[0].Last != 0 {
		t.Fatalf("after two 1s: %+v", v.View)
	}
	dicetest.Act(t, g, `{"undo":true}`)   // the 1s were tapped in wrong
	dicetest.Act(t, g, `{"enter":[6,6]}`) // 19 + 10 + 12 = 41
	dicetest.Act(t, g, `{"enter":[6,6]}`) // 53: the goal ends the game at once
	if v := dicetest.View(t, g); !v.Over || v.Won != 0 || v.Players[0].Score != 53 {
		t.Fatalf("the goal: %+v", v.View)
	}
}

// Level 3 against a brute force over every stop rule on small goals, with and without a score to lose.
func TestStopRule(t *testing.T) {
	for _, c := range [][2]int{{0, 16}, {0, 18}, {5, 21}, {30, 46}, {85, 100}} {
		dicetest.BruteHold(t, 2, c[0], c[1])
	}
	slow := dicetest.HoldThinkTime(t, Set, 100)
	t.Logf("slowest choice for one score: %v", slow)
}

func TestRandomGames(t *testing.T) {
	for seed := uint64(1); seed <= 20; seed++ {
		dicetest.Play(t, Def(), `{"players":[{"colour":0},{"colour":1},{"colour":2,"tablet":true,"level":3},{"colour":3,"tablet":true,"level":1}],"dice":"tablet","goal":50}`, seed, dicetest.HoldChild, nil)
		dicetest.Play(t, Def(), `{"players":[{"colour":0},{"colour":3,"tablet":true,"level":2}],"dice":"real"}`, seed, dicetest.HoldChild, nil)
	}
}

func TestLevels(t *testing.T) {
	const n = 600
	p := `{"colour":0}`
	l1 := `{"colour":1,"tablet":true,"level":1}`
	l2 := `{"colour":1,"tablet":true,"level":2}`
	l3 := `{"colour":0,"tablet":true,"level":3}`
	kid := dicetest.WinRate(t, Def(), "", p, l1, n, dicetest.HoldChild)
	vs1 := dicetest.WinRate(t, Def(), "", l3, l1, n, dicetest.HoldChild)
	vs2 := dicetest.WinRate(t, Def(), "", l3, l2, n, dicetest.HoldChild)
	t.Logf("child vs level 1: %.2f; level 3 vs level 1: %.2f; level 3 vs level 2: %.2f", kid, vs1, vs2)
	if kid < 0.2 || vs1 < 0.52 || vs2 < 0.52 {
		t.Errorf("levels out of order")
	}
}

func TestLinked(t *testing.T) { dicetest.HoldLinked(t, Def()) }

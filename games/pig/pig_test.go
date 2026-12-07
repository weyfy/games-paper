package pig

import (
	"testing"

	"gamespaper/games/dicecore"
	"gamespaper/games/dicecore/dicetest"
)

const two = `{"players":[{"colour":0},{"colour":1}]`

// Known throws with real dice: numbers add up, a 1 loses the turn, holding writes it, the goal ends the game.
func TestKnownThrows(t *testing.T) {
	g := dicetest.New(t, Def(), two+`,"goal":50}`, 1)
	dicetest.Refuse(t, g, `{"bank":true}`) // nothing to write yet
	dicetest.Refuse(t, g, `{"roll":true}`) // real dice
	dicetest.Refuse(t, g, `{"enter":[3,4]}`)
	dicetest.Refuse(t, g, `{"enter":[7]}`)
	dicetest.Act(t, g, `{"enter":[3]}`)
	dicetest.Act(t, g, `{"enter":[6]}`)
	g = dicetest.Reload(t, Def(), g) // in the middle of a turn
	if v := dicetest.View(t, g); v.Total != 9 || v.Turn != 0 || !v.CanBank || !v.CanUndo {
		t.Fatalf("after 3 and 6: %+v", v.View)
	}
	dicetest.Act(t, g, `{"undo":true}`)
	if v := dicetest.View(t, g); v.Total != 3 {
		t.Fatalf("undo: %+v", v.View)
	}
	dicetest.Act(t, g, `{"enter":[6]}`)
	dicetest.Act(t, g, `{"bank":true}`)
	if v := dicetest.View(t, g); v.Turn != 1 || v.Players[0].Score != 9 || v.Total != 0 {
		t.Fatalf("after holding 9: %+v", v.View)
	}
	dicetest.Act(t, g, `{"enter":[5]}`)
	dicetest.Act(t, g, `{"enter":[1]}`)
	if v := dicetest.View(t, g); v.Turn != 0 || v.Players[1].Score != 0 || v.Players[1].Last != 0 {
		t.Fatalf("after a 1: %+v", v.View)
	}
	for _, d := range []string{"6", "6", "6", "6", "6", "6", "5"} { // 9 + 41 = 50: the goal
		dicetest.Act(t, g, `{"enter":[`+d+`]}`)
	}
	if v := dicetest.View(t, g); !v.Over || v.Won != 0 || v.Players[0].Score != 50 {
		t.Fatalf("the goal: %+v", v.View)
	}
	dicetest.Refuse(t, g, `{"enter":[3]}`)
}

// The tablet with real dice asks a person to roll for it; it never acts on its own dice then.
func TestTabletAsks(t *testing.T) {
	g := dicetest.New(t, Def(), `{"players":[{"colour":0,"tablet":true,"level":3},{"colour":1}]}`, 1)
	dicetest.Refuse(t, g, `{"enter":[3]}`) // the tablet has not asked yet
	if !dicetest.Step(g) {
		t.Fatal("the tablet does not act")
	}
	v := dicetest.View(t, g)
	if !v.Ask || !v.Enter || v.Need != 1 || v.CanBank || dicetest.Step(g) {
		t.Fatalf("the tablet asks for its die: %+v", v.View)
	}
	dicetest.Refuse(t, g, `{"bank":true}`)
	dicetest.Act(t, g, `{"enter":[4]}`)
	if v := dicetest.View(t, g); v.Total != 4 || v.Ask {
		t.Fatalf("after the throw for the tablet: %+v", v.View)
	}
}

// Level 3 against a brute force over every stop rule on small goals; with the goal far away it holds at 20.
func TestStopRule(t *testing.T) {
	for _, c := range [][2]int{{0, 14}, {0, 18}, {40, 55}, {90, 100}} {
		dicetest.BruteHold(t, 1, c[0], c[1])
	}
	for k := 1; k < 40; k++ {
		if got := dicecore.HoldNow(Set, 3, 0, k, 100); got != (k >= 20) {
			t.Errorf("score 0, turn %d: hold %v", k, got)
		}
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

// Level 3 beats level 1 and level 2 more often than not; a child wins some games against level 1.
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

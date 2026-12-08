package dicecore

import (
	"encoding/json"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/table"
)

// A tablet seat with real dice keeps the line that ended the turn before at its turn's first throw, so a lost
// throw stays readable; within a turn and at the game's start its own line stands alone.
func TestAskDiceKeepsTheTurnBefore(t *testing.T) {
	p := NewPos(2)
	p.AskDice("{0} throws.")
	if p.Text != "{0} throws." || !p.Ask || p.Moves != 1 {
		t.Fatalf("game start: %+v", p)
	}
	p = NewPos(2)
	p.Moves, p.Turn = 4, 1
	p.Text = "{0} threw 2, 3: nothing scores."
	p.AskDice("{1} throws.")
	if p.Text != "{0} threw 2, 3: nothing scores. {1} throws." || p.Moves != 5 {
		t.Fatalf("turn start: %q", p.Text)
	}
	p.Rolls = 1
	p.AskDice("{1} throws on.")
	if p.Text != "{1} throws on." {
		t.Fatalf("within the turn: %q", p.Text)
	}
}

// Without a dice option people roll real dice round one tablet; on two devices the tablet rolls. Real dice on
// two devices must be chosen, and then the view says so for the whole game.
func TestDiceDefaultAndNotice(t *testing.T) {
	sp := Spec{Min: 2, Max: 4, Dice: 1}
	for _, c := range []struct {
		opts, dice, notice string
	}{
		{`{}`, table.DiceReal, ""},
		{`{"dice":"tablet"}`, table.DiceTablet, ""},
		{`{"mode":"two"}`, table.DiceTablet, ""},
		{`{"mode":"two","dice":"tablet"}`, table.DiceTablet, ""},
		{`{"mode":"two","dice":"real"}`, table.DiceReal, RealTwo},
	} {
		s, err := NewSetup(json.RawMessage(c.opts), sp)
		if err != nil {
			t.Fatalf("%s: %v", c.opts, err)
		}
		p := NewPos(len(s.Players))
		v := Base(s, p, 1, false, false, false, []int{0, 1}, []int{0, 0}, "")
		if s.Dice != c.dice || v.Dice != c.dice || v.Notice != c.notice {
			t.Errorf("%s: dice %q, view dice %q, notice %q", c.opts, s.Dice, v.Dice, v.Notice)
		}
		p.End(0)
		if v := Base(s, p, 0, false, false, false, []int{0, 1}, []int{0, 0}, ""); v.Notice != c.notice {
			t.Errorf("%s: at the end the notice is %q", c.opts, v.Notice)
		}
	}
	if _, err := NewSetup(json.RawMessage(`{"mode":"two","dice":""}`), sp); err == nil {
		t.Error("an empty dice option must be refused")
	}
}

// testHold is a hold game for the tests of this package: one die, a goal far away, so a long game stays running.
var testHold = Hold{ID: "holdtest", Title: "Hold test", Blurb: "test", Dice: 1, Goals: []int{1000}, Level1: 10, Level2: 20}

// newTwoPeople starts testHold for two people with real dice.
func newTwoPeople(t *testing.T) kit.Game {
	t.Helper()
	g, err := HoldDef(testHold).New(json.RawMessage(`{"players":[{"colour":0},{"colour":1}],"dice":"real"}`), kit.Rand(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// The text of a position is at most 300 bytes: a save with a longer text never loads (M2 of the 0.6.0 review).
func TestPosTextLimit(t *testing.T) {
	p := NewPos(2)
	p.Text = strings.Repeat("a", 300)
	if err := p.Check(2, 1); err != nil {
		t.Fatalf("a text of 300 bytes is refused: %v", err)
	}
	p.Text = strings.Repeat("a", 301)
	if err := p.Check(2, 1); err == nil {
		t.Fatal("a text of 301 bytes passes the check")
	}
	// The same through a save file.
	g := newTwoPeople(t)
	good, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(good, &m); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{300, 301, 100_000} {
		var now map[string]json.RawMessage
		if err := json.Unmarshal(m["now"], &now); err != nil {
			t.Fatal(err)
		}
		now["text"], _ = json.Marshal(strings.Repeat("a", n))
		m["now"], _ = json.Marshal(now)
		b, _ := json.Marshal(m)
		_, err := HoldDef(testHold).Load(b)
		if n <= 300 && err != nil {
			t.Errorf("a save with a text of %d bytes is refused: %v", n, err)
		}
		if n > 300 && err == nil {
			t.Errorf("a save with a text of %d bytes loads", n)
		}
	}
}

// The undo stack keeps the last MaxUndo steps and drops the oldest (M3 of the 0.6.0 review).
func TestUndoCap(t *testing.T) {
	var u Undo[Pos]
	u.Clear()
	for i := range 3 * MaxUndo {
		p := NewPos(2)
		p.Moves = i
		u.Push(p)
		if want := min(i+1, MaxUndo); len(u.Steps) != want {
			t.Fatalf("after %d pushes the stack holds %d steps, want %d", i+1, len(u.Steps), want)
		}
	}
	for i := 3*MaxUndo - 1; i >= 2*MaxUndo; i-- {
		p, ok := u.Pop()
		if !ok || p.Moves != i {
			t.Fatalf("pop gives moves %d (%v), want %d", p.Moves, ok, i)
		}
	}
	if _, ok := u.Pop(); ok {
		t.Fatal("the stack holds more than MaxUndo steps")
	}
}

// A long game with real dice keeps its save loadable: the stack stays at MaxUndo steps, and a save never holds
// more than the load allows. Without the cap the game is lost at the next start of the app.
func TestLongGameWithRealDiceStaysLoadable(t *testing.T) {
	g := newTwoPeople(t)
	for i := range 2 * MaxUndo {
		if err := g.Act(json.RawMessage(`{"enter":[2]}`)); err != nil {
			t.Fatalf("throw %d: %v", i+1, err)
		}
	}
	data, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	var s struct {
		Undo []json.RawMessage `json:"undo"`
	}
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatal(err)
	}
	if len(s.Undo) != MaxUndo {
		t.Errorf("the save holds %d undo steps, want %d", len(s.Undo), MaxUndo)
	}
	h, err := HoldDef(testHold).Load(data)
	if err != nil {
		t.Fatalf("the save of a long game does not load: %v", err)
	}
	for i := range MaxUndo {
		if err := h.Act(json.RawMessage(`{"undo":true}`)); err != nil {
			t.Fatalf("undo %d: %v", i+1, err)
		}
	}
	if err := h.Act(json.RawMessage(`{"undo":true}`)); err == nil {
		t.Error("an undo past MaxUndo steps works")
	}
}

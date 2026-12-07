package dicecore

import (
	"encoding/json"
	"testing"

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

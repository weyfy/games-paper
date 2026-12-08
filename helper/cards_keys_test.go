package main

import (
	"os"
	"strings"
	"testing"
)

// A card over the page holds the keys of a keyboard cover as a sheet does (shell/KeyHold.qml), so a typed letter,
// digit or Backspace changes nothing in the game behind it. The QML tests press the keys: tools/qmltest/tst_cardkeys.qml
// and games/{words,letters,letterstwo,wordsteps}/testdata/tst_cardkeys.qml; the question "End the game for both?"
// (LeaveCard, shown by main.qml) in games/{words,wordsteps}/testdata/tst_leavecard.qml.
func TestCardsHoldTheKeys(t *testing.T) {
	need := map[string][]string{
		"../shell/KeyHold.qml":    {"Keyboard.take(holder)", "Keyboard.give(holder)", "forceActiveFocus()", "Keys.onPressed: (e) => e.accepted = true"},
		"../shell/EndCard.qml":    {"KeyHold { holder: card; on: card.visible }"},
		"../shell/LinkCard.qml":   {"KeyHold { on: parent.visible }"},
		"../shell/WaitCard.qml":   {"KeyHold { holder: wc; on: wc.visible }"},
		"../shell/InviteCard.qml": {"KeyHold { holder: ic; on: ic.visible }"},
		"../shell/DuoEnd.qml":     {"\nEndCard {"},
		"../shell/LeaveCard.qml":  {"KeyHold { holder: lc; on: lc.visible }"},
		"../shell/main.qml":       {"LeaveCard { id: leaveQuestion; app: app; z: 46 }"},
		"../shell/qmldir":         {"KeyHold KeyHold.qml", "LeaveCard LeaveCard.qml"},
	}
	for f, parts := range need {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range parts {
			if !strings.Contains(string(b), p) {
				t.Errorf("%s: no %q: keys would reach the page behind the card", strings.TrimPrefix(f, "../"), p)
			}
		}
	}
}

package link

import (
	"os"
	"strings"
	"testing"
)

// The QML test of the link card (tools/qmltest/tst_brokenview.qml) draws the sentence of brokenView from its own
// copy of the text. When the constant changes, this test asks for the copy to change too.
func TestBrokenViewTextInQMLTest(t *testing.T) {
	b, err := os.ReadFile("../tools/qmltest/tst_brokenview.qml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"`+brokenView+`"`) {
		t.Errorf("tools/qmltest/tst_brokenview.qml does not hold the text of brokenView (link/remote.go): %q", brokenView)
	}
}

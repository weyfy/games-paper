package conquest

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

// TestPageView keeps testdata/view.js, the view the page test (testdata/tst_status.qml) draws, equal to what the
// rules make: four people at one tablet, seat 0 in its attack phase after a battle in which both sides lost an
// army (the longest kind of log line). After a change of the view: GAMES_WRITE_VIEW=1 writes the file again.
//
//	tools/go.sh env GAMES_WRITE_VIEW=1 go test -count=1 -timeout 5m -run TestPageView ./games/conquest/
func TestPageView(t *testing.T) {
	g := position(t, 4, "real")
	cliff, heath := idx(t, "Cliff"), idx(t, "Heath")
	g.Armies[heath] = 3
	act(t, g, `{"attack":{"from":`+itoa(cliff)+`,"to":`+itoa(heath)+`,"dice":3}}`)
	act(t, g, `{"throw":[6,5,2]}`)
	act(t, g, `{"throw":[6,3]}`)
	if g.Last == nil || g.Last.AttLoss != 1 || g.Last.DefLoss != 2 || g.Last.Taken {
		t.Fatalf("the battle: %+v", g.Last)
	}
	raw, err := json.MarshalIndent(g.View(), "", " ")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	b.WriteString("// The view of games/conquest/pageview_test.go (TestPageView): do not edit; GAMES_WRITE_VIEW=1 writes it again.\n")
	b.WriteString("var battle = ")
	b.Write(raw)
	b.WriteString("\n")
	const path = "testdata/view.js"
	if os.Getenv("GAMES_WRITE_VIEW") != "" {
		if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	old, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(old, b.Bytes()) {
		t.Fatalf("%s is not the view the rules make now (%v): write it again with GAMES_WRITE_VIEW=1", path, err)
	}
}

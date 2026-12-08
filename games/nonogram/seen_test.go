package nonogram

import (
	"encoding/json"
	"testing"

	"gamespaper/kit"
)

// withSeen is a good save whose list of seen pictures is seen.
func withSeen(t *testing.T, seen []string) []byte {
	t.Helper()
	g, _ := newGame(json.RawMessage(`{"size":5}`), kit.Rand(9, 9))
	data, _ := g.(*state).Save()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	m["seen"], _ = json.Marshal(seen)
	b, _ := json.Marshal(m)
	return b
}

// N1: a save that lists more seen pictures than four times the pictures there are is refused, even when every
// name is a real picture (the list of names is bounded on load, not only by the file's size).
func TestLoadRefusesTooManySeen(t *testing.T) {
	name := pictures[0].Name
	many := make([]string, 4*len(pictures)+1)
	for i := range many {
		many[i] = name
	}
	if _, err := load(withSeen(t, many)); err == nil {
		t.Fatal("a save with too many seen pictures loaded")
	}
	if _, err := load(withSeen(t, many[1:])); err != nil {
		t.Fatalf("a save at the limit: %v", err)
	}
}

// N3: on load the list keeps only names of drawn pictures, each once, in their order.
func TestLoadFiltersSeen(t *testing.T) {
	a, b := pictures[0].Name, pictures[1].Name
	g, err := load(withSeen(t, []string{"Nothing", a, a, "<b>x</b>", b, a}))
	if err != nil {
		t.Fatal(err)
	}
	if s := g.(*state).Seen; len(s) != 2 || s[0] != a || s[1] != b {
		t.Fatalf("seen after load: %q", s)
	}
}

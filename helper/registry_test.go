package main

import (
	"os"
	"strings"
	"testing"
)

// The list file, the generated registry and the generated qrc must agree (run ./build.sh gen after an edit).
func TestRegistryMatchesList(t *testing.T) {
	data, err := os.ReadFile("../games.list")
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, line := range strings.Split(string(data), "\n") {
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		if line = strings.TrimSpace(line); line != "" {
			ids = append(ids, line)
		}
	}
	defs := registry()
	if len(defs) != len(ids) {
		t.Fatalf("games.list has %d games, the registry %d: run ./build.sh gen", len(ids), len(defs))
	}
	qrc, err := os.ReadFile("../application.qrc")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for i, d := range defs {
		if d.ID != ids[i] || seen[d.ID] {
			t.Errorf("entry %d: registry %q, list %q", i, d.ID, ids[i])
		}
		seen[d.ID] = true
		if d.Title == "" || d.New == nil || d.Load == nil {
			t.Errorf("%s: Def is incomplete", d.ID)
		}
		if !strings.Contains(string(qrc), "<file>games/"+d.ID+"/Page.qml</file>") {
			t.Errorf("%s: Page.qml is not in application.qrc", d.ID)
		}
	}
}

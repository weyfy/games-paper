package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestSelfCheckRunsEveryGame(t *testing.T) {
	var out bytes.Buffer
	defs := registry()
	if err := selfCheck(defs, &out); err != nil {
		t.Fatal(err)
	}
	for _, d := range defs {
		if !strings.Contains(out.String(), d.ID+" ") {
			t.Errorf("no line for %s in:\n%s", d.ID, out.String())
		}
	}
}

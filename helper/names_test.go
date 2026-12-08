package main

import (
	"os"
	"path/filepath"
	"testing"

	"gamespaper/link"
)

// Names hold no control or format character (Unicode classes Cc and Cf): a right-to-left override, NUL and a
// zero-width space are refused where a name comes in, and the room's own check refuses them too.
func TestNamesRefuseHiddenRunes(t *testing.T) {
	for _, n := range []string{"‮Anna", "Ben\x00", "Cl​eo", "a\nb", "Dan⁦"} {
		if okName(n) {
			t.Errorf("okName(%q) is true", n)
		}
		if link.ValidName(n, link.MaxName) {
			t.Errorf("link.ValidName(%q) is true", n)
		}
	}
	for _, n := range []string{"", "Anna", "Jürgen-Zoë", "Ben 2"} {
		if !okName(n) {
			t.Errorf("okName(%q) is false", n)
		}
	}

	r := newRecRig(t, t.TempDir(), evening8)
	defer r.s.stop()
	r.end("ludo", `{"over":true}`, `{"game":"ludo","result":"win","together":true,"me":"‮Anna","other":"Ben"}`)
	if v := r.last(); len(v.Evenings) != 0 && len(v.Evenings[0].Rounds) != 0 {
		t.Fatalf("a round with a hidden rune in a name was written: %+v", v.Evenings[0])
	}
}

// A name in an old sheet that holds such a rune is shown without it; the evening is not dropped.
func TestNamesOldSheetShownWithoutHiddenRunes(t *testing.T) {
	dir := t.TempDir()
	body := `{"v":1,"pair":["‮Anna","Ben\u0000"],"evenings":[{"date":"2026-12-03","rounds":[` +
		`{"game":"ludo","a":"Cl​eo","b":"Dan\u0000","win":"a","at":"20:15","key":"a1"}]}]}`
	if err := os.WriteFile(filepath.Join(dir, eveningsFile), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	r := newRecRig(t, dir, evening8)
	defer r.s.stop()
	if body, n := r.k.last(outNotice); n != 0 {
		t.Errorf("a notice: %q", body)
	}
	rs := r.s.records()
	if rs.eve.Pair != [2]string{"Anna", "Ben"} {
		t.Errorf("pair %q", rs.eve.Pair)
	}
	if len(rs.eve.Evenings) != 1 || len(rs.eve.Evenings[0].Rounds) != 1 {
		t.Fatalf("evenings %+v", rs.eve.Evenings)
	}
	if x := rs.eve.Evenings[0].Rounds[0]; x.A != "Cleo" || x.B != "Dan" {
		t.Errorf("round names %q %q", x.A, x.B)
	}
	if names, _ := filepath.Glob(filepath.Join(dir, "*.bad*")); len(names) != 0 {
		t.Fatalf("put aside: %v", names)
	}
}

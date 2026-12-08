package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

// newRecRigOf: a records rig whose games are stand-ins with these ids.
func newRecRigOf(t *testing.T, dir string, at time.Time, ids ...string) *recRig {
	r := &recRig{t: t, dir: dir, k: &typedSink{}, at: at}
	defs := []kit.Def{}
	for _, id := range ids {
		defs = append(defs, shownDef(id))
	}
	r.s = newServer(defs, dir, r.k.out)
	r.s.now = func() time.Time { return r.at }
	r.s.handle(inReady, `{}`)
	return r
}

// Racetrack alone: the six drawn tracks and the tracks of 15 days, all won. The records file still reads after a
// restart, every game keeps its records, and Racetrack keeps the six tracks and only the day written last.
func TestRecordsRacetrackManyTracks(t *testing.T) {
	dir := t.TempDir()
	r := newRecRigOf(t, dir, evening8, "fourrow", "racetrack")
	r.end("fourrow", `{"mode":"tablet","level":1}`, `{"game":"fourrow","result":"win","top":5}`)
	ids := []string{"t1", "t2", "t3", "t4", "t5", "t6"}
	for d := 1; d <= 15; d++ {
		ids = append(ids, fmt.Sprintf("d202612%02d", d))
	}
	for i, id := range ids {
		r.at = evening8.AddDate(0, 0, i-len(ids)+1)
		v := r.end("racetrack", fmt.Sprintf(`{"track":"%s","moves":%d}`, id, 40-i), `{"game":"racetrack","result":"win"}`)
		if v.End.Best != 40-i {
			t.Fatalf("track %s: best %d, want %d", id, v.End.Best, 40-i)
		}
	}
	// An older day after a newer one (a clock set back) is the day written last: it replaces the newer one.
	if v := r.end("racetrack", `{"track":"d20261203","moves":5}`, `{"game":"racetrack","result":"win"}`); v.End.Best != 5 {
		t.Fatalf("the older day after the newer one: best %d, want 5", v.End.Best)
	}
	if n, _ := r.k.last(outNotice); n != "" {
		t.Errorf("a notice while playing: %q", n)
	}
	r.s.stop()

	r2 := newRecRigOf(t, dir, r.at, "fourrow", "racetrack")
	defer r2.s.stop()
	v := r2.last()
	if n, _ := r2.k.last(outNotice); n != "" {
		t.Errorf("a notice after the restart: %q", n)
	}
	if v.Lines["fourrow"] != "Won 1" || v.Lines["racetrack"] != "Best 5 moves" {
		t.Fatalf("records after a restart: %v", v.Lines)
	}
	best := r2.s.records().rec.Games["racetrack"].Best
	if len(best) != 7 || best["d20261203"] != 5 || best["t1"] != 40 {
		t.Fatalf("racetrack bests: %v", best)
	}
	if names, _ := filepath.Glob(filepath.Join(dir, "*.bad*")); len(names) != 0 {
		t.Fatalf("files put aside: %v", names)
	}
}

// Every best rule keeps a bounded set of kinds: a rule with a kind field lists its kinds, and they stay below
// maxBest. Fed with any kinds a view may say, no game's bests grow past its list and no result is refused.
func TestBestRulesBounded(t *testing.T) {
	ids := []string{}
	for id, rule := range bestRules {
		n := len(rule.kinds)
		if rule.days {
			n++
		}
		switch {
		case rule.kind == "" && n > 0, rule.kind != "" && n == 0:
			t.Errorf("%s: a kind field %q and %d listed kinds", id, rule.kind, n)
		case n > maxBest:
			t.Errorf("%s: %d kinds, more than %d", id, n, maxBest)
		}
		if rule.kind != "" {
			ids = append(ids, id)
		}
	}
	dir := t.TempDir()
	r := newRecRigOf(t, dir, evening8, ids...)
	rnd := rand.New(rand.NewPCG(7, 8))
	for _, id := range ids {
		rule := bestRules[id]
		tries := append([]string{}, rule.kinds...)
		for i := range 30 {
			tries = append(tries, "x"+strconv.Itoa(i), strconv.Itoa(20+i), fmt.Sprintf("d2026%02d%02d", 1+i%12, 1+i))
		}
		for i, k := range tries {
			view := map[string]any{"moves": 50 - i%40, "rows": []int{1}, "misses": 1, "pegs": 2, "turns": 3, "mistakes": 2,
				"won": true, "n": rnd.Int(), rule.kind: k}
			if n, err := strconv.Atoi(k); err == nil {
				view[rule.kind] = n
			}
			b, _ := json.Marshal(view)
			r.end(id, string(b), `{"game":"`+id+`","result":"win"}`)
		}
		g := r.s.records().rec.Games[id]
		limit := len(rule.kinds)
		if rule.days {
			limit++
		}
		if g == nil || len(g.Best) == 0 || len(g.Best) > limit {
			t.Errorf("%s: bests %v (at most %d)", id, g, limit)
		}
	}
	if notes := r.k.all(outNotice); len(notes) != 0 {
		t.Errorf("notices: %q", notes)
	}
	r.s.stop()
	r2 := newRecRigOf(t, dir, evening8, ids...)
	defer r2.s.stop()
	if v := r2.last(); len(v.Lines) != len(ids) || len(r2.k.all(outNotice)) != 0 {
		t.Fatalf("after a restart: lines %v, notices %q", v.Lines, r2.k.all(outNotice))
	}
}

// The helper never writes a file its own load refuses: a change that fails the check is not written, the state
// goes back, the old file stays, and nothing is put aside.
func TestRecordsNeverWriteWhatDoesNotRead(t *testing.T) {
	dir := t.TempDir()
	// A best rule that lists one kind too many, as a rule without a bound would grow.
	old := bestRules["patience"]
	wide := old
	wide.kinds = nil
	for i := range maxBest + 1 {
		wide.kinds = append(wide.kinds, "k"+strconv.Itoa(i))
	}
	bestRules["patience"] = wide
	defer func() { bestRules["patience"] = old }()
	r := newRecRigOf(t, dir, evening8, "fourrow", "patience")
	r.end("fourrow", `{"mode":"tablet","level":1}`, `{"game":"fourrow","result":"win","top":5}`)
	for i := range maxBest {
		r.end("patience", `{"draw":"k`+strconv.Itoa(i)+`","moves":9,"won":true}`, `{"game":"patience","result":"win"}`)
	}
	before, _ := os.ReadFile(filepath.Join(dir, recordsFile))
	v := r.end("patience", `{"draw":"k20","moves":5,"won":true}`, `{"game":"patience","result":"win"}`) // the 21st kind
	if n, _ := r.k.last(outNotice); !strings.Contains(n, "not in the records") {
		t.Errorf("no notice: %q", n)
	}
	if after, _ := os.ReadFile(filepath.Join(dir, recordsFile)); string(after) != string(before) {
		t.Errorf("the file changed:\n%s\n%s", before, after)
	}
	if g := r.s.records().rec.Games["patience"]; len(g.Best) != maxBest || v.End.Best != 0 || v.End.NewBest {
		t.Errorf("the state did not go back: %v %+v", g.Best, v.End)
	}
	// The next good change is written.
	r.end("fourrow", `{"mode":"tablet","level":3}`, `{"game":"fourrow","result":"win","top":5}`)
	r.s.stop()
	r2 := newRecRigOf(t, dir, evening8, "fourrow", "patience")
	defer r2.s.stop()
	if v := r2.last(); v.Lines["fourrow"] != "Won 2" || v.Lines["patience"] != "Best 9 moves" || len(r2.k.all(outNotice)) != 0 {
		t.Fatalf("after a restart: %v %q", v.Lines, r2.k.all(outNotice))
	}
	if names, _ := filepath.Glob(filepath.Join(dir, "*.bad*")); len(names) != 0 {
		t.Fatalf("files put aside: %v", names)
	}

	// The same for tonight's sheet: an evening that would not read back is not written.
	r2.s.handle(inTonight, `{"do":"pair","a":"Anna","b":"Ben"}`)
	eveBefore, _ := os.ReadFile(filepath.Join(dir, eveningsFile))
	r2.s.records().eve.Evenings = append(r2.s.records().eve.Evenings, evening{Date: "1970-01-01", Rounds: []round{}})
	r2.s.handle(inTonight, `{"do":"pair","a":"Cleo","b":"Dan"}`)
	if eveAfter, _ := os.ReadFile(filepath.Join(dir, eveningsFile)); string(eveAfter) != string(eveBefore) {
		t.Errorf("tonight's sheet changed:\n%s\n%s", eveBefore, eveAfter)
	}
	if p := r2.s.records().eve.Pair; p != [2]string{"Anna", "Ben"} {
		t.Errorf("the sheet did not go back: %v", p)
	}
}

// One game's record that fails its check is dropped alone with a notice; the other games keep their records.
func TestRecordsDropOneBadGame(t *testing.T) {
	dir := t.TempDir()
	best := []string{}
	for i := range maxBest + 1 {
		best = append(best, fmt.Sprintf(`"t%d":%d`, i, 30+i))
	}
	os.WriteFile(filepath.Join(dir, recordsFile), []byte(`{"v":1,"games":{`+
		`"fourrow":{"vs":{"3":{"w":2,"l":0,"d":0}}},`+
		`"racetrack":{"best":{`+strings.Join(best, ",")+`},"kind":"t1"},`+
		`"reversi":{"vs":{"0":{"w":1,"l":0,"d":0}}},`+
		`"dots":{"won":-4},"../x":{},`+
		`"ludo":{"won":3}},"days":["2026-12-04"]}`), 0o600)
	r := newRecRigOf(t, dir, evening8, "fourrow", "racetrack", "reversi", "ludo")
	defer r.s.stop()
	v := r.last()
	if v.Lines["fourrow"] != "Won 2" || v.Lines["ludo"] != "Won 3" || v.Lines["racetrack"] != "" || v.Lines["reversi"] != "" {
		t.Errorf("records: %v", v.Lines)
	}
	if n := strings.Join(r.k.all(outNotice), "\n"); !strings.Contains(n, recordsFile+" held 4 bad entries") {
		t.Errorf("notices: %q", n)
	}
}

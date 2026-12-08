package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gamespaper/kit"
)

// A second file put aside never overwrites the first: the first stays <name>.bad, the later one goes to
// <name>.bad.2, and only that second place is replaced by a third. Each notice names the file it kept.
func TestSetAsideKeepsTheFirst(t *testing.T) {
	// A game's save, broken three times.
	dir := t.TempDir()
	for i, body := range []string{`{"n":"first"}`, `{"n":"second"}`, `{"n":"third"}`} {
		os.WriteFile(filepath.Join(dir, "counter.json"), []byte(`{"v":1,"game":"counter","state":`+body+`}`), 0o600)
		k := &sink{}
		s := newServer([]kit.Def{counterDef()}, dir, k.out)
		s.handle(inOpen, `{"game":"counter"}`)
		s.wg.Wait()
		s.stop()
		want := []string{"counter.json.bad.", "counter.json.bad.2.", "counter.json.bad.2."}[i]
		if !k.has("It is kept as " + want) {
			t.Errorf("break %d: the notice does not name %s: %v", i+1, want, k.msgs)
		}
	}
	if !fileHas(filepath.Join(dir, "counter.json.bad"), "first") || !fileHas(filepath.Join(dir, "counter.json.bad.2"), "third") {
		t.Error("the saves kept aside are not the first and the last")
	}

	// The records file and the evenings file, broken three times.
	dir = t.TempDir()
	for i := range 3 {
		mark := []string{"first", "second", "third"}[i]
		os.WriteFile(filepath.Join(dir, recordsFile), []byte(`{{`+mark), 0o600)
		os.WriteFile(filepath.Join(dir, eveningsFile), []byte(`{{`+mark), 0o600)
		r := newRecRig(t, dir, evening8)
		notes := strings.Join(r.k.all(outNotice), "\n")
		r.s.stop()
		for _, f := range []string{recordsFile, eveningsFile} {
			want := []string{f + ".bad;", f + ".bad.2;", f + ".bad.2;"}[i]
			if !strings.Contains(notes, "It is kept as "+want) {
				t.Errorf("break %d of %s: the notice does not name %s: %q", i+1, f, want, notes)
			}
		}
	}
	for _, f := range []string{recordsFile, eveningsFile} {
		if !fileHas(filepath.Join(dir, f+".bad"), "first") || !fileHas(filepath.Join(dir, f+".bad.2"), "third") {
			t.Errorf("%s: the files kept aside are not the first and the last", f)
		}
	}
	if names, _ := filepath.Glob(filepath.Join(dir, "*.bad*")); len(names) != 4 {
		t.Errorf("files put aside: %v", names)
	}
}

// A file that cannot be moved aside (a folder stands in the place of both names) stays where it is: the notice
// says it could not be kept, and nothing in this run writes over it, the game's save nor the records.
func TestSetAsideFailsAndKeepsTheFile(t *testing.T) {
	dir := t.TempDir()
	block := func(name string) {
		t.Helper()
		for _, to := range []string{name + ".bad", name + ".bad.2"} {
			if err := os.MkdirAll(filepath.Join(dir, to, "inside"), 0o700); err != nil {
				t.Fatal(err)
			}
		}
	}
	broken := `{"v":1,"game":"counter","state":{"n":"broken"}}`
	os.WriteFile(filepath.Join(dir, "counter.json"), []byte(broken), 0o600)
	block("counter.json")
	k := &sink{}
	s := newServer([]kit.Def{counterDef()}, dir, k.out)
	s.handle(inOpen, `{"game":"counter"}`)
	s.wg.Wait()
	s.handle(inAct, `{"game":"counter","act":{"add":5}}`)
	s.wg.Wait()
	s.stop()
	if !k.has("It could not be kept aside: it stays as counter.json,") || k.has("It is kept as") {
		t.Errorf("the notice does not say the save could not be kept: %v", k.msgs)
	}
	if k.has("was not saved") {
		t.Errorf("a notice for each save after the first: %v", k.msgs)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "counter.json")); string(b) != broken {
		t.Errorf("the broken save was written over: %s", b)
	}

	// The records and the evenings file.
	dir = t.TempDir()
	for _, f := range []string{recordsFile, eveningsFile} {
		os.WriteFile(filepath.Join(dir, f), []byte(`{{broken`), 0o600)
		block(f)
	}
	r := newRecRig(t, dir, evening8)
	r.s.handle(inTonight, `{"do":"pair","a":"Anna","b":"Ben"}`)
	r.end("fourrow", `{"mode":"two"}`, `{"game":"fourrow","result":"win","top":5}`)
	r.s.handle(inTonight, `{"do":"round","game":"fourrow","win":"a"}`)
	if v := r.last(); len(v.Evenings) == 0 || len(v.Evenings[0].Rounds) != 1 || !v.Stamps[len(v.Stamps)-1] {
		t.Errorf("the records of this run are not on the screen: %+v", v)
	}
	notes := strings.Join(r.k.all(outNotice), "\n")
	r.s.stop()
	for _, f := range []string{recordsFile, eveningsFile} {
		if !strings.Contains(notes, "The records file "+f+" did not read and could not be kept aside") {
			t.Errorf("%s: the notice does not say it could not be kept: %q", f, notes)
		}
		if b, _ := os.ReadFile(filepath.Join(dir, f)); string(b) != `{{broken` {
			t.Errorf("%s was written over: %s", f, b)
		}
	}
	if strings.Contains(notes, "It is kept as") || strings.Contains(notes, "not saved:") {
		t.Errorf("notices: %q", notes)
	}
}

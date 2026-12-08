package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A tablet whose clock lost the time (1970 after a full drain) ends games: no day and no evening of that year is
// written, and a restart with a good clock still has every record.
func TestRecordsClockOutsideTheCentury(t *testing.T) {
	dir := t.TempDir()
	good := evening8
	r := newRecRig(t, dir, good)
	r.end("fourrow", `{"mode":"tablet","level":3,"over":true,"winner":"x"}`, `{"game":"fourrow","result":"win","top":5}`)
	r.end("reversi", `{"mode":"tablet","level":2,"over":true,"winner":"x"}`, `{"game":"reversi","result":"win","top":5}`)
	r.end("ludo", `{"over":true}`, `{"game":"ludo","result":"win","together":true,"me":"Anna","other":"Ben"}`)
	r.s.stop()

	for _, bad := range []time.Time{time.Unix(3600, 0), time.Date(2100, 1, 2, 20, 0, 0, 0, evening8.Location()),
		time.Date(2000, 1, 1, 3, 0, 0, 0, evening8.Location())} { // the last one's evening is 1999-12-31
		r2 := newRecRig(t, dir, bad)
		r2.end("fourrow", `{"mode":"tablet","level":4,"over":true,"winner":"o","n":`+bad.Format("2006")+`}`, `{"game":"fourrow","result":"loss","top":5}`)
		r2.end("ludo", `{"over":true,"n":`+bad.Format("2006")+`}`, `{"game":"ludo","result":"win","together":true,"me":"Anna","other":"Ben"}`)
		if body, _ := r2.k.last(outNotice); !strings.Contains(body, "clock") {
			t.Errorf("%s: no word about the clock: %q", bad, body)
		}
		r2.s.stop()
		for _, f := range []string{recordsFile, eveningsFile} {
			data, _ := os.ReadFile(filepath.Join(dir, f))
			if strings.Contains(string(data), "1970") || strings.Contains(string(data), "2100") || strings.Contains(string(data), "1999") {
				t.Errorf("%s: %s holds a day outside the century: %s", bad, f, data)
			}
		}
	}

	r3 := newRecRig(t, dir, good.Add(time.Hour))
	defer r3.s.stop()
	v := r3.last()
	if body, n := r3.k.last(outNotice); n != 0 {
		t.Errorf("a notice after the restart: %q", body)
	}
	if v.Lines["fourrow"] != "Won 1" || v.Lines["reversi"] != "Won 1" || len(v.Evenings[0].Rounds) != 1 {
		t.Fatalf("records after the restart: lines %v, tonight %+v", v.Lines, v.Evenings[0])
	}
	if names, _ := filepath.Glob(filepath.Join(dir, "*.bad*")); len(names) != 0 {
		t.Fatalf("files put aside: %v", names)
	}
}

// A file written by an older build that holds one bad day or one bad evening loses only that entry; a notice says
// how many entries were left out.
func TestRecordsDropOneBadEntry(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, recordsFile), []byte(`{"v":1,"games":{"fourrow":{"vs":{"3":{"w":2,"l":0,"d":0}}}},`+
		`"days":["1970-01-01","2026-12-03","2026-02-31","2026-12-04"]}`), 0o600)
	os.WriteFile(filepath.Join(dir, eveningsFile), []byte(`{"v":1,"pair":["Anna","Ben"],"evenings":[`+
		`{"date":"1970-01-01","rounds":[{"game":"ludo","a":"Anna","b":"Ben","win":"a","at":"01:00"}]},`+
		`{"date":"2026-12-04","rounds":[{"game":"ludo","a":"Anna","b":"Ben","win":"b","at":"20:00"}]}]}`), 0o600)
	r := newRecRig(t, dir, evening8)
	defer r.s.stop()
	v := r.last()
	if v.Lines["fourrow"] != "Won 2" || !v.Stamps[stampDays-1] || !v.Stamps[stampDays-2] {
		t.Errorf("records: %v, stamps %v", v.Lines, v.Stamps)
	}
	if len(v.Evenings[0].Rounds) != 1 || v.Evenings[0].Rounds[0].Win != "b" || v.Pair != [2]string{"Anna", "Ben"} {
		t.Errorf("tonight: %+v", v.Evenings)
	}
	notes := strings.Join(r.k.all(outNotice), "\n")
	if !strings.Contains(notes, recordsFile+" held 2 bad entries") || !strings.Contains(notes, eveningsFile+" held 1 bad entry") {
		t.Errorf("notices: %q", notes)
	}
	if names, _ := filepath.Glob(filepath.Join(dir, "*.bad*")); len(names) != 0 {
		t.Errorf("files put aside: %v", names)
	}
}

// all: the bodies of every message of one type, oldest first.
func (k *typedSink) all(typ uint32) []string {
	k.mu.Lock()
	defer k.mu.Unlock()
	out := []string{}
	for _, m := range k.msgs {
		if m.typ == typ {
			out = append(out, m.body)
		}
	}
	return out
}

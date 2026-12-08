package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"gamespaper/kit"
)

// One hostile _records.json or _evenings.json per limit of the load. Each row says what the load must do: put
// the file aside, or leave out the bad entries and keep the rest. The check that guards a write must refuse the
// raw file too, so a row fails when either the load's guard or the write's guard is gone.
func TestRecordsHostileFiles(t *testing.T) {
	join := func(n int, f func(i int) string) string {
		parts := make([]string, n)
		for i := range parts {
			parts[i] = f(i)
		}
		return strings.Join(parts, ",")
	}
	day := func(i int) string { return fmt.Sprintf(`"%s"`, evening8.AddDate(0, 0, -i).Format("2006-01-02")) }
	rnd := `{"game":"ludo","a":"Anna","b":"Ben","win":"a","at":"20:00"}`
	eve := func(date string, rounds string) string { return `{"date":"` + date + `","rounds":[` + rounds + `]}` }
	pad := func(body string) string { return body + strings.Repeat(" ", kit.MaxSave+1-len(body)) }

	rows := []struct {
		name, file, body string
		special          string // "fifo": the body waits in a fifo
		aside            bool   // the whole file goes aside
		dropped          int    // else: entries left out
		keep             string // a list line that must stay ("fourrow:Won 2"); "" for none
		evenings         int    // evenings kept (evenings file only)
	}{
		{name: "too many games", file: recordsFile, aside: true,
			body: `{"v":1,"games":{` + join(201, func(i int) string { return fmt.Sprintf(`"g%d":{"won":1}`, i) }) + `},"days":[]}`},
		{name: "too many days", file: recordsFile, dropped: 1, keep: "fourrow:Won 2",
			body: `{"v":1,"games":{"fourrow":{"vs":{"3":{"w":2,"l":0,"d":0}}}},"days":[` + join(maxDays+1, day) + `]}`},
		{name: "too many bests", file: recordsFile, dropped: 1, keep: "fourrow:Won 2",
			body: `{"v":1,"games":{"fourrow":{"vs":{"3":{"w":2,"l":0,"d":0}}},"patience":{"best":{` +
				join(maxBest+1, func(i int) string { return fmt.Sprintf(`"k%d":%d`, i, i) }) + `}}},"days":[]}`},
		{name: "too many best keys", file: recordsFile, dropped: 1, keep: "fourrow:Won 2",
			body: `{"v":1,"games":{"fourrow":{"vs":{"3":{"w":2,"l":0,"d":0}}},"patience":{"bestKey":{` +
				join(maxBest+1, func(i int) string { return fmt.Sprintf(`"k%d":"ab"`, i) }) + `}}},"days":[]}`},
		{name: "level 0", file: recordsFile, dropped: 1, keep: "fourrow:Won 2",
			body: `{"v":1,"games":{"fourrow":{"vs":{"3":{"w":2,"l":0,"d":0}}},"reversi":{"vs":{"0":{"w":1,"l":0,"d":0}}}},"days":[]}`},
		{name: "level 10", file: recordsFile, dropped: 1, keep: "fourrow:Won 2",
			body: `{"v":1,"games":{"fourrow":{"vs":{"3":{"w":2,"l":0,"d":0}}},"reversi":{"vs":{"10":{"w":1,"l":0,"d":0}}}},"days":[]}`},
		{name: "top level 10", file: recordsFile, dropped: 1, keep: "fourrow:Won 2",
			body: `{"v":1,"games":{"fourrow":{"vs":{"3":{"w":2,"l":0,"d":0}}},"reversi":{"top":10,"won":1}},"days":[]}`},
		{name: "too many evenings", file: eveningsFile, dropped: 1, evenings: maxEvenings,
			body: `{"v":1,"pair":["",""],"evenings":[` + join(maxEvenings+1, func(i int) string {
				return eve(evening8.AddDate(0, 0, i-maxEvenings).Format("2006-01-02"), rnd)
			}) + `]}`},
		{name: "too many rounds", file: eveningsFile, dropped: 1, evenings: 2,
			body: `{"v":1,"pair":["",""],"evenings":[` + eve("2026-12-03", join(maxRounds+1, func(int) string { return rnd })) + `,` +
				eve("2026-12-04", rnd) + `]}`},
		{name: "a bad name in a round", file: eveningsFile, dropped: 1, evenings: 1,
			body: `{"v":1,"pair":["",""],"evenings":[` + eve("2026-12-03", strings.Replace(rnd, "Anna", strings.Repeat("a", maxName+1), 1)) + `,` +
				eve("2026-12-04", rnd) + `]}`},
		{name: "a bad name in the pair", file: eveningsFile, dropped: 1, evenings: 1,
			body: `{"v":1,"pair":["Anna","` + strings.Repeat("b", maxName+1) + `"],"evenings":[` + eve("2026-12-04", rnd) + `]}`},
		{name: "a fifo", file: recordsFile, special: "fifo", aside: true,
			body: `{"v":1,"games":{"fourrow":{"won":5}},"days":[]}`},
		{name: "over the size limit", file: recordsFile, aside: true,
			body: pad(`{"v":1,"games":{"fourrow":{"won":5}},"days":[]}`)},
		{name: "evenings over the size limit", file: eveningsFile, aside: true,
			body: pad(`{"v":1,"pair":["Anna","Ben"],"evenings":[]}`)},
	}
	for _, c := range rows {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			p := filepath.Join(dir, c.file)
			if c.special == "fifo" {
				// A fifo whose writer has put a whole file in it: a load that reads it would see good records.
				if err := syscall.Mkfifo(p, 0o600); err != nil {
					t.Skip("no fifo here:", err)
				}
				w, err := os.OpenFile(p, os.O_RDWR, 0)
				if err != nil {
					t.Fatal(err)
				}
				defer w.Close()
				w.Write([]byte(c.body))
				done := make(chan error, 1)
				go func() { _, err := readPlain(p); done <- err }()
				select {
				case err := <-done:
					if err == nil {
						t.Error("readPlain read a fifo")
					}
				case <-time.After(5 * time.Second):
					t.Fatal("readPlain waits on a fifo")
				}
			} else {
				os.WriteFile(p, []byte(c.body), 0o600)
				if len(c.body) > kit.MaxSave {
					if _, err := readPlain(p); err == nil {
						t.Error("readPlain read a file over the size limit")
					}
				}
				// The write's guard: the check refuses the file as it stands.
				var err error
				if c.file == recordsFile {
					var f recFile
					if err = kit.Decode([]byte(c.body), &f); err == nil {
						err = f.check()
					}
				} else {
					var f eveFile
					if err = kit.Decode([]byte(c.body), &f); err == nil {
						err = f.check()
					}
				}
				if err == nil {
					t.Error("the check takes the hostile file")
				}
			}
			r := newRecRigOf(t, dir, evening8, "fourrow", "patience", "reversi", "ludo")
			defer r.s.stop()
			v := r.last()
			notes := strings.Join(r.k.all(outNotice), "\n")
			_, err := os.Lstat(p + ".bad")
			if c.aside {
				if err != nil || !strings.Contains(notes, c.file+" did not read") || len(v.Games) != 0 || len(v.Evenings[0].Rounds) != 0 {
					t.Errorf("not put aside: %v, notices %q, games %+v", err, notes, v.Games)
				}
				return
			}
			if err == nil {
				t.Errorf("put aside: %q", notes)
			}
			if want := c.file + " held " + plural(c.dropped, "bad entry", "bad entries"); !strings.Contains(notes, want) {
				t.Errorf("notices %q, want %q", notes, want)
			}
			if c.keep != "" {
				id, line, _ := strings.Cut(c.keep, ":")
				if v.Lines[id] != line {
					t.Errorf("lines %v, want %s", v.Lines, c.keep)
				}
			}
			rs := r.s.records()
			if c.file == recordsFile && len(rs.rec.Days) > maxDays {
				t.Errorf("%d days kept", len(rs.rec.Days))
			}
			if c.file == eveningsFile {
				if len(rs.eve.Evenings) != c.evenings {
					t.Errorf("%d evenings kept, want %d", len(rs.eve.Evenings), c.evenings)
				}
				if rs.eve.check() != nil {
					t.Errorf("the evenings kept fail the check: %v", rs.eve.check())
				}
			}
			if c.file == recordsFile && rs.rec.check() != nil {
				t.Errorf("the records kept fail the check: %v", rs.rec.check())
			}
		})
	}
}

// The end card's message: a top level of 10 or a name of 13 runes is dropped; nothing is counted.
func TestRecordsHostileEndMessage(t *testing.T) {
	r := newRecRigOf(t, t.TempDir(), evening8, "fourrow", "ludo")
	defer r.s.stop()
	r.s.handle(inOpen, `{"game":"fourrow"}`)
	r.s.wg.Wait()
	r.s.handle(inAct, `{"game":"fourrow","act":{"mode":"tablet","level":3}}`)
	_, before := r.k.last(outRecords)
	for _, m := range []string{
		`{"game":"fourrow","result":"win","top":10}`,
		`{"game":"fourrow","result":"win","top":-1}`,
		`{"game":"fourrow","result":"win","top":5,"together":true,"me":"` + strings.Repeat("ä", maxName+1) + `","other":"Ben"}`,
		`{"game":"fourrow","result":"win","top":5,"together":true,"me":"Anna","other":"` + strings.Repeat("b", maxName+1) + `"}`,
	} {
		r.s.handle(inEnd, m)
	}
	if _, n := r.k.last(outRecords); n != before {
		t.Errorf("a hostile end message was answered")
	}
	if g := r.s.records().rec.Games["fourrow"]; g != nil {
		t.Errorf("a hostile end message was counted: %+v", g)
	}
	// The same message within its limits is counted: a top level of 9, a name of 12 runes.
	r.s.handle(inEnd, `{"game":"fourrow","result":"win","top":9,"me":"`+strings.Repeat("ä", maxName)+`"}`)
	if g := r.s.records().rec.Games["fourrow"]; g == nil || g.Top != 9 {
		t.Errorf("a good end message was not counted: %+v", g)
	}
}

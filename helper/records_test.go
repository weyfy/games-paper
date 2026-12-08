package main

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gamespaper/kit"
)

// shown is a stand-in game: its view is whatever the last act set, so a test can put any end on the screen.
type shown struct{ V json.RawMessage }

func (g *shown) View() any                     { return g.V }
func (g *shown) Act(raw json.RawMessage) error { g.V = append(json.RawMessage{}, raw...); return nil }
func (g *shown) Save() ([]byte, error)         { return g.V, nil }

func shownDef(id string) kit.Def {
	return kit.Def{ID: id, Title: strings.ToUpper(id[:1]) + id[1:],
		New:  func(json.RawMessage, *rand.Rand) (kit.Game, error) { return &shown{V: json.RawMessage(`{}`)}, nil },
		Load: func(data []byte) (kit.Game, error) { return &shown{V: append(json.RawMessage{}, data...)}, nil }}
}

type recRig struct {
	t   *testing.T
	dir string
	k   *typedSink
	s   *server
	at  time.Time
}

func newRecRig(t *testing.T, dir string, at time.Time) *recRig {
	r := &recRig{t: t, dir: dir, k: &typedSink{}, at: at}
	defs := []kit.Def{shownDef("fourrow"), shownDef("patience"), shownDef("ludo"), shownDef("reversi")}
	for _, g := range []string{"categories", "dominoes", "liarsdice", "letterstwo", "sudokurace", "codebreaker", "seabattle", "drawguess"} {
		defs = append(defs, shownDef(g)) // the games of "Try level N?" after an act of their own (P1)
	}
	r.s = newServer(defs, dir, r.k.out)
	r.s.now = func() time.Time { return r.at }
	r.s.handle(inReady, `{}`)
	return r
}

// end puts a finished game with this view on the screen and sends the end card's message.
func (r *recRig) end(game, view, endMsg string) recView {
	r.t.Helper()
	r.s.handle(inOpen, `{"game":"`+game+`"}`)
	r.s.wg.Wait()
	r.s.handle(inAct, `{"game":"`+game+`","act":`+view+`}`)
	r.s.handle(inEnd, endMsg)
	return r.last()
}

func (r *recRig) last() recView {
	r.t.Helper()
	body, n := r.k.last(outRecords)
	if n == 0 {
		r.t.Fatal("no records message")
	}
	var v recView
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		r.t.Fatal(err)
	}
	return v
}

var evening8 = time.Date(2026, 12, 4, 20, 15, 0, 0, time.Local)

// The records file: new, read back after a restart, whole on disk.
func TestRecordsNewAndReadBack(t *testing.T) {
	dir := t.TempDir()
	r := newRecRig(t, dir, evening8)
	if v := r.last(); len(v.Games) != 0 || len(v.Stamps) != stampDays {
		t.Fatalf("a new tablet has records: %+v", v)
	}
	if _, err := os.Stat(filepath.Join(dir, recordsFile)); !os.IsNotExist(err) {
		t.Fatal("the records file was written before any record")
	}
	v := r.end("fourrow", `{"mode":"tablet","level":3,"over":true,"winner":"x"}`, `{"game":"fourrow","result":"win","top":5}`)
	if v.End == nil || !v.End.Vs || v.End.Level != 3 || v.End.Stars != 3 || v.End.Next != 4 || v.End.Result != "win" {
		t.Fatalf("end after a win at level 3: %+v", v.End)
	}
	if v.Lines["fourrow"] != "Won 1" {
		t.Fatalf("list line %q", v.Lines["fourrow"])
	}
	// The same end card again (the game reopened) counts nothing new.
	r.s.handle(inEnd, `{"game":"fourrow","result":"win","top":5}`)
	if v := r.last(); v.Lines["fourrow"] != "Won 1" {
		t.Fatalf("a reopened end counted twice: %q", v.Lines["fourrow"])
	}
	r.end("fourrow", `{"mode":"tablet","level":4,"over":true,"winner":"o"}`, `{"game":"fourrow","result":"loss","top":5}`)
	r.s.stop()

	r2 := newRecRig(t, dir, evening8.Add(time.Hour))
	v = r2.last()
	if len(v.Games) != 1 || v.Games[0].ID != "fourrow" || len(v.Games[0].Vs) != 2 ||
		v.Games[0].Vs[0].Level != 3 || v.Games[0].Vs[0].W != 1 || v.Games[0].Vs[1].Level != 4 || v.Games[0].Vs[1].L != 1 {
		t.Fatalf("records after a restart: %+v", v.Games)
	}
	if !v.Stamps[stampDays-1] || v.Stamps[0] {
		t.Fatalf("stamps: %v", v.Stamps)
	}
	names, _ := filepath.Glob(filepath.Join(dir, "*"))
	for _, n := range names {
		if strings.HasSuffix(n, ".tmp") {
			t.Fatalf("a temporary file is left: %v", names)
		}
	}
	data, _ := os.ReadFile(filepath.Join(dir, recordsFile))
	var f recFile
	if err := kit.Decode(data, &f); err != nil || f.check() != nil {
		t.Fatalf("the file on disk is not whole: %v %s", err, data)
	}
	r2.s.stop()
}

// A broken file does not stop the app: records start empty, the file is kept as .bad, a notice says so.
func TestRecordsBrokenFile(t *testing.T) {
	for name, body := range map[string]string{
		"not json": `{{{`,
		"other v":  `{"v":2,"games":{},"days":[]}`,
		"extra":    `{"v":1,"games":{},"days":[],"x":1}`,
		"oversize": `{"v":1,"games":{},"days":[],"pad":"` + strings.Repeat("a", kit.MaxSave) + `"}`,
	} {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, recordsFile), []byte(body), 0o600)
		r := newRecRig(t, dir, evening8)
		if v := r.last(); len(v.Games) != 0 {
			t.Errorf("%s: records from a broken file: %+v", name, v.Games)
		}
		if _, err := os.Stat(filepath.Join(dir, recordsFile+".bad")); err != nil {
			t.Errorf("%s: the broken file was not kept: %v", name, err)
		}
		if body, n := r.k.last(outNotice); n == 0 || !strings.Contains(body, recordsFile+".bad") {
			t.Errorf("%s: no notice: %q", name, body)
		}
		// The app goes on: a new record is written whole beside the kept file.
		r.end("fourrow", `{"mode":"tablet","level":1}`, `{"game":"fourrow","result":"win","top":5}`)
		r.s.stop()
		r2 := newRecRig(t, dir, evening8)
		if v := r2.last(); v.Lines["fourrow"] != "Won 1" {
			t.Errorf("%s: no new record after the broken file: %+v", name, v.Lines)
		}
		r2.s.stop()
	}
	// A symlink in the file's place is not followed.
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "elsewhere"), []byte(`{"v":1,"games":{"fourrow":{"won":3}},"days":[]}`), 0o600)
	os.Symlink(filepath.Join(dir, "elsewhere"), filepath.Join(dir, recordsFile))
	r := newRecRig(t, dir, evening8)
	if v := r.last(); len(v.Games) != 0 {
		t.Errorf("a symlinked records file was read: %+v", v.Games)
	}
	r.s.stop()
}

// A write is whole or not at all: a write that fails leaves the old file as it was and no temporary file.
func TestRecordsWholeWrite(t *testing.T) {
	dir := t.TempDir()
	if err := writeWhole(dir, recordsFile, recFile{V: 1, Games: map[string]*gameRec{"fourrow": {Won: 1}}, Days: []string{}}); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(dir, recordsFile))
	// A value that does not encode fails before the file is touched.
	if err := writeWhole(dir, recordsFile, map[string]any{"x": func() {}}); err == nil {
		t.Fatal("a write of a bad value did not fail")
	}
	// A folder that takes no new file: the old file stays whole.
	os.Chmod(dir, 0o500)
	err := writeWhole(dir, recordsFile, recFile{V: 1, Games: map[string]*gameRec{"fourrow": {Won: 2}}, Days: []string{}})
	os.Chmod(dir, 0o700)
	if err == nil && os.Getuid() != 0 {
		t.Fatal("a write into a read-only folder did not fail")
	}
	after, _ := os.ReadFile(filepath.Join(dir, recordsFile))
	if os.Getuid() != 0 && string(after) != string(before) {
		t.Fatalf("a failed write changed the file: %s", after)
	}
	names, _ := filepath.Glob(filepath.Join(dir, "*"))
	if len(names) != 1 {
		t.Fatalf("files after the writes: %v", names)
	}
	// The write goes through a new file and a rename: the file is a new file, not the old one changed.
	fi1, _ := os.Stat(filepath.Join(dir, recordsFile))
	writeWhole(dir, recordsFile, recFile{V: 1, Games: map[string]*gameRec{}, Days: []string{}})
	fi2, _ := os.Stat(filepath.Join(dir, recordsFile))
	if os.SameFile(fi1, fi2) {
		t.Fatal("the write changed the old file in place")
	}
}

// "New best": only when an earlier best is beaten, and again when the same end card shows after a reopen.
func TestRecordsNewBest(t *testing.T) {
	r := newRecRig(t, t.TempDir(), evening8)
	defer r.s.stop()
	v := r.end("patience", `{"draw":1,"moves":120,"won":true}`, `{"game":"patience","result":"win"}`)
	if v.End.NewBest || v.End.Best != 120 || v.End.Unit != "moves" || v.Lines["patience"] != "Best 120 moves" {
		t.Fatalf("first solve: %+v %q", v.End, v.Lines["patience"])
	}
	v = r.end("patience", `{"draw":1,"moves":90,"won":true}`, `{"game":"patience","result":"win"}`)
	if !v.End.NewBest || v.End.Best != 90 || v.Lines["patience"] != "Best 90 moves" {
		t.Fatalf("a better solve: %+v %q", v.End, v.Lines["patience"])
	}
	r.s.handle(inEnd, `{"game":"patience","result":"win"}`) // the same end card after a reopen
	if v := r.last(); !v.End.NewBest {
		t.Fatal("the reopened end card lost its New best")
	}
	v = r.end("patience", `{"draw":1,"moves":95,"won":true}`, `{"game":"patience","result":"win"}`)
	if v.End.NewBest || v.End.Best != 90 {
		t.Fatalf("a worse solve: %+v", v.End)
	}
	v = r.end("patience", `{"draw":3,"moves":200,"won":true}`, `{"game":"patience","result":"win"}`)
	if v.End.NewBest || v.End.Best != 200 {
		t.Fatalf("another deal keeps its own best: %+v", v.End)
	}
	v = r.end("patience", `{"draw":1,"moves":10,"over":true}`, `{"game":"patience","result":"loss"}`)
	if v.End.NewBest || v.End.Best == 10 {
		t.Fatalf("a lost game set a best: %+v", v.End)
	}
}

// The next-level offer: after a win against the tablet below the top level, for a game whose Again keeps a level.
func TestRecordsNextLevel(t *testing.T) {
	r := newRecRig(t, t.TempDir(), evening8)
	defer r.s.stop()
	cases := []struct {
		game, view, msg string
		next            int
	}{
		{"fourrow", `{"mode":"tablet","level":3}`, `{"game":"fourrow","result":"win","top":5}`, 4},
		{"fourrow", `{"mode":"tablet","level":5}`, `{"game":"fourrow","result":"win","top":5}`, 0},
		{"fourrow", `{"mode":"tablet","level":2}`, `{"game":"fourrow","result":"loss","top":5}`, 0},
		{"fourrow", `{"mode":"two","level":2}`, `{"game":"fourrow","result":"win","top":5}`, 0},
		{"reversi", `{"mode":"tablet","level":1,"n":1}`, `{"game":"reversi","result":"win","top":4}`, 2},
		// Games whose own Again goes on with an act; "Try level N?" starts a new game (P1).
		{"categories", `{"mode":"tablet","level":1,"rounds":3}`, `{"game":"categories","result":"win","top":3}`, 2},
		{"dominoes", `{"mode":"tablet","level":2,"target":100}`, `{"game":"dominoes","result":"win","top":3}`, 3},
		{"dominoes", `{"mode":"tablet","level":3,"target":100}`, `{"game":"dominoes","result":"win","top":3}`, 0},
		{"liarsdice", `{"mode":"tablet","level":1}`, `{"game":"liarsdice","result":"win","top":3}`, 2},
		{"liarsdice", `{"mode":"linked","level":0}`, `{"game":"liarsdice","result":"win","top":3,"together":true}`, 0},
		{"letterstwo", `{"mode":"tablet","level":2,"lang":"en","rounds":3}`, `{"game":"letterstwo","result":"win","top":3}`, 3},
		{"sudokurace", `{"mode":"tablet","level":"easy","pace":1}`, `{"game":"sudokurace","result":"win","top":3}`, 2},
		{"sudokurace", `{"mode":"tablet","level":"hard","pace":2}`, `{"game":"sudokurace","result":"loss","top":3}`, 0},
		{"codebreaker", `{"mode":"tablet","level":2,"role":"make"}`, `{"game":"codebreaker","result":"win","top":3}`, 3},
		{"seabattle", `{"mode":"tablet","level":1}`, `{"game":"seabattle","result":"win","top":3}`, 2},
		{"drawguess", `{"mode":"tablet","level":1}`, `{"game":"drawguess","result":"win","top":3}`, 0},
		// A table of seats: the person's seat decides, whatever the card said.
		{"ludo", `{"players":[{"tablet":false,"level":0},{"tablet":true,"level":2}],"won":0}`, `{"game":"ludo","result":"win","top":3}`, 3},
		{"ludo", `{"players":[{"tablet":false,"level":0},{"tablet":true,"level":2}],"won":1,"x":1}`, `{"game":"ludo","result":"win","top":3}`, 0},
	}
	for i, c := range cases {
		v := r.end(c.game, c.view, c.msg)
		if v.End.Next != c.next {
			t.Errorf("case %d: next %d, want %d (%+v)", i, v.End.Next, c.next, v.End)
		}
	}
	if v := r.last(); v.End.Result != "loss" {
		t.Errorf("a table game the tablet won reads %q", v.End.Result)
	}
}

// Tonight's sheet: a together round is noted by itself, a shared-tablet round by one tap; both survive a
// restart; a round after midnight belongs to the evening before; the next evening starts empty.
func TestTonightAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	r := newRecRig(t, dir, evening8)
	r.s.handle(inTonight, `{"do":"pair","a":"Anna","b":"Ben"}`)
	v := r.end("fourrow", `{"mode":"two"}`, `{"game":"fourrow","result":"win","top":5}`)
	if !v.End.Shared || v.End.Noted != "" {
		t.Fatalf("a shared-tablet end: %+v", v.End)
	}
	r.s.handle(inTonight, `{"do":"round","game":"fourrow","win":"b"}`)
	r.s.handle(inTonight, `{"do":"round","game":"fourrow","win":"a"}`) // a second tap changes nothing
	if v := r.last(); v.End == nil || v.End.Noted != "b" || len(v.Evenings[0].Rounds) != 1 {
		t.Fatalf("after the tap: %+v", v)
	}
	r.at = evening8.Add(5 * time.Hour) // 01:15 the next day
	r.end("reversi", `{"mode":"linked","n":2}`, `{"game":"reversi","result":"win","together":true,"me":"Cleo","other":"Dan"}`)
	r.s.stop()

	r2 := newRecRig(t, dir, evening8.Add(5*time.Hour+10*time.Minute))
	v = r2.last()
	ev := v.Evenings[0]
	if ev.Label != "Tonight" || ev.Date != "2026-12-04" || len(ev.Rounds) != 2 {
		t.Fatalf("tonight after a restart: %+v", v.Evenings)
	}
	if ev.Rounds[0].A != "Anna" || ev.Rounds[0].Win != "b" || ev.Rounds[1].A != "Cleo" || ev.Rounds[1].B != "Dan" || ev.Rounds[1].Win != "a" {
		t.Fatalf("rounds: %+v", ev.Rounds)
	}
	if v.Pair != [2]string{"Anna", "Ben"} {
		t.Fatalf("pair: %v", v.Pair)
	}
	r2.s.stop()
	r3 := newRecRig(t, dir, evening8.Add(22*time.Hour)) // the next evening, 18:15
	v = r3.last()
	if len(v.Evenings) != 2 || v.Evenings[0].Label != "Tonight" || len(v.Evenings[0].Rounds) != 0 || len(v.Evenings[1].Rounds) != 2 {
		t.Fatalf("the next evening: %+v", v.Evenings)
	}
	if v.Evenings[1].Label != "Fri 4 Dec" {
		t.Fatalf("label of the evening before: %q", v.Evenings[1].Label)
	}
	r3.s.stop()
}

// Clear records asks once on the screen; the helper clears the records and keeps tonight's sheet.
func TestRecordsClear(t *testing.T) {
	dir := t.TempDir()
	r := newRecRig(t, dir, evening8)
	r.end("fourrow", `{"mode":"tablet","level":1}`, `{"game":"fourrow","result":"win","top":5}`)
	r.s.handle(inRecords, `{"do":"clear"}`)
	if v := r.last(); len(v.Games) != 0 || v.Stamps[stampDays-1] {
		t.Fatalf("after clear: %+v", v)
	}
	r.s.stop()
	r2 := newRecRig(t, dir, evening8)
	if v := r2.last(); len(v.Games) != 0 {
		t.Fatalf("cleared records came back: %+v", v.Games)
	}
	r2.s.stop()
}

// No game of this build has the records files' names; nothing but the two files is written.
func TestRecordsFilesStayHome(t *testing.T) {
	for _, d := range registry() {
		if d.ID+".json" == recordsFile || d.ID+".json" == eveningsFile {
			t.Fatalf("game %s meets a records file", d.ID)
		}
	}
	dir := t.TempDir()
	r := newRecRig(t, dir, evening8)
	r.s.handle(inTonight, `{"do":"pair","a":"Anna","b":"Ben"}`)
	r.end("patience", `{"draw":1,"moves":50,"won":true}`, `{"game":"patience","result":"win"}`)
	r.s.stop()
	names, _ := filepath.Glob(filepath.Join(dir, "*"))
	want := map[string]bool{recordsFile: true, eveningsFile: true, "patience.json": true}
	for _, n := range names {
		if !want[filepath.Base(n)] {
			t.Errorf("unexpected file %s", n)
		}
	}
	// Hostile messages are dropped.
	r2 := newRecRig(t, dir, evening8)
	for _, m := range []string{`{{`, `{"game":"../x","result":"win"}`, `{"game":"fourrow","result":"crown"}`,
		`{"game":"fourrow","result":"win","top":99}`, `{"game":"fourrow","result":"win","me":"` + strings.Repeat("a", 40) + `"}`} {
		r2.s.handle(inEnd, m)
	}
	r2.s.handle(inTonight, `{"do":"pair","a":"`+strings.Repeat("b", 40)+`","b":"x"}`)
	r2.s.handle(inTonight, `{"do":"round","game":"fourrow","win":"a"}`) // no end card on screen
	r2.s.stop()
	if v := r2.last(); v.Pair != [2]string{"Anna", "Ben"} || len(v.Evenings[0].Rounds) != 0 {
		t.Fatalf("a hostile message changed something: %+v", v)
	}
}

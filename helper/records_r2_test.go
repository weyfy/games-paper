package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gamespaper/link"
)

// A clock that once ran ahead: the track of 2099-12-31 is won, then the clock is right again and the track of
// 2026-12-09 is won. The day written last wins: the records keep only the second day's best, the end view shows
// it, and a restart keeps it.
func TestRecordsDayBestNewestWritten(t *testing.T) {
	dir := t.TempDir()
	loc := evening8.Location()
	r := newRecRigOf(t, dir, time.Date(2099, 12, 31, 20, 0, 0, 0, loc), "racetrack")
	if v := r.end("racetrack", `{"track":"d20991231","moves":26}`, `{"game":"racetrack","result":"win"}`); v.End == nil || v.End.Best != 26 {
		t.Fatalf("the day of 2099: end %+v", v.End)
	}
	r.at = time.Date(2026, 12, 9, 20, 0, 0, 0, loc)
	v := r.end("racetrack", `{"track":"d20261209","moves":31}`, `{"game":"racetrack","result":"win"}`)
	if v.End == nil || v.End.Best != 31 || v.End.Unit != "moves" {
		t.Fatalf("the day of 2026-12-09: end %+v, want best 31 moves", v.End)
	}
	best := r.s.records().rec.Games["racetrack"].Best
	if len(best) != 1 || best["d20261209"] != 31 {
		t.Fatalf("racetrack bests: %v, want only d20261209", best)
	}
	r.s.stop()
	r2 := newRecRigOf(t, dir, r.at, "racetrack")
	defer r2.s.stop()
	if v := r2.last(); v.Lines["racetrack"] != "Best 31 moves" {
		t.Fatalf("after a restart: %v", v.Lines)
	}
	if names, _ := filepath.Glob(filepath.Join(dir, "*.bad*")); len(names) != 0 {
		t.Fatalf("files put aside: %v", names)
	}
}

// One bad round among three: the evening keeps its two good rounds, and the notice counts one bad entry.
func TestRecordsDropOneBadRound(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, eveningsFile), []byte(`{"v":1,"pair":["Anna","Ben"],"evenings":[{"date":"2026-12-04","rounds":[`+
		`{"game":"ludo","a":"Anna","b":"Ben","win":"a","at":"20:00"},`+
		`{"game":"ludo","a":"Anna","b":"Ben","win":"x","at":"20:05"},`+
		`{"game":"ludo","a":"Anna","b":"Ben","win":"b","at":"20:10"}]}]}`), 0o600)
	r := newRecRig(t, dir, evening8)
	defer r.s.stop()
	v := r.last()
	rs := v.Evenings[0].Rounds
	if v.Evenings[0].Date != "2026-12-04" || len(rs) != 2 || rs[0].At != "20:00" || rs[1].At != "20:10" {
		t.Fatalf("tonight: %+v", v.Evenings[0])
	}
	notes := strings.Join(r.k.all(outNotice), "\n")
	if !strings.Contains(notes, eveningsFile+" held 1 bad entry.") {
		t.Errorf("notices: %q", notes)
	}
	if names, _ := filepath.Glob(filepath.Join(dir, "*.bad*")); len(names) != 0 {
		t.Errorf("files put aside: %v", names)
	}
}

// The write path over its limits: 75 days with a finished game, a round on each of the last 12 evenings and 205
// rounds on the last one. Each write trims (days, evenings, rounds), so nothing is refused: the newest day,
// evening and round are kept, no notice comes, and the file loads again after a restart without a notice. A pair
// of names typed and a name from the room's table that the records would refuse are kept out on the way.
func TestRecordsWritePathKeepsTheNewest(t *testing.T) {
	dir := t.TempDir()
	first := evening8.AddDate(0, 0, -74)
	r := newRecRigOf(t, dir, first, "fourrow", "ludo")
	r.s.handle(inTonight, `{"do":"pair","a":"Anna","b":"Ben"}`)
	r.s.handle(inTonight, `{"do":"pair","a":"`+strings.Repeat("a", maxName+1)+`","b":"Ben"}`)
	// A round with the names of a room's table, one of them too long, as ended writes it.
	room := &link.Lobby{Table: &link.Table{Game: "ludo", Seat: 0, Names: []string{strings.Repeat("c", maxName+1), "Dan"}}}
	me, other := tableNames(endMsg{Game: "ludo", Result: "win", Together: true, Me: "Anna", Other: "Ben"}, room)
	r.s.noteRound(first.AddDate(0, 0, 75-12), round{Game: "ludo", A: me, B: other, Win: "a", Key: "0a"})
	n := 0
	for d := 0; d < 75; d++ {
		day := first.AddDate(0, 0, d)
		r.at = day
		n++
		r.end("fourrow", fmt.Sprintf(`{"mode":"tablet","level":1,"n":%d}`, n), `{"game":"fourrow","result":"win","top":5}`)
		if d < 75-12 {
			continue
		}
		rounds := 1
		if d == 74 {
			rounds = maxRounds + 5
		}
		for i := 0; i < rounds; i++ {
			r.at = day.Add(time.Duration(i) * time.Minute)
			n++
			r.end("ludo", fmt.Sprintf(`{"over":true,"n":%d}`, n), `{"game":"ludo","result":"win","together":true,"me":"Anna","other":"Ben"}`)
		}
	}
	if notes := r.k.all(outNotice); len(notes) != 0 {
		t.Fatalf("notices while writing: %q", notes)
	}
	if p := r.s.records().eve.Pair; p != [2]string{"Anna", "Ben"} {
		t.Fatalf("pair %q", p)
	}
	lastDay, lastEve := r.at.Format("2006-01-02"), eveningOf(r.at)
	lastAt := r.at.Format("15:04")
	firstEve := eveningOf(first.AddDate(0, 0, 75-maxEvenings))
	check := func(when string, rs *recState) {
		t.Helper()
		days, evs := rs.rec.Days, rs.eve.Evenings
		if len(days) != maxDays || days[len(days)-1] != lastDay {
			t.Errorf("%s: %d days, the newest %q, want %d and %q", when, len(days), days[len(days)-1], maxDays, lastDay)
		}
		if len(evs) != maxEvenings || evs[0].Date != firstEve || evs[len(evs)-1].Date != lastEve {
			t.Fatalf("%s: %d evenings from %s to %s, want %d from %s to %s", when, len(evs), evs[0].Date, evs[len(evs)-1].Date,
				maxEvenings, firstEve, lastEve)
		}
		rounds := evs[len(evs)-1].Rounds
		if len(rounds) != maxRounds || rounds[len(rounds)-1].At != lastAt || rounds[0].At != day0At(r.at, maxRounds) {
			t.Errorf("%s: tonight holds %d rounds, from %s to %s; want %d to %s", when, len(rounds), rounds[0].At,
				rounds[len(rounds)-1].At, maxRounds, lastAt)
		}
	}
	check("after writing", r.s.records())
	r.s.stop()
	r2 := newRecRigOf(t, dir, r.at, "fourrow", "ludo")
	defer r2.s.stop()
	r2.last()
	if notes := r2.k.all(outNotice); len(notes) != 0 {
		t.Fatalf("notices after the restart: %q", notes)
	}
	check("after the restart", r2.s.records())
}

// day0At: the clock of the oldest round kept when the last of count rounds, one a minute, was at last.
func day0At(last time.Time, count int) string {
	return last.Add(-time.Duration(count-1) * time.Minute).Format("15:04")
}

// A pair of names typed on the shared tablet that the records would refuse changes nothing: no notice, the old
// pair stays, and a round after it is written.
func TestRecordsPairNamesTyped(t *testing.T) {
	dir := t.TempDir()
	r := newRecRigOf(t, dir, evening8, "ludo")
	defer r.s.stop()
	r.s.handle(inTonight, `{"do":"pair","a":"Anna","b":"Ben"}`)
	for _, bad := range []string{strings.Repeat("a", maxName+1), "Cleo\u202e", "Dan\u0000"} {
		r.s.handle(inTonight, `{"do":"pair","a":"`+bad+`","b":"Ben"}`)
		r.s.handle(inTonight, `{"do":"pair","a":"Anna","b":"`+bad+`"}`)
	}
	if notes := r.k.all(outNotice); len(notes) != 0 {
		t.Fatalf("notices: %q", notes)
	}
	if p := r.s.records().eve.Pair; p != [2]string{"Anna", "Ben"} {
		t.Fatalf("pair %q", p)
	}
}

// The names of the room's table: a name the records would refuse becomes "This tablet" or "The other", and the
// round with it is written without a notice.
func TestRecordsTableNamesFromTheRoom(t *testing.T) {
	m := endMsg{Game: "ludo", Result: "win", Together: true, Me: "Anna", Other: "Ben"}
	table := func(names ...string) *link.Lobby {
		return &link.Lobby{Table: &link.Table{Game: "ludo", Seat: 0, Names: names}}
	}
	for _, c := range []struct {
		l         *link.Lobby
		me, other string
	}{
		{nil, "Anna", "Ben"},
		{table("Cleo", "Dan"), "Cleo", "Dan"},
		{table(strings.Repeat("c", maxName+1), "Dan"), "This tablet", "Dan"},
		{table("Cleo\u202e", "Dan"), "This tablet", "Dan"},
		{table("Cleo", "Dan\u200b"), "Cleo", "The other"},
		{table("", ""), "This tablet", "The other"},
	} {
		me, other := tableNames(m, c.l)
		if me != c.me || other != c.other {
			t.Errorf("table %+v: names %q and %q, want %q and %q", c.l, me, other, c.me, c.other)
		}
		if !okName(me) || !okName(other) {
			t.Errorf("table %+v: a name the records refuse: %q %q", c.l, me, other)
		}
	}
}

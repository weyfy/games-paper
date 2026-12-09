package main

// Records and the evening's sheet (docs/play-together.md, "Records and tonight's sheet"). Everything stays on this
// tablet: two files beside the saved games, written whole (a new file, then a rename). Nothing goes to the room
// or to the other tablet. A file that does not read is moved aside to <name>.bad (a second one to <name>.bad.2) and
// the app starts empty.
//
// The screen tells the helper when an end card shows (message 6); the helper reads the game's own view to say
// against what the game was played (the tablet at a level, alone, two people), who won, and whether a best
// fell, and answers with message 106.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"gamespaper/kit"
	"gamespaper/link"
)

const (
	inEnd      = 6   // {game, result, top, together, me, other}: an end card shows
	inTonight  = 7   // {do: "pair", a, b} | {do: "round", game, win: "a"|"b"|"draw"}
	inRecords  = 8   // {do: "get"|"clear"}
	outRecords = 106 // recView
)

// The two files. A game id starts with a letter, so these names never meet a game's save.
const (
	recordsFile  = "_records.json"
	eveningsFile = "_evenings.json"
	maxDays      = 60 // days with a finished game, kept for the stamps
	stampDays    = 14 // the Records page shows the last two weeks
	maxEvenings  = 10 // evenings kept: tonight and the nine before
	maxRounds    = 200
	maxName      = 12 // as the name keypad (shell/KeyPad.qml)
	eveningTurn  = 6  // a round before 06:00 belongs to the evening before
)

type wld struct {
	W int `json:"w"`
	L int `json:"l"`
	D int `json:"d"`
}

// gameRec is one game's record.
type gameRec struct {
	Vs      map[string]*wld   `json:"vs,omitempty"`      // level → games against the tablet
	Won     int               `json:"won,omitempty"`     // alone: won or solved
	Lost    int               `json:"lost,omitempty"`    // alone: lost
	Best    map[string]int    `json:"best,omitempty"`    // per kind (size, deal, language; "" for one kind)
	BestKey map[string]string `json:"bestKey,omitempty"` // the end that set it, so the card says "New best" again on a reopen
	Kind    string            `json:"kind,omitempty"`    // the kind of the last best, for the list line
	Last    string            `json:"last,omitempty"`    // the last end counted: a reopened end card counts once
	Top     int               `json:"top,omitempty"`     // the game's highest level, for the level names (shell/Levels.qml)
}

type recFile struct {
	V     int                 `json:"v"`
	Games map[string]*gameRec `json:"games"`
	Days  []string            `json:"days"` // YYYY-MM-DD, oldest first
}

type round struct {
	Game string `json:"game"`
	A    string `json:"a"`
	B    string `json:"b"`
	Win  string `json:"win"` // "a", "b" or "draw"
	At   string `json:"at"`  // HH:MM, the tablet's clock
	Key  string `json:"key,omitempty"`
}

type evening struct {
	Date   string  `json:"date"`
	Rounds []round `json:"rounds"`
}

type eveFile struct {
	V        int       `json:"v"`
	Pair     [2]string `json:"pair"` // the two names typed for one shared tablet
	Evenings []evening `json:"evenings"`
}

// endInfo is what the end card shows beside the game's own words.
type endInfo struct {
	Game    string `json:"game"`
	Result  string `json:"result"` // win, loss, draw: for the person at this tablet
	Vs      bool   `json:"vs"`     // against the tablet
	Level   int    `json:"level"`
	Stars   int    `json:"stars"` // levels beaten: one star each
	Next    int    `json:"next"`  // the level a "Try level N?" starts; 0: no offer
	NewBest bool   `json:"newBest"`
	Best    int    `json:"best"`
	Unit    string `json:"unit"`
	Shared  bool   `json:"shared"` // two people on this tablet: the card asks who won, for tonight's sheet
	Noted   string `json:"noted"`  // the round is on tonight's sheet: a, b or draw
}

type recState struct {
	rec      recFile
	eve      eveFile
	ends     map[string]string // game → key of the end card on screen now
	broken   []string          // what the load found: one notice each (a file moved aside, entries left out)
	clockOff bool              // the notice about a clock outside 2000 to 2099 was given
}

// ---- loading and writing ----

// clone: a copy that shares nothing a change of the records touches, kept to go back to when a change would
// make a file the load refuses.
func (r *recFile) clone() recFile {
	c := recFile{V: r.V, Games: make(map[string]*gameRec, len(r.Games)), Days: slices.Clone(r.Days)}
	for id, g := range r.Games {
		if g == nil {
			c.Games[id] = nil
			continue
		}
		h := *g
		h.Best, h.BestKey = maps.Clone(g.Best), maps.Clone(g.BestKey)
		if g.Vs != nil {
			h.Vs = make(map[string]*wld, len(g.Vs))
			for lv, w := range g.Vs {
				if w != nil {
					x := *w
					w = &x
				}
				h.Vs[lv] = w
			}
		}
		c.Games[id] = &h
	}
	return c
}

// clone: rounds are only added at the end or dropped at the front, so copies of the slices are enough.
func (e *eveFile) clone() eveFile {
	c := *e
	c.Evenings = slices.Clone(e.Evenings)
	return c
}

func emptyRecords() recFile  { return recFile{V: 1, Games: map[string]*gameRec{}, Days: []string{}} }
func emptyEvenings() eveFile { return eveFile{V: 1, Evenings: []evening{}} }

// readPlain reads a small file of ours. Every check assumes a hostile file: no symlink, no fifo, a size limit.
func readPlain(p string) ([]byte, error) {
	f, err := os.OpenFile(p, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		if errors.Is(err, syscall.ELOOP) {
			return nil, errors.New("not a plain file")
		}
		return nil, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, errors.New("not a plain file")
	}
	data, err := io.ReadAll(io.LimitReader(f, kit.MaxSave+1))
	if err != nil {
		return nil, err
	}
	if len(data) > kit.MaxSave {
		return nil, errors.New("file too large")
	}
	return data, nil
}

// writeWhole writes a file whole or not at all: a new file in the same folder, synced, then renamed over the old.
func writeWhole(dir, name string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if len(data) > kit.MaxSave {
		return errors.New("too large")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, name+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, name))
}

var (
	dateRx  = regexp.MustCompile(`^20[0-9]{2}-[01][0-9]-[0-3][0-9]$`)
	clockRx = regexp.MustCompile(`^[0-2][0-9]:[0-5][0-9]$`)
	kindRx  = regexp.MustCompile(`^[a-z0-9]{0,12}$`)
	keyRx   = regexp.MustCompile(`^[0-9a-f]{0,32}$`)
)

const maxCount = 1_000_000

func okCount(n int) bool { return n >= 0 && n <= maxCount }

func (r *recFile) check() error {
	if r.V != 1 || r.Games == nil || r.Days == nil || len(r.Games) > 200 || len(r.Days) > maxDays {
		return errors.New("records of another version")
	}
	for id, g := range r.Games {
		if err := g.check(id); err != nil {
			return err
		}
	}
	for _, d := range r.Days {
		if !okDate(d) {
			return errors.New("a bad day")
		}
	}
	return nil
}

// maxBest: the kinds of best one game may keep. bestRule.kinds keeps every rule below it (TestBestRulesBounded).
const maxBest = 20

// check: one game's record.
func (g *gameRec) check(id string) error {
	if !gameID.MatchString(id) || g == nil || len(g.Vs) > 9 || len(g.Best) > maxBest || len(g.BestKey) > maxBest ||
		!okCount(g.Won) || !okCount(g.Lost) || g.Top < 0 || g.Top > 9 || !kindRx.MatchString(g.Kind) || !keyRx.MatchString(g.Last) {
		return errors.New("a bad game record")
	}
	for lv, c := range g.Vs {
		if n, err := strconv.Atoi(lv); err != nil || n < 1 || n > 9 || c == nil || !okCount(c.W) || !okCount(c.L) || !okCount(c.D) {
			return errors.New("a bad level record")
		}
	}
	for k, b := range g.Best {
		if !kindRx.MatchString(k) || !okCount(b) {
			return errors.New("a bad best")
		}
	}
	for k, key := range g.BestKey {
		if !kindRx.MatchString(k) || !keyRx.MatchString(key) {
			return errors.New("a bad best")
		}
	}
	return nil
}

// okDate: a day the files may hold, 2000-01-01 to 2099-12-31. A tablet whose clock lost the time (1970 after a
// full drain) writes no day at all, so its files stay readable when the clock is right again.
func okDate(d string) bool {
	if !dateRx.MatchString(d) {
		return false
	}
	_, err := time.Parse("2006-01-02", d)
	return err == nil
}

// clean drops the single entries that do not pass their check, so one bad day costs that day and one bad game's
// record that game's record, not the file. It counts what it dropped. The parts it can not judge alone (the
// version, the number of games) stay for check.
func (r *recFile) clean() int {
	if r.V != 1 || r.Days == nil || r.Games == nil {
		return 0
	}
	n := 0
	for id, g := range r.Games {
		if g.check(id) != nil {
			delete(r.Games, id)
			n++
		}
	}
	days := []string{}
	for _, d := range r.Days {
		if okDate(d) && !slices.Contains(days, d) {
			days = append(days, d)
		} else {
			n++
		}
	}
	sort.Strings(days)
	if len(days) > maxDays {
		n += len(days) - maxDays
		days = days[len(days)-maxDays:]
	}
	r.Days = days
	return n
}

// okName: valid UTF-8, at most maxName runes, no control or format character (classes Cc and Cf:
// a line break, NUL, a right-to-left override, a zero-width space).
func okName(n string) bool {
	if !utf8.ValidString(n) || utf8.RuneCountInString(n) > maxName {
		return false
	}
	for _, r := range n {
		if hiddenRune(r) {
			return false
		}
	}
	return true
}

func hiddenRune(r rune) bool { return unicode.Is(unicode.Cc, r) || unicode.Is(unicode.Cf, r) }

// plainName drops control and format characters from a name in a file written before okName refused them.
func plainName(n string) string {
	if !strings.ContainsFunc(n, hiddenRune) {
		return n
	}
	return strings.Map(func(r rune) rune {
		if hiddenRune(r) {
			return -1
		}
		return r
	}, n)
}

func (e *eveFile) check() error {
	if e.V != 1 || e.Evenings == nil || len(e.Evenings) > maxEvenings || !okName(e.Pair[0]) || !okName(e.Pair[1]) {
		return errors.New("evenings of another version")
	}
	for _, ev := range e.Evenings {
		if err := ev.check(); err != nil {
			return err
		}
	}
	return nil
}

func (ev *evening) check() error {
	if !okDate(ev.Date) || len(ev.Rounds) > maxRounds {
		return errors.New("a bad evening")
	}
	for _, r := range ev.Rounds {
		if !r.ok() {
			return errors.New("a bad round")
		}
	}
	return nil
}

func (r round) ok() bool {
	return gameID.MatchString(r.Game) && okName(r.A) && okName(r.B) && clockRx.MatchString(r.At) &&
		keyRx.MatchString(r.Key) && (r.Win == "a" || r.Win == "b" || r.Win == "draw")
}

// clean drops a bad round alone and keeps an evening's newest rounds; an evening goes when its date is bad, or when
// it had rounds and none was good. It keeps the newest evenings; a bad pair of names is forgotten. Each entry
// dropped counts one.
func (e *eveFile) clean() int {
	if e.V != 1 || e.Evenings == nil {
		return 0
	}
	n := 0
	for i := range e.Pair {
		e.Pair[i] = plainName(e.Pair[i])
		if !okName(e.Pair[i]) {
			e.Pair[i] = ""
			n++
		}
	}
	evs := []evening{}
	for _, ev := range e.Evenings {
		if !okDate(ev.Date) {
			n++
			continue
		}
		for i := range ev.Rounds {
			ev.Rounds[i].A, ev.Rounds[i].B = plainName(ev.Rounds[i].A), plainName(ev.Rounds[i].B)
		}
		k := len(ev.Rounds)
		ev.Rounds = slices.DeleteFunc(ev.Rounds, func(r round) bool { return !r.ok() })
		n += k - len(ev.Rounds)
		if k > 0 && len(ev.Rounds) == 0 {
			continue // every round was bad (counted above): no empty sheet stays
		}
		if len(ev.Rounds) > maxRounds {
			n += len(ev.Rounds) - maxRounds
			ev.Rounds = ev.Rounds[len(ev.Rounds)-maxRounds:]
		}
		evs = append(evs, ev)
	}
	if len(evs) > maxEvenings {
		n += len(evs) - maxEvenings
		evs = evs[len(evs)-maxEvenings:]
	}
	e.Evenings = evs
	return n
}

// loadOne reads one file into v. A missing file is empty. A file that does not parse is moved aside (aside: the
// name it is kept as); one that parses loses only its bad entries (dropped: how many). A file that does not parse
// and could not be moved gives dropped -1: it stays held, and this run does not write it.
func loadOne(st store, name string, v interface {
	check() error
	clean() int
}) (aside string, dropped int) {
	p := filepath.Join(st.dir, name)
	data, err := readPlain(p)
	if err == nil {
		if err = kit.Decode(data, v); err == nil {
			dropped = v.clean()
			err = v.check()
		}
	}
	if err == nil {
		return "", dropped
	}
	if os.IsNotExist(err) {
		return "", 0
	}
	kept, ok := st.putAside(p)
	if !ok {
		return "", -1
	}
	return kept, 0
}

// records loads both files on first use.
func (s *server) records() *recState {
	if s.rs != nil {
		return s.rs
	}
	rs := &recState{rec: emptyRecords(), eve: emptyEvenings(), ends: map[string]string{}}
	var r recFile
	if aside, dropped := loadOne(s.st, recordsFile, &r); aside != "" {
		rs.broken = append(rs.broken, "The records file "+recordsFile+" did not read. It is kept as "+aside+"; records start new.")
	} else if dropped < 0 {
		rs.broken = append(rs.broken, heldText(recordsFile))
	} else if r.V == 1 {
		rs.rec = r
		if dropped > 0 {
			rs.broken = append(rs.broken, droppedText(recordsFile, dropped))
		}
	}
	var e eveFile
	if aside, dropped := loadOne(s.st, eveningsFile, &e); aside != "" {
		rs.broken = append(rs.broken, "The records file "+eveningsFile+" did not read. It is kept as "+aside+"; records start new.")
	} else if dropped < 0 {
		rs.broken = append(rs.broken, heldText(eveningsFile))
	} else if e.V == 1 {
		rs.eve = e
		if dropped > 0 {
			rs.broken = append(rs.broken, droppedText(eveningsFile, dropped))
		}
	}
	s.rs = rs
	return rs
}

func heldText(name string) string {
	return "The records file " + name + " did not read and could not be kept aside: it stays as it is, and " +
		"the records of this run are not saved until Games starts again."
}

func droppedText(name string, n int) string {
	return "The records file " + name + " held " + plural(n, "bad entry", "bad entries") + ". " +
		map[bool]string{true: "It was", false: "They were"}[n == 1] + " left out; the other records stay."
}

func (s *server) recNotices() {
	rs := s.records()
	for _, n := range rs.broken {
		s.out(outNotice, notice{n, true})
	}
	rs.broken = nil
}

// saveRecords writes the records, but never a file its own load would refuse: when the new state fails the
// check, the change is dropped (the records go back to before), the old file stays, and nothing is put aside.
func (s *server) saveRecords(before recFile) bool {
	rs := s.records()
	if err := rs.rec.check(); err != nil {
		rs.rec = before
		s.out(outNotice, notice{"This result is not in the records: they would not read back. The records stay as they were.", true})
		return false
	}
	if s.st.isHeld(filepath.Join(s.st.dir, recordsFile)) {
		return true // the broken file stays; the load's notice said so
	}
	if err := writeWhole(s.st.dir, recordsFile, rs.rec); err != nil {
		s.out(outNotice, notice{"The records were not saved: " + err.Error(), true})
	}
	return true
}

// saveEvenings: the same rule for tonight's sheet.
func (s *server) saveEvenings(before eveFile) bool {
	rs := s.records()
	if err := rs.eve.check(); err != nil {
		rs.eve = before
		s.out(outNotice, notice{"This round is not on tonight's sheet: the sheet would not read back. It stays as it was.", true})
		return false
	}
	if s.st.isHeld(filepath.Join(s.st.dir, eveningsFile)) {
		return true // the broken file stays; the load's notice said so
	}
	if err := writeWhole(s.st.dir, eveningsFile, rs.eve); err != nil {
		s.out(outNotice, notice{"Tonight's sheet was not saved: " + err.Error(), true})
	}
	return true
}

func (s *server) clock() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

// eveningOf: the evening a moment belongs to. A round at 01:30 still counts for the evening before.
func eveningOf(t time.Time) string { return t.Add(-eveningTurn * time.Hour).Format("2006-01-02") }

// ---- reading a game's end ----

// endMsg is message 6.
type endMsg struct {
	Game     string `json:"game"`
	Result   string `json:"result"`
	Top      int    `json:"top"`      // the highest level the game's sheet offers (shell/Levels.qml)
	Together bool   `json:"together"` // a game on two tablets
	Me       string `json:"me"`
	Other    string `json:"other"`
}

// Games whose "Again" starts the same game with a level the screen can raise (app.nextLevel in shell/main.qml).
// Hidden word (words) is a game against the tablet: its level gives the tries; a best of guesses from an older
// version stays in the file and is no longer shown.
// Categories, dominoes, liar's dice, letters for two, sudoku race, code breaker and sea battle go on with their
// own act after a plain Again and start a new game after "Try level N?". Draw and guess (no tablet player),
// torch deck (no levels) and deep halls (alone; its level is the dungeon's) have no next level; the card table
// games end one deal of a running score.
var nextLevelGames = map[string]bool{
	"chess": true, "fourrow": true, "dots": true, "mill": true, "draughts": true, "reversi": true, "mancala": true,
	"fiverow": true, "backgammon": true, "ludo": true, "yacht": true, "snakes": true, "pairs": true, "market": true,
	"tenthousand": true, "pig": true, "hundred": true, "ship": true, "shutbox": true,
	"categories": true, "dominoes": true, "liarsdice": true, "letterstwo": true, "sudokurace": true,
	"codebreaker": true, "seabattle": true, "goban": true,
	"foxgeese": true, "konane": true, "honeycomb": true,
	"conquest": true, "delta": true, "words": true, "raid": true, "crosstiles": true,
}

// bestRule: what "best" means for a game played alone, where it has a plain meaning.
type bestRule struct {
	unit string
	more bool                                                    // a higher value is better
	kind string                                                  // the view field that makes a separate best (a size, a deal); "" for one
	val  func(v map[string]any, save map[string]any) (int, bool) // the result to compare
	won  bool                                                    // only a won game sets a best
	// kinds: every kind the rule keeps a best for; a kind outside the list sets no best. So a game's bests
	// stay below maxBest, whatever a view says.
	kinds []string
	// days: a kind "d" and a date (Racetrack's track of the day) is kept too, but only one: the day written last.
	days bool
}

var dayKind = regexp.MustCompile(`^d20[0-9]{6}$`)

// keep: the rule keeps a best of this kind. A kind of a day replaces the other day's best: the day written last
// wins, so a day from a clock that once ran ahead does not block the days after it.
func (b bestRule) keep(g *gameRec, kind string) bool {
	if slices.Contains(b.kinds, kind) || (b.kind == "" && kind == "") {
		return true
	}
	if !b.days || !dayKind.MatchString(kind) {
		return false
	}
	for k := range g.Best {
		if dayKind.MatchString(k) && k != kind {
			delete(g.Best, k)
			delete(g.BestKey, k)
		}
	}
	return true
}

// levelKinds: the levels 1 to 9 of a game played alone at a level.
var levelKinds = []string{"1", "2", "3", "4", "5", "6", "7", "8", "9"}

func viewNum(key string) func(v, save map[string]any) (int, bool) {
	return func(v, _ map[string]any) (int, bool) {
		f, ok := v[key].(float64)
		return int(f), ok
	}
}

func saveNum(key string) func(v, save map[string]any) (int, bool) {
	return func(_, save map[string]any) (int, bool) {
		f, ok := save[key].(float64)
		return int(f), ok
	}
}

// humanTotal: the points of the only person at the table.
func humanTotal(v, _ map[string]any) (int, bool) {
	ps, _ := v["players"].([]any)
	if len(ps) != 1 {
		return 0, false
	}
	p, _ := ps[0].(map[string]any)
	f, ok := p["total"].(float64)
	return int(f), ok
}

var bestRules = map[string]bestRule{
	"patience":  {unit: "moves", kind: "draw", val: viewNum("moves"), won: true, kinds: []string{"1", "3"}},
	"fifteen":   {unit: "moves", kind: "size", val: saveNum("moves"), won: true, kinds: []string{"3", "4", "5"}},
	"letters":   {unit: "misses", kind: "lang", val: viewNum("misses"), won: true, kinds: []string{"de", "en"}},
	"pegs":      {unit: "pegs left", kind: "board", val: viewNum("pegs"), kinds: []string{"cross"}},
	"torchdeck": {unit: "turns", val: viewNum("turns"), won: true},
	"spider":    {unit: "moves", kind: "level", val: viewNum("moves"), won: true, kinds: levelKinds},
	"freecells": {unit: "moves", kind: "level", val: viewNum("moves"), won: true, kinds: levelKinds},
	"golf":      {unit: "moves", kind: "level", val: viewNum("moves"), won: true, kinds: levelKinds},
	"pyramid":   {unit: "moves", kind: "level", val: viewNum("moves"), won: true, kinds: levelKinds},
	"yukon":     {unit: "moves", kind: "level", val: viewNum("moves"), won: true, kinds: levelKinds},
	"clock":     {unit: "moves", kind: "level", val: viewNum("moves"), won: true, kinds: levelKinds},
	"yacht":     {unit: "points", more: true, val: humanTotal},
	"pairs":     {unit: "moves", kind: "size", val: viewNum("moves"), kinds: []string{"8", "12", "18"}},
}

// solvedGames say "Solved 3" on the list; the other games alone say "Won 3".
var solvedGames = map[string]bool{"sudoku": true, "nonogram": true, "bridges": true, "fifteen": true, "queens": true,
	"knight": true, "pegs": true, "mines": true}

// played is the game's end read from its view.
type played struct {
	vs     bool // one person against the tablet
	level  int
	alone  bool // one person, no tablet seat
	shared bool // two or more people on this tablet
	result string
}

func toInt(x any) (int, bool) {
	f, ok := x.(float64)
	return int(f), ok
}

// readEnd reads who played and who won. result is the end card's own word, used where the view says no more.
func readEnd(v map[string]any, result string) played {
	p := played{result: result}
	mode, _ := v["mode"].(string)
	if ps, ok := v["players"].([]any); ok && len(ps) > 0 {
		human, humans, tablets, level := -1, 0, 0, 0
		for i, x := range ps {
			q, _ := x.(map[string]any)
			if t, _ := q["tablet"].(bool); t {
				tablets++
				if l, ok := toInt(q["level"]); ok && l > level {
					level = l
				}
			} else {
				humans++
				human = i
			}
		}
		switch {
		case mode == "linked" || mode == "room":
		case humans == 1 && tablets > 0:
			p.vs, p.level = true, level
			p.result = seatResult(v, ps, human, result)
		case humans == 1:
			p.alone = true
		case humans > 1 && tablets == 0:
			p.shared = true
		}
		return p
	}
	switch mode {
	case "tablet":
		p.vs = true
		var ok bool
		if p.level, ok = toInt(v["level"]); !ok {
			p.level, _ = toInt(v["pace"]) // sudoku race: the level names the puzzle, the pace is the tablet's
		}
	case "two", "same", "here":
		p.shared = true
	case "":
		p.alone = true
	}
	return p
}

// seatResult: the person's result at a table of seats. The views say the winner as a seat (won), as a ranking
// (rank, place), or not at all; then the end card's word stands.
func seatResult(v map[string]any, ps []any, human int, result string) string {
	if tie, _ := v["tie"].(bool); tie {
		return "draw"
	}
	firsts, humanFirst := 0, false
	for i, x := range ps {
		q, _ := x.(map[string]any)
		if pl, ok := toInt(q["place"]); ok && pl == 1 {
			firsts++
			humanFirst = humanFirst || i == human
		}
	}
	if firsts > 0 {
		switch {
		case !humanFirst:
			return "loss"
		case firsts > 1:
			return "draw"
		}
		return "win"
	}
	if w, ok := toInt(v["won"]); ok {
		switch {
		case w < 0:
			return "draw"
		case w == human:
			return "win"
		}
		return "loss"
	}
	if r, ok := v["rank"].([]any); ok && len(r) > 0 {
		if w, ok := toInt(r[0]); ok {
			if w == human {
				return "win"
			}
			return "loss"
		}
	}
	return result
}

func endKey(save []byte, result string) string {
	h := sha256.Sum256(append(append([]byte{}, save...), []byte("|"+result)...))
	return hex.EncodeToString(h[:16])
}

func kindOf(v map[string]any, field string) string {
	if field == "" {
		return ""
	}
	var s string
	switch x := v[field].(type) {
	case string:
		s = strings.ToLower(x)
	case float64:
		s = strconv.Itoa(int(x))
	case bool:
		s = strconv.FormatBool(x)
	}
	if !kindRx.MatchString(s) {
		return ""
	}
	return s
}

func (r *recFile) game(id string) *gameRec {
	g := r.Games[id]
	if g == nil {
		g = &gameRec{}
		r.Games[id] = g
	}
	return g
}

func addDay(days []string, d string) []string {
	for _, x := range days {
		if x == d {
			return days
		}
	}
	days = append(days, d)
	sort.Strings(days)
	if len(days) > maxDays {
		days = days[len(days)-maxDays:]
	}
	return days
}

// ended handles message 6: count the end once, answer with what the card shows.
func (s *server) ended(body string) {
	var m endMsg
	if err := kit.Decode([]byte(body), &m); err != nil || !gameID.MatchString(m.Game) ||
		(m.Result != "win" && m.Result != "loss" && m.Result != "draw") || m.Top < 0 || m.Top > 9 ||
		!okName(m.Me) || !okName(m.Other) {
		return
	}
	e := s.games[m.Game]
	if e == nil || e.g == nil || e.busy {
		return
	}
	save, err := e.g.Save()
	if err != nil {
		return
	}
	var v map[string]any
	if b, err := json.Marshal(e.g.View()); err != nil || json.Unmarshal(b, &v) != nil {
		return
	}
	var sv map[string]any
	json.Unmarshal(save, &sv)
	rs := s.records()
	before := rs.rec.clone()
	key := endKey(save, m.Result)
	rs.ends[m.Game] = key
	now := s.clock()
	p := readEnd(v, m.Result)
	if m.Together {
		p = played{result: m.Result}
	}
	info := endInfo{Game: m.Game, Result: p.result, Shared: p.shared}
	g := rs.rec.game(m.Game)
	fresh := g.Last != key
	if fresh {
		g.Last = key
		if d := now.Format("2006-01-02"); okDate(d) {
			rs.rec.Days = addDay(rs.rec.Days, d)
		}
	}
	switch {
	case p.vs && p.level >= 1 && p.level <= 9:
		info.Vs, info.Level = true, p.level
		if fresh {
			if g.Vs == nil {
				g.Vs = map[string]*wld{}
			}
			c := g.Vs[strconv.Itoa(p.level)]
			if c == nil {
				c = &wld{}
				g.Vs[strconv.Itoa(p.level)] = c
			}
			switch p.result {
			case "win":
				c.W++
			case "loss":
				c.L++
			default:
				c.D++
			}
		}
		if m.Top > 0 {
			g.Top = m.Top
		}
		if p.result == "win" {
			info.Stars = p.level
			if m.Top > p.level && nextLevelGames[m.Game] {
				info.Next = p.level + 1
			}
		}
	case p.alone:
		if fresh {
			if p.result == "win" {
				g.Won++
			} else if p.result == "loss" {
				g.Lost++
			}
		}
		if rule, ok := bestRules[m.Game]; ok && (!rule.won || p.result == "win") {
			if val, ok := rule.val(v, sv); ok && okCount(val) && rule.keep(g, kindOf(v, rule.kind)) {
				kind := kindOf(v, rule.kind)
				if g.Best == nil {
					g.Best = map[string]int{}
				}
				if g.BestKey == nil {
					g.BestKey = map[string]string{}
				}
				old, had := g.Best[kind]
				if fresh && (!had || (rule.more && val > old) || (!rule.more && val < old)) {
					// The first result of a kind is the best without beating one: "New best" only for a beaten one.
					g.Best[kind] = val
					if had {
						g.BestKey[kind] = key
					} else {
						delete(g.BestKey, kind)
					}
				}
				g.Kind = kind
				info.Best, info.Unit = g.Best[kind], rule.unit
				info.NewBest = g.BestKey[kind] == key
			}
		}
	case m.Together:
		if fresh {
			me, other := tableNames(m, s.hall.Lobby())
			s.noteRound(now, round{Game: m.Game, A: me, B: other, Win: map[string]string{"win": "a", "loss": "b", "draw": "draw"}[p.result], Key: key})
		}
	}
	if p.shared {
		info.Noted = s.noted(m.Game, key)
	}
	if fresh && !s.saveRecords(before) {
		info.NewBest, info.Best, info.Unit = false, 0, ""
	}
	s.sendRecords(&info)
}

// tableNames: the two names of a game on two tablets, as the players typed them; the room's table (in l, the
// hall's last look at the lobby) says them. A name the records would refuse gives way to a plain one.
func tableNames(m endMsg, l *link.Lobby) (me, other string) {
	me, other = m.Me, m.Other
	if l != nil && l.Table != nil && l.Table.Game == m.Game && len(l.Table.Names) == 2 &&
		l.Table.Seat >= 0 && l.Table.Seat < 2 {
		me, other = l.Table.Names[l.Table.Seat], l.Table.Names[1-l.Table.Seat]
	}
	if me == "" || !okName(me) {
		me = "This tablet"
	}
	if other == "" || !okName(other) {
		other = "The other"
	}
	return me, other
}

// noteRound writes a round on tonight's sheet.
func (s *server) noteRound(now time.Time, r round) {
	rs := s.records()
	r.At = now.Format("15:04")
	date := eveningOf(now)
	if !okDate(date) {
		// A clock outside 2000 to 2099 has lost the time: the round has no evening to go on.
		if !rs.clockOff {
			rs.clockOff = true
			s.out(outNotice, notice{"The tablet's clock is not set, so tonight's sheet was not written.", true})
		}
		return
	}
	before := rs.eve.clone()
	evs := rs.eve.Evenings
	if len(evs) == 0 || evs[len(evs)-1].Date != date {
		evs = append(evs, evening{Date: date, Rounds: []round{}})
		if len(evs) > maxEvenings {
			evs = evs[len(evs)-maxEvenings:]
		}
	}
	ev := &evs[len(evs)-1]
	if len(ev.Rounds) >= maxRounds {
		ev.Rounds = ev.Rounds[1:]
	}
	ev.Rounds = append(ev.Rounds, r)
	rs.eve.Evenings = evs
	s.saveEvenings(before)
}

// noted: who won the round with this key, when it is already on the sheet.
func (s *server) noted(game, key string) string {
	for _, ev := range s.records().eve.Evenings {
		for _, r := range ev.Rounds {
			if r.Game == game && r.Key == key {
				return r.Win
			}
		}
	}
	return ""
}

type tonightMsg struct {
	Do   string `json:"do"`
	A    string `json:"a"`
	B    string `json:"b"`
	Game string `json:"game"`
	Win  string `json:"win"`
}

// tonight handles message 7: the two names for one shared tablet, and a round two people played on it.
func (s *server) tonight(body string) {
	var m tonightMsg
	if err := kit.Decode([]byte(body), &m); err != nil {
		return
	}
	rs := s.records()
	switch m.Do {
	case "pair":
		a, b := strings.TrimSpace(m.A), strings.TrimSpace(m.B)
		if !okName(a) || !okName(b) {
			return
		}
		before := rs.eve.clone()
		rs.eve.Pair = [2]string{a, b}
		s.saveEvenings(before)
	case "round":
		key := rs.ends[m.Game]
		if !gameID.MatchString(m.Game) || key == "" || (m.Win != "a" && m.Win != "b" && m.Win != "draw") {
			return
		}
		if s.noted(m.Game, key) == "" {
			a, b := rs.eve.Pair[0], rs.eve.Pair[1]
			if a == "" {
				a = "Player 1"
			}
			if b == "" {
				b = "Player 2"
			}
			s.noteRound(s.clock(), round{Game: m.Game, A: a, B: b, Win: m.Win, Key: key})
		}
		s.sendRecords(&endInfo{Game: m.Game, Shared: true, Noted: s.noted(m.Game, key)}) // no result: only the sheet line changes
		return
	default:
		return
	}
	s.sendRecords(nil)
}

// recordsMsg handles message 8.
func (s *server) recordsMsg(body string) {
	var m struct {
		Do string `json:"do"`
	}
	if err := kit.Decode([]byte(body), &m); err != nil {
		return
	}
	if m.Do == "clear" {
		rs := s.records()
		before := rs.rec.clone()
		rs.rec = emptyRecords()
		s.saveRecords(before)
	}
	s.sendRecords(nil)
}

// ---- what the screen gets (message 106) ----

type recLevel struct {
	Level int `json:"level"`
	wld
}

type recGame struct {
	ID    string     `json:"id"`
	Title string     `json:"title"`
	Line  string     `json:"line"`
	Vs    []recLevel `json:"vs"`
	Won   int        `json:"won"`
	Lost  int        `json:"lost"`
	Best  string     `json:"best"` // "41 moves"
	Top   int        `json:"top"`  // the highest level; 0: unknown
}

type tally struct {
	Name string `json:"name"`
	Wins int    `json:"wins"`
}

type eveView struct {
	Date   string  `json:"date"`
	Label  string  `json:"label"` // "Tonight", "Fri 4 Dec"
	Rounds []round `json:"rounds"`
	Tally  []tally `json:"tally"`
	Draws  int     `json:"draws"`
}

type recView struct {
	Games    []recGame         `json:"games"`    // games with a record, in the list's order
	Lines    map[string]string `json:"lines"`    // game → the list card's line
	Stamps   []bool            `json:"stamps"`   // the last 14 days, oldest first: a game was finished that day
	Days     []string          `json:"days"`     // their labels, "Mo 23"
	Evenings []eveView         `json:"evenings"` // newest first; the first is tonight's, empty or not
	Pair     [2]string         `json:"pair"`
	End      *endInfo          `json:"end"`
}

func plural(n int, one, more string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + more
}

func bestText(n int, unit string) string {
	switch unit {
	case "moves":
		return plural(n, "move", "moves")
	case "guesses":
		return plural(n, "guess", "guesses")
	case "misses":
		return plural(n, "miss", "misses")
	case "turns":
		return plural(n, "turn", "turns")
	case "points":
		return plural(n, "point", "points")
	case "pegs left":
		return plural(n, "peg left", "pegs left")
	case "mistakes":
		return plural(n, "mistake", "mistakes")
	}
	return strconv.Itoa(n) + " " + unit
}

// line is the list card's record line: short, one line.
func line(id string, g *gameRec, best string) string {
	w, l, d := 0, 0, 0
	for _, c := range g.Vs {
		w, l, d = w+c.W, l+c.L, d+c.D
	}
	switch {
	case best != "":
		return "Best " + best
	case w > 0:
		return "Won " + strconv.Itoa(w)
	case l+d > 0:
		return "Played " + strconv.Itoa(w+l+d)
	case g.Won > 0 && solvedGames[id]:
		return "Solved " + strconv.Itoa(g.Won)
	case g.Won > 0:
		return "Won " + strconv.Itoa(g.Won)
	case g.Lost > 0:
		return "Played " + strconv.Itoa(g.Lost)
	}
	return ""
}

func eveLabel(date, today string) string {
	if date == today {
		return "Tonight"
	}
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}
	return t.Format("Mon 2 Jan")
}

func (s *server) recView(end *endInfo) recView {
	rs := s.records()
	v := recView{Games: []recGame{}, Lines: map[string]string{}, Stamps: []bool{}, Days: []string{},
		Evenings: []eveView{}, Pair: rs.eve.Pair, End: end}
	for _, d := range s.order {
		g := rs.rec.Games[d.ID]
		if g == nil {
			continue
		}
		if d.ID == "words" {
			g = fiveLettersAsStrong(g)
		}
		rg := recGame{ID: d.ID, Title: d.Title, Vs: []recLevel{}, Won: g.Won, Lost: g.Lost, Top: g.Top}
		if rule, ok := bestRules[d.ID]; ok {
			if b, ok := g.Best[g.Kind]; ok {
				rg.Best = bestText(b, rule.unit)
			}
		}
		for lv, c := range g.Vs {
			n, _ := strconv.Atoi(lv)
			rg.Vs = append(rg.Vs, recLevel{n, *c})
		}
		sort.Slice(rg.Vs, func(i, j int) bool { return rg.Vs[i].Level < rg.Vs[j].Level })
		rg.Line = line(d.ID, g, rg.Best)
		if rg.Line == "" {
			continue
		}
		v.Lines[d.ID] = rg.Line
		v.Games = append(v.Games, rg)
	}
	now := s.clock()
	for i := stampDays - 1; i >= 0; i-- {
		day := now.AddDate(0, 0, -i)
		d := day.Format("2006-01-02")
		on := false
		for _, x := range rs.rec.Days {
			on = on || x == d
		}
		v.Stamps = append(v.Stamps, on)
		v.Days = append(v.Days, day.Format("Mon")[:2]+" "+strconv.Itoa(day.Day()))
	}
	today := eveningOf(now)
	evs := rs.eve.Evenings
	if len(evs) == 0 || evs[len(evs)-1].Date != today {
		evs = append(append([]evening{}, evs...), evening{Date: today, Rounds: []round{}})
	}
	for i := len(evs) - 1; i >= 0 && len(v.Evenings) < maxEvenings; i-- {
		ev := evs[i]
		ew := eveView{Date: ev.Date, Label: eveLabel(ev.Date, today), Rounds: ev.Rounds, Tally: []tally{}}
		if ew.Rounds == nil {
			ew.Rounds = []round{}
		}
		wins := map[string]int{}
		order := []string{}
		for _, r := range ev.Rounds {
			for _, n := range []string{r.A, r.B} {
				if _, ok := wins[n]; !ok {
					wins[n] = 0
					order = append(order, n)
				}
			}
			switch r.Win {
			case "a":
				wins[r.A]++
			case "b":
				wins[r.B]++
			default:
				ew.Draws++
			}
		}
		for _, n := range order {
			ew.Tally = append(ew.Tally, tally{n, wins[n]})
		}
		v.Evenings = append(v.Evenings, ew)
	}
	return v
}

// fiveLettersAsStrong: the games of "Five letters", Hidden word before pack R1 (five letters, six tries, counted
// as games alone), read as Hidden word at Strong, level 3 of 3, which gives five letters those six tries. Only the
// page sees this: the file keeps them as they were, and their best of guesses too (no longer shown).
func fiveLettersAsStrong(g *gameRec) *gameRec {
	if g.Won == 0 && g.Lost == 0 {
		return g
	}
	c := *g
	c.Vs = map[string]*wld{}
	for lv, x := range g.Vs {
		y := *x
		c.Vs[lv] = &y
	}
	if c.Vs["3"] == nil {
		c.Vs["3"] = &wld{}
	}
	c.Vs["3"].W += g.Won
	c.Vs["3"].L += g.Lost
	c.Won, c.Lost = 0, 0
	if c.Top == 0 {
		c.Top = 3
	}
	return &c
}

func (s *server) sendRecords(end *endInfo) {
	s.recNotices()
	s.out(outRecords, s.recView(end))
}

// Pack G1: Word steps alone says "Solved 3" on the list; Dice sheets alone keeps the best total; Racetrack alone
// keeps the fewest moves of each of the six drawn tracks, and of the track of the day only the day played last.
func init() {
	bestRules["racetrack"] = bestRule{unit: "moves", kind: "track", val: viewNum("moves"), won: true,
		kinds: []string{"t1", "t2", "t3", "t4", "t5", "t6"}, days: true}
	solvedGames["wordsteps"] = true
	bestRules["dicesheets"] = bestRule{unit: "points", more: true, val: func(v, _ map[string]any) (int, bool) {
		f, ok := obj(v["mine"])["total"].(float64)
		return int(f), ok
	}}
}

// Pack G4, the puzzle shelf: each says "Solved 3" on the list and keeps the fewest mistakes (a wrong move or a
// hint) of each size; Dominosa of each set.
func init() {
	// The kinds are the sizes each game makes (its own `sizes`, Dominosa's `sets`): a best of any other size
	// is not kept (pack R1, TestBestRulesBounded).
	for id, kinds := range map[string][]string{"pipes": {"5", "7", "9"}, "galaxies": {"7", "10"}, "tents": {"6", "8", "10"}} {
		bestRules[id] = bestRule{unit: "mistakes", kind: "size", val: viewNum("mistakes"), won: true, kinds: kinds}
		solvedGames[id] = true
	}
	bestRules["dominosa"] = bestRule{unit: "mistakes", kind: "set", val: viewNum("mistakes"), won: true,
		kinds: []string{"3", "4", "6"}}
	solvedGames["dominosa"] = true
}

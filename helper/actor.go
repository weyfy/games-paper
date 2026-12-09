// The actor: entry --actor <plan> plays the person's part without a screen (docs/actor.md). It is a screen made
// of code: it sends the helper the same messages the QML screen sends (main.qml) and reads the same answers,
// so the same message loop, game sessions, link client, lobby client and settings code run as under AppLoad.
//
// Plans: solo (every game against the tablet, each level once), host and guest (two actors meet in the lobby
// and play every room game), code (the same with a table code). The report is JSON lines on stdout, one per
// step, then one last line with the counts and the verdict. Exit 0: every step passed; 1: a step failed;
// 2: usage; 3: stopped by --max-minutes or a signal (the steps so far passed).
//
// Limits: the actor works in its own temp folder and removes it at the end. It reads the tablet's room.json
// (address, start, label, name) and writes nothing in the app's data folder. It enters the lobby as
// <name>-actor with its own fresh device key. Its tables end and its lobby place goes back at the end, also
// after a fault, --max-minutes or a signal. It starts nothing that stays.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"os/signal"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf8"

	"gamespaper/kit"
	"gamespaper/kit/cards"
	"gamespaper/kit/table"
	"gamespaper/link"
)

const (
	actorPass    = 0
	actorFail    = 1
	actorUsage   = 2
	actorStopped = 3
)

// actorOpts: the command line, and for tests the parts a process gives.
type actorOpts struct {
	plan     string
	games    []string      // empty: all of the plan's games
	maxDur   time.Duration // --max-minutes
	data     string        // the app's data folder: only room.json is read
	room     string        // --room: the room's address instead of the one in room.json
	name     string        // --name: the base of the lobby name instead of the one in room.json
	code     string        // code plan: a table code to join, "-" for lines "code <game> <code>" on stdin
	with     string        // host: the other actor's lobby name ("" any name that ends in -actor)
	unhappy  bool          // run the unhappy paths (host and guest)
	realPace bool          // solo: keep the tablet players' pause for the eye (table.Pause, cards.Pause)
	seed     uint64
	sent     func(game, act string) // tests: each action the actor sends, in order (nil: none)
	tmp      string                 // the parent of the temp state folder ("" the system's)
	defs     []kit.Def              // the games (registry() in the binary)
	stdin    io.Reader
	stdout   io.Writer
	stderr   io.Writer
	stop     <-chan struct{} // closed: stop clean, as on a signal
}

// actorPlans: the plans, for the usage texts.
const actorPlans = "solo|host|guest|code"

func actorMain(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	// The plan names are keys; the texts around them avoid the words the screen never says (words_test.go).
	usage := "usage: entry --actor " + actorPlans + " [--games a,b] [--max-minutes N] [--room ADDRESS:PORT] [--name N]\n" +
		"       [--data DIR] [--code CODE|-] [--with NAME] [--calm] [--real-pace] [--seed N]"
	if len(args) < 1 || strings.HasPrefix(args[0], "-") {
		fmt.Fprintln(stderr, usage)
		return actorUsage
	}
	o := actorOpts{plan: args[0], stdin: stdin, stdout: stdout, stderr: stderr, defs: registry(), unhappy: true}
	fs := flag.NewFlagSet("actor", flag.ContinueOnError)
	fs.SetOutput(stderr)
	games := fs.String("games", "", "only these games, by id, comma separated")
	minutes := fs.Float64("max-minutes", 15, "stop clean after this time")
	dataDir := os.Getenv("GAMESPAPER_DATA")
	if dataDir == "" {
		dataDir = defaultDir
	}
	fs.StringVar(&o.data, "data", dataDir, "the app's data folder; only room.json is read")
	fs.StringVar(&o.room, "room", "", "the game room's address (address:port) instead of the one in room.json")
	fs.StringVar(&o.name, "name", "", "the base of the lobby name (the name in room.json if empty); -actor is added")
	fs.StringVar(&o.code, "code", "", "code plan: play at the table with this code; - reads lines \"code <game> <code>\" from stdin")
	fs.StringVar(&o.with, "with", "", "the asking actor: the other actor's lobby name")
	calm := fs.Bool("calm", false, "two devices: skip the unhappy paths (both sides must agree)")
	seed := fs.Uint64("seed", 0, "the random seed of the moves (0: from the clock)")
	fs.BoolVar(&o.realPace, "real-pace", false, "solo: the tablet players wait as on the screen (2.5 s a move at the table games)")
	if err := fs.Parse(args[1:]); err != nil || fs.NArg() > 0 {
		fmt.Fprintln(stderr, usage)
		return actorUsage
	}
	switch o.plan {
	case "solo", "host", "guest", "code":
	default:
		fmt.Fprintln(stderr, usage)
		return actorUsage
	}
	if *minutes <= 0 || *minutes > 24*60 {
		fmt.Fprintln(stderr, "games: --max-minutes is 0 to 1440")
		return actorUsage
	}
	o.maxDur = time.Duration(*minutes * float64(time.Minute))
	o.unhappy = !*calm
	o.seed = *seed
	if *games != "" {
		o.games = strings.Split(*games, ",")
	}
	sig := make(chan os.Signal, 2)
	// SIGPIPE: the desk's ssh went away and stdout broke; without this Go ends at once, without the clean stop.
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGPIPE)
	stop := make(chan struct{})
	go func() {
		if _, ok := <-sig; ok {
			close(stop)
		}
	}()
	defer func() { signal.Stop(sig); close(sig) }()
	o.stop = stop
	return runActor(o)
}

// seenView is the last view message of one game.
type seenView struct {
	v        view
	seq      uint64
	busy     bool
	thinking bool
	n        int // view messages of this game so far
}

type actor struct {
	o        actorOpts
	s        *server
	dir      string
	start    time.Time
	deadline time.Time
	rnd      *rand.Rand
	halt     atomic.Bool
	timeUp   atomic.Bool
	set      link.Settings // the actor's own room settings (address, start, label, its name)

	mu      sync.Mutex // the helper's messages: under the helper's lock, then this one
	views   map[string]*seenView
	hall    link.HallView
	hallN   int
	opens   []string // outOpenUp: pages to open
	notices []string
	list    []listItem
	secrets map[string]bool // table codes seen: never in the report

	outMu        sync.Mutex
	passed, fail int
	trace        bool // GAMESPAPER_ACTOR_TRACE=1: every message in and out on stderr, cleaned as the report
}

var errHalt = errors.New("stopped")

func runActor(o actorOpts) int {
	if o.seed == 0 {
		o.seed = uint64(time.Now().UnixNano())
	}
	a := &actor{o: o, start: time.Now(), views: map[string]*seenView{}, secrets: map[string]bool{},
		rnd: rand.New(rand.NewPCG(o.seed, o.seed^0x9e3779b97f4a7c15))}
	a.deadline = a.start.Add(o.maxDur)
	a.trace = os.Getenv("GAMESPAPER_ACTOR_TRACE") == "1"
	known := map[string]bool{}
	for _, d := range o.defs {
		known[d.ID] = true
	}
	for _, g := range o.games {
		if !known[g] {
			a.report("", "games", false, 0, "not a game of this build: "+g)
			return a.summary()
		}
	}
	dir, err := os.MkdirTemp(o.tmp, "gamespaper-actor-")
	if err != nil {
		a.report("", "state", false, 0, "no temp folder: "+err.Error())
		return a.summary()
	}
	a.dir = dir
	defer os.RemoveAll(dir)
	if o.plan != "solo" {
		if err := a.settings(); err != nil {
			a.report("", "settings", false, 0, err.Error())
			return a.summary()
		}
	}
	if o.plan == "solo" && !o.realPace {
		// The tablet players' pause is for the eye only (the same moves come without it); this process has no
		// screen. Set before the helper starts and back after it stopped (cleanup). The room keeps its own pace.
		tp, cp := table.Pause, cards.Pause
		table.Pause, cards.Pause = 50*time.Millisecond, 50*time.Millisecond
		defer func() { table.Pause, cards.Pause = tp, cp }()
	}
	a.s = newServer(o.defs, dir, a.take)
	// One seed repeats a run: the actor's moves and every deal, puzzle and throw of the helper come from it.
	a.s.seed, a.s.fixed = o.seed, true
	a.s.loadRoom()
	done := make(chan struct{})
	go func() {
		t := time.NewTimer(time.Until(a.deadline))
		defer t.Stop()
		select {
		case <-o.stop:
		case <-t.C:
			a.timeUp.Store(true)
		case <-done:
			return
		}
		a.halt.Store(true)
	}()
	func() {
		defer func() {
			if p := recover(); p != nil {
				a.report("", "fault", false, 0, fmt.Sprint(p))
			}
		}()
		switch o.plan {
		case "solo":
			a.solo()
		case "host":
			a.host()
		case "guest":
			a.guest()
		case "code":
			a.codePlan()
		}
	}()
	close(done)
	a.cleanup()
	return a.summary()
}

// settings: the tablet's room settings, read only; the actor's own copy goes to its temp folder with its own
// name. The key comes from the helper's own connect (a fresh one, never the tablet's).
func (a *actor) settings() error {
	set := link.LoadSettings(a.o.data) // read only: O_RDONLY, a hostile file gives empty settings
	if a.o.room != "" {
		addr, err := link.ParseAddress(a.o.room)
		if err != nil {
			return fmt.Errorf("--room: %v", err)
		}
		set.Address = addr
	}
	if set.Address == "" {
		return errors.New("no game room: the app's room.json has no address and --room is not given")
	}
	base := a.o.name
	if base == "" {
		base = set.Name
	}
	a.set = link.Settings{Address: set.Address, Start: set.Start, Label: set.Label, Name: actorName(base)}
	return link.SaveSettings(a.dir, a.set)
}

// actorName: <name>-actor within the lobby's 12 letters; never the person's own name.
func actorName(base string) string {
	base = strings.Join(strings.Fields(base), " ")
	var b strings.Builder
	n := 0
	for _, r := range base {
		if n == 5 {
			break
		}
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r > 127 && link.ValidName(string(r), 1) {
			b.WriteRune(r)
			n++
		}
	}
	if b.Len() == 0 {
		return "actor"
	}
	name := b.String() + "-actor"
	if !link.ValidName(name, link.MaxName) || utf8.RuneCountInString(name) > link.MaxName {
		return "actor"
	}
	return name
}

// take is the helper's out: it runs under the helper's lock and only keeps what came.
func (a *actor) take(typ uint32, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	if a.trace {
		a.traceLine(fmt.Sprintf("out %d %s", typ, b))
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	switch typ {
	case outView:
		var m struct {
			Game     string `json:"game"`
			Seq      uint64 `json:"seq"`
			Busy     bool   `json:"busy"`
			Thinking bool   `json:"thinking"`
			View     view   `json:"view"`
		}
		if json.Unmarshal(b, &m) != nil {
			return
		}
		old := a.views[m.Game]
		n := 1
		if old != nil {
			n = old.n + 1
		}
		a.views[m.Game] = &seenView{v: m.View, seq: m.Seq, busy: m.Busy, thinking: m.Thinking, n: n}
		if c, _ := obj(m.View["link"])["code"].(string); c != "" {
			a.secrets[c] = true
		}
	case outLobby:
		var h link.HallView
		if json.Unmarshal(b, &h) == nil {
			a.hall = h
			a.hallN++
		}
	case outOpenUp:
		var m struct {
			Game string `json:"game"`
		}
		if json.Unmarshal(b, &m) == nil {
			a.opens = append(a.opens, m.Game)
		}
	case outNotice:
		var n notice
		if json.Unmarshal(b, &n) == nil {
			a.notices = append(a.notices, n.Text)
			if len(a.notices) > 200 {
				a.notices = a.notices[100:]
			}
		}
	case outList:
		var m struct {
			Games []listItem `json:"games"`
		}
		if json.Unmarshal(b, &m) == nil {
			a.list = m.Games
		}
	}
}

// send is the screen's send(type, obj).
func (a *actor) send(typ uint32, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	if a.trace {
		a.traceLine(fmt.Sprintf("in %d %s", typ, b))
	}
	a.s.handle(typ, string(b))
}

// traceLine: the trace (stderr), cleaned as the report; the views are long, so cut.
func (a *actor) traceLine(s string) {
	if len(s) > 4000 {
		s = s[:4000]
	}
	s = fmt.Sprintf("%7.1f %s", time.Since(a.start).Seconds(), s)
	fmt.Fprintln(a.o.stderr, a.cleanLong(s))
}

func (a *actor) halted() bool { return a.halt.Load() }

// until waits for f (run under the actor's lock) up to d; false on time out, or when the actor stops and
// always is false.
func (a *actor) until(d time.Duration, always bool, f func() bool) bool {
	end := time.Now().Add(d)
	for {
		a.mu.Lock()
		ok := f()
		a.mu.Unlock()
		if ok {
			return true
		}
		if (!always && a.halted()) || time.Now().After(end) {
			return false
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func (a *actor) pause(d time.Duration) { a.until(d, false, func() bool { return false }) }

func (a *actor) viewOf(id string) seenView {
	a.mu.Lock()
	defer a.mu.Unlock()
	if sv := a.views[id]; sv != nil {
		return *sv
	}
	return seenView{}
}

func (a *actor) hallNow() link.HallView {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.hall
}

func (a *actor) noticeCount() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.notices)
}

func (a *actor) noticesSince(n int) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if n > len(a.notices) {
		n = 0
	}
	return strings.Join(a.notices[n:], " ")
}

// ---- The report ----

type reportLine struct {
	Plan   string `json:"plan"`
	Game   string `json:"game"`
	Step   string `json:"step"`
	OK     bool   `json:"ok"`
	MS     int64  `json:"ms"`
	Detail string `json:"detail"`
}

var (
	sixDigits = regexp.MustCompile(`\b[0-9]{6}\b`)
	longHex   = regexp.MustCompile(`[0-9a-fA-F]{16,}`)
)

// clean takes out what may not be in the report: table codes, tokens and keys, the room's address.
func (a *actor) clean(s string) string {
	s = a.cleanLong(s)
	if len(s) > 300 {
		s = s[:300] + "…"
	}
	return s
}

func (a *actor) cleanLong(s string) string {
	a.mu.Lock()
	for c := range a.secrets {
		s = strings.ReplaceAll(s, c, "******")
	}
	a.mu.Unlock()
	if a.set.Address != "" {
		s = strings.ReplaceAll(s, a.set.Address, "the room")
	}
	s = sixDigits.ReplaceAllString(s, "******")
	return longHex.ReplaceAllString(s, "…")
}

func (a *actor) report(game, step string, ok bool, ms int64, detail string) {
	if !ok && step != "clean stop" && a.halted() { // a step the stop cut short is no fault: stderr only
		fmt.Fprintln(a.o.stderr, a.clean(fmt.Sprintf("cut by the stop: %s %s (%s)", game, step, detail)))
		return
	}
	l := reportLine{Plan: a.o.plan, Game: game, Step: step, OK: ok, MS: ms, Detail: a.clean(detail)}
	b, _ := json.Marshal(l)
	a.outMu.Lock()
	defer a.outMu.Unlock()
	if ok {
		a.passed++
	} else {
		a.fail++
	}
	fmt.Fprintf(a.o.stdout, "%s\n", b)
}

func (a *actor) since(t time.Time) int64 { return time.Since(t).Milliseconds() }

func (a *actor) summary() int {
	a.outMu.Lock()
	defer a.outMu.Unlock()
	verdict, code := "pass", actorPass
	switch {
	case a.fail > 0:
		verdict, code = "fail", actorFail
	case a.halt.Load():
		verdict, code = "stopped", actorStopped
	case a.passed == 0:
		verdict, code = "fail", actorFail
	}
	why := ""
	if a.timeUp.Load() {
		why = "max-minutes"
	} else if a.halt.Load() && verdict != "pass" {
		why = "signal"
	}
	b, _ := json.Marshal(map[string]any{"plan": a.o.plan, "steps": a.passed + a.fail, "passed": a.passed,
		"failed": a.fail, "ms": time.Since(a.start).Milliseconds(), "verdict": verdict, "stop": why, "seed": a.o.seed})
	fmt.Fprintf(a.o.stdout, "%s\n", b)
	return code
}

// ---- Moves ----

// mover makes candidate actions for one game, from the move makers of drivers.go.
type mover struct {
	cands  func(v view, r *rand.Rand, step int) []string
	over   func(v view) bool
	budget int    // own moves before the actor ends the game its own way (resign) or calls it a game without end
	resign string // the game's own way to end it early ("" none)
	noEnd  bool   // random play may never end it (patience, fifteen): no end after the budget is a pass
	race   bool   // the tablet works while the person plays (the sudoku race): its thinking is no turn
}

// calmKeys: actions a person rarely takes while playing on: tried only when nothing else goes.
var calmKeys = []string{`"undo"`, `"resign"`, `"draw"`, `"reset"`, `"again"`, `"clear"`, `"flag"`, `"giveUp"`, `"end"`, `"withdraw"`}

func calm(c string) bool {
	for _, k := range calmKeys {
		if strings.Contains(c, k+":") {
			return false
		}
	}
	return true
}

func (a *actor) mover(id string, together bool) mover {
	d, sc := drivers(), seatCands()
	dr, ok := d[id]
	m := mover{cands: dr.cands, over: dr.over, budget: max(2*dr.max, 60), noEnd: dr.noEnd}
	if together {
		if c := sc[id]; c != nil {
			m.cands = c
		}
		if id == "drawguess" {
			// The driver's "never over" is for one device, where nobody guesses. At a table the match ends at
			// the end card; without this an actor at a table with a code never saw the end.
			m.over = anyOver
			m.cands = func(v view, r *rand.Rand, step int) []string {
				dr := v["draw"] == true
				out := drawguessCands(v, r, step, dr, !dr)
				if step > 30 && v["phase"] == "draw" { // nobody guesses a random drawing: give the round up
					out = append(out, `{"giveUp":true}`)
				}
				// The actor never asks for a new match: the end card is the end of its table. An "again" from a
				// list made before the end would start the next match before the other actor saw the end.
				return slices.DeleteFunc(out, func(c string) bool { return c == `{"again":true}` })
			}
		}
		if id == "rummy" { // two random players take the top discard and throw it back without end: draw from the
			// stock (the discard only when the stock is empty), and never throw back the card just taken
			rc := m.cands
			m.cands = func(v view, r *rand.Rand, step int) []string {
				if rc == nil {
					return nil
				}
				if v["phase"] != "play" {
					return rc(v, r, step)
				}
				if v["drew"] != true {
					if num(v["stockCount"]) > 0 {
						return []string{`{"draw":true}`}
					}
					return []string{`{"take":true}`}
				}
				took := map[string]bool{}
				for _, c := range arr(v, "took") {
					took[`{"discard":`+js(c)+`}`] = true
				}
				var out []string
				for _, c := range rc(v, r, step) {
					if !took[c] && c != `{"draw":true}` && c != `{"take":true}` {
						out = append(out, c)
					}
				}
				return out
			}
		}
		if id == "market" { // a loan and its repayment, again and again, use up the moves: no loans
			mc := m.cands
			m.cands = func(v view, r *rand.Rand, step int) []string {
				var out []string
				for _, c := range mc(v, r, step) {
					if !strings.HasPrefix(c, `{"loan":`) && !strings.HasPrefix(c, `{"repay":`) {
						out = append(out, c)
					}
				}
				return out
			}
		}
		m.budget = 150
		// A card deal over while the table's round goes on (sixtysix: a match of deals to 7 points): the page's
		// Next deal sends again; the next deal comes when both seats asked. Once asked, this seat waits.
		inner := m.cands
		m.cands = func(v view, r *rand.Rand, step int) []string {
			if v["phase"] == "over" && obj(v["link"])["over"] != true {
				if v["again"] == true {
					return nil
				}
				return []string{`{"again":true}`}
			}
			if inner == nil {
				return nil
			}
			return inner(v, r, step)
		}
	} else if !ok {
		if c := sc[id]; c != nil {
			m.cands = c
		}
	}
	if id == "sudokurace" {
		m.cands, m.race = sudokuCands, true
	}
	if m.over == nil {
		m.over = anyOver
	}
	switch id {
	case "chess", "goban":
		m.resign = `{"resign":true}`
		m.budget = 60
	case "poker":
		m.resign = `{"end":true}`
		m.budget = 80
	case "wordsteps": // random words seldom reach the goal word: after the budget the actor gives the ladder up
		m.resign = `{"giveUp":true}`
	}
	if m.cands == nil {
		m.cands = func(v view, r *rand.Rand, step int) []string { return nil }
	}
	return m
}

// anyOver reads the end of a round from the shapes the games use.
func anyOver(v view) bool {
	if overField(v) || obj(v["duo"])["over"] == true || obj(v["link"])["over"] == true {
		return true
	}
	switch v["phase"] {
	case "over", "end":
		return true
	}
	if r, _ := v["result"].(string); r != "" {
		return true
	}
	return v["res"] != nil
}

// sudokuCands: the race needs the right numbers; random ones never finish it. The actor solves the puzzle.
func sudokuCands(v view, r *rand.Rand, step int) []string {
	if v["phase"] != "race" {
		return []string{`{"next":true}`}
	}
	var g [81]int
	for i, x := range arr(v, "givens") {
		if i < 81 {
			g[i] = num(x)
		}
	}
	sol, ok := solveSudoku(g)
	if !ok {
		return []string{`{"next":true}`}
	}
	cells := arr(v, "cells")
	var out []string
	for _, i := range r.Perm(81) {
		if g[i] == 0 && i < len(cells) && num(cells[i]) != sol[i] {
			out = append(out, fmt.Sprintf(`{"set":{"i":%d,"n":%d}}`, i, sol[i]))
			if len(out) == 3 {
				break
			}
		}
	}
	return out
}

func solveSudoku(g [81]int) ([81]int, bool) {
	ok := func(g *[81]int, i, n int) bool {
		r, c := i/9, i%9
		for k := 0; k < 9; k++ {
			if g[r*9+k] == n || g[k*9+c] == n || g[(r/3*3+k/3)*9+c/3*3+k%3] == n {
				return false
			}
		}
		return true
	}
	var solve func(g *[81]int, steps *int) bool
	solve = func(g *[81]int, steps *int) bool {
		*steps++
		if *steps > 2_000_000 {
			return false
		}
		for i := 0; i < 81; i++ {
			if g[i] != 0 {
				continue
			}
			for n := 1; n <= 9; n++ {
				if ok(g, i, n) {
					g[i] = n
					if solve(g, steps) {
						return true
					}
					g[i] = 0
				}
			}
			return false
		}
		return true
	}
	steps := 0
	return g, solve(&g, &steps)
}

// tryOrder: the calm candidates shuffled first, the rest after. The list is sorted first: a driver that walks a map
// gives its candidates in Go's random order, and the same seed must give the same moves.
func (a *actor) tryOrder(cs []string) []string {
	cs = slices.Sorted(slices.Values(cs))
	var calmOnes, rest []string
	for _, c := range cs {
		if calm(c) {
			calmOnes = append(calmOnes, c)
		} else {
			rest = append(rest, c)
		}
	}
	a.rnd.Shuffle(len(calmOnes), func(i, j int) { calmOnes[i], calmOnes[j] = calmOnes[j], calmOnes[i] })
	a.rnd.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
	return slices.Compact(append(calmOnes, rest...))
}

// endText: the end card's data in short words, from the shapes the games use; "" if the view has none.
func endText(v view) string {
	var parts []string
	if d := obj(v["duo"]); d != nil {
		if r, _ := d["result"].(string); r != "" {
			parts = append(parts, "result "+r)
		}
		parts = append(parts, fmt.Sprintf("match %d:%d", num(d["me"]), num(d["they"])))
	}
	for _, k := range []string{"result", "res", "winner", "won", "solved", "wins", "myWins", "theirWins", "score", "scores", "points"} {
		x, ok := v[k]
		if !ok || x == nil || x == "" {
			continue
		}
		s := js(x)
		if len(s) > 60 {
			s = s[:60] + "…"
		}
		parts = append(parts, k+" "+s)
	}
	for _, k := range []string{"winners", "rank"} { // pairs
		if x, ok := v[k]; ok && x != nil && len(parts) == 0 {
			parts = append(parts, k+" "+js(x))
		}
	}
	if len(parts) == 0 { // yacht: each player's place and total
		var ps []string
		for _, p := range arr(v, "players") {
			if o := obj(p); o != nil && o["place"] != nil {
				ps = append(ps, fmt.Sprintf("%d:%d", num(o["place"]), num(o["total"])))
			}
		}
		if len(ps) > 0 {
			parts = append(parts, "places "+strings.Join(ps, " "))
		}
	}
	if len(parts) == 0 {
		for _, k := range []string{"status", "text"} { // goban: the status line says who won and by how much
			if st, _ := v[k].(string); st != "" {
				parts = append(parts, k+" "+st)
				break
			}
		}
	}
	return strings.Join(parts, ", ")
}

// ---- Solo: every game against the tablet ----

// soloVariants: the options of each new game: against the tablet at each of its levels, else the game's own
// variants (puzzle sizes and levels), else one game with both seats here.
func (a *actor) soloVariants(def kit.Def) []string {
	id := def.ID
	lv := func(f func(int) string) []string {
		var out []string
		for l := 1; l <= 10; l++ {
			o := f(l)
			if _, err := def.New(json.RawMessage(o), kit.Rand(1, 1)); err != nil {
				break
			}
			out = append(out, o)
		}
		return out
	}
	board := func(l int) string { return fmt.Sprintf(`{"mode":"tablet","level":%d,"human":%d}`, l, 1+l%2) }
	cardsAt := func(l int) string { return fmt.Sprintf(`{"mode":"tablet","level":%d}`, l) }
	switch id {
	case "chess":
		return lv(func(l int) string { return fmt.Sprintf(`{"mode":"tablet","side":"%s","level":%d}`, "wb"[l%2:l%2+1], l) })
	case "fourrow", "dots", "mill", "draughts", "reversi", "mancala":
		return lv(board)
	case "fiverow":
		return lv(func(l int) string { return fmt.Sprintf(`{"mode":"tablet","level":%d,"human":%d,"size":3}`, l, 1+l%2) })
	case "foxgeese":
		return lv(board)
	case "konane":
		return lv(func(l int) string { return fmt.Sprintf(`{"mode":"tablet","level":%d,"human":%d,"size":6}`, l, 1+l%2) })
	case "honeycomb":
		return lv(func(l int) string { return fmt.Sprintf(`{"mode":"tablet","level":%d,"human":%d,"size":7}`, l, 1+l%2) })
	case "seabattle", "dominoes", "liarsdice", "eights", "sixtysix", "rummy", "gofish", "war",
		"cribbage", "oldmaid", "spite", "hearts", "skat", "doppelkopf", "canasta", "mystery", "delta", "raid":
		return lv(cardsAt)
	case "codebreaker":
		return lv(func(l int) string { return fmt.Sprintf(`{"mode":"tablet","level":%d,"role":"break"}`, l) })
	case "letterstwo":
		return lv(func(l int) string { return fmt.Sprintf(`{"mode":"tablet","lang":"en","level":%d,"rounds":2}`, l) })
	case "crosstiles":
		return lv(func(l int) string { return fmt.Sprintf(`{"mode":"tablet","lang":"en","short":true,"level":%d}`, l) })
	case "categories":
		return lv(func(l int) string { return fmt.Sprintf(`{"mode":"tablet","level":%d,"rounds":1}`, l) })
	case "sudokurace":
		return lv(func(l int) string { return fmt.Sprintf(`{"mode":"tablet","level":"easy","pace":%d}`, l) })
	case "poker":
		return lv(func(l int) string { return fmt.Sprintf(`{"mode":"tablet","level":%d,"bots":1}`, l) })
	case "backgammon", "yacht":
		return lv(func(l int) string { return fmt.Sprintf(`{"players":%s,"dice":"tablet"}`, seats(2, l)) })
	case "ludo", "snakes":
		return lv(func(l int) string { return fmt.Sprintf(`{"players":%s,"dice":"tablet"}`, seats(2, l)) })
	case "pairs":
		return lv(func(l int) string { return fmt.Sprintf(`{"players":%s,"size":8}`, seats(2, l)) })
	case "market":
		return lv(func(l int) string { return fmt.Sprintf(`{"players":%s,"dice":"tablet","length":"short"}`, seats(2, l)) })
	case "conquest":
		return lv(func(l int) string { return fmt.Sprintf(`{"players":%s,"dice":"tablet","length":"short"}`, seats(2, l)) })
	case "tenthousand", "pig", "hundred", "ship", "shutbox": // the shortest goal: dicecore.Spec.Goals
		short := map[string]int{"tenthousand": 5000, "pig": 50, "hundred": 50, "ship": 3}[id]
		return lv(func(l int) string {
			if short == 0 {
				return fmt.Sprintf(`{"players":%s,"dice":"tablet"}`, seats(2, l))
			}
			return fmt.Sprintf(`{"players":%s,"dice":"tablet","goal":%d}`, seats(2, l), short)
		})
	case "drawguess":
		return nil // on two tablets only: one tablet alone refuses every action
	case "folded":
		return nil // on two tablets only, like Draw and guess
	case "goban", "words", "letters", "patience", "fifteen", "torchdeck", "pentest":
		if dr, ok := drivers()[id]; ok && len(dr.opts) > 0 {
			return dr.opts[:1]
		}
	case "pipes", "galaxies", "dominosa", "tents": // the puzzle shelf (pack G4): each size and level
		if dr, ok := drivers()[id]; ok {
			return dr.opts
		}
	case "sudoku", "nonogram", "bridges", "deephalls", "mines", "pegs", "knight", "queens",
		"spider", "freecells", "golf", "pyramid", "yukon", "clock": // the patience pack: each level (kit/solo)
		if dr, ok := drivers()[id]; ok {
			return dr.opts
		}
	}
	if dr, ok := drivers()[id]; ok && len(dr.opts) > 0 {
		return dr.opts[:1]
	}
	return []string{`{}`}
}

func (a *actor) pick(ids []string) []string {
	if len(a.o.games) == 0 {
		return ids
	}
	var out []string
	for _, id := range ids {
		if slices.Contains(a.o.games, id) {
			out = append(out, id)
		}
	}
	return out
}

func (a *actor) solo() {
	t0 := time.Now()
	a.send(inReady, struct{}{})
	var ids []string
	a.mu.Lock()
	for _, g := range a.list {
		ids = append(ids, g.ID)
	}
	a.mu.Unlock()
	a.report("", "list", len(ids) > 0, a.since(t0), fmt.Sprintf("%d games", len(ids)))
	defs := map[string]kit.Def{}
	for _, d := range a.o.defs {
		defs[d.ID] = d
	}
	for _, id := range a.pick(ids) {
		if a.halted() {
			return
		}
		variants := a.soloVariants(defs[id])
		if len(variants) == 0 {
			a.report(id, "skip", true, 0, "plays on two tablets only")
			continue
		}
		t := time.Now()
		a.send(inOpen, request{Game: id}) // the page: the defaults, the game is new in the temp folder
		if !a.until(60*time.Second, false, func() bool { sv := a.views[id]; return sv != nil && !sv.busy }) {
			if !a.halted() {
				a.report(id, "open", false, a.since(t), "the page did not open")
			}
			continue
		}
		for i, opts := range variants {
			if a.halted() {
				break
			}
			a.playSolo(id, opts, i+1, len(variants))
		}
		a.send(inLeave, request{Game: id, Back: true})
		a.send(inReady, struct{}{})
	}
}

func (a *actor) playSolo(id, opts string, k, n int) {
	t0 := time.Now()
	label := fmt.Sprintf("%d/%d %s", k, n, opts)
	n0 := a.viewOf(id).n
	a.send(inNew, request{Game: id, Opts: json.RawMessage(opts)})
	if !a.until(90*time.Second, false, func() bool { sv := a.views[id]; return sv != nil && sv.n > n0 && !sv.busy }) {
		if !a.halted() {
			a.report(id, "new", false, a.since(t0), label+": the new game did not come")
		}
		return
	}
	m := a.mover(id, false)
	moves, tries, resigned := 0, 0, false
	for {
		if a.halted() {
			return
		}
		// The tablet's move: chess at its top level thinks up to 5 s, the room-less games at once.
		if !a.until(3*time.Minute, false, func() bool { sv := a.views[id]; return !sv.busy && (!sv.thinking || m.race) }) {
			if !a.halted() {
				a.report(id, "game", false, a.since(t0), label+": the tablet did not move within 3 minutes")
			}
			return
		}
		sv := a.viewOf(id)
		if m.over(sv.v) {
			end := endText(sv.v)
			how := ""
			if resigned {
				how = ", resigned after the move budget"
			}
			a.report(id, "game", end != "", a.since(t0), fmt.Sprintf("%s: over after %d moves (%d tries)%s; %s", label, moves, tries, how, end))
			return
		}
		if moves >= m.budget {
			if m.resign != "" && !resigned {
				resigned = true
				a.send(inAct, request{Game: id, Act: json.RawMessage(m.resign)})
				continue
			}
			a.report(id, "game", m.noEnd, a.since(t0), fmt.Sprintf("%s: no end after %d moves (random play)", label, moves))
			return
		}
		// The move makers are random: a round of candidates may hold no legal move. New rounds, as a person
		// looks again.
		moved := false
		for round, sent := 0, 0; round < 40 && sent < 200 && !moved; round++ {
			for _, c := range a.tryOrder(m.cands(sv.v, a.rnd, moves)) {
				if sent == 200 {
					break
				}
				seq := a.viewOf(id).seq
				if a.o.sent != nil {
					a.o.sent(id, c)
				}
				a.send(inAct, request{Game: id, Act: json.RawMessage(c)})
				tries++
				sent++
				if a.viewOf(id).seq != seq {
					moved = true
					break
				}
			}
		}
		if !moved {
			a.report(id, "game", false, a.since(t0), fmt.Sprintf("%s: stuck after %d moves: no action was taken", label, moves))
			return
		}
		moves++
	}
}

// ---- Together: the lobby and tables ----

// roomOpts: the options of a question or a table, as the game's page sends them (linkOpts), with the
// shortest choice the page offers.
func roomOpts(id string) json.RawMessage {
	o := map[string]any{"mode": "linked"}
	switch id {
	case "fiverow", "dots":
		o["size"] = 3
	case "goban":
		o["size"] = 9
	case "konane":
		o["size"] = 6
	case "honeycomb":
		o["size"] = 7
	case "delta":
		o["level"], o["short"] = 1, true
	case "categories":
		o["rounds"] = 3
	case "codebreaker":
		o["rounds"] = 2
	case "letterstwo":
		o["lang"], o["rounds"] = "en", 2
	case "crosstiles":
		o["lang"], o["short"] = "en", true
	case "draughts":
		o["rules"] = "german"
	case "drawguess":
		o["rounds"], o["own"] = 4, false
	case "dominoes":
		o["target"] = 50
	case "market":
		o["players"] = []map[string]any{{"colour": 0, "tablet": false, "level": 0}, {"colour": 1, "tablet": false, "level": 0}}
		o["length"] = "short"
	case "conquest":
		o["players"] = []map[string]any{{"colour": 0, "tablet": false, "level": 0}, {"colour": 1, "tablet": false, "level": 0}}
		o["length"], o["dice"] = "short", "tablet"
	case "mill":
		o["flying"] = true
	case "sudokurace":
		o["level"] = "easy"
	case "poker":
		o["level"] = 1
	case "tenthousand", "pig", "hundred", "ship", "shutbox":
		o["dice"] = "tablet"
		if g := map[string]int{"tenthousand": 5000, "pig": 50, "hundred": 50, "ship": 3}[id]; g > 0 {
			o["goal"] = g
		}
	}
	b, _ := json.Marshal(o)
	return b
}

// roomGames: the games this build plays in the room: on two tablets through the lobby (lobby), or every game
// with a table code.
func (a *actor) roomGames(lobby bool) []string {
	var ids []string
	if lobby {
		ids = tablets(a.o.defs)
	} else {
		for _, d := range a.o.defs {
			if d.CheckView != nil {
				ids = append(ids, d.ID)
			}
		}
	}
	return a.pick(ids)
}

// enter: the Together tab's Connect, as main.qml sends it.
func (a *actor) enter() bool {
	t0 := time.Now()
	a.send(inReady, struct{}{})
	a.send(inLobby, lobbyMsg{Do: "connect"})
	// The room may need its start first: up to a minute (Hall, hStart).
	ok := a.until(3*time.Minute, false, func() bool { return a.hall.State == "on" })
	h := a.hallNow()
	a.report("", "enter", ok, a.since(t0), fmt.Sprintf("as %s: %s", h.Name, firstNonEmpty(h.Text, h.State)))
	return ok
}

func firstNonEmpty(xs ...string) string {
	for _, x := range xs {
		if x != "" {
			return x
		}
	}
	return ""
}

// partner: the other actor in the lobby.
func (a *actor) partner(h link.HallView) *link.HallPerson {
	for i := range h.People {
		p := &h.People[i]
		if p.Me || !strings.HasSuffix(p.Name, "-actor") || (a.o.with != "" && p.Name != a.o.with) {
			continue
		}
		return p
	}
	return nil
}

// wakeLobby: the first touch after a long quiet (main.qml wakeIfQuiet): the held request is dropped and asks
// again on a new connection. The lobby must come back with the same people.
func (a *actor) wakeLobby() {
	t0 := time.Now()
	a.mu.Lock()
	before, n := a.hall, a.hallN
	a.mu.Unlock()
	a.send(inLobby, lobbyMsg{Do: "wake"})
	ok := a.until(30*time.Second, false, func() bool { return a.hallN > n && a.hall.State == "on" })
	after := a.hallNow()
	ok = ok && len(after.People) >= 1
	a.report("", "wake lobby", ok, a.since(t0), fmt.Sprintf("people before %d, after %d", len(before.People), len(after.People)))
}

// tableEnd: how a table went for this seat.
type tableEnd struct {
	over   bool   // the round reached its result
	ended  bool   // the table ended (the other left, or chose another game after the round)
	why    string // the room's reason
	text   string
	result string
	moves  int
	quit   bool // this seat left in the middle (quitAfter)
}

// playTable plays this tablet's seat of a game in the room until the round's end, the table's end, or quitAfter
// own moves (then it returns quit; the caller ends the table). wakeAt: after so many own moves, the first touch
// after a long quiet (lobby wake: the held requests drop and ask again).
func (a *actor) playTable(id string, quitAfter, wakeAt int) (tableEnd, error) {
	m := a.mover(id, true)
	var te tableEnd
	lastChange := time.Now()
	lastN := 0
	end := ender{id: id, resign: m.resign, budget: m.budget}
	for {
		if a.halted() {
			return te, errHalt
		}
		sv := a.viewOf(id)
		if sv.n != lastN {
			lastN, lastChange = sv.n, time.Now()
		}
		if time.Since(lastChange) > 4*time.Minute {
			return te, fmt.Errorf("nothing changed for 4 minutes (state %v)", obj(sv.v["link"])["state"])
		}
		lk := obj(sv.v["link"])
		state, _ := lk["state"].(string)
		te.why, _ = lk["why"].(string)
		te.text, _ = lk["text"].(string)
		over := lk["over"] == true || (lk["together"] != true && m.over(sv.v)) || obj(sv.v["duo"])["over"] == true
		if over {
			te.over = true
			te.result = resultOf(sv.v)
			return te, nil
		}
		if state == "ended" {
			te.ended = true
			te.result = resultOf(sv.v)
			return te, nil
		}
		if state != "play" || lk["pending"] == true || sv.busy {
			a.until(2*time.Second, false, func() bool { return a.views[id] != nil && a.views[id].n != sv.n })
			continue
		}
		if quitAfter >= 0 && te.moves >= quitAfter {
			te.quit = true
			return te, nil
		}
		if wakeAt >= 0 && te.moves == wakeAt {
			wakeAt = -1
			t0 := time.Now()
			a.send(inLobby, lobbyMsg{Do: "wake"})
			ok := a.until(30*time.Second, false, func() bool {
				l := obj(a.views[id].v["link"])
				return l["state"] == "play" || l["state"] == "ended" || l["over"] == true
			})
			a.report(id, "wake game", ok, a.since(t0), "the held request dropped and asked again")
			continue
		}
		if !mine(sv.v) && time.Since(lastChange) < 3*time.Second {
			a.until(time.Second, false, func() bool { return a.views[id] != nil && a.views[id].n != sv.n })
			continue
		}
		if end.try(sv.v, te.moves, func(c string) bool { _, ok := a.act(id, c); return ok }) {
			continue
		}
		if te.moves >= 3*m.budget {
			return te, errors.New("no end")
		}
		moved := false
		for i, c := range a.tryOrder(m.cands(sv.v, a.rnd, te.moves)) {
			if i == 12 || a.halted() {
				break
			}
			note, ok := a.act(id, c)
			if ok {
				moved = true
				break
			}
			if strings.Contains(note, "turn") || strings.Contains(note, "wait") {
				break
			}
		}
		if moved {
			te.moves++
			continue
		}
		// No move went through. Keep still until the room's screen changes, as a person does. Every try cancels
		// the helper's held view request, and after fast play that request first waits up to a second (the
		// link's pacing): an actor that keeps trying never sees the other seat's last move. Found at Market on a
		// tablet: the other seat lost and left, and this seat tried refused moves until the table was gone.
		was, n := boardOf(sv.v), sv.n
		a.until(quietWait, false, func() bool {
			now := a.views[id]
			if now == nil || now.n == n {
				return false
			}
			n = now.n
			return boardOf(now.v) != was
		})
	}
}

// ender is this seat's own end of a table that random play may never finish: a resign at chess, the opener's end
// at poker. It is due once the seat's own moves reach the budget, and at poker also once the opener has no chips
// left: such a seat makes no more moves, while the other seat and the tablet may play on for hundreds of moves.
// A refused end is asked again until the room takes it.
type ender struct {
	id     string
	resign string // the game's way to end ("" none)
	budget int
	taken  bool
}

func (e *ender) due(v view, moves int) bool {
	if e.resign == "" || e.taken {
		return false
	}
	if e.id != "poker" {
		return moves >= e.budget
	}
	if num(obj(v["link"])["seat"]) != 0 {
		return false
	}
	return moves >= e.budget || ((v["phase"] == "play" || v["phase"] == "show") && stateOfMine(v) == "out")
}

// stateOfMine: the state of this tablet's place at poker ("out": no chips left).
func stateOfMine(v view) string {
	seats, i := arr(v, "seats"), num(v["seat"])
	if i < 0 || i >= len(seats) {
		return ""
	}
	st, _ := obj(seats[i])["state"].(string)
	return st
}

// try sends the end when it is due and tells whether the room took it. Refused, the seat plays on this round (an
// opener without chips finds nothing and keeps still) and asks again at the next.
func (e *ender) try(v view, moves int, send func(act string) bool) bool {
	if !e.due(v, moves) {
		return false
	}
	e.taken = send(e.resign)
	return e.taken
}

// quietWait is how long the actor keeps still after a round of refused moves; endStay is its look at the end
// card before it ends the table. The other seat needs up to twelve tries (about half a second), the pacing's
// second and one answer of the room to see the end: endStay is well above that, quietWait above the pacing.
const (
	quietWait = 2 * time.Second
	endStay   = 4 * time.Second
)

// boardOf is the screen without the marks of this seat's own tries (the room's refusal, the move on its way):
// it changes only when the room sends another table.
func boardOf(v view) string {
	c := make(view, len(v))
	for k, x := range v {
		c[k] = x
	}
	if lk := obj(v["link"]); lk != nil {
		l := make(view, len(lk))
		for k, x := range lk {
			if k != "note" && k != "pending" && k != "trying" {
				l[k] = x
			}
		}
		c["link"] = l
	}
	b, _ := json.Marshal(c)
	return string(b)
}

// act sends one action at a together table and waits for the room's answer: taken, or refused with its note.
func (a *actor) act(id, c string) (string, bool) {
	nn := a.noticeCount()
	a.send(inAct, request{Game: id, Act: json.RawMessage(c)})
	if a.noticeCount() > nn { // refused here: no move on its way
		return a.noticesSince(nn), false
	}
	a.until(30*time.Second, false, func() bool {
		sv := a.views[id]
		return sv != nil && obj(sv.v["link"])["pending"] != true
	})
	lk := obj(a.viewOf(id).v["link"])
	note, _ := lk["note"].(string)
	return note, note == "" && lk["pending"] != true
}

func mine(v view) bool {
	if d := obj(v["duo"]); d != nil {
		return d["mine"] == true
	}
	if t, ok := v["myTurn"].(bool); ok {
		return t
	}
	return true
}

// resultOf: this seat's result in short words.
func resultOf(v view) string {
	if d := obj(v["duo"]); d != nil {
		if r, _ := d["result"].(string); r != "" {
			return r
		}
	}
	lk := obj(v["link"])
	if r, _ := v["result"].(string); r != "" {
		return r
	}
	seat := num(lk["seat"])
	if w, ok := v["won"].(float64); ok && v["over"] == true { // market: the winning seat; "you" is this device's
		if y, ok := v["you"].(float64); ok && y >= 0 {
			seat = int(y)
		}
		switch {
		case v["tie"] == true:
			return "draw"
		case int(w) == seat:
			return "win"
		default:
			return "loss"
		}
	}
	if w := arr(v, "winner"); w == nil {
		if x, ok := v["winner"].(float64); ok {
			switch {
			case int(x) == seat:
				return "win"
			case x < 0:
				return "draw"
			default:
				return "loss"
			}
		}
	}
	if e := endText(v); e != "" {
		return e
	}
	return "over"
}

// leaveTable is the screen's back(): a together game that has not ended ends (act link end), then the page
// goes back to the list. It waits for the end to reach the room.
func (a *actor) leaveTable(id string) bool {
	t0 := time.Now()
	lk := obj(a.viewOf(id).v["link"])
	ended := lk["state"] == "ended"
	if !ended && lk["state"] != nil {
		a.send(inAct, request{Game: id, Act: json.RawMessage(`{"link":"end"}`)})
		ended = a.until(20*time.Second, true, func() bool { return obj(a.views[id].v["link"])["state"] == "ended" })
	}
	a.send(inLeave, request{Game: id, Back: true})
	a.send(inReady, struct{}{})
	a.report(id, "table ended", ended, a.since(t0), "")
	return ended
}

// ask asks the partner for a game as the page's Together tab does (the page open, then the question), and
// waits for the room's word: a table (yes), or the question's end. Too many questions: it waits as asked.
func (a *actor) ask(to int, id, first string) (table bool, note string) {
	a.send(inOpen, request{Game: id})
	a.until(30*time.Second, false, func() bool { sv := a.views[id]; return sv != nil && !sv.busy })
	for try := 0; try < 8 && !a.halted(); try++ {
		a.mu.Lock()
		nOpen := len(a.opens)
		a.hall.Note = "" // the screen's note goes with a new question (Hall.Ask); an unchanged view is not sent again
		a.mu.Unlock()
		nn := a.noticeCount()
		a.send(inLobby, lobbyMsg{Do: "ask", To: to, Game: id, Opts: roomOpts(id), First: first})
		asked := a.until(20*time.Second, false, func() bool {
			return a.hall.Asked != nil || len(a.opens) > nOpen || len(a.notices) > nn || a.hall.Note != ""
		})
		if !asked {
			return false, "the question was not sent"
		}
		ns := a.noticesSince(nn)
		if w := ns + a.hallNow().Note; strings.Contains(w, "Too many questions") || strings.Contains(w, "Wait a minute") {
			a.pause(15 * time.Second)
			continue
		}
		if ns != "" && a.hallNow().Asked == nil {
			return false, ns
		}
		return a.answered(id, nOpen)
	}
	return false, "too many questions"
}

// answered waits for the answer to this tablet's question.
func (a *actor) answered(id string, nOpen int) (bool, string) {
	var got string
	a.until(4*time.Minute, false, func() bool {
		if len(a.opens) > nOpen {
			got = a.opens[len(a.opens)-1]
			return true
		}
		return a.hall.Asked == nil && a.hall.Note != ""
	})
	if got != "" {
		a.send(inOpen, request{Game: got}) // main.qml: 162 opens the page
		return got == id, ""
	}
	return false, a.hallNow().Note
}

// ---- Host and guest ----

// unhappyGame: a short game with turns for the unhappy paths.
func unhappyGame(games []string) string {
	for _, g := range []string{"fourrow", "reversi", "mancala", "dots"} {
		if slices.Contains(games, g) {
			return g
		}
	}
	return games[0]
}

func (a *actor) host() {
	if !a.enter() {
		return
	}
	t0 := time.Now()
	var p link.HallPerson
	ok := a.until(10*time.Minute, false, func() bool {
		if q := a.partner(a.hall); q != nil && len(q.Games) > 0 {
			p = *q
			return true
		}
		return false
	})
	if !ok {
		if !a.halted() {
			a.report("", "partner", false, a.since(t0), "no other actor came to the lobby")
		}
		return
	}
	a.report("", "partner", true, a.since(t0), "found "+p.Name)
	var games []string
	for _, g := range a.roomGames(true) {
		if slices.Contains(p.Games, g) {
			games = append(games, g)
		}
	}
	if len(games) == 0 {
		a.report("", "games", false, 0, "no game both play")
		return
	}
	a.report("", "games", true, 0, strings.Join(games, ","))
	if a.o.unhappy {
		a.wakeLobby()
		a.hostUnhappy(p.ID, unhappyGame(games))
	}
	for i, id := range games {
		if a.halted() {
			return
		}
		wake := -1
		if a.o.unhappy && i == 0 {
			wake = 2
		}
		a.hostGame(p.ID, id, wake)
	}
	t1 := time.Now()
	a.send(inLobby, lobbyMsg{Do: "leave"})
	a.report("", "done", a.until(10*time.Second, true, func() bool { return a.hall.State == "off" }), a.since(t1), "left the lobby")
}

func (a *actor) hostGame(to int, id string, wake int) {
	t0 := time.Now()
	table, note := a.ask(to, id, link.FirstChance)
	if !table {
		if !a.halted() {
			a.report(id, "ask", false, a.since(t0), "no table: "+note)
			a.send(inLeave, request{Game: id, Back: true})
			a.send(inReady, struct{}{})
		}
		return
	}
	a.report(id, "ask", true, a.since(t0), "yes")
	a.finishTable(id, t0, -1, wake, false)
}

// finishTable plays the table, leaves it as the screen does and reports the game's line.
func (a *actor) finishTable(id string, t0 time.Time, quit, wake int, wantEnded bool) {
	te, err := a.playTable(id, quit, wake)
	if errors.Is(err, errHalt) {
		return
	}
	if te.quit {
		// End the game for both: the screen's question, then End.
		a.leaveTable(id)
		a.report(id, "left in the middle", true, a.since(t0), fmt.Sprintf("after %d moves", te.moves))
		return
	}
	if te.over && te.ended {
		te.ended = false
	}
	// The round over: a short look at the end card, then back to the list (the table ends for both).
	if te.over {
		a.pause(endStay)
	}
	a.leaveTable(id)
	switch {
	case err != nil:
		a.report(id, "end", false, a.since(t0), fmt.Sprintf("%v after %d moves", err, te.moves))
	case wantEnded:
		a.report(id, "the other left", te.ended && !te.over, a.since(t0), fmt.Sprintf("%s%s after %d moves", te.text, why(te.why), te.moves))
	case te.over:
		a.report(id, "end", true, a.since(t0), fmt.Sprintf("%s after %d moves", te.result, te.moves))
	default:
		a.report(id, "end", false, a.since(t0), fmt.Sprintf("the table ended before the round's end: %s%s after %d moves", te.text, why(te.why), te.moves))
	}
}

// hostUnhappy: the question taken back, the "no", the question that runs out, the guest leaving a game in the
// middle, the host leaving one in the middle. The guest's side: guest().
func (a *actor) hostUnhappy(to int, g string) {
	// Taken back: asked with "me" (the guest waits 1.5 s before it says no to those).
	t0 := time.Now()
	a.send(inOpen, request{Game: g})
	a.send(inLobby, lobbyMsg{Do: "ask", To: to, Game: g, Opts: roomOpts(g), First: link.FirstMe})
	shown := a.until(20*time.Second, false, func() bool { return a.hall.Asked != nil })
	a.pause(300 * time.Millisecond)
	a.send(inLobby, lobbyMsg{Do: "takeback"})
	back := a.until(20*time.Second, false, func() bool { return a.hall.Asked == nil })
	a.report(g, "question taken back", shown && back, a.since(t0), a.hallNow().Note)
	a.send(inLeave, request{Game: g, Back: true})
	a.send(inReady, struct{}{})

	// No.
	t0 = time.Now()
	table, note := a.ask(to, g, link.FirstMe)
	a.report(g, "question answered no", !table && strings.Contains(note, "not now"), a.since(t0), note)
	if table {
		a.leaveTable(g)
	} else {
		a.send(inLeave, request{Game: g, Back: true})
		a.send(inReady, struct{}{})
	}

	// Runs out: asked with "you" (the guest lets those run out).
	t0 = time.Now()
	table, note = a.ask(to, g, link.FirstYou)
	a.report(g, "question ran out", !table && strings.Contains(note, "ran out"), a.since(t0), note)
	if table {
		a.leaveTable(g)
	} else {
		a.send(inLeave, request{Game: g, Back: true})
		a.send(inReady, struct{}{})
	}

	// The guest leaves the first table in the middle.
	t0 = time.Now()
	if table, note = a.ask(to, g, link.FirstChance); table {
		a.finishTable(g, t0, -1, -1, true)
	} else {
		a.report(g, "the other left", false, a.since(t0), "no table: "+note)
	}
	// The host leaves the second table in the middle.
	t0 = time.Now()
	if table, note = a.ask(to, g, link.FirstChance); table {
		a.finishTable(g, t0, 2, -1, false)
	} else {
		a.report(g, "left in the middle", false, a.since(t0), "no table: "+note)
	}
}

func (a *actor) guest() {
	if !a.enter() {
		return
	}
	t0 := time.Now()
	hostID, hostName := 0, ""
	tables := 0
	handled := map[int]string{} // question id -> what the guest did
	firstSeen := map[int]time.Time{}
	opened := 0
	wokeLobby := false
	for !a.halted() {
		h := a.hallNow()
		if hostID == 0 {
			if p := a.partner(h); p != nil {
				hostID, hostName = p.ID, p.Name
				a.report("", "partner", true, a.since(t0), "found "+hostName)
			} else if time.Since(t0) > 10*time.Minute {
				a.report("", "partner", false, a.since(t0), "no other actor came to the lobby")
				return
			}
		} else if h.State == "on" && !slices.ContainsFunc(h.People, func(p link.HallPerson) bool { return p.ID == hostID }) {
			a.report("", "done", true, a.since(t0), fmt.Sprintf("the asking actor left the lobby after %d tables", tables))
			break
		}
		if a.o.unhappy && !wokeLobby && hostID != 0 {
			wokeLobby = true
			a.wakeLobby()
			continue
		}
		a.mu.Lock()
		var next string
		if len(a.opens) > opened {
			next = a.opens[opened]
			opened++
		}
		a.mu.Unlock()
		if next != "" {
			tables++
			t := time.Now()
			a.send(inOpen, request{Game: next})
			quit, wake, wantEnded := -1, -1, false
			if a.o.unhappy {
				switch tables {
				case 1:
					quit = 2 // the guest leaves this one in the middle
				case 2:
					wantEnded = true // the host leaves this one in the middle
				case 3:
					wake = 2
				}
			}
			a.finishTable(next, t, quit, wake, wantEnded)
			continue
		}
		// The questions to this tablet: the host's first word says what to do (the unhappy paths).
		for _, q := range h.Asks {
			if q.State != "" || handled[q.ID] != "" || q.With != hostID {
				continue
			}
			if _, ok := firstSeen[q.ID]; !ok {
				firstSeen[q.ID] = time.Now()
			}
			switch {
			case strings.HasPrefix(q.Text, "Chance "): // yes
				handled[q.ID] = "yes"
				a.send(inLobby, lobbyMsg{Do: "answer", Ask: q.ID, Yes: true})
			case q.Text == "You start.": // let it run out
				handled[q.ID] = "wait"
			case strings.HasSuffix(q.Text, " starts."): // no, after a moment (a question taken back goes first)
				if time.Since(firstSeen[q.ID]) >= 1500*time.Millisecond {
					handled[q.ID] = "no"
					a.send(inLobby, lobbyMsg{Do: "answer", Ask: q.ID, Yes: false})
					a.report(q.Game, "said no", true, 0, "")
				}
			default:
				handled[q.ID] = "yes"
				a.send(inLobby, lobbyMsg{Do: "answer", Ask: q.ID, Yes: true})
			}
		}
		// Questions that went without an answer: taken back, or run out.
		for id, what := range handled {
			if what != "wait" && what != "" {
				continue
			}
			if !slices.ContainsFunc(h.Asks, func(q link.HallAsk) bool { return q.ID == id && q.State == "" }) {
				handled[id] = "gone"
				a.report("", "question ran out", true, a.since(firstSeen[id]), "left without an answer until it went")
			}
		}
		for id, at := range firstSeen {
			if handled[id] == "" && !slices.ContainsFunc(h.Asks, func(q link.HallAsk) bool { return q.ID == id && q.State == "" }) {
				handled[id] = "gone"
				a.report("", "question taken back", true, a.since(at), "it went before the answer")
			}
		}
		a.until(300*time.Millisecond, false, func() bool { return a.hallN != 0 && len(a.opens) > opened })
	}
}

// ---- Code: a table code instead of the lobby ----

func (a *actor) codePlan() {
	a.send(inReady, struct{}{})
	games := a.roomGames(false)
	if a.o.code == "" {
		for _, id := range games {
			if a.halted() {
				return
			}
			a.codeHost(id)
		}
		return
	}
	if a.o.code != "-" {
		if len(games) != 1 {
			a.report("", "code", false, 0, "--code needs --games with the one game of the table")
			return
		}
		a.codeJoin(games[0], a.o.code)
		return
	}
	lines := make(chan string)
	go func() {
		defer close(lines)
		sc := bufio.NewScanner(a.o.stdin)
		for sc.Scan() {
			lines <- sc.Text()
		}
	}()
	for {
		var line string
		var ok bool
		select {
		case line, ok = <-lines:
		case <-time.After(time.Second):
			if a.halted() {
				return
			}
			continue
		}
		if !ok {
			return
		}
		f := strings.Fields(line)
		if len(f) == 3 && f[0] == "code" && slices.Contains(games, f[1]) {
			a.codeJoin(f[1], f[2])
		}
	}
}

func (a *actor) codeHost(id string) {
	t0 := time.Now()
	a.send(inOpen, request{Game: id})
	a.until(30*time.Second, false, func() bool { sv := a.views[id]; return sv != nil && !sv.busy })
	opts, _ := json.Marshal(map[string]any{"link": "host", "opts": roomOpts(id)})
	a.send(inNew, request{Game: id, Opts: opts})
	var code string
	ok := a.until(3*time.Minute, false, func() bool {
		code, _ = obj(a.views[id].v["link"])["code"].(string)
		return code != ""
	})
	if !ok {
		if !a.halted() {
			a.report(id, "table", false, a.since(t0), "no table code came: "+fmt.Sprint(obj(a.viewOf(id).v["link"])["text"]))
			a.leaveTable(id)
		}
		return
	}
	a.report(id, "table", true, a.since(t0), "a code came")
	fmt.Fprintf(a.o.stderr, "code %s %s\n", id, code) // for the other side (actor-run pipes it), never in the report
	joined := a.until(10*time.Minute, false, func() bool {
		lk := obj(a.views[id].v["link"])
		if id == "poker" {
			return seated(a.views[id].v) >= 2
		}
		return lk["state"] == "play" || lk["state"] == "away"
	})
	if !joined {
		if !a.halted() {
			a.report(id, "joined", false, a.since(t0), "nobody came to the table")
			a.leaveTable(id)
		}
		return
	}
	if id == "poker" {
		a.act(id, `{"deal":{"bots":1,"level":2,"rise":false}}`)
	}
	a.finishCode(id, t0)
}

func (a *actor) codeJoin(id, code string) {
	t0 := time.Now()
	a.mu.Lock()
	a.secrets[code] = true
	a.mu.Unlock()
	a.send(inOpen, request{Game: id})
	a.until(30*time.Second, false, func() bool { sv := a.views[id]; return sv != nil && !sv.busy })
	opts, _ := json.Marshal(map[string]any{"link": "join", "code": code})
	a.send(inNew, request{Game: id, Opts: opts})
	ok := a.until(3*time.Minute, false, func() bool {
		lk := obj(a.views[id].v["link"])
		return lk["state"] == "play" || lk["state"] == "waiting" || lk["state"] == "ended"
	})
	lk := obj(a.viewOf(id).v["link"])
	if !ok || lk["state"] == "ended" {
		if !a.halted() {
			a.report(id, "joined", false, a.since(t0), fmt.Sprint(lk["text"]))
			a.leaveTable(id)
		}
		return
	}
	a.report(id, "joined", true, a.since(t0), "")
	if id == "poker" {
		a.act(id, js(map[string]string{"sit": a.set.Name}))
	}
	a.finishCode(id, t0)
}

func seated(v view) int {
	n := 0
	for _, p := range arr(v, "seats") {
		if k, _ := obj(p)["kind"].(string); k != "" {
			n++
		}
	}
	return n
}

func (a *actor) finishCode(id string, t0 time.Time) {
	te, err := a.playTable(id, -1, -1)
	if errors.Is(err, errHalt) {
		return
	}
	if te.over {
		a.pause(endStay)
	}
	a.leaveTable(id)
	switch {
	case err != nil:
		a.report(id, "end", false, a.since(t0), fmt.Sprintf("%v after %d moves", err, te.moves))
	case te.over:
		a.report(id, "end", true, a.since(t0), fmt.Sprintf("%s after %d moves", te.result, te.moves))
	default:
		a.report(id, "end", false, a.since(t0), fmt.Sprintf("the table ended before the round's end: %s after %d moves", te.text, te.moves))
	}
}

// ---- The clean stop ----

// cleanup: every table of the actor ends, its lobby place goes back, the helper stops, as the end of the app
// does (the temp folder goes in runActor). It runs after a fault, --max-minutes and a signal too.
func (a *actor) cleanup() {
	if a.s == nil {
		return
	}
	t0 := time.Now()
	a.s.mu.Lock()
	var tables []string
	for id, e := range a.s.games {
		switch e.g.(type) {
		case *link.Paired, *link.Remote:
			tables = append(tables, id)
		}
	}
	a.s.mu.Unlock()
	slices.Sort(tables)
	left := 0
	for _, id := range tables {
		lk := obj(a.viewOf(id).v["link"])
		if lk["state"] != nil && lk["state"] != "ended" {
			a.send(inAct, request{Game: id, Act: json.RawMessage(`{"link":"end"}`)})
			if a.until(15*time.Second, true, func() bool { return obj(a.views[id].v["link"])["state"] == "ended" }) {
				left++
			}
		}
		a.send(inLeave, request{Game: id, Back: true})
	}
	hallOn := a.hallNow().State
	a.s.stop() // leaves the lobby (the room hears it within a second) and waits for every request
	if left > 0 || (hallOn != "" && hallOn != "off" && hallOn != "noroom") {
		a.report("", "clean stop", true, a.since(t0), fmt.Sprintf("%d tables ended, lobby left", left))
	}
}

// why: the room's reason for an end, when it gave one.
func why(w string) string {
	if w == "" {
		return ""
	}
	return " (" + w + ")"
}

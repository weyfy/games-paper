package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/cards"
	"gamespaper/kit/table"
	"gamespaper/link"
	"gamespaper/room"
)

// The actor (actor.go) against real rooms on the loopback address: each plan, two actors in one process and as
// two processes, the unhappy paths, the data folder untouched, the room left clean, no token or live code in the
// report, --max-minutes and a signal stop clean.

// The test binary is the actor's second process when this is set (TestActorTwoProcesses).
func TestMain(m *testing.M) {
	if os.Getenv("GAMESPAPER_ACTOR_CHILD") == "1" && len(os.Args) > 2 && os.Args[1] == "--actor" {
		os.Exit(actorMain(os.Args[2:], os.Stdin, os.Stdout, os.Stderr))
	}
	os.Exit(m.Run())
}

// syncBuf is a buffer several goroutines write.
type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// actorRoom is a game room on the loopback address with its log kept.
type actorRoom struct {
	addr string
	log  *syncBuf
}

func startActorRoom(t *testing.T, ids ...string) *actorRoom {
	t.Helper()
	var defs []kit.Def
	for _, d := range registry() {
		if slices.Contains(ids, d.ID) {
			defs = append(defs, d)
		}
	}
	if len(defs) != len(ids) {
		t.Fatalf("games %v: %d found", ids, len(defs))
	}
	lb := &syncBuf{}
	r := room.New(room.Config{Games: defs, Log: log.New(lb, "", 0)})
	ln, err := room.Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := r.Server()
	go srv.Serve(ln)
	t.Cleanup(func() { r.Close(); srv.Close() })
	return &actorRoom{addr: ln.Addr().String(), log: lb}
}

// clean: every device that entered the lobby left it, and every table made has ended (the room's log).
func (r *actorRoom) clean(t *testing.T) {
	t.Helper()
	ok := false
	var entered, left, made, ended int
	for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		l := r.log.String()
		entered = countRe(l, `lobby: device \d+ entered`)
		left = countRe(l, `lobby: device \d+ left`)
		made = countRe(l, `table made`)
		ended = countRe(l, `table ended by seat`)
		if entered == left && ended >= made { // both seats may end a table: the room logs each
			ok = true
			break
		}
	}
	if !ok {
		t.Errorf("room not clean: %d entered, %d left the lobby; %d tables made, %d ended\n%s", entered, left, made, ended, r.log.String())
	}
}

func countRe(s, re string) int { return len(regexp.MustCompile(re).FindAllStringIndex(s, -1)) }

// actorData is a tablet's data folder: its room settings, a save file and the solo note, as a person leaves them.
func actorData(t *testing.T, addr, name string) string {
	t.Helper()
	dir := t.TempDir()
	if err := link.SaveSettings(dir, link.Settings{Address: addr, Name: name, Key: link.NewKey()}); err != nil {
		t.Fatal(err)
	}
	for f, b := range map[string]string{"fourrow.json": `{"person":"a game in the middle"}`, ".solo.json": `{"fourrow":"x"}`} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte(b), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// folderPrint: every file's name, mode, size, time and content.
func folderPrint(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		h := ""
		if fi.Mode().IsRegular() {
			c, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			h = fmt.Sprintf("%x", sha256.Sum256(c))
		}
		fmt.Fprintf(&b, "%s %v %d %d %s\n", p, fi.Mode(), fi.Size(), fi.ModTime().UnixNano(), h)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// actorRun is one actor's run in this process.
type actorRun struct {
	o    actorOpts
	out  *syncBuf
	errw *syncBuf
	code int
	stop chan struct{}
}

func newActorRun(t *testing.T, plan, data string, games ...string) *actorRun {
	r := &actorRun{out: &syncBuf{}, errw: &syncBuf{}, stop: make(chan struct{})}
	r.o = actorOpts{plan: plan, games: games, maxDur: 8 * time.Minute, data: data, unhappy: false, seed: 7,
		tmp: t.TempDir(), defs: registry(), stdin: strings.NewReader(""), stdout: r.out, stderr: r.errw,
		stop: r.stop, realPace: true}
	return r
}

func (r *actorRun) run() { r.code = runActor(r.o) }

// lines: the report, each line checked: the six fields, and the last line's counts.
func (r *actorRun) lines(t *testing.T) (steps []reportLine, last map[string]any) {
	t.Helper()
	sc := bufio.NewScanner(strings.NewReader(r.out.String()))
	var all []string
	for sc.Scan() {
		all = append(all, sc.Text())
	}
	if len(all) == 0 {
		t.Fatalf("%s: no report", r.o.plan)
	}
	for _, l := range all[:len(all)-1] {
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("not JSON: %s", l)
		}
		for _, k := range []string{"plan", "game", "step", "ok", "ms", "detail"} {
			if _, ok := m[k]; !ok || len(m) != 6 {
				t.Fatalf("line without %s: %s", k, l)
			}
		}
		var s reportLine
		json.Unmarshal([]byte(l), &s)
		steps = append(steps, s)
	}
	if err := json.Unmarshal([]byte(all[len(all)-1]), &last); err != nil || last["verdict"] == nil {
		t.Fatalf("last line: %s", all[len(all)-1])
	}
	if int(num(last["steps"])) != len(steps) {
		t.Errorf("last line counts %v steps, the report has %d", last["steps"], len(steps))
	}
	return steps, last
}

// passed: the run's exit code and verdict are a pass, every step ok, and the wanted steps are there.
func (r *actorRun) passed(t *testing.T, want ...string) []reportLine {
	t.Helper()
	steps, last := r.lines(t)
	for _, s := range steps {
		if !s.OK {
			t.Errorf("%s: %s %s failed: %s", r.o.plan, s.Game, s.Step, s.Detail)
		}
	}
	if r.code != actorPass || last["verdict"] != "pass" {
		t.Errorf("%s: exit %d, verdict %v\n%s", r.o.plan, r.code, last["verdict"], r.out.String())
	}
	for _, w := range want {
		g, st, _ := strings.Cut(w, ":")
		if !slices.ContainsFunc(steps, func(s reportLine) bool { return s.Game == g && s.Step == st }) {
			t.Errorf("%s: no step %q", r.o.plan, w)
		}
	}
	return steps
}

// noSecrets: the report holds no table code, key, token or the room's address.
func noSecrets(t *testing.T, report string, secrets ...string) {
	t.Helper()
	for _, s := range secrets {
		if s != "" && strings.Contains(report, s) {
			t.Errorf("the report holds %q", s)
		}
	}
	for _, l := range strings.Split(report, "\n") {
		var m map[string]any
		if json.Unmarshal([]byte(l), &m) != nil {
			continue
		}
		for _, v := range m {
			if s, ok := v.(string); ok {
				if c := regexp.MustCompile(`\b[0-9]{6}\b|[0-9a-f]{32}`).FindString(s); c != "" {
					t.Errorf("the report holds a code or a key: %q", c)
				}
			}
		}
	}
}

func tempLeft(t *testing.T, dirs ...string) {
	t.Helper()
	for _, d := range dirs {
		if es, _ := os.ReadDir(d); len(es) > 0 {
			t.Errorf("the actor's temp folder is still there: %s/%s", d, es[0].Name())
		}
	}
}

func fastTables(t *testing.T) {
	tp, cp := table.Pause, cards.Pause
	table.Pause, cards.Pause = 0, 0
	t.Cleanup(func() { table.Pause, cards.Pause = tp, cp })
}

func TestActorName(t *testing.T) {
	for in, want := range map[string]string{"": "actor", "Pad": "Pad-actor", "Desk two": "Deskt-actor",
		"ÄÖÜäöüß": "ÄÖÜäö-actor", "--": "actor", "a\x00b": "ab-actor"} {
		if got := actorName(in); got != want || !link.ValidName(got, link.MaxName) {
			t.Errorf("actorName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestActorUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"dance"}, {"--games", "x"}, {"solo", "--max-minutes", "0"}, {"solo", "extra"}} {
		var o, e bytes.Buffer
		if c := actorMain(args, nil, &o, &e); c != actorUsage || o.Len() != 0 {
			t.Errorf("%v: exit %d, out %q", args, c, o.String())
		}
	}
	// A game this build does not have: a failed step and exit 1, before anything runs.
	r := newActorRun(t, "solo", t.TempDir(), "nosuchgame")
	r.run()
	if _, last := r.lines(t); r.code != actorFail || last["verdict"] != "fail" {
		t.Errorf("unknown game: exit %d", r.code)
	}
	// Host without a room: a failed step, no lobby.
	r = newActorRun(t, "host", t.TempDir())
	r.run()
	if r.code != actorFail || !strings.Contains(r.out.String(), "no game room") {
		t.Errorf("no room: exit %d\n%s", r.code, r.out.String())
	}
}

// Solo: games against the tablet at each level, a puzzle, a card game, a game with both seats here; the data
// folder untouched, the temp folder gone.
func TestActorSolo(t *testing.T) {
	fastTables(t)
	data := actorData(t, "", "Desk")
	before := folderPrint(t, data)
	r := newActorRun(t, "solo", data, "fourrow", "sudoku", "war", "backgammon", "fifteen", "drawguess", "sudokurace")
	r.run()
	steps := r.passed(t, "fourrow:game", "sudoku:game", "war:game", "backgammon:game", "drawguess:skip", "sudokurace:game")
	levels := 0
	for _, s := range steps {
		if s.Game == "fourrow" {
			levels++
			if !strings.Contains(s.Detail, "over after") || !strings.Contains(s.Detail, "winner") {
				t.Errorf("fourrow: no end card: %s", s.Detail)
			}
		}
	}
	if levels != 5 {
		t.Errorf("fourrow: %d levels played, want 5", levels)
	}
	if after := folderPrint(t, data); after != before {
		t.Errorf("the data folder changed:\n%s\n%s", before, after)
	}
	tempLeft(t, r.o.tmp)
}

// Host and guest in one process, through the lobby, with every unhappy path: a question taken back, a no, a
// question that runs out, each side leaving a game in the middle, a reconnect after a dropped request.
func TestActorHostGuestUnhappy(t *testing.T) {
	fastTables(t)
	rm := startActorRoom(t, "fourrow", "mancala")
	dh, dg := actorData(t, rm.addr, "Desk"), actorData(t, rm.addr, "Pad")
	bh, bg := folderPrint(t, dh), folderPrint(t, dg)
	h := newActorRun(t, "host", dh, "fourrow", "mancala")
	g := newActorRun(t, "guest", dg)
	h.o.unhappy, g.o.unhappy = true, true
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); g.run() }()
	go func() { defer wg.Done(); h.run() }()
	wg.Wait()
	h.passed(t, ":enter", ":partner", ":wake lobby", "fourrow:question taken back", "fourrow:question answered no",
		"fourrow:question ran out", "fourrow:the other left", "fourrow:left in the middle", "fourrow:wake game",
		"fourrow:end", "mancala:end", ":done")
	g.passed(t, ":enter", ":partner", ":wake lobby", ":question taken back", "fourrow:said no", ":question ran out",
		"fourrow:left in the middle", "fourrow:the other left", "fourrow:end", "mancala:end", ":done")
	for _, r := range []*actorRun{h, g} {
		if s := r.out.String(); !strings.Contains(s, "Desk-actor") && !strings.Contains(s, "Pad-actor") {
			t.Errorf("%s: no actor name in the report", r.o.plan)
		}
		noSecrets(t, r.out.String(), rm.addr)
	}
	if !strings.Contains(rm.log.String(), "lobby: device") {
		t.Fatal("nobody entered the lobby")
	}
	rm.clean(t)
	if folderPrint(t, dh) != bh || folderPrint(t, dg) != bg {
		t.Error("a data folder changed")
	}
	tempLeft(t, h.o.tmp, g.o.tmp)
}

// The code plan: the host makes a table per game and gives the code on stderr, the other joins with it
// (actor-run pipes the one into the other). Poker plays only this way.
func TestActorCode(t *testing.T) {
	fastTables(t)
	rm := startActorRoom(t, "fourrow", "war", "poker")
	dh, dg := actorData(t, rm.addr, "Desk"), actorData(t, rm.addr, "Pad")
	bh, bg := folderPrint(t, dh), folderPrint(t, dg)
	h := newActorRun(t, "code", dh, "fourrow", "war", "poker")
	g := newActorRun(t, "code", dg, "fourrow", "war", "poker")
	g.o.code = "-"
	pr, pw := io.Pipe()
	var codes syncBuf
	h.o.stderr = io.MultiWriter(pw, &codes)
	g.o.stdin = pr
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); g.run() }()
	go func() { defer wg.Done(); h.run(); pw.Close() }()
	wg.Wait()
	h.passed(t, "fourrow:table", "fourrow:end", "war:end", "poker:end")
	g.passed(t, "fourrow:joined", "fourrow:end", "war:end", "poker:joined", "poker:end")
	var live []string
	for _, l := range strings.Split(codes.String(), "\n") {
		if f := strings.Fields(l); len(f) == 3 && f[0] == "code" {
			live = append(live, f[2])
		}
	}
	if len(live) != 3 {
		t.Errorf("codes given: %q", codes.String())
	}
	noSecrets(t, h.out.String()+g.out.String(), append(live, rm.addr)...)
	rm.clean(t)
	if folderPrint(t, dh) != bh || folderPrint(t, dg) != bg {
		t.Error("a data folder changed")
	}
	tempLeft(t, h.o.tmp, g.o.tmp)
}

// The match games with a table code: an actor never asks for a new match. One seat's "again" at the end card
// starts the next match at once, so the other actor never saw the end (found on a tablet against a second
// actor: Draw and guess had no end after 450 moves).
func TestActorCodeMatchGamesEnd(t *testing.T) {
	fastTables(t)
	ids := []string{"drawguess", "letterstwo", "codebreaker"}
	rm := startActorRoom(t, ids...)
	h := newActorRun(t, "code", actorData(t, rm.addr, "Desk"), ids...)
	g := newActorRun(t, "code", actorData(t, rm.addr, "Pad"), ids...)
	g.o.code = "-"
	pr, pw := io.Pipe()
	var codes syncBuf
	h.o.stderr = io.MultiWriter(pw, &codes)
	g.o.stdin = pr
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); g.run() }()
	go func() { defer wg.Done(); h.run(); pw.Close() }()
	wg.Wait()
	h.passed(t, "drawguess:end", "letterstwo:end", "codebreaker:end")
	g.passed(t, "drawguess:end", "letterstwo:end", "codebreaker:end")
	rm.clean(t)
	tempLeft(t, h.o.tmp, g.o.tmp)
}

// boardOf: the seat's own tries (the room's refusal, the move on its way) do not count as a new table; a change
// of the board or of the table's state does. The actor keeps still after refused moves until this changes.
func TestActorBoardOf(t *testing.T) {
	mk := func(phase, note string, pending bool, state string) view {
		return view{"phase": phase, "link": map[string]any{"note": note, "pending": pending, "state": state, "seat": 0.0}}
	}
	base := boardOf(mk("after", "", false, "play"))
	for name, v := range map[string]view{"a refusal": mk("after", "the game is over", false, "play"),
		"a move on its way": mk("after", "", true, "play")} {
		if boardOf(v) != base {
			t.Errorf("%s counts as a new table", name)
		}
	}
	for name, v := range map[string]view{"the end": mk("over", "", false, "play"), "the table gone": mk("after", "", false, "ended")} {
		if boardOf(v) == base {
			t.Errorf("%s does not count as a new table", name)
		}
	}
	if _, refill := link.Pacing(); quietWait <= refill || endStay < 2*quietWait {
		t.Errorf("the waits: quietWait %v must lie above the link's pacing %v, endStay %v well above quietWait", quietWait, refill, endStay)
	}
}

// A guest with a code given on the command line (the desk's --code): a wrong code fails clean.
func TestActorCodeWrong(t *testing.T) {
	rm := startActorRoom(t, "fourrow")
	g := newActorRun(t, "code", actorData(t, rm.addr, "Pad"), "fourrow")
	g.o.code = "123456"
	g.o.maxDur = time.Minute
	g.run()
	if g.code != actorFail {
		t.Errorf("wrong code: exit %d\n%s", g.code, g.out.String())
	}
	noSecrets(t, g.out.String(), "123456")
	rm.clean(t)
}

// --max-minutes: a host without a partner stops clean when the time is up: exit 3, the lobby place given back.
// A stop (a signal) mid-game: the table ends and the place goes back.
func TestActorStops(t *testing.T) {
	fastTables(t)
	rm := startActorRoom(t, "fourrow", "chess")
	h := newActorRun(t, "host", actorData(t, rm.addr, "Desk"))
	h.o.maxDur = 3 * time.Second
	t0 := time.Now()
	h.run()
	_, last := h.lines(t)
	if h.code != actorStopped || last["verdict"] != "stopped" || last["stop"] != "max-minutes" {
		t.Errorf("max-minutes: exit %d, %v", h.code, last)
	}
	if d := time.Since(t0); d > 30*time.Second {
		t.Errorf("max-minutes: took %v", d)
	}
	rm.clean(t)

	// The stop channel (a signal) while a game of chess runs.
	h = newActorRun(t, "host", actorData(t, rm.addr, "Desk"), "chess")
	g := newActorRun(t, "guest", actorData(t, rm.addr, "Pad"))
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); g.run() }()
	go func() { defer wg.Done(); h.run() }()
	for end := time.Now().Add(2 * time.Minute); time.Now().Before(end) && !strings.Contains(rm.log.String(), "table made"); {
		time.Sleep(50 * time.Millisecond)
	}
	time.Sleep(time.Second)
	close(h.stop)
	close(g.stop)
	wg.Wait()
	for _, r := range []*actorRun{h, g} {
		if _, last := r.lines(t); r.code != actorStopped || last["stop"] != "signal" {
			t.Errorf("%s stopped: exit %d, %v\n%s", r.o.plan, r.code, last, r.out.String())
		}
	}
	rm.clean(t)
	tempLeft(t, h.o.tmp, g.o.tmp)

	// A stop while the host waits for a question to run out: the cut step is no fault, the verdict is stopped.
	h = newActorRun(t, "host", actorData(t, rm.addr, "Desk"), "fourrow")
	g = newActorRun(t, "guest", actorData(t, rm.addr, "Pad"))
	h.o.unhappy, g.o.unhappy = true, true
	wg.Add(2)
	go func() { defer wg.Done(); g.run() }()
	go func() { defer wg.Done(); h.run() }()
	for end := time.Now().Add(2 * time.Minute); time.Now().Before(end) && !strings.Contains(h.out.String(), `"question answered no"`); {
		time.Sleep(50 * time.Millisecond)
	}
	time.Sleep(2 * time.Second)
	close(h.stop)
	close(g.stop)
	wg.Wait()
	for _, r := range []*actorRun{h, g} {
		if _, last := r.lines(t); r.code != actorStopped || last["verdict"] != "stopped" || strings.Contains(r.out.String(), `"ok":false`) {
			t.Errorf("%s stopped in a question: exit %d, %v\n%s", r.o.plan, r.code, last, r.out.String())
		}
	}
	rm.clean(t)
}

// Two processes (the test binary as entry --actor): host and guest each in its own process, and a real signal.
func TestActorTwoProcesses(t *testing.T) {
	fastTables(t)
	rm := startActorRoom(t, "fourrow")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	start := func(plan, data string, args ...string) (*exec.Cmd, *syncBuf) {
		out := &syncBuf{}
		c := exec.Command(exe, append([]string{"--actor", plan, "--data", data, "--seed", "3"}, args...)...)
		c.Env = append(os.Environ(), "GAMESPAPER_ACTOR_CHILD=1", "TMPDIR="+tmp, "GAMESPAPER_DATA=/nonexistent")
		c.Stdout, c.Stderr = out, io.Discard
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		return c, out
	}
	dh, dg := actorData(t, rm.addr, "Desk"), actorData(t, rm.addr, "Pad")
	bh, bg := folderPrint(t, dh), folderPrint(t, dg)
	gc, gout := start("guest", dg, "--calm")
	hc, hout := start("host", dh, "--calm", "--games", "fourrow")
	herr, gerr := hc.Wait(), gc.Wait()
	if herr != nil || gerr != nil {
		t.Errorf("exit: host %v, guest %v\n%s\n%s", herr, gerr, hout.String(), gout.String())
	}
	for _, s := range []string{hout.String(), gout.String()} {
		if !strings.Contains(s, `"step":"end","ok":true`) || !strings.Contains(s, `"verdict":"pass"`) {
			t.Errorf("no game played:\n%s", s)
		}
		noSecrets(t, s, rm.addr)
	}
	rm.clean(t)

	// SIGTERM while the host waits in the lobby: exit 3, the place given back.
	hc, hout = start("host", dh, "--calm")
	for end := time.Now().Add(time.Minute); time.Now().Before(end) && !strings.Contains(hout.String(), `"step":"enter"`); {
		time.Sleep(50 * time.Millisecond)
	}
	hc.Process.Signal(syscall.SIGTERM)
	err = hc.Wait()
	if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != actorStopped {
		t.Errorf("SIGTERM: %v\n%s", err, hout.String())
	}
	rm.clean(t)
	if folderPrint(t, dh) != bh || folderPrint(t, dg) != bg {
		t.Error("a data folder changed")
	}
	tempLeft(t, tmp)
}

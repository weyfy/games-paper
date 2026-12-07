package link_test

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"gamespaper/link"
)

// simRoom is a room on the link's virtual clock. After the tablet's first look (t0) the other seat changes
// the table at t0 + changes[k]. A held view request returns at the next change; the clock jumps there.
// So a test of minutes runs in milliseconds, and the pacing sees the times a real room would give.
type simRoom struct {
	clk     *link.VClock
	view    string
	changes []time.Duration // after t0, rising
	hostile bool            // the room answers at once with a new table (a new seq), forever
	repeat  bool            // hostile: the same view every time; else a view the screen has not seen
	rtt     time.Duration   // the time of one answer on the network
	failAt  map[int]bool    // view requests (counted from 1) answered with 500
	countUp bool            // the seat's own count rises with every answer (hostile)

	mu      sync.Mutex
	t0      time.Time // the first look
	reqs    int
	answers []answer
	// held, if set, holds every view request until the request is cancelled (a real held request).
	held bool
}

type answer struct {
	seq int
	at  time.Time
}

// evenly gives moves changes, one every d.
func evenly(d time.Duration, moves int) []time.Duration {
	c := make([]time.Duration, moves)
	for k := range c {
		c[k] = time.Duration(k+1) * d
	}
	return c
}

// seqAt is the table's seq at t: 1, and one more for every change up to t.
func (s *simRoom) seqAt(t time.Time) int {
	if s.t0.IsZero() {
		return 1
	}
	return 1 + sort.Search(len(s.changes), func(k int) bool { return s.t0.Add(s.changes[k]).After(t) })
}

func (s *simRoom) ServeHTTP(w http.ResponseWriter, q *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch q.URL.Path {
	case "/api/hello":
		fmt.Fprint(w, `{"room":"gamesroom","v":1,"games":[{"id":"seabattle","title":"Sea battle"}]}`)
		return
	case "/api/new":
		fmt.Fprintf(w, `{"seat":0,"token":%q,"game":"seabattle","code":"123456"}`, fakeToken)
		return
	case "/api/view":
	default:
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"error":"Not here."}`)
		return
	}
	since, _ := strconv.Atoi(q.URL.Query().Get("since"))
	s.mu.Lock()
	if s.held {
		s.mu.Unlock()
		<-q.Context().Done()
		return
	}
	defer s.mu.Unlock()
	s.reqs++
	if s.failAt[s.reqs] {
		s.clk.Advance(s.rtt)
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, `{"error":"Wi-Fi gone."}`)
		return
	}
	now := s.clk.Now()
	var seq int
	switch {
	case s.hostile: // a new table at once, every time
		seq = s.reqs + 1
		s.clk.Advance(s.rtt)
	case since == 0:
		if s.t0.IsZero() {
			s.t0 = now
		}
		seq = s.seqAt(now)
		s.clk.Advance(s.rtt)
	case s.seqAt(now) > since:
		seq = s.seqAt(now)
		s.clk.Advance(s.rtt)
	case s.seqAt(now) <= len(s.changes): // hold until the next change
		next := s.t0.Add(s.changes[s.seqAt(now)-1])
		s.clk.Set(next.Add(s.rtt))
		seq = s.seqAt(next)
	default: // no more changes: the hold runs out
		s.clk.Advance(link.Hold)
		seq = s.seqAt(now)
	}
	n := 0
	if s.countUp {
		n = s.reqs
	}
	s.answers = append(s.answers, answer{seq, s.clk.Now()})
	view := s.view
	if !s.repeat { // every table looks different on the screen, as the lines of a drawing do
		view = strings.Replace(view, `"status":"`, fmt.Sprintf(`"status":"%d `, seq), 1)
	}
	fmt.Fprintf(w, `{"seq":%d,"game":"seabattle","seat":0,"seats":2,"peers":["here","here"],"n":%d,"thinking":false,"view":%s}`, seq, n, view)
}

// lateness gives, for every change, how long after it the tablet got a table that holds it.
func (s *simRoom) lateness() []time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	late := make([]time.Duration, len(s.changes))
	for k := 1; k <= len(s.changes); k++ {
		at := s.t0.Add(s.changes[k-1])
		late[k-1] = -1
		for _, a := range s.answers {
			if a.seq >= k+1 && !a.at.Before(at) {
				late[k-1] = a.at.Sub(at)
				break
			}
		}
	}
	return late
}

func (s *simRoom) nReqs() int    { s.mu.Lock(); defer s.mu.Unlock(); return s.reqs }
func (s *simRoom) nAnswers() int { s.mu.Lock(); defer s.mu.Unlock(); return len(s.answers) }

func (s *simRoom) lastSeq() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.answers) == 0 {
		return 0
	}
	return s.answers[len(s.answers)-1].seq
}

func simHost(t *testing.T, s *simRoom) *link.Remote {
	t.Helper()
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	r := hostAt(t, strings.TrimPrefix(srv.URL, "http://"))
	for i := 0; i < 3 && see(t, r).Link.State != "play"; i++ { // hello, new, the first look
		step(t, r)
	}
	if v := see(t, r); v.Link.State != "play" {
		t.Fatalf("no table: %+v", v.Link)
	}
	return r
}

// playOut steps the tablet until it holds the room's last change. It checks that every change showed at
// most maxLate after it came, and that the wait then falls back by itself.
func playOut(t *testing.T, s *simRoom, r *link.Remote, maxLate time.Duration) {
	t.Helper()
	for i := 0; i < 10*len(s.changes) && s.lastSeq() < len(s.changes)+1; i++ {
		step(t, r)
	}
	late := s.lateness()
	worst, sum := time.Duration(0), time.Duration(0)
	for k, d := range late {
		if d < 0 {
			t.Fatalf("change %d never reached the tablet", k+1)
		}
		worst, sum = max(worst, d), sum+d
	}
	t.Logf("%d changes in %v: worst %v late, mean %v; %d view requests", len(late),
		s.changes[len(s.changes)-1].Round(time.Second), worst, sum/time.Duration(len(late)), s.nReqs())
	for k, d := range late {
		if d > maxLate {
			t.Errorf("change %d of %d showed %v late (at most %v)", k+1, len(late), d, maxLate)
		}
	}
	// The wait falls back by itself: after a pause as long as the bucket, no request waits.
	s.clk.Advance(time.Duration(link.Burst()) * link.Refill())
	if d := link.PaceWait(r); d != 0 {
		t.Errorf("after a pause the next request still waits %v", d)
	}
}

// An honest room in a lively game: the other seat moves every 300 ms for 100 moves, or every 1.2 s for 60.
// The tablet must show each change soon, also after a long fast streak (the fault seen on two tablets:
// the wait rose to 30 s and stayed there).
func TestLivelyGameIsNotSlowed(t *testing.T) {
	for _, c := range []struct {
		every   time.Duration
		moves   int
		maxLate time.Duration // the latest any change may show
	}{
		{300 * time.Millisecond, 100, 1100 * time.Millisecond}, // faster than a person: one token's wait at most
		{1200 * time.Millisecond, 60, 100 * time.Millisecond},  // a quick person: never late
	} {
		t.Run(c.every.String(), func(t *testing.T) {
			s := &simRoom{clk: link.FakeClock(t), view: goodView(t), changes: evenly(c.every, c.moves), rtt: 30 * time.Millisecond}
			playOut(t, s, simHost(t, s), c.maxLate)
		})
	}
}

// A pen game ("Draw and guess"): the drawer sends one action per lifted pen line, so the watching tablet
// gets a new view every 0.3 to 2 s for a minute and more: here 120 new views in about 90 s. Each must show
// within 1.5 s.
func TestPenLinesKeepUp(t *testing.T) {
	rnd := rand.New(rand.NewPCG(7, 7))
	gaps := make([]float64, 120)
	sum := 0.0
	for k := range gaps {
		u := rnd.Float64()
		gaps[k] = 0.3 + 1.7*u*u*u // seconds: mostly short lines, some pauses
		sum += gaps[k]
	}
	changes := make([]time.Duration, len(gaps))
	at := time.Duration(0)
	for k, g := range gaps {
		at += time.Duration(min(max(g*90/sum, 0.3), 2) * float64(time.Second)) // about 90 s in all
		changes[k] = at
	}
	s := &simRoom{clk: link.FakeClock(t), view: goodView(t), changes: changes, rtt: 30 * time.Millisecond}
	playOut(t, s, simHost(t, s), 1500*time.Millisecond)
}

// A short Wi-Fi break in a lively game: three requests fail, then the room answers again. The back-off
// must end with that answer: the next change shows at once, and the failure count is 0 again.
func TestWifiBreakDoesNotSlowTheGame(t *testing.T) {
	clk := link.FakeClock(t)
	s := &simRoom{clk: clk, view: goodView(t), changes: evenly(300*time.Millisecond, 200), rtt: 30 * time.Millisecond,
		failAt: map[int]bool{5: true, 6: true, 7: true}}
	r := simHost(t, s)
	for i := 0; i < 6; i++ { // three answers after the first look, then three failures
		step(t, r)
	}
	if link.Fails(r) != 3 {
		t.Fatalf("%d failures in a row, want 3", link.Fails(r))
	}
	step(t, r) // the room answers again
	if link.Fails(r) != 0 {
		t.Fatalf("after an answer, %d failures in a row are still counted", link.Fails(r))
	}
	got := s.nAnswers()
	t0 := clk.Now()
	step(t, r) // the next change: held at most 300 ms, never paced
	if s.nAnswers() != got+1 {
		t.Fatal("no answer")
	}
	if d := clk.Now().Sub(t0); d > 300*time.Millisecond+s.rtt {
		t.Fatalf("the next change came %v after the last answer (at most %v)", d, 300*time.Millisecond+s.rtt)
	}
	if v := see(t, r); v.Link.State != "play" || link.Fails(r) != 0 {
		t.Fatalf("%+v, %d failures", v.Link, link.Fails(r))
	}
}

// A hostile room answers at once forever, with a new table each time. Over 10 minutes the tablet makes at
// most Burst + 10 min / Refill + 1 requests (10 + 600 + 1 = 611 with the numbers in remote.go), draws at
// most once per request, and the save file never changes. A room that repeats one view gets no redraw.
func TestHostileRoomIsBounded(t *testing.T) {
	for _, c := range []struct {
		name            string
		repeat, countUp bool
		maxDraws        int // -1: as many as requests
	}{
		{"a new view and a higher own count each time", false, true, -1},
		{"a new view each time (as a fast pen game, forever)", false, false, -1},
		{"the same view with a new seq each time", true, false, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			clk := link.FakeClock(t)
			s := &simRoom{clk: clk, view: goodView(t), hostile: true, repeat: c.repeat, countUp: c.countUp}
			r := simHost(t, s)
			start, first := clk.Now(), s.nReqs()
			saves, last := 0, ""
			draws, perMin := 0, map[int]int{}
			for clk.Now().Sub(start) < 10*time.Minute {
				job := r.Think()
				if job == nil {
					t.Fatalf("the game stopped: %+v", see(t, r).Link)
				}
				if apply := job(context.Background()); apply != nil {
					apply()
					draws++ // the helper sends the screen a view after each result: one e-ink redraw
				}
				perMin[int(clk.Now().Sub(start)/time.Minute)]++
				b, _ := r.Save()
				if string(b) != last {
					saves, last = saves+1, string(b)
				}
			}
			reqs := s.nReqs() - first
			t.Logf("10 minutes: %d view requests (first minute %d, then %d a minute), %d redraws, %d different saves",
				reqs, perMin[0], perMin[5], draws, saves)
			most := link.Burst() + int(10*time.Minute/link.Refill()) + 1
			if c.maxDraws >= 0 {
				most = c.maxDraws
			}
			if limit := link.Burst() + int(10*time.Minute/link.Refill()) + 1; reqs > limit || draws > most {
				t.Errorf("%d requests (at most %d) and %d redraws (at most %d) in 10 minutes", reqs, limit, draws, most)
			}
			if saves > 1 {
				t.Errorf("the save changed %d times: a room's answer must not rewrite the save file", saves-1)
			}
		})
	}
}

// The player's own move cancels the held request. A cancelled request costs nothing: after many of them
// the next request still goes at once.
func TestCancelledRequestsCostNothing(t *testing.T) {
	clk := link.FakeClock(t)
	s := &simRoom{clk: clk, view: goodView(t), changes: evenly(time.Second, 1000)}
	r := simHost(t, s)
	s.mu.Lock()
	s.held = true
	s.mu.Unlock()
	for i := 0; i < 3*link.Burst(); i++ {
		job := r.Think()
		ctx, cancel := context.WithCancel(context.Background())
		t0 := clk.Now()
		done := make(chan func())
		go func() { done <- job(ctx) }()
		time.Sleep(2 * time.Millisecond)
		cancel()
		if apply := <-done; apply != nil {
			t.Fatal("a cancelled request gave a result")
		}
		if d := clk.Now().Sub(t0); d > 0 {
			t.Fatalf("request %d after %d cancelled ones waited %v", i+1, i, d)
		}
	}
}

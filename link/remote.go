package link

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"gamespaper/kit"
)

// Settings say where the game room is. They live in <data dir>/room.json; install.sh --room writes them,
// and the game page can set the address. The environment variable GAMESPAPER_ROOM overrides the address.
type Settings struct {
	Address string `json:"address"`         // host:port of the room
	Start   string `json:"start,omitempty"` // a switch page's button address that starts the room, or ""
	// Playing together (together.go): the room's name in texts (install.sh --room-label), this tablet's name
	// (install.sh --name, Settings), and the device key the helper makes once (128 random bits).
	Label string `json:"label,omitempty"`
	Name  string `json:"name,omitempty"`
	Key   string `json:"key,omitempty"`
}

const settingsFile = "room.json"

// LoadSettings reads the settings; a missing, odd or hostile file gives empty settings.
func LoadSettings(dir string) Settings {
	var s Settings
	f, err := os.OpenFile(filepath.Join(dir, settingsFile), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err == nil {
		if fi, err := f.Stat(); err == nil && fi.Mode().IsRegular() {
			b, _ := io.ReadAll(io.LimitReader(f, 4097))
			if len(b) <= 4096 && kit.Decode(b, &s) != nil {
				s = Settings{}
			}
		}
		f.Close()
	}
	if a := os.Getenv("GAMESPAPER_ROOM"); a != "" {
		s.Address = a
	}
	if s.Address != "" {
		if a, err := ParseAddress(s.Address); err == nil {
			s.Address = a
		} else {
			s.Address = ""
		}
	}
	if len(s.Start) > 200 {
		s.Start = ""
	}
	if s.Label != "" && !ValidLabel(s.Label) {
		s.Label = ""
	}
	if s.Name != "" && !ValidName(s.Name, MaxName) {
		s.Name = ""
	}
	if s.Key != "" && !ValidToken(s.Key) {
		s.Key = ""
	}
	return s
}

// SaveSettings writes the settings whole, through a temporary file.
func SaveSettings(dir string, s Settings) error {
	if s.Address != "" {
		a, err := ParseAddress(s.Address)
		if err != nil {
			return err
		}
		s.Address = a
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "room.*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, settingsFile))
}

// Phases of a Remote.
const (
	phHello   = "hello"   // is the room there?
	phStart   = "start"   // ask the switch page to start it
	phOpen    = "open"    // make the table or join it
	phPlay    = "play"    // the table runs: send actions, wait for changes
	phOffline = "offline" // the room did not answer after the retries; the player taps Try again
	phEnded   = "ended"
)

// Backoff after failed requests; after the last one the game waits for a tap.
var backoff = []time.Duration{0, 2 * time.Second, 5 * time.Second, 15 * time.Second, 30 * time.Second, 60 * time.Second}

// startWait: after the switch ran, the room is asked again this often, 10 times at most.
var startWait = 3 * time.Second

// Pacing of held view requests (security review S3), a token bucket. A real room holds a view request
// until the table changes; a broken or hostile room may answer at once, forever. Each answer of a view
// request takes one token; the bucket holds viewBurst tokens and gains one every viewRefill. A request
// waits only while the bucket is empty, for the next token. The first look (since 0) is free: only the
// player's touch or a resume asks for it. A request that the player's own move or leaving the page cancels,
// and a failed one (it has its own back-off), takes no token.
//
// The numbers, from the tests in pace_test.go:
//   - viewRefill 1 s: a quick person moves about once a second or slower, so an honest game at human speed
//     never waits (the other seat moving every 1.2 s for 60 moves: never late). 2 s fails that test: from
//     move 24 on, changes show up to 1.7 s late. Faster play (every 300 ms) shows each change at most
//     1 s late, also after 100 moves, and the wait falls back by itself when play slows. A pen game (a new
//     view every 0.3 to 2 s, 120 in 90 s) shows each within 1 s; with 2 s per token, up to 2 s late.
//   - viewBurst 10: a short fast streak (placing a fleet, the room's own player, a few hits) is never paced.
//   - A room that answers at once gets at most 1 + viewBurst + 60 requests in the first minute, 60 a minute
//     after: the pace of a lively honest game. Each answer causes at most one redraw (none when the screen
//     would show the same), and no save (see keptN).
var (
	viewBurst  = 10
	viewRefill = time.Second
)

// Pacing gives the view requests' burst and refill (for the helper's tests and its log).
func Pacing() (burst int, refill time.Duration) { return viewBurst, viewRefill }

// budget is the token bucket of the view requests. full is the time the bucket is full again; the tokens
// at time t are viewBurst - (full - t) / viewRefill. One time value: no ticker, nothing runs between requests.
type budget struct {
	mu   sync.Mutex // a cancelled job may still read it while the next one starts
	full time.Time
}

// wait is how long a view request at time now waits for a token.
func (b *budget) wait(now time.Time) time.Duration {
	if viewRefill <= 0 {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.full.After(now) {
		return 0 // full (also before the first answer: full is the zero time)
	}
	return max(0, b.full.Sub(now)-time.Duration(viewBurst-1)*viewRefill)
}

// spend takes one token for an answer that came back at now.
func (b *budget) spend(now time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.full.Before(now) {
		b.full = now
	}
	b.full = b.full.Add(viewRefill)
}

// brokenView is the screen's text when the room sends a view the game can not draw.
const brokenView = "This tablet can not show what the game room sent. The game ended: update Games on both tablets and the game room."

// Remote is a linked game as the tablet helper sees it: a kit.Game whose rules run in the room.
// Act queues one action; Think sends it, or holds one request open until the table changes.
// Nothing runs while no game page is open: the helper stops Think when the page closes.
type Remote struct {
	set    Settings
	cl     *Client
	game   string
	check  func(json.RawMessage) error // the game's own check of a view from the room (kit.Def.CheckView)
	pace   budget                      // the view requests' token bucket; only the view job uses it
	seen   atomic.Uint64               // the newest seq of an answer that changed nothing on the screen
	resync bool                        // the room said "out of step": take its action count as it is
	intent string                      // "host" or "join"
	opts   json.RawMessage
	code   string
	tapped bool

	phase   string
	seat    int
	token   string
	n       int // the last action number the room took
	keptN   int // the action number the save holds: it follows n on the seat's own actions, not on a view
	pending json.RawMessage
	leaving bool
	st      *State
	since0  bool // fetch the table at once (after a wake)
	fail    int
	note    string // the room's last refusal of an action
	text    string // why the game ended
}

type startOpts struct {
	Link string          `json:"link"` // "host" or "join"
	Opts json.RawMessage `json:"opts,omitempty"`
	Code string          `json:"code,omitempty"`
}

// Wants tells whether new-game options ask for a linked game ({"link": ...}).
func Wants(opts json.RawMessage) bool {
	var m map[string]json.RawMessage
	if len(opts) > MaxBody || json.Unmarshal(opts, &m) != nil {
		return false
	}
	_, ok := m["link"]
	return ok
}

// Start makes a linked game of def from the new-game options; it does not connect yet (Think does).
func Start(def kit.Def, opts json.RawMessage, set Settings) (*Remote, error) {
	if def.CheckView == nil {
		return nil, kit.Errorf("this game can not be played on two devices")
	}
	var o startOpts
	if err := decode(opts, MaxBody, &o); err != nil {
		return nil, kit.Errorf("bad options for two tablets")
	}
	switch o.Link {
	case "host":
		if len(o.Opts) == 0 {
			o.Opts = json.RawMessage("{}")
		}
		if err := object(o.Opts, MaxOpts); err != nil {
			return nil, kit.Errorf("bad game options")
		}
	case "join":
		if !ValidCode(o.Code) {
			return nil, kit.Errorf("a code has six digits")
		}
	default:
		return nil, kit.Errorf("bad options for two tablets")
	}
	if set.Address == "" {
		return nil, kit.Errorf("set the room address first")
	}
	cl, err := NewClient(set.Address)
	if err != nil {
		return nil, err
	}
	return &Remote{set: set, cl: cl, game: def.ID, check: def.CheckView, intent: o.Link, opts: o.Opts, code: o.Code,
		phase: phHello}, nil
}

type saved struct {
	Link struct {
		V       int    `json:"v"`
		Game    string `json:"game"`
		Address string `json:"address"`
		Seat    int    `json:"seat"`
		Token   string `json:"token"`
		N       int    `json:"n"`
		Intent  string `json:"intent"`
	} `json:"link"`
}

// IsSave tells whether a save file holds a linked game.
func IsSave(data []byte) bool { return Wants(data) }

// Load resumes a linked game of def from its save. The bytes come from a file: hostile.
func Load(data []byte, def kit.Def, set Settings) (*Remote, error) {
	game := def.ID
	if def.CheckView == nil {
		return nil, errors.New("this game can not be played on two devices")
	}
	var s saved
	if err := decode(data, MaxBody, &s); err != nil {
		return nil, err
	}
	l := s.Link
	if l.V != 1 || l.Game != game || l.Seat < 0 || l.Seat >= MaxSeats || l.N < 0 || l.N > MaxActs ||
		(l.Intent != "host" && l.Intent != "join") || (l.Token != "" && !ValidToken(l.Token)) {
		return nil, errors.New("bad save of a game through the room")
	}
	if _, err := ParseAddress(l.Address); err != nil {
		return nil, err
	}
	set.Address = l.Address // the table lives in the room that made it
	cl, err := NewClient(l.Address)
	if err != nil {
		return nil, err
	}
	r := &Remote{set: set, cl: cl, game: game, check: def.CheckView, intent: l.Intent, seat: l.Seat, token: l.Token,
		n: l.N, keptN: l.N, phase: phPlay, since0: true}
	if l.Token == "" {
		r.phase, r.text = phEnded, "This game did not start."
	}
	cl.SetToken(l.Token)
	return r, nil
}

func (r *Remote) Save() ([]byte, error) {
	var s saved
	s.Link.V, s.Link.Game, s.Link.Address, s.Link.Seat, s.Link.Token, s.Link.N, s.Link.Intent =
		1, r.game, r.set.Address, r.seat, r.token, r.keptN, r.intent
	return json.Marshal(s)
}

// Act takes a game action for the room, or a link action: {"link": "retry" | "end" | "wake"}.
func (r *Remote) Act(raw json.RawMessage) error {
	var l struct {
		Link string `json:"link"`
	}
	if Wants(raw) {
		if err := decode(raw, MaxBody, &l); err != nil {
			return kit.Errorf("unknown action")
		}
		switch l.Link {
		case "retry":
			if r.phase == phOffline {
				r.fail = 0
				r.tapped = false // the room may have stopped since the last tap: the switch may start it again
				r.phase = phPlay
				if r.token == "" {
					r.phase = phHello
				}
				r.since0 = true
			}
		case "end":
			if r.phase == phPlay && r.token != "" {
				r.leaving = true
				r.pending = nil
			} else {
				r.phase, r.text = phEnded, "You ended the game."
			}
		case "wake":
			r.since0 = true
		default:
			return kit.Errorf("unknown action")
		}
		return nil
	}
	if r.phase == phOffline {
		return kit.Errorf("the game room does not answer: tap Try again")
	}
	if r.phase != phPlay || r.st == nil || r.st.Ended != "" {
		return kit.Errorf("the game has not started yet")
	}
	if r.pending != nil || r.leaving {
		return kit.Errorf("wait: your last move is still on its way")
	}
	if err := object(raw, MaxOpts); err != nil {
		return kit.Errorf("unknown action")
	}
	r.pending = append(json.RawMessage(nil), raw...)
	r.note = ""
	return nil
}

// Pause closes kept connections when the player leaves the page (the helper calls it).
func (r *Remote) Pause()  { r.cl.CloseIdle() }
func (r *Remote) Resume() {}

func refused(err error) bool {
	var ne *net.OpError
	return errors.As(err, &ne) && (errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, syscall.EHOSTUNREACH) ||
		errors.Is(err, syscall.ENETUNREACH))
}

func roomErr(err error) *RoomError {
	var re *RoomError
	if errors.As(err, &re) {
		return re
	}
	return nil
}

func (r *Remote) failed(err error) {
	r.fail++
	if r.fail >= len(backoff) {
		r.phase = phOffline
	}
	_ = err
}

// clock and sleep are the link's time; tests replace both with a virtual clock (export_test.go).
var clock = time.Now

var sleep = func(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-ctx.Done():
		return false
	}
}

// Think returns the next network step, or nil when the game waits for the player.
func (r *Remote) Think() func(ctx context.Context) func() {
	if r.phase == phEnded || r.phase == phOffline {
		return nil
	}
	if r.st != nil && r.st.Ended != "" {
		return nil
	}
	wait := backoff[min(r.fail, len(backoff)-1)]
	cl, set := r.cl, r.set
	switch r.phase {
	case phHello:
		return func(ctx context.Context) func() {
			if !sleep(ctx, wait) {
				return nil
			}
			c, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()
			_, err := cl.Hello(c)
			if ctx.Err() != nil {
				return nil
			}
			return func() {
				switch {
				case err == nil:
					r.phase, r.fail = phOpen, 0
				case set.Start != "" && !r.tapped && refused(err):
					r.phase = phStart
				default:
					r.failed(err)
				}
			}
		}
	case phStart:
		return func(ctx context.Context) func() {
			c, cancel := context.WithTimeout(ctx, 3*time.Minute)
			defer cancel()
			err := Tap(c, set.Start)
			if err == nil { // the switch ran: the room needs a few seconds to listen
				for k := 0; k < 10; k++ {
					if _, err = cl.Hello(c); err == nil || !sleep(c, startWait) {
						break
					}
				}
			}
			if ctx.Err() != nil {
				return nil
			}
			return func() {
				r.tapped = true
				if err == nil {
					r.phase, r.fail = phOpen, 0
				} else {
					r.phase = phHello
					r.failed(err)
				}
			}
		}
	case phOpen:
		intent, opts, code, game := r.intent, r.opts, r.code, r.game
		return func(ctx context.Context) func() {
			if !sleep(ctx, wait) {
				return nil
			}
			c, cancel := context.WithTimeout(ctx, 15*time.Second)
			defer cancel()
			var t Ticket
			var err error
			if intent == "host" {
				t, err = cl.New(c, game, opts)
			} else {
				t, err = cl.Join(c, code)
			}
			if ctx.Err() != nil {
				return nil
			}
			return func() {
				if re := roomErr(err); re != nil && re.Status < 500 {
					r.phase, r.text = phEnded, re.Text
					return
				}
				if err == nil && t.Game != game {
					r.phase, r.text = phEnded, "This code belongs to another game."
					return
				}
				if err != nil {
					r.failed(err)
					return
				}
				r.token, r.seat, r.phase, r.fail, r.n, r.keptN, r.since0 = t.Token, t.Seat, phPlay, 0, 0, 0, true
			}
		}
	}
	// phPlay
	if r.leaving {
		return func(ctx context.Context) func() {
			c, cancel := context.WithTimeout(ctx, 15*time.Second)
			defer cancel()
			cl.Leave(c)
			if ctx.Err() != nil {
				return nil
			}
			return func() {
				r.leaving, r.phase, r.text = false, phEnded, "You ended the game."
				cl.CloseIdle()
			}
		}
	}
	check := r.check
	if r.pending != nil {
		n, a := r.n+1, r.pending
		return func(ctx context.Context) func() {
			if !sleep(ctx, wait) {
				return nil
			}
			c, cancel := context.WithTimeout(ctx, 20*time.Second)
			defer cancel()
			st, err := cl.Act(c, n, a)
			if ctx.Err() != nil {
				return nil
			}
			var bad error
			if err == nil {
				bad = check(st.View)
			}
			return func() {
				re := roomErr(err)
				switch {
				case bad != nil:
					r.pending, r.phase, r.text = nil, phEnded, brokenView
				case err == nil:
					r.pending, r.n, r.keptN, r.fail = nil, n, n, 0 // the room took action n (a real room answers n)
					r.take(st)
				case re != nil && re.Status == 422: // the rules refused the action
					r.pending, r.n, r.keptN, r.fail, r.note = nil, n, n, 0, re.Text
				case re != nil && re.Status == 409: // out of step: fetch the table and its count
					r.pending, r.since0, r.resync = nil, true, true
				case re != nil && re.Status < 500 && re.Status != http.StatusTooManyRequests:
					r.pending, r.phase, r.text = nil, phEnded, "This game is no longer in the room."
				default:
					r.failed(err) // the same number goes again: the room applies it once
				}
			}
		}
	}
	var since uint64
	if r.st != nil && !r.since0 {
		since = max(r.st.Seq, r.seen.Load())
	}
	old, failNow, pace, seen, n, resync := r.st, r.fail, &r.pace, &r.seen, r.n, r.resync
	return func(ctx context.Context) func() {
		d := wait
		if since != 0 {
			d = max(d, pace.wait(clock()))
		}
		if !sleep(ctx, d) {
			return nil
		}
		c, cancel := context.WithTimeout(ctx, Hold+20*time.Second)
		defer cancel()
		st, err := cl.View(c, since)
		if ctx.Err() != nil {
			return nil // the player's move or leaving the page: no token taken
		}
		if err == nil && since != 0 {
			pace.spend(clock())
		}
		if err == nil && st.N > n+1 && !resync {
			// The seat's count moves only by its own actions, one at a time: a jump is a broken room.
			err = errors.New("the room's action count jumped")
		}
		var bad error
		if err == nil {
			bad = check(st.View)
		}
		if err == nil && bad == nil && old != nil && since != 0 && failNow == 0 && !resync && st.N == n && sameShow(st, *old) {
			// The hold ran out, or the table changed in a way this screen does not show (the other seat's
			// hidden move, a false room that repeats one view): remember its seq, draw nothing, ask again.
			seen.Store(max(seen.Load(), st.Seq))
			return nil
		}
		return func() {
			re := roomErr(err)
			switch {
			case bad != nil:
				r.phase, r.text = phEnded, brokenView
			case err == nil:
				if r.st == nil || resync { // the first look after a resume, or after "out of step"
					r.n, r.keptN = st.N, st.N
				} else if r.n < st.N {
					// An honest room never raises the seat's own count in a view. Take it, so the next action
					// gets a number the room has not seen, but keep it out of the save: else every answer of
					// a false room would rewrite the save file. The first look after a resume takes it again.
					r.n = st.N
				}
				r.fail, r.since0, r.resync = 0, false, false
				r.take(st)
			case re != nil && re.Status < 500 && re.Status != http.StatusTooManyRequests:
				r.phase, r.text = phEnded, "This game is no longer in the room. The room closes tables after 20 minutes without players."
			default:
				r.failed(err)
			}
		}
	}
}

// sameShow tells whether two tables look the same on this screen (View shows these fields, not Thinking).
func sameShow(a, b State) bool {
	return a.Game == b.Game && a.Seat == b.Seat && a.Seats == b.Seats && a.Code == b.Code && a.Ended == b.Ended &&
		same(a.Peers, b.Peers) && bytes.Equal(a.View, b.View)
}

func same(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (r *Remote) take(st State) {
	r.st = &st
	switch st.Ended {
	case EndedLeft:
		r.phase, r.text = phEnded, "The other player ended the game."
	case EndedClosed:
		r.phase, r.text = phEnded, "The room closed this game."
	}
}

// linkView is the "link" part of the view: what the page shows over the board.
type linkView struct {
	State   string   `json:"state"` // connecting, starting, waiting, away, play, offline, ended
	Text    string   `json:"text"`
	Note    string   `json:"note"`
	Code    string   `json:"code"`
	Address string   `json:"address"`
	Seat    int      `json:"seat"`
	Seats   int      `json:"seats"`
	Peers   []string `json:"peers"`
	Role    string   `json:"role"` // host or join
	Pending bool     `json:"pending"`
	Trying  bool     `json:"trying"` // a request failed; the helper tries again
	Start   bool     `json:"start"`  // the helper can start the room itself
}

func (r *Remote) View() any {
	lv := linkView{Note: r.note, Address: r.set.Address, Seat: r.seat, Role: r.intent, Pending: r.pending != nil,
		Trying: r.fail > 0 && r.phase != phOffline && r.phase != phEnded, Start: r.set.Start != "", Peers: []string{}}
	switch r.phase {
	case phHello, phOpen:
		lv.State, lv.Text = "connecting", "Connecting to the game room."
	case phPlay:
		lv.State = "play"
		if r.st == nil { // a seat, but no look at the table yet
			lv.State, lv.Text = "connecting", "Connecting to the game room."
		}
	case phStart:
		lv.State, lv.Text = "starting", "Starting the game room. This takes up to a minute."
	case phOffline:
		lv.State = "offline"
		lv.Text = "The game room does not answer."
		if r.set.Start == "" {
			lv.Text += " Switch it on: the Games card of the switch page."
		}
	case phEnded:
		lv.State, lv.Text = "ended", r.text
	default:
		lv.State = "play"
	}
	out := map[string]json.RawMessage{}
	if st := r.st; st != nil {
		lv.Code, lv.Seats, lv.Peers = st.Code, st.Seats, st.Peers
		if lv.State == "play" {
			for i, p := range st.Peers {
				if i == st.Seat {
					continue
				}
				switch p {
				case PeerWaiting:
					lv.State, lv.Text = "waiting", "Waiting for the second player."
					if st.Seats > 2 {
						lv.Text = "Waiting for more players."
					}
				case PeerAway:
					lv.State, lv.Text = "away", "The other player is gone for now."
				}
			}
		}
		dec := json.NewDecoder(bytes.NewReader(st.View))
		if dec.Decode(&out) != nil {
			out = map[string]json.RawMessage{}
		}
	}
	b, _ := json.Marshal(lv)
	out["link"] = b
	return out
}

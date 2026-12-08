// Package room is the game room: a small web server that holds linked games. Each table is one game with
// one or two seats, up to six for a game of more players (kit.Crowd); each seat sees only its own view
// (kit.Seated) and acts only for itself. The room also
// serves the browser page and can play the other side of a game itself (kit.Thinker).
//
// State lives in memory only. A table ends when a player ends it, after Idle without any player, or after
// MaxAge. Nothing is written to disk. While nobody asks, the room runs no timer and no goroutine besides
// the listener: a held request has one timer, which stops when the request ends.
package room

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	mrand "math/rand/v2"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"gamespaper/kit"
	"gamespaper/kit/cards"
	"gamespaper/link"
)

//go:embed web
var webFiles embed.FS

// Config of a room. Zero values take the defaults below.
type Config struct {
	Games      []kit.Def
	Rules      map[string]string // game id -> rules text
	Hold       time.Duration     // how long a view request waits for a change (link.Hold)
	Idle       time.Duration     // a table without any player for this long ends (20 min)
	MaxAge     time.Duration     // no table lives longer (4 h)
	Away       time.Duration     // a seat that has not asked for this long is away (30 s)
	EndedKeep  time.Duration     // an ended table answers "ended" this long (5 min)
	ThinkLimit time.Duration     // the room's own move takes at most this long (10 s)
	MaxTables  int               // tables in the room, ended ones included (16)
	PerAddr    int               // open tables one address may have made (4); ended ones do not count
	Allow      []netip.Prefix    // if set, only these networks may play (inside the private ranges)
	Deny       []netip.Addr      // these addresses may never play (a router that forwards outside traffic)
	Hosts      []string          // extra names the room answers to (besides addresses and home names)
	// LobbyAllow: only these addresses may use the lobby (/api/lobby/*); empty: every address that may play.
	// The others keep the 6-digit code.
	LobbyAllow   []netip.Addr
	LobbyPerAddr int // lobby places of one address (2)
	Log          *log.Logger
	Now          func() time.Time // tests
}

const (
	maxFails     = 5                // wrong codes from one address before it waits
	failWait     = 30 * time.Second // that wait
	rotateAfter  = 5                // wrong codes in the whole room before every waiting code changes
	maxFailAddrs = 256
	maxConns     = 64
	maxConnsAddr = 16 // connections of one address: one device can not lock the others out
	maxPolls     = 3  // held view requests of one seat (a woken tablet may still have one held from before)
)

type seat struct {
	token   string
	taken   bool
	left    bool
	addr    netip.Addr
	polls   int
	seen    time.Time
	n       int
	lastErr string
	away    bool            // as the other seats were last told
	view    json.RawMessage // the last view it got: a table whose game failed shows it on its end
}

type table struct {
	def      kit.Def
	g        kit.Seated
	seats    []*seat
	code     string
	seq      uint64
	gameSeq  uint64
	changed  chan struct{}
	made     time.Time
	ended    string
	endedAt  time.Time
	thinking bool
	cancel   context.CancelFunc
	// A table the lobby made (lobby.go): the devices on its seats, their names and signs, why it ended, and
	// whether the round is over (so it is counted once).
	lobby  bool
	devs   [2]int
	names  [2]string
	signs  [2]int
	why    string
	over   bool
	opts   json.RawMessage // the options of the question that made it (Again asks with them)
	closed bool            // a kit.Crowd game started: no more seats, the code is gone
	fault  bool            // the game's code failed (a panic): the table ended and its game is not called again
}

type failure struct {
	count int
	until time.Time
}

type ref struct {
	t *table
	s int
}

// Room is the server. Use Handler for tests, Serve for a listener.
type Room struct {
	cfg     Config
	mu      sync.Mutex
	defs    map[string]kit.Def
	tables  map[*table]bool
	tokens  map[string]ref
	codes   map[string]*table
	fails   map[netip.Addr]*failure
	wrong   int
	rnd     *mrand.Rand
	wg      sync.WaitGroup
	static  http.Handler
	closing bool
	lob     *lobby
	stir    chan struct{} // closed when a held request ends: the other held requests look again who turns away
}

func New(cfg Config) *Room {
	def := func(d *time.Duration, v time.Duration) {
		if *d <= 0 {
			*d = v
		}
	}
	def(&cfg.Hold, link.Hold)
	def(&cfg.Idle, 20*time.Minute)
	def(&cfg.MaxAge, 4*time.Hour)
	def(&cfg.Away, 30*time.Second)
	def(&cfg.EndedKeep, 5*time.Minute)
	def(&cfg.ThinkLimit, 10*time.Second)
	if cfg.MaxTables <= 0 {
		cfg.MaxTables = 16
	}
	if cfg.PerAddr <= 0 {
		cfg.PerAddr = 4
	}
	if cfg.LobbyPerAddr <= 0 {
		cfg.LobbyPerAddr = 2
	}
	if cfg.Log == nil {
		cfg.Log = log.New(io.Discard, "", 0)
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	sub, _ := fs.Sub(webFiles, "web")
	r := &Room{cfg: cfg, defs: map[string]kit.Def{}, tables: map[*table]bool{}, tokens: map[string]ref{},
		codes: map[string]*table{}, fails: map[netip.Addr]*failure{}, static: http.FileServerFS(sub), lob: newLobby(),
		stir: make(chan struct{}), rnd: mrand.New(mrand.NewPCG(uint64(time.Now().UnixNano()), randUint()))}
	for _, d := range cfg.Games {
		r.defs[d.ID] = d
	}
	return r
}

func randUint() uint64 {
	var b [8]byte
	rand.Read(b[:])
	var v uint64
	for _, x := range b {
		v = v<<8 | uint64(x)
	}
	return v
}

func token() string {
	var b [16]byte
	rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// newCode returns six random digits that no waiting table uses.
func (r *Room) newCode() string {
	for {
		var b [4]byte
		rand.Read(b[:])
		n := (uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])) % 1_000_000
		c := fmt.Sprintf("%06d", n)
		if r.codes[c] == nil {
			return c
		}
	}
}

// Listen opens a TCP listener without keep-alive probes: a held request to a sleeping tablet sends nothing.
func Listen(addr string) (net.Listener, error) {
	lc := net.ListenConfig{KeepAlive: -1}
	ln, err := lc.Listen(context.Background(), "tcp", addr)
	if err != nil {
		return nil, err
	}
	return &limitListener{Listener: ln, sem: make(chan struct{}, maxConns), per: map[netip.Addr]int{}}, nil
}

// Server is an http.Server with a timeout on every read and write.
func (r *Room) Server() *http.Server {
	return &http.Server{
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      r.cfg.Hold + 30*time.Second,
		IdleTimeout:       30 * time.Second, // a kept connection without a request; a held view is not idle
		MaxHeaderBytes:    4 << 10,
		ErrorLog:          log.New(io.Discard, "", 0),
	}
}

// Close ends every table and waits for the room's own moves to stop.
func (r *Room) Close() {
	r.mu.Lock()
	r.closing = true
	for t := range r.tables {
		t.why = link.WhyClosed
		r.end(t, link.EndedClosed)
	}
	r.lbump() // held lobby requests answer at once
	r.mu.Unlock()
	r.wg.Wait()
}

// limitListener takes at most maxConns connections in all and maxConnsAddr from one address. A connection
// over the limit of its address is closed at once, so the others still get in.
type limitListener struct {
	net.Listener
	sem chan struct{}
	mu  sync.Mutex
	per map[netip.Addr]int
}

func (l *limitListener) Accept() (net.Conn, error) {
	for {
		l.sem <- struct{}{}
		c, err := l.Listener.Accept()
		if err != nil {
			<-l.sem
			return nil, err
		}
		var a netip.Addr
		if ap, err := netip.ParseAddrPort(c.RemoteAddr().String()); err == nil {
			a = ap.Addr().Unmap()
		}
		l.mu.Lock()
		if l.per[a] >= maxConnsAddr {
			l.mu.Unlock()
			c.Close()
			<-l.sem
			continue
		}
		l.per[a]++
		l.mu.Unlock()
		return &limitConn{Conn: c, release: func() {
			l.mu.Lock()
			if l.per[a]--; l.per[a] <= 0 {
				delete(l.per, a)
			}
			l.mu.Unlock()
			<-l.sem
		}}, nil
	}
}

type limitConn struct {
	net.Conn
	once    sync.Once
	release func()
}

func (c *limitConn) Close() error {
	err := c.Conn.Close()
	c.once.Do(c.release)
	return err
}

func reply(w http.ResponseWriter, status int, v any) {
	b, _ := json.Marshal(v)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	w.Write(b)
}

func problem(w http.ResponseWriter, status int, text string) {
	reply(w, status, link.Problem{Error: text})
}

// hostOK refuses a Host header of a foreign name (DNS rebinding): only addresses, single names, home
// suffixes and the configured names pass.
func (r *Room) hostOK(h string) bool {
	if host, _, err := net.SplitHostPort(h); err == nil {
		h = host
	}
	h = strings.ToLower(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSuffix(h, "]"), "["), "."))
	if _, err := netip.ParseAddr(h); err == nil {
		return true
	}
	if h == "" || len(h) > 253 {
		return false
	}
	for _, x := range r.cfg.Hosts {
		if strings.EqualFold(h, x) {
			return true
		}
	}
	for _, c := range h {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '.') {
			return false
		}
	}
	if !strings.Contains(h, ".") {
		return true
	}
	for _, suf := range []string{".lan", ".local", ".home.arpa", ".internal", ".home"} {
		if strings.HasSuffix(h, suf) {
			return true
		}
	}
	return false
}

// allowed applies the Allow and Deny settings; without them every private address may play.
func (r *Room) allowed(a netip.Addr) bool {
	for _, d := range r.cfg.Deny {
		if d.Unmap() == a {
			return false
		}
	}
	if len(r.cfg.Allow) == 0 {
		return true
	}
	for _, p := range r.cfg.Allow {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

// ParseAllow reads a list of networks such as "192.0.2.0/24,fd00::/64" (the flag -allow). Each must lie in
// the private ranges: the setting narrows who may play, it never widens it.
func ParseAllow(s string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for _, x := range strings.Split(s, ",") {
		p, err := netip.ParsePrefix(strings.TrimSpace(x))
		if err != nil {
			return nil, fmt.Errorf("allow: %q is not a network such as 192.0.2.0/24", x)
		}
		p = p.Masked()
		if p.Addr().Is4In6() || p.Bits() < 8 || !link.Private(p.Addr()) {
			return nil, fmt.Errorf("allow: %s is not a home network", p)
		}
		out = append(out, p)
	}
	return out, nil
}

// ParseDeny reads a list of single addresses (the flag -deny).
func ParseDeny(s string) ([]netip.Addr, error) {
	var out []netip.Addr
	for _, x := range strings.Split(s, ",") {
		a, err := netip.ParseAddr(strings.TrimSpace(x))
		if err != nil {
			return nil, fmt.Errorf("%q is not one address", x)
		}
		out = append(out, a.Unmap())
	}
	return out, nil
}

func (r *Room) ServeHTTP(w http.ResponseWriter, q *http.Request) {
	h := w.Header()
	h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; "+
		"connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Frame-Options", "DENY")
	ap, err := netip.ParseAddrPort(q.RemoteAddr)
	if err != nil || !link.Private(ap.Addr()) {
		problem(w, http.StatusForbidden, "Only devices in the home network may play.")
		return
	}
	addr := ap.Addr().Unmap()
	if !r.allowed(addr) {
		problem(w, http.StatusForbidden, "Only devices in the home network may play.")
		return
	}
	if !r.hostOK(q.Host) {
		problem(w, http.StatusMisdirectedRequest, "This room does not answer to that name.")
		return
	}
	path := q.URL.Path
	if !strings.HasPrefix(path, "/api/") {
		if q.Method != http.MethodGet && q.Method != http.MethodHead {
			problem(w, http.StatusMethodNotAllowed, "Not here.")
			return
		}
		if picPath(path) { // a game's picture, for the page beside the game's name
			r.static.ServeHTTP(w, q)
			return
		}
		switch path {
		case "/", "/room.css", "/room.js", "/g/seabattle.js", "/index.html", "/poker.html", "/poker.css", "/g/poker.js":
			h.Set("Cache-Control", "no-cache")
			r.static.ServeHTTP(w, q)
		default:
			problem(w, http.StatusNotFound, "Not here.")
		}
		return
	}
	if q.Method == http.MethodPost {
		// A browser page of another site can not send this: JSON needs a preflight, which the room never allows.
		if ct := q.Header.Get("Content-Type"); ct != "application/json" {
			problem(w, http.StatusUnsupportedMediaType, "Send JSON.")
			return
		}
		if o := q.Header.Get("Origin"); o != "" && o != "http://"+q.Host {
			problem(w, http.StatusForbidden, "Not from here.")
			return
		}
		if s := q.Header.Get("Sec-Fetch-Site"); s != "" && s != "same-origin" && s != "none" {
			problem(w, http.StatusForbidden, "Not from here.")
			return
		}
	}
	var body []byte
	if q.Method == http.MethodPost {
		body, err = io.ReadAll(http.MaxBytesReader(w, q.Body, link.MaxBody))
		if err != nil {
			problem(w, http.StatusRequestEntityTooLarge, "The message is too large.")
			return
		}
	}
	switch {
	case path == "/api/hello" && q.Method == http.MethodGet:
		r.hello(w)
	case path == "/api/rules" && q.Method == http.MethodGet:
		text, ok := r.cfg.Rules[q.URL.Query().Get("game")]
		if !ok {
			problem(w, http.StatusNotFound, "No rules for this game.")
			return
		}
		h.Set("Content-Type", "text/plain; charset=utf-8")
		io.WriteString(w, text)
	case path == "/api/new" && q.Method == http.MethodPost:
		r.newTable(w, addr, body)
	case path == "/api/join" && q.Method == http.MethodPost:
		r.join(w, addr, body)
	case path == "/api/view" && q.Method == http.MethodGet:
		r.view(w, q, addr)
	case path == "/api/act" && q.Method == http.MethodPost:
		r.act(w, q, addr, body)
	case path == "/api/leave" && q.Method == http.MethodPost:
		r.leave(w, q)
	case path == "/api/lobby" || strings.HasPrefix(path, "/api/lobby/"):
		r.lobbyHTTP(w, q, addr, body)
	default:
		problem(w, http.StatusNotFound, "Not here.")
	}
}

func (r *Room) hello(w http.ResponseWriter) {
	r.mu.Lock()
	r.sweep()
	r.mu.Unlock()
	hl := link.Hello{Room: "gamesroom", V: link.Version, Games: []link.GameInfo{}}
	for _, d := range r.cfg.Games {
		hl.Games = append(hl.Games, link.GameInfo{ID: d.ID, Title: d.Title})
	}
	reply(w, http.StatusOK, hl)
}

// sweep ends and drops old tables. It runs on requests: the room keeps no timer of its own.
func (r *Room) sweep() {
	now := r.cfg.Now()
	for t := range r.tables {
		if t.ended != "" {
			if now.Sub(t.endedAt) > r.cfg.EndedKeep {
				r.drop(t)
			}
			continue
		}
		last := t.made
		active := false
		for _, s := range t.seats {
			if s.polls > 0 {
				active = true
			}
			if s.seen.After(last) {
				last = s.seen
			}
		}
		if now.Sub(t.made) > r.cfg.MaxAge {
			t.why = link.WhyAge
			r.end(t, link.EndedClosed)
		} else if !active && now.Sub(last) > r.cfg.Idle {
			t.why = link.WhyIdle
			r.end(t, link.EndedClosed)
		} else if r.markAway(t, now) {
			r.bump(t)
		}
	}
	r.sweepLobby()
}

// markAway notes the seats that turned away since the others were last told. It tells whether one did.
func (r *Room) markAway(t *table, now time.Time) bool {
	changed := false
	for _, s := range t.seats {
		if s.taken && !s.left && !s.away && !r.present(s, now) {
			s.away, changed = true, true
		}
	}
	return changed
}

// seatAwayAt is the soonest moment another seat of t turns away if it asks nothing more (zero: none).
func (r *Room) seatAwayAt(t *table, si int) time.Time {
	var next time.Time
	if t.ended != "" {
		return next
	}
	for i, s := range t.seats {
		if i == si || !s.taken || s.left || s.away || s.polls > 0 {
			continue
		}
		if at := s.seen.Add(r.cfg.Away); next.IsZero() || at.Before(next) {
			next = at
		}
	}
	return next
}

// stirAll wakes the held requests to look again who turns away: a request that held a device or seat present ended.
func (r *Room) stirAll() {
	close(r.stir)
	r.stir = make(chan struct{})
}

// hold waits for a change (changed), the end of the hold or of the request. r.mu is held on entry and on return.
// Meanwhile it wakes at the moment someone else turns away (awayAt) and when a held request elsewhere ends
// (r.stir): the sweep marks the away and bumps, which ends the hold; a wake that found nothing holds on. So a
// tablet that sleeps shows as away on the others within a second of its 30 s, not at the end of their hold.
func (r *Room) hold(q *http.Request, d time.Duration, changed func() chan struct{}, awayAt func() time.Time) {
	end := time.Now().Add(d)
	for {
		ch, stir := changed(), r.stir
		wait, flip := time.Until(end), false
		if at := awayAt(); !at.IsZero() {
			if w := at.Sub(r.cfg.Now()) + minHold; w < wait {
				wait, flip = max(w, minHold), true
			}
		}
		r.mu.Unlock()
		timer := time.NewTimer(max(wait, 0))
		again := false
		select {
		case <-ch:
		case <-stir:
			again = true
		case <-timer.C:
			again = flip
		case <-q.Context().Done():
		}
		timer.Stop()
		r.mu.Lock()
		if !again || r.closing || !time.Now().Before(end) {
			return
		}
		r.sweep()
		select {
		case <-ch: // the sweep marked someone away
			return
		default:
		}
	}
}

func (r *Room) drop(t *table) {
	delete(r.tables, t)
	for _, s := range t.seats {
		if s.token != "" {
			delete(r.tokens, s.token)
		}
	}
	if t.code != "" && r.codes[t.code] == t {
		delete(r.codes, t.code)
	}
}

func (r *Room) end(t *table, why string) {
	if t.ended != "" {
		return
	}
	t.ended, t.endedAt = why, r.cfg.Now()
	if t.cancel != nil {
		t.cancel()
	}
	if t.code != "" {
		delete(r.codes, t.code)
		t.code = ""
	}
	r.bump(t)
	if t.lobby {
		// After a round both tablets hold the lobby's request, not the table's: the other end card hears of
		// the end (Another game) only through the lobby, whose Table is now gone.
		r.lbump()
	}
}

// bump marks a change and wakes every held request of the table.
func (r *Room) bump(t *table) {
	t.seq++
	close(t.changed)
	t.changed = make(chan struct{})
}

// dropEnded drops the oldest ended table, one made by an address of own first: a device that makes and ends
// tables fast pushes out its own, not another player's "ended" answer. It tells whether one went.
func (r *Room) dropEnded(own ...netip.Addr) bool {
	var old, mine *table
	for t := range r.tables {
		if t.ended == "" {
			continue
		}
		if old == nil || t.endedAt.Before(old.endedAt) {
			old = t
		}
		if slices.Contains(own, t.seats[0].addr) && (mine == nil || t.endedAt.Before(mine.endedAt)) {
			mine = t
		}
	}
	if mine != nil {
		old = mine
	}
	if old != nil {
		r.drop(old)
	}
	return old != nil
}

// keepEnded drops the oldest ended tables an address made beyond PerAddr, before it makes another: one device
// holds at most PerAddr open and PerAddr+1 ended tables of the room's MaxTables.
func (r *Room) keepEnded(a netip.Addr) {
	for {
		n := 0
		for t := range r.tables {
			if t.ended != "" && t.seats[0].addr == a {
				n++
			}
		}
		if n <= r.cfg.PerAddr || !r.dropEnded(a) {
			return
		}
	}
}

// madeBy counts the open tables an address made. An ended table does not count: it only answers "ended" to
// its other seat until EndedKeep, keepEnded bounds those of one address, and MaxTables bounds the room with
// the ended ones included (dropEnded: the maker's own oldest ended table goes first when the room is full).
func (r *Room) madeBy(a netip.Addr) int {
	n := 0
	for t := range r.tables {
		if t.ended == "" && t.seats[0].addr == a {
			n++
		}
	}
	return n
}

func (r *Room) newTable(w http.ResponseWriter, addr netip.Addr, body []byte) {
	req, err := link.ParseNew(body)
	if err != nil {
		problem(w, http.StatusBadRequest, "The room did not understand: "+err.Error()+".")
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sweep()
	d, ok := r.defs[req.Game]
	if !ok {
		problem(w, http.StatusNotFound, "This room does not have that game.")
		return
	}
	if r.closing {
		problem(w, http.StatusServiceUnavailable, "The room is full. Try again later.")
		return
	}
	// Only open tables count: an ended table holds a little memory until it goes, and the room's limit
	// (MaxTables, below) bounds those, the oldest ended one making room first.
	if r.madeBy(addr) >= r.cfg.PerAddr {
		problem(w, http.StatusTooManyRequests, "This device has too many open games. End one first.")
		return
	}
	r.keepEnded(addr)
	for len(r.tables) >= r.cfg.MaxTables {
		if !r.dropEnded(addr) {
			problem(w, http.StatusServiceUnavailable, "The room is full. Try again later.")
			return
		}
	}
	sg, seats, _, err := r.start(d, req.Opts)
	if err != nil {
		problem(w, http.StatusBadRequest, "The game did not start: "+err.Error()+".")
		return
	}
	// One seat: the room plays the other side, only through kit.Thinker (on its turn, under ThinkLimit). A game
	// that answers inside its own act (War against the tablet) or one screen for two is not a game of the room.
	_, thinks := sg.(kit.Thinker)
	if seats < 1 || seats > link.MaxSeats || seats == 1 && !thinks {
		problem(w, http.StatusBadRequest, "This game can not be played in the room.")
		return
	}
	now := r.cfg.Now()
	t := &table{def: d, g: sg, made: now, seq: 1, changed: make(chan struct{})} // seq 1: a first view (since 0) never waits
	for i := 0; i < seats; i++ {
		t.seats = append(t.seats, &seat{})
	}
	s0 := t.seats[0]
	s0.token, s0.taken, s0.addr, s0.seen = token(), true, addr, now
	r.tokens[s0.token] = ref{t, 0}
	if len(t.seats) > 1 {
		t.code = r.newCode()
		r.codes[t.code] = t
	}
	r.tables[t] = true
	r.cfg.Log.Printf("table made: %s, %d seats", d.ID, len(t.seats))
	r.think(t)
	reply(w, http.StatusOK, link.Ticket{Seat: 0, Token: s0.token, Game: d.ID, Code: t.code})
}

func (r *Room) join(w http.ResponseWriter, addr netip.Addr, body []byte) {
	req, err := link.ParseJoin(body)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sweep()
	now := r.cfg.Now()
	f := r.fails[addr]
	if f != nil && now.Before(f.until) {
		problem(w, http.StatusTooManyRequests, "Too many wrong codes. Wait half a minute.")
		return
	}
	if err != nil {
		problem(w, http.StatusBadRequest, "A code has six digits.")
		return
	}
	t := r.codes[req.Code]
	if t == nil || t.ended != "" || t.closed {
		if f == nil {
			if len(r.fails) >= maxFailAddrs {
				for a, x := range r.fails {
					if now.After(x.until) {
						delete(r.fails, a)
					}
				}
			}
			if len(r.fails) >= maxFailAddrs {
				problem(w, http.StatusTooManyRequests, "Too many wrong codes. Wait half a minute.")
				return
			}
			f = &failure{}
			r.fails[addr] = f
		}
		f.count++
		if f.count >= maxFails {
			f.count, f.until = 0, now.Add(failWait)
		}
		r.wrong++
		if r.wrong >= rotateAfter {
			r.rotate()
		}
		problem(w, http.StatusNotFound, "No game has this code. Check the code on the other screen.")
		return
	}
	free := -1
	for i, s := range t.seats {
		if !s.taken {
			free = i
			break
		}
	}
	if free < 0 {
		problem(w, http.StatusConflict, "This game has all its players.")
		return
	}
	delete(r.fails, addr)
	s := t.seats[free]
	s.token, s.taken, s.addr, s.seen = token(), true, addr, now
	r.tokens[s.token] = ref{t, free}
	full := true
	for _, x := range t.seats {
		full = full && x.taken
	}
	if full {
		delete(r.codes, t.code)
		t.code = ""
	}
	r.bump(t)
	r.cfg.Log.Printf("seat %d joined: %s", free, t.def.ID)
	reply(w, http.StatusOK, link.Ticket{Seat: free, Token: s.token, Game: t.def.ID})
}

// rotate gives every waiting table a new code, so guessing has to start again.
func (r *Room) rotate() {
	r.wrong = 0
	for c, t := range r.codes {
		delete(r.codes, c)
		t.code = ""
	}
	for t := range r.tables {
		if t.ended == "" && !t.closed && len(t.seats) > 1 {
			open := false
			for _, s := range t.seats {
				open = open || !s.taken
			}
			if open {
				t.code = r.newCode()
				r.codes[t.code] = t
				r.bump(t)
			}
		}
	}
	r.cfg.Log.Printf("codes changed after %d wrong codes", rotateAfter)
}

// seatOf finds the seat of a request's token. The caller holds the lock.
func (r *Room) seatOf(q *http.Request) (*table, int, bool) {
	a := q.Header.Get("Authorization")
	tok, ok := strings.CutPrefix(a, "Bearer ")
	if !ok || !link.ValidToken(tok) {
		return nil, 0, false
	}
	x, ok := r.tokens[tok]
	if !ok {
		return nil, 0, false
	}
	return x.t, x.s, true
}

func (r *Room) present(s *seat, now time.Time) bool {
	return s.polls > 0 || now.Sub(s.seen) < r.cfg.Away
}

func (r *Room) state(t *table, si int) link.State {
	now := r.cfg.Now()
	st := link.State{Seq: t.seq, Game: t.def.ID, Seat: si, Seats: len(t.seats), Ended: t.ended, N: t.seats[si].n,
		Thinking: t.thinking, Peers: make([]string, len(t.seats))}
	if si == 0 {
		st.Code = t.code
	}
	for i, s := range t.seats {
		switch {
		case s.left:
			st.Peers[i] = link.PeerLeft
		case !s.taken && t.closed:
			st.Peers[i] = link.PeerLeft // a game of more players started without this seat
		case !s.taken:
			st.Peers[i] = link.PeerWaiting
		case i == si || r.present(s, now):
			st.Peers[i] = link.PeerHere
		default:
			st.Peers[i] = link.PeerAway
		}
	}
	s := t.seats[si]
	if !t.fault {
		r.guard(t, "view", func() {
			if v, err := json.Marshal(t.g.ViewFor(si)); err == nil {
				s.view = v
			}
		})
	}
	if s.view == nil {
		s.view = json.RawMessage("{}")
	}
	st.View, st.Ended, st.Seq = s.view, t.ended, t.seq // a fault in the view above ends the table
	r.lobbyState(t, si, &st)
	return st
}

// touch notes that a seat asked; a seat that was away and is back wakes the other seats.
func (r *Room) touch(t *table, s *seat) {
	now := r.cfg.Now()
	back := !r.present(s, now) || s.away
	s.seen, s.away = now, false
	if back && t.ended == "" {
		r.bump(t)
	}
}

func (r *Room) view(w http.ResponseWriter, q *http.Request, addr netip.Addr) {
	since, err := strconv.ParseUint(q.URL.Query().Get("since"), 10, 53)
	if q.URL.Query().Get("since") == "" {
		since, err = 0, nil
	}
	if err != nil || len(q.URL.RawQuery) > 40 {
		problem(w, http.StatusBadRequest, "Bad request.")
		return
	}
	// The lock ends by defer, whatever happens under it; the answer is written after it.
	st, code, text := func() (link.State, int, string) {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.sweep()
		t, si, ok := r.seatOf(q)
		if !ok {
			return link.State{}, http.StatusGone, "This game is no longer in the room."
		}
		s := t.seats[si]
		r.touch(t, s)
		r.seatSeen(t, si, true)
		r.nudge(t, si)
		if t.seq > since || t.ended != "" || since > t.seq {
			return r.state(t, si), 0, ""
		}
		if s.polls >= maxPolls {
			return link.State{}, http.StatusTooManyRequests, "Too many open requests from this seat."
		}
		s.polls++
		r.hold(q, r.seatHold(t, si), func() chan struct{} { return t.changed }, func() time.Time {
			at := r.seatAwayAt(t, si)
			if l := r.lobbyAwayAt(t, si); !l.IsZero() && (at.IsZero() || l.Before(at)) {
				at = l
			}
			return at
		})
		s.polls--
		r.stirAll()
		s.seen = r.cfg.Now()
		r.seatSeen(t, si, false)
		r.sweep() // a question that ran out ends this hold: the state says so
		r.nudge(t, si)
		return r.state(t, si), 0, ""
	}()
	if code != 0 {
		problem(w, code, text)
		return
	}
	reply(w, http.StatusOK, st)
}

func (r *Room) act(w http.ResponseWriter, q *http.Request, addr netip.Addr, body []byte) {
	req, err := link.ParseAct(body)
	if err != nil {
		problem(w, http.StatusBadRequest, "The room did not understand: "+err.Error()+".")
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sweep()
	t, si, ok := r.seatOf(q)
	if !ok {
		problem(w, http.StatusGone, "This game is no longer in the room.")
		return
	}
	s := t.seats[si]
	r.touch(t, s)
	r.seatSeen(t, si, false)
	r.nudge(t, si)
	if t.ended != "" {
		problem(w, http.StatusGone, "This game has ended.")
		return
	}
	switch {
	case req.N == s.n && s.lastErr != "":
		problem(w, http.StatusUnprocessableEntity, s.lastErr)
		return
	case req.N == s.n:
		reply(w, http.StatusOK, r.state(t, si)) // a resend of an action the room took
		return
	case req.N != s.n+1:
		problem(w, http.StatusConflict, "Out of step: the screen fetches the game again.")
		return
	}
	s.n = req.N
	if t.lobby && t.over {
		// The round has its result: both tablets left the table's request for the lobby's, so a move here
		// would reach only one of them. The next round comes from the lobby (Again), on a new table.
		s.lastErr = "This round is over: Again asks for the next one."
		problem(w, http.StatusUnprocessableEntity, s.lastErr)
		return
	}
	var aerr error
	if !r.guard(t, "act", func() { aerr = t.g.ActFor(si, req.Act) }) {
		reply(w, http.StatusOK, r.state(t, si)) // the game failed: the table ended, the state says so
		return
	}
	if aerr != nil {
		s.lastErr = clip(aerr.Error(), 200)
		problem(w, http.StatusUnprocessableEntity, s.lastErr)
		return
	}
	s.lastErr = ""
	r.changed(t)
	reply(w, http.StatusOK, r.state(t, si))
}

// changed follows an action on the game: the room's own move restarts, every held view wakes, and a game of
// more players that started closes its code. The caller holds the lock.
func (r *Room) changed(t *table) {
	if t.cancel != nil {
		t.cancel()
	}
	t.thinking, t.cancel = false, nil
	t.gameSeq++
	if c, ok := t.g.(kit.Crowd); ok && !t.closed && !r.ask1(t, "open", c.Open) {
		t.closed = true
		if t.code != "" {
			delete(r.codes, t.code)
			t.code = ""
		}
	}
	r.bump(t)
	r.tally(t)
	r.think(t)
}

// nudge lets a game of more players (kit.Crowd) act for seats whose device is gone. It runs only on a
// request of seat si: the room keeps no timer for it. The caller holds the lock.
func (r *Room) nudge(t *table, si int) {
	c, ok := t.g.(kit.Crowd)
	if !ok || t.ended != "" {
		return
	}
	now := r.cfg.Now()
	acted := false
	ok = r.guard(t, "absent", func() {
		// Each call acts once at most; a few rounds let a run of absent seats pass. The bound keeps it finite.
		for range 4 * len(t.seats) {
			moved := false
			for i, s := range t.seats {
				if i == si || !s.taken {
					continue
				}
				away := now.Sub(s.seen)
				switch {
				case s.left:
					away = kit.Gone
				case s.polls > 0:
					continue
				}
				if c.Absent(i, away) {
					moved = true
				}
			}
			if !moved {
				break
			}
			acted = true
		}
	})
	if ok && acted {
		r.changed(t)
	}
}

func clip(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

func (r *Room) leave(w http.ResponseWriter, q *http.Request) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, si, ok := r.seatOf(q)
	if !ok {
		problem(w, http.StatusGone, "This game is no longer in the room.")
		return
	}
	if c, ok := t.g.(kit.Crowd); ok && si != 0 && t.ended == "" {
		// A game of more players goes on without this seat: the game plays it as gone (it folds).
		s := t.seats[si]
		s.left = true
		delete(r.tokens, s.token)
		if r.guard(t, "absent", func() { c.Absent(si, kit.Gone) }) {
			r.changed(t)
		}
		r.cfg.Log.Printf("seat %d left: %s", si, t.def.ID)
		reply(w, http.StatusOK, r.state(t, si))
		return
	}
	t.seats[si].left = true
	if t.ended == "" {
		t.why = link.WhyLeft
		if t.over {
			t.why = link.WhyAnother
		}
	}
	r.end(t, link.EndedLeft)
	r.cfg.Log.Printf("table ended by seat %d: %s", si, t.def.ID)
	st := r.state(t, si)
	gone := true
	for _, s := range t.seats {
		gone = gone && (!s.taken || s.left)
	}
	if gone { // nobody is left to tell that it ended
		r.drop(t)
	}
	reply(w, http.StatusOK, st)
}

// think runs the room's own move, if the game has one to make. The caller holds the lock.
func (r *Room) think(t *table) {
	th, ok := t.g.(kit.Thinker)
	if !ok || t.thinking || t.ended != "" || r.closing {
		return
	}
	var job func(context.Context) func()
	if !r.guard(t, "think", func() { job = th.Think() }) || job == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), r.cfg.ThinkLimit)
	t.thinking, t.cancel = true, cancel
	gs := t.gameSeq
	r.wg.Add(1)
	go func() {
		defer r.wg.Done()
		defer cancel()
		var apply func()
		failed := false
		func() {
			defer func() {
				if recover() != nil {
					failed = true
				}
			}()
			apply = job(ctx)
		}()
		r.mu.Lock()
		defer r.mu.Unlock()
		if failed {
			r.fault(t, "think")
			return
		}
		if t.gameSeq != gs || t.ended != "" {
			return
		}
		t.thinking, t.cancel = false, nil
		if apply == nil || ctx.Err() != nil {
			r.bump(t) // the move ran out of time: the table shows it waits; the next action tries again
			return
		}
		if !r.guard(t, "think", apply) {
			return
		}
		t.gameSeq++
		r.bump(t)
		r.tally(t)
		r.think(t)
	}()
}

// errNotSeated: a game that can not be played on its own seats (kit.Seated).
var errNotSeated = errors.New("this game can not be played in the room")

// errFault: the game's code failed while it started.
var errFault = errors.New("the game failed")

// start makes a game of d with opts: its New, Seats and FirstSeat (0 without kit.Starter). These are the
// game's own code: a panic there makes no table and comes back as errFault; the log names the game only.
func (r *Room) start(d kit.Def, opts json.RawMessage) (sg kit.Seated, seats, first int, err error) {
	defer func() {
		if recover() != nil {
			r.cfg.Log.Printf("game failed in new: %s", d.ID)
			sg, seats, first, err = nil, 0, 0, errFault
		}
	}()
	// Every deal in the room comes from ChaCha8 seeded from crypto/rand: a player who sees some cards, dice or
	// words can not work out the hidden ones from them, as with a PCG's output.
	g, err := d.New(opts, cards.Secure())
	if err != nil {
		return nil, 0, 0, err
	}
	sg, ok := g.(kit.Seated)
	if !ok {
		return nil, 0, 0, errNotSeated
	}
	if s, ok := g.(kit.Starter); ok {
		first = s.FirstSeat()
	}
	return sg, sg.Seats(), first, nil
}

// guard runs fn, a call into the game of table t (where names it for the log). A panic there ends that table
// only: the room answers on, the other tables play on. It tells whether fn returned. The caller holds the lock.
func (r *Room) guard(t *table, where string, fn func()) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
			r.fault(t, where)
		}
	}()
	fn()
	return true
}

// ask1 asks the game of t a yes or no (fn) under guard; a failed game says false.
func (r *Room) ask1(t *table, where string, fn func() bool) bool {
	yes := false
	r.guard(t, where, func() { yes = fn() })
	return yes
}

// fault ends table t after its game failed. The log names the game and the call, never the panic's value: it
// may hold a player's text. Each seat's last view stays; the game is not called again. The caller holds the lock.
func (r *Room) fault(t *table, where string) {
	if !t.fault {
		t.fault = true
		r.cfg.Log.Printf("game failed in %s: %s; its table ends", where, t.def.ID)
	}
	t.thinking = false
	r.end(t, link.EndedClosed)
}

// picPath tells whether path names a game's picture, /pics/<id>.svg (an id of games.list: lowercase letters and
// digits, starting with a letter). Only these and the page's own files are served.
func picPath(path string) bool {
	id, ok := strings.CutPrefix(path, "/pics/")
	if id, ok = strings.CutSuffix(id, ".svg"); !ok || id == "" || len(id) > 24 || id[0] < 'a' || id[0] > 'z' {
		return false
	}
	for _, c := range id {
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') {
			return false
		}
	}
	return true
}

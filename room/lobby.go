package room

// The lobby (link/lobby.go): devices enter with a name and the install's key, see each other, and ask for a
// game. A "yes" makes a table like /api/new and /api/join together; both devices then play it as before.
// Like the tables it lives in memory only and runs no timer: a held lobby request has one timer, which stops
// when the request ends, and sweepLobby ages everything when a request comes.

import (
	"encoding/json"
	"net/http"
	"net/netip"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"gamespaper/kit"
	"gamespaper/link"
)

const (
	askWait      = 60 * time.Second // a question waits this long after the asked device's request took it
	askMax       = 3 * time.Minute  // and never longer than this after it was asked (the asked tablet sleeps)
	maxAskRate   = 10               // questions of one device per minute
	maxLobbyPoll = 3                // held lobby requests of one device
	maxKeys      = 64               // keys (and their ids) the room remembers while it runs
	minHold      = 10 * time.Millisecond
	enterKeyGap  = 5 * time.Second // a device in the lobby enters again at most this often
	enterAddrGap = 2 * time.Second // and one address enters at most this often
	maxEnterAddr = 256             // addresses whose last enter the room remembers
)

type device struct {
	id      int
	key     string
	token   string
	name    string
	sign    int
	addr    netip.Addr
	proto   int
	games   []string // the games the device and the room both have
	polls   int
	seen    time.Time // the start or end of its last request, the table's included
	asks    []time.Time
	asked   *ask // its last question
	table   *table
	seat    int
	viewed  bool      // its seat at table has had a view request: the ticket is no longer repeated
	away    bool      // as the lobby last showed it
	entered time.Time // its last enter
}

type ask struct {
	id       int
	from, to *device
	game     string
	opts     json.RawMessage
	first    string // me, you or chance, from the asker
	state    string
	made     time.Time
	shown    time.Time // when the asked device first got it; zero until then
	fromName string    // kept for the asker's own view after the asked one left
}

type pair struct {
	lo, hi int // device ids, lo < hi
	game   string
}

type lobby struct {
	devs    map[int]*device
	tokens  map[string]*device
	keys    map[string]int // key -> id, so a device that comes back gets its id (and its rounds) again
	keyAge  []string       // keys in the order they came, to forget the oldest past maxKeys
	asks    map[int]*ask   // open questions and each device's last one
	nextID  int
	nextAsk int
	seq     uint64
	changed chan struct{}
	wins    map[pair]*[2]int         // rounds won this evening: [0] by lo, [1] by hi
	starter map[pair]int             // who started the pair's last game
	enters  map[netip.Addr]time.Time // each address's last enter (enterAddrGap)
}

func newLobby() *lobby {
	return &lobby{devs: map[int]*device{}, tokens: map[string]*device{}, keys: map[string]int{}, asks: map[int]*ask{},
		seq: 1, changed: make(chan struct{}), wins: map[pair]*[2]int{}, starter: map[pair]int{},
		enters: map[netip.Addr]time.Time{}}
}

func pairOf(a, b int, game string) pair {
	if a > b {
		a, b = b, a
	}
	return pair{a, b, game}
}

// lobbyOK: the lobby answers only the addresses of -lobby-allow (all allowed addresses when it is empty).
func (r *Room) lobbyOK(a netip.Addr) bool {
	if len(r.cfg.LobbyAllow) == 0 {
		return true
	}
	for _, x := range r.cfg.LobbyAllow {
		if x.Unmap() == a {
			return true
		}
	}
	return false
}

// lbump marks a change of the lobby. It wakes every held lobby request and every running table the lobby made,
// whose requests carry the lobby too.
func (r *Room) lbump() {
	l := r.lob
	l.seq++
	close(l.changed)
	l.changed = make(chan struct{})
	for t := range r.tables {
		if t.lobby && t.ended == "" {
			r.bump(t)
		}
	}
}

// running is the device's table while it runs.
func (r *Room) running(d *device) *table {
	if t := d.table; t != nil && t.ended == "" && r.tables[t] {
		return t
	}
	return nil
}

// partner is the other device at d's running table, or nil.
func (r *Room) partner(d *device) *device {
	t := r.running(d)
	if t == nil {
		return nil
	}
	return r.lob.devs[t.devs[1-d.seat]]
}

func (r *Room) here(d *device, now time.Time) bool {
	if d.polls > 0 || now.Sub(d.seen) < r.cfg.Away {
		return true
	}
	if t := r.running(d); t != nil {
		return t.seats[d.seat].polls > 0
	}
	return false
}

func (a *ask) expires() time.Time {
	end := a.made.Add(askMax)
	if !a.shown.IsZero() && a.shown.Add(askWait).Before(end) {
		end = a.shown.Add(askWait)
	}
	return end
}

// sweepLobby ages the lobby: questions run out, devices away for Idle go. The caller holds the lock.
func (r *Room) sweepLobby() {
	l := r.lob
	now := r.cfg.Now()
	changed := false
	for _, a := range l.asks {
		if a.state == link.AskOpen && !now.Before(a.expires()) {
			a.state = link.AskLate
			changed = true
		}
	}
	for _, d := range l.devs {
		if !r.here(d, now) && now.Sub(d.seen) > r.cfg.Idle {
			r.removeDev(d)
			changed = true
		} else if h := r.here(d, now); h == d.away { // turned away, or is back: the others see it now
			d.away, changed = !h, true
		}
	}
	if changed {
		r.lbump()
	}
}

// alive notes a request of d. A device that was shown away and is back wakes the lobby.
func (r *Room) alive(d *device) {
	d.seen = r.cfg.Now()
	if d.away {
		d.away = false
		r.lbump()
	}
}

// devAwayAt is the soonest moment a device other than d turns away if it asks nothing more (zero: none).
func (r *Room) devAwayAt(d *device) time.Time {
	var next time.Time
	for _, x := range r.lob.devs {
		if x == d || x.away || x.polls > 0 {
			continue
		}
		if t := r.running(x); t != nil && t.seats[x.seat].polls > 0 {
			continue
		}
		if at := x.seen.Add(r.cfg.Away); next.IsZero() || at.Before(next) {
			next = at
		}
	}
	return next
}

// lobbyAwayAt is devAwayAt for the device of a lobby table's seat (zero for other tables).
func (r *Room) lobbyAwayAt(t *table, si int) time.Time {
	if t.lobby {
		if d := r.lob.devs[t.devs[si]]; d != nil && d.table == t {
			return r.devAwayAt(d)
		}
	}
	return time.Time{}
}

// removeDev takes a device out of the lobby. Its questions end; its table runs on (it is a table like any).
func (r *Room) removeDev(d *device) {
	l := r.lob
	delete(l.devs, d.id)
	delete(l.tokens, d.token)
	for id, a := range l.asks {
		switch {
		case a.from == d:
			delete(l.asks, id)
		case a.to == d && a.state == link.AskOpen:
			a.state = link.AskGone
		}
	}
}

// lobbyFor is d's look at the lobby. Questions to d count as shown from now (their 60 s start).
func (r *Room) lobbyFor(d *device) link.Lobby {
	l := r.lob
	now := r.cfg.Now()
	lb := link.Lobby{Seq: l.seq, Me: d.id, People: []link.Person{}, Asks: []link.Ask{}}
	mate := r.partner(d)
	ids := make([]int, 0, len(l.devs))
	for id := range l.devs {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	for _, id := range ids {
		x := l.devs[id]
		st := link.PersonHere
		switch {
		case !r.here(x, now):
			st = link.PersonAway
		case x != d && r.running(x) != nil && x != mate:
			st = link.PersonPlaying
		}
		// Only the games d has too: d needs no others, and a tablet of 0.6.0 takes no list longer than its own 32.
		games := []string{}
		for _, g := range x.games {
			if x == d || has(d.games, g) {
				games = append(games, g)
			}
		}
		lb.People = append(lb.People, link.Person{ID: x.id, Name: x.name, Sign: x.sign, State: st, Proto: x.proto,
			Games: games})
	}
	if a := d.asked; a != nil && l.asks[a.id] == a {
		lb.Asked = &link.Ask{ID: a.id, From: d.id, To: a.to.id, Game: a.game, First: a.first, State: a.state, Opts: a.opts}
	}
	open := []*ask{}
	for _, a := range l.asks {
		if a.to == d && a.state == link.AskOpen {
			open = append(open, a)
		}
	}
	sort.Slice(open, func(i, j int) bool { return open[i].id < open[j].id })
	for _, a := range open {
		if a.shown.IsZero() {
			a.shown = now
		}
		lb.Asks = append(lb.Asks, link.Ask{ID: a.id, From: a.from.id, To: d.id, Game: a.game, First: a.first,
			State: a.state, Opts: a.opts})
	}
	if t := r.running(d); t != nil {
		tb := &link.Table{Game: t.def.ID, Seat: d.seat, With: t.devs[1-d.seat], Names: t.names[:], Signs: t.signs[:],
			Wins: []int{0, 0}, Opts: t.opts}
		if !d.viewed {
			tb.Ticket = &link.Ticket{Seat: d.seat, Token: t.seats[d.seat].token, Game: t.def.ID}
		}
		if w := l.wins[pairOf(t.devs[0], t.devs[1], t.def.ID)]; w != nil {
			for s := range 2 {
				if t.devs[s] < t.devs[1-s] {
					tb.Wins[s] = w[0]
				} else {
					tb.Wins[s] = w[1]
				}
			}
		}
		lb.Table = tb
	}
	return lb
}

// nextExpiry is the soonest end of a question that concerns d (zero: none).
func (r *Room) nextExpiry(d *device) time.Time {
	var next time.Time
	for _, a := range r.lob.asks {
		if a.state == link.AskOpen && (a.from == d || a.to == d) {
			if e := a.expires(); next.IsZero() || e.Before(next) {
				next = e
			}
		}
	}
	return next
}

// holdFor: a held request ends at the next expiry of a question it concerns, never later than the hold.
func (r *Room) holdFor(d *device) time.Duration {
	h := r.cfg.Hold
	if e := r.nextExpiry(d); !e.IsZero() {
		if w := e.Sub(r.cfg.Now()) + minHold; w < h {
			h = max(w, minHold)
		}
	}
	return h
}

// devOf finds the device of a request's lobby token. The caller holds the lock.
func (r *Room) devOf(q *http.Request) *device {
	tok, ok := strings.CutPrefix(q.Header.Get("Authorization"), "Bearer ")
	if !ok || !link.ValidToken(tok) {
		return nil
	}
	return r.lob.tokens[tok]
}

func (r *Room) lobbyHTTP(w http.ResponseWriter, q *http.Request, addr netip.Addr, body []byte) {
	if !r.lobbyOK(addr) {
		problem(w, http.StatusForbidden, "This device may play only with a code.")
		return
	}
	path, m := q.URL.Path, q.Method
	switch {
	case path == "/api/lobby" && m == http.MethodGet:
		r.lobbyView(w, q)
	case path == "/api/lobby/enter" && m == http.MethodPost:
		r.enter(w, addr, body)
	case path == "/api/lobby/ask" && m == http.MethodPost:
		r.ask(w, q, body)
	case path == "/api/lobby/answer" && m == http.MethodPost:
		r.answer(w, q, body)
	case path == "/api/lobby/takeback" && m == http.MethodPost:
		r.takeBack(w, q, body)
	case path == "/api/lobby/leave" && m == http.MethodPost:
		r.mu.Lock()
		defer r.mu.Unlock()
		if d := r.devOf(q); d != nil {
			r.removeDev(d)
			r.lbump()
			r.cfg.Log.Printf("lobby: device %d left", d.id)
		}
		reply(w, http.StatusOK, struct{}{})
	default:
		problem(w, http.StatusNotFound, "Not here.")
	}
}

const goneText = "This tablet is no longer in the game room. Tap Connect."

func (r *Room) enter(w http.ResponseWriter, addr netip.Addr, body []byte) {
	req, err := link.ParseEnter(body)
	if err != nil {
		problem(w, http.StatusBadRequest, "The room did not understand: "+err.Error()+".")
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sweep()
	if r.closing {
		problem(w, http.StatusServiceUnavailable, "The game room stops.")
		return
	}
	l := r.lob
	now := r.cfg.Now()
	id, known := l.keys[req.Key]
	d := l.devs[id]
	// The pace of enters: an enter wakes the lobby's held requests when it changes what they show, and a
	// device has no reason to enter often (once per start, or after the room forgot it).
	if d != nil && now.Sub(d.entered) < enterKeyGap {
		problem(w, http.StatusTooManyRequests, "This tablet entered a moment ago. Wait a few seconds.")
		return
	}
	if at, ok := l.enters[addr]; ok && now.Sub(at) < enterAddrGap {
		problem(w, http.StatusTooManyRequests, "This device entered a moment ago. Wait a few seconds.")
		return
	}
	if _, ok := l.enters[addr]; !ok && len(l.enters) >= maxEnterAddr {
		for a, at := range l.enters {
			if now.Sub(at) >= enterAddrGap {
				delete(l.enters, a)
			}
		}
		if len(l.enters) >= maxEnterAddr {
			problem(w, http.StatusTooManyRequests, "Too many devices enter. Wait a few seconds.")
			return
		}
	}
	if !known || d == nil {
		if len(l.devs) >= link.MaxLobby {
			problem(w, http.StatusTooManyRequests, "The game room is full: 8 devices are in it.")
			return
		}
	}
	perAddr := 0
	for _, x := range l.devs {
		if x.addr == addr && x != d {
			perAddr++
		}
	}
	if perAddr >= r.cfg.LobbyPerAddr {
		problem(w, http.StatusTooManyRequests, "This device is in the game room already.")
		return
	}
	l.enters[addr] = now
	// What the others see of d before this enter: the lobby wakes only when it changes.
	changed := d == nil
	var wasName string
	var wasGames []string
	wasProto, wasHere := 0, false
	if d != nil {
		wasName, wasGames, wasProto, wasHere = d.name, slices.Clone(d.games), d.proto, !d.away && r.here(d, now)
	}
	if d == nil {
		if !known {
			l.nextID++
			id = l.nextID
			l.keys[req.Key] = id
			l.keyAge = append(l.keyAge, req.Key)
			for len(l.keyAge) > maxKeys {
				old := l.keyAge[0]
				l.keyAge = l.keyAge[1:]
				if l.devs[l.keys[old]] == nil {
					r.forget(l.keys[old])
					delete(l.keys, old)
				} else {
					l.keyAge = append(l.keyAge, old) // in the lobby now: keep it, forget the next one
				}
			}
		}
		d = &device{id: id, key: req.Key, sign: -1}
		l.devs[id] = d
	} else { // the same install again: it takes over its place, and its old token dies
		delete(l.tokens, d.token)
	}
	d.token, d.addr, d.proto, d.seen, d.entered = token(), addr, req.Proto, now, now
	l.tokens[d.token] = d
	d.games = d.games[:0]
	for _, g := range req.Games {
		if _, ok := r.defs[g]; ok {
			d.games = append(d.games, g)
		}
	}
	d.name = r.freeName(req.Name, d)
	if d.sign < 0 {
		used := map[int]bool{}
		for _, x := range l.devs {
			used[x.sign] = true
		}
		for d.sign = 0; used[d.sign]; d.sign++ {
		}
	}
	if t := d.table; t != nil && r.tables[t] {
		t.names[d.seat] = d.name
	}
	d.away = false // it is here: it entered now
	if changed || wasName != d.name || !wasHere || wasProto != d.proto || !slices.Equal(wasGames, d.games) {
		r.lbump()
	}
	r.cfg.Log.Printf("lobby: device %d entered (%d in the lobby)", d.id, len(l.devs))
	reply(w, http.StatusOK, link.Entry{Token: d.token, Lobby: r.lobbyFor(d)})
}

// forget drops the evening of a device id whose key the room forgets: its pairs' rounds and who started.
func (r *Room) forget(id int) {
	for p := range r.lob.wins {
		if p.lo == id || p.hi == id {
			delete(r.lob.wins, p)
		}
	}
	for p := range r.lob.starter {
		if p.lo == id || p.hi == id {
			delete(r.lob.starter, p)
		}
	}
}

// freeName is name, or "name 2", "name 3" ... when another device has it.
func (r *Room) freeName(name string, d *device) string {
	taken := func(n string) bool {
		for _, x := range r.lob.devs {
			if x != d && strings.EqualFold(x.name, n) {
				return true
			}
		}
		return false
	}
	if !taken(name) {
		return name
	}
	for k := 2; ; k++ {
		n := name + " " + strconv.Itoa(k)
		if !taken(n) {
			return n
		}
	}
}

func (r *Room) lobbyView(w http.ResponseWriter, q *http.Request) {
	since, err := strconv.ParseUint(q.URL.Query().Get("since"), 10, 53)
	if q.URL.Query().Get("since") == "" {
		since, err = 0, nil
	}
	if err != nil || len(q.URL.RawQuery) > 40 {
		problem(w, http.StatusBadRequest, "Bad request.")
		return
	}
	r.mu.Lock()
	r.sweep()
	d := r.devOf(q)
	if d == nil {
		r.mu.Unlock()
		problem(w, http.StatusGone, goneText)
		return
	}
	r.alive(d)
	l := r.lob
	if l.seq > since || since > l.seq || r.closing {
		lb := r.lobbyFor(d)
		r.mu.Unlock()
		reply(w, http.StatusOK, lb)
		return
	}
	if d.polls >= maxLobbyPoll {
		r.mu.Unlock()
		problem(w, http.StatusTooManyRequests, "Too many open requests from this device.")
		return
	}
	d.polls++
	r.hold(q, r.holdFor(d), func() chan struct{} { return l.changed }, func() time.Time { return r.devAwayAt(d) })
	d.polls--
	d.seen = r.cfg.Now()
	r.stirAll()
	r.sweep()
	if r.lob.tokens[d.token] != d {
		r.mu.Unlock()
		problem(w, http.StatusGone, goneText)
		return
	}
	lb := r.lobbyFor(d)
	r.mu.Unlock()
	reply(w, http.StatusOK, lb)
}

func (r *Room) ask(w http.ResponseWriter, q *http.Request, body []byte) {
	req, err := link.ParseAsk(body)
	if err != nil {
		problem(w, http.StatusBadRequest, "The room did not understand: "+err.Error()+".")
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sweep()
	d := r.devOf(q)
	if d == nil {
		problem(w, http.StatusGone, goneText)
		return
	}
	l := r.lob
	now := r.cfg.Now()
	r.alive(d)
	kept := d.asks[:0]
	for _, t := range d.asks {
		if now.Sub(t) < time.Minute {
			kept = append(kept, t)
		}
	}
	d.asks = kept
	if len(d.asks) >= maxAskRate {
		problem(w, http.StatusTooManyRequests, "Too many questions. Wait a minute.")
		return
	}
	if d.asked != nil && d.asked.state == link.AskOpen {
		problem(w, http.StatusTooManyRequests, "Take back your question first.")
		return
	}
	to := l.devs[req.To]
	switch {
	case to == d:
		problem(w, http.StatusBadRequest, "A device can not ask itself.")
		return
	case to == nil:
		problem(w, http.StatusGone, "That player left the game room.")
		return
	case d.proto < link.LobbyProto: // the room runs the games of its own version: an older tablet can not show them
		problem(w, http.StatusConflict, link.TabletOlder)
		return
	case d.proto > link.LobbyProto:
		problem(w, http.StatusConflict, link.RoomOlder)
		return
	case to.proto < d.proto:
		problem(w, http.StatusConflict, link.OtherOlder)
		return
	case to.proto != d.proto:
		problem(w, http.StatusConflict, "The two tablets have different versions of Games. Update both to play together.")
		return
	}
	def, ok := r.defs[req.Game]
	if !ok || !has(d.games, req.Game) || !has(to.games, req.Game) {
		problem(w, http.StatusConflict, to.name+"'s tablet does not have this game.")
		return
	}
	if p := r.partner(d); r.running(d) != nil && p != to {
		problem(w, http.StatusConflict, "End your game first.")
		return
	}
	if p := r.partner(to); r.running(to) != nil && p != d {
		problem(w, http.StatusConflict, to.name+" is playing.")
		return
	}
	// The game's own check of the options runs now, so a "yes" can not fail on them.
	if _, seats, _, err := r.start(def, req.Opts); err != nil && err != errNotSeated {
		problem(w, http.StatusBadRequest, "The game did not start: "+err.Error()+".")
		return
	} else if seats != 2 {
		problem(w, http.StatusBadRequest, "This game is not for two tablets.")
		return
	}
	d.asks = append(d.asks, now)
	first := req.First
	if first == link.FirstTurn {
		first = link.FirstChance
		switch l.starter[pairOf(d.id, to.id, req.Game)] {
		case d.id:
			first = link.FirstYou
		case to.id:
			first = link.FirstMe
		}
	}
	// Two people asking each other for the same game: that is a yes for both. The earlier question decides.
	if e := to.asked; e != nil && e.state == link.AskOpen && e.to == d && e.game == req.Game {
		if !r.yes(w, e) {
			return
		}
		r.lbump()
		reply(w, http.StatusOK, r.lobbyFor(d))
		return
	}
	if old := d.asked; old != nil {
		delete(l.asks, old.id)
	}
	l.nextAsk++
	a := &ask{id: l.nextAsk, from: d, to: to, game: req.Game, opts: append(json.RawMessage(nil), req.Opts...),
		first: first, state: link.AskOpen, made: now}
	l.asks[a.id] = a
	d.asked = a
	r.lbump()
	r.cfg.Log.Printf("lobby: device %d asks device %d: %s", d.id, to.id, req.Game)
	reply(w, http.StatusOK, r.lobbyFor(d))
}

func has(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func (r *Room) answer(w http.ResponseWriter, q *http.Request, body []byte) {
	req, err := link.ParseAnswer(body)
	if err != nil {
		problem(w, http.StatusBadRequest, "The room did not understand: "+err.Error()+".")
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sweep()
	d := r.devOf(q)
	if d == nil {
		problem(w, http.StatusGone, goneText)
		return
	}
	r.alive(d)
	a := r.lob.asks[req.Ask]
	if a == nil || a.to != d {
		// The asker asked again or left: this question is gone.
		problem(w, http.StatusGone, "The question is no longer open.")
		return
	}
	who := a.from.name
	switch a.state {
	case link.AskYes:
		if !req.Yes {
			problem(w, http.StatusConflict, "The game has started.")
			return
		}
		reply(w, http.StatusOK, r.lobbyFor(d)) // a repeated yes: the same ticket
		return
	case link.AskBack:
		problem(w, http.StatusGone, who+" took it back.")
		return
	case link.AskLate:
		problem(w, http.StatusGone, "The question ran out.")
		return
	case link.AskNo:
		if req.Yes {
			problem(w, http.StatusGone, "The question was answered.")
			return
		}
		reply(w, http.StatusOK, r.lobbyFor(d))
		return
	case link.AskGone:
		problem(w, http.StatusGone, who+" left.")
		return
	}
	if r.lob.devs[a.from.id] != a.from {
		problem(w, http.StatusGone, who+" left.")
		return
	}
	if !req.Yes {
		a.state = link.AskNo
		r.lbump()
		reply(w, http.StatusOK, r.lobbyFor(d))
		return
	}
	if !r.yes(w, a) {
		return
	}
	r.lbump()
	reply(w, http.StatusOK, r.lobbyFor(d))
}

// yes makes the table of question a and seats both devices. On a refusal it writes the problem and says false.
// The caller holds the lock and bumps the lobby.
func (r *Room) yes(w http.ResponseWriter, a *ask) bool {
	from, to := a.from, a.to
	if p := r.partner(from); r.running(from) != nil && p != to {
		problem(w, http.StatusConflict, from.name+" is playing.")
		return false
	}
	if p := r.partner(to); r.running(to) != nil && p != from {
		problem(w, http.StatusConflict, "End your game first.")
		return false
	}
	d := r.defs[a.game]
	sg, seats, first, err := r.start(d, a.opts)
	if err != nil && err != errNotSeated {
		problem(w, http.StatusBadRequest, "The game did not start: "+err.Error()+".")
		return false
	}
	if seats != 2 {
		problem(w, http.StatusBadRequest, "This game is not for two tablets.")
		return false
	}
	// Their game before this one ends: Again (or another game) replaces it.
	if t := r.running(from); t != nil {
		t.why = link.WhyAgain
		r.end(t, link.EndedClosed)
	}
	r.keepEnded(from.addr)
	r.keepEnded(to.addr)
	for len(r.tables) >= r.cfg.MaxTables {
		if !r.dropEnded(from.addr, to.addr) {
			problem(w, http.StatusServiceUnavailable, "The room is full. Try again later.")
			return false
		}
	}
	starter := from
	switch a.first {
	case link.FirstYou:
		starter = to
	case link.FirstChance:
		if r.rnd.IntN(2) == 1 {
			starter = to
		}
	}
	fs := 0
	if first == 1 {
		fs = 1
	}
	now := r.cfg.Now()
	t := &table{def: d, g: sg, made: now, seq: 1, changed: make(chan struct{}), lobby: true, opts: a.opts}
	for si := range 2 {
		x := starter
		if si != fs {
			x = from
			if starter == from {
				x = to
			}
		}
		s := &seat{token: token(), taken: true, addr: x.addr, seen: now}
		t.seats = append(t.seats, s)
		t.devs[si], t.names[si], t.signs[si] = x.id, x.name, x.sign
		r.tokens[s.token] = ref{t, si}
		x.table, x.seat, x.viewed = t, si, false
	}
	r.tables[t] = true
	if len(r.lob.starter) >= maxKeys*4 {
		r.lob.starter = map[pair]int{} // a bound, as for wins
	}
	r.lob.starter[pairOf(from.id, to.id, d.ID)] = starter.id
	a.state = link.AskYes
	r.cfg.Log.Printf("table made by the lobby: %s", d.ID)
	r.think(t)
	return true
}

func (r *Room) takeBack(w http.ResponseWriter, q *http.Request, body []byte) {
	req, err := link.ParseTakeBack(body)
	if err != nil {
		problem(w, http.StatusBadRequest, "The room did not understand: "+err.Error()+".")
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sweep()
	d := r.devOf(q)
	if d == nil {
		problem(w, http.StatusGone, goneText)
		return
	}
	r.alive(d)
	a := r.lob.asks[req.Ask]
	if a == nil || a.from != d {
		problem(w, http.StatusGone, "The question is no longer open.")
		return
	}
	switch a.state {
	case link.AskYes:
		problem(w, http.StatusConflict, a.to.name+" said yes. The game starts.")
		return
	case link.AskOpen:
		a.state = link.AskBack
		r.lbump()
	}
	reply(w, http.StatusOK, r.lobbyFor(d))
}

// tally counts a round of a lobby table once, when it turns over. The caller holds the lock.
func (r *Room) tally(t *table) {
	if !t.lobby {
		return
	}
	e, ok := t.g.(kit.Ender)
	if !ok || t.fault {
		return
	}
	var over bool
	winner := -1
	if !r.guard(t, "outcome", func() { over, winner = e.Outcome() }) {
		return
	}
	if over && !t.over && winner >= 0 && winner < 2 {
		p := pairOf(t.devs[0], t.devs[1], t.def.ID)
		w := r.lob.wins[p]
		if w == nil {
			if len(r.lob.wins) >= maxKeys*4 {
				r.lob.wins = map[pair]*[2]int{} // a bound, far above one evening
			}
			w = &[2]int{}
			r.lob.wins[p] = w
		}
		if t.devs[winner] == p.lo {
			w[0]++
		} else {
			w[1]++
		}
		r.lbump()
	}
	t.over = over
}

// lobbyState adds the lobby to a lobby table's state. The caller holds the lock.
func (r *Room) lobbyState(t *table, si int, st *link.State) {
	if !t.lobby {
		return
	}
	st.Why, st.Over = t.why, t.over
	// The device may sit at a newer table already (Again): this last answer of the old one brings its ticket.
	if d := r.lob.devs[t.devs[si]]; d != nil {
		lb := r.lobbyFor(d)
		st.Lobby = &lb
	}
}

// seatSeen notes a lobby table's request as its device's sign of life; the first view ends the ticket's repeat.
func (r *Room) seatSeen(t *table, si int, viewed bool) {
	if !t.lobby {
		return
	}
	if d := r.lob.devs[t.devs[si]]; d != nil && d.table == t && d.seat == si {
		r.alive(d)
		if viewed {
			d.viewed = true
		}
	}
}

// seatHold is the hold of a lobby table's view request: it ends at the next expiry of a question for its device.
func (r *Room) seatHold(t *table, si int) time.Duration {
	if t.lobby {
		if d := r.lob.devs[t.devs[si]]; d != nil && d.table == t {
			return r.holdFor(d)
		}
	}
	return r.cfg.Hold
}

package link

// The tablet's side of playing together (docs/play-together.md): the lobby calls of a Client, the Hall (the
// lobby job: who is here, questions, the seat tickets a "yes" brings), and Paired (a table the lobby made, with
// the names, signs and rounds of the two people at it).
//
// Energy: the Hall makes requests only between Connect and Leave, one at a time, and none while it rests (the
// helper lets it rest while a running together game is on screen: that game's own request carries the lobby).
// Every text from the room passes ParseLobby before anything uses it.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"gamespaper/kit"
)

// ---- Lobby calls ----

func (c *Client) lobby(ctx context.Context, method, path string, body any) (Lobby, error) {
	var l Lobby
	err := c.do(ctx, method, path, body, func(b []byte) (err error) { l, err = ParseLobby(b); return })
	return l, err
}

// Enter takes this device's place in the lobby; the client keeps the lobby token.
func (c *Client) Enter(ctx context.Context, q EnterReq) (Entry, error) {
	var e Entry
	err := c.do(ctx, http.MethodPost, "/api/lobby/enter", q, func(b []byte) (err error) { e, err = ParseEntry(b); return })
	if err == nil {
		c.token = e.Token
	}
	return e, err
}

// Lobby returns the lobby as soon as it is newer than since, or after the room's hold time.
func (c *Client) Lobby(ctx context.Context, since uint64) (Lobby, error) {
	return c.lobby(ctx, http.MethodGet, "/api/lobby?since="+strconv.FormatUint(since, 10), nil)
}

func (c *Client) Ask(ctx context.Context, q AskReq) (Lobby, error) {
	return c.lobby(ctx, http.MethodPost, "/api/lobby/ask", q)
}

func (c *Client) Answer(ctx context.Context, q AnswerReq) (Lobby, error) {
	return c.lobby(ctx, http.MethodPost, "/api/lobby/answer", q)
}

func (c *Client) TakeBack(ctx context.Context, q TakeBackReq) (Lobby, error) {
	return c.lobby(ctx, http.MethodPost, "/api/lobby/takeback", q)
}

// LeaveLobby gives up this device's place.
func (c *Client) LeaveLobby(ctx context.Context) error {
	return c.do(ctx, http.MethodPost, "/api/lobby/leave", struct{}{}, func([]byte) error { return nil })
}

// ---- Settings ----

// MaxLabel: runes of the room's label ("the game room").
const MaxLabel = 30

// DefaultLabel is the room's name in texts when install.sh --room-label set none.
const DefaultLabel = "the game room"

// ValidLabel: 1 to MaxLabel runes of letters, digits, spaces and . ' - ; no control or format characters.
func ValidLabel(s string) bool {
	if s == "" || len(s) > 4*MaxLabel || utf8.RuneCountInString(s) > MaxLabel || strings.TrimSpace(s) != s {
		return false
	}
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune(" .'-", r) {
			return false
		}
	}
	return true
}

// NewKey makes the install's device key (128 random bits).
func NewKey() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand does not fail on Linux
	}
	return hex.EncodeToString(b)
}

// ---- The hall: the lobby job ----

// Hall phases.
const (
	hOff     = "off"
	hHello   = "hello"
	hStart   = "start"
	hEnter   = "enter"
	hOn      = "on"
	hOffline = "offline"
)

type hallOp struct {
	kind   string // ask, answer, takeback
	ask    AskReq
	answer AnswerReq
	back   TakeBackReq
	of     *Ask // answer: the question it answers (a late yes can ask back)
}

// Hall is the lobby job of one tablet. The helper owns it under its lock, as it owns a game: Think gives the
// next network step, Connect, Leave and the questions change what it does next.
type Hall struct {
	set    Settings
	games  []string // the games this tablet plays on two tablets
	cl     *Client
	phase  string
	tapped bool
	fail   int
	pace   budget // the held lobby requests: the same token bucket as a table's view requests (remote.go)
	since0 bool
	lb     *Lobby
	ops    []hallOp
	want   *AskReq // Two tablets chosen before anyone else was here: ask the first who comes (To 0)
	note   string  // the room's last word on a question of this tablet ("Ben took it back.")
	taken  map[string]bool
	last   int // the id of the last partner (C4: the default in "With")
	answer map[int]string
	late   *Ask // a yes that came after the question ran out: [Ask Ben] asks back with the same game
	Rest   bool // the helper sets it: a running together game is on screen
}

// NewHall makes the lobby job; it runs nothing until Connect.
func NewHall(set Settings, games []string) *Hall {
	return &Hall{set: set, games: games, phase: hOff, taken: map[string]bool{}, answer: map[int]string{}}
}

// SetSettings takes new settings (a new name or address); a change of either needs a new Connect.
func (h *Hall) SetSettings(s Settings) { h.set = s }

func (h *Hall) Settings() Settings { return h.set }

// On tells whether the hall is connected or connecting (a held request may run).
func (h *Hall) On() bool { return h.phase != hOff && h.phase != hOffline }

// Connect starts the lobby job: wake the room, enter with this tablet's name and key.
func (h *Hall) Connect() error {
	if h.set.Address == "" {
		return kit.Errorf("set the game room's address first (Settings)")
	}
	if h.set.Name == "" {
		return kit.Errorf("give this tablet a name first (Settings)")
	}
	if !ValidToken(h.set.Key) {
		return kit.Errorf("this tablet has no device key")
	}
	if h.phase != hOff && h.phase != hOffline {
		return nil
	}
	cl, err := NewClient(h.set.Address)
	if err != nil {
		return err
	}
	h.cl, h.phase, h.fail, h.tapped, h.lb, h.ops, h.note, h.since0 = cl, hHello, 0, false, nil, nil, "", true
	return nil
}

// Retry: after "offline", the tap on Try again.
func (h *Hall) Retry() {
	if h.phase == hOffline {
		h.phase, h.fail, h.tapped, h.since0 = hHello, 0, false, true
	}
}

// Wake: the tablet woke up (or the screen asked): the next lobby request asks with since=0 at once.
func (h *Hall) Wake() {
	h.since0, h.fail = true, 0
	if h.cl != nil {
		h.cl.CloseIdle()
	}
}

// Leave ends the lobby job. It returns the request that tells the room (nil if none is due); the helper runs it
// with a one-second limit, so leaving never waits on a room that is gone.
func (h *Hall) Leave() func() {
	cl, on := h.cl, h.phase == hOn
	h.phase, h.lb, h.ops, h.want, h.note, h.since0, h.cl, h.late = hOff, nil, nil, nil, "", false, nil, nil
	h.taken = map[string]bool{}
	if cl == nil {
		return nil
	}
	return func() {
		if on {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			cl.LeaveLobby(ctx)
			cancel()
		}
		cl.CloseIdle()
	}
}

// Ask queues a question to one device (To > 0), or waits for the first device that comes (To 0).
func (h *Hall) Ask(q AskReq) error {
	if !ValidGame(q.Game) || (!validFirst(q.First) && q.First != FirstTurn) {
		return kit.Errorf("bad question")
	}
	if len(q.Opts) == 0 {
		q.Opts = json.RawMessage("{}")
	}
	if err := object(q.Opts, MaxOpts); err != nil {
		return kit.Errorf("bad options")
	}
	h.note, h.late = "", nil
	if q.To == 0 {
		h.want = &q
		h.wanted()
		return nil
	}
	if h.phase != hOn {
		return kit.Errorf("connect first")
	}
	h.want = nil
	h.ops = append(h.ops, hallOp{kind: "ask", ask: q})
	return nil
}

// Answer queues the answer to a question to this tablet.
func (h *Hall) Answer(id int, yes bool) error {
	if h.phase != hOn || id < 1 {
		return kit.Errorf("connect first")
	}
	var of *Ask
	if h.lb != nil {
		for _, a := range h.lb.Asks {
			if a.ID == id {
				c := a
				of = &c
			}
		}
	}
	h.note, h.late = "", nil
	h.ops = append(h.ops, hallOp{kind: "answer", answer: AnswerReq{Ask: id, Yes: yes}, of: of})
	return nil
}

// AskBack: the tap on [Ask Ben] after a yes came too late. The same game and options; the same person starts.
func (h *Hall) AskBack() error {
	a := h.late
	if a == nil {
		return kit.Errorf("the question ran out")
	}
	first := a.First
	switch first { // First is seen from the asker: the roles turn round
	case FirstMe:
		first = FirstYou
	case FirstYou:
		first = FirstMe
	case FirstTurn:
		first = FirstChance
	}
	h.late = nil
	return h.Ask(AskReq{To: a.From, Game: a.Game, Opts: a.Opts, First: first})
}

// TakeBack withdraws this tablet's open question (and a waiting "ask the first who comes").
func (h *Hall) TakeBack() {
	h.want = nil
	ops := h.ops[:0]
	for _, o := range h.ops { // a question not sent yet goes too
		if o.kind != "ask" {
			ops = append(ops, o)
		}
	}
	h.ops = ops
	if h.lb != nil && h.lb.Asked != nil && h.lb.Asked.State == AskOpen && h.phase == hOn {
		h.ops = append(h.ops, hallOp{kind: "takeback", back: TakeBackReq{Ask: h.lb.Asked.ID}})
	}
}

// Pending tells whether a tap (ask, answer, take back) waits to be sent: the held request then gives way.
func (h *Hall) Pending() bool { return h.phase == hOn && len(h.ops) > 0 }

// Asking tells whether this tablet waits for an answer for game (or for someone to come).
func (h *Hall) Asking(game string) bool {
	if h.want != nil && h.want.Game == game {
		return true
	}
	for _, o := range h.ops {
		if o.kind == "ask" && o.ask.Game == game {
			return true
		}
	}
	return h.lb != nil && h.lb.Asked != nil && h.lb.Asked.State == AskOpen && h.lb.Asked.Game == game
}

// Lobby is the hall's last look at the lobby (nil before the first).
func (h *Hall) Lobby() *Lobby { return h.lb }

// Take reads the lobby that a together game's own request brought (the table's State.Lobby).
func (h *Hall) Take(l *Lobby) {
	if l == nil || h.phase != hOn || (h.lb != nil && l.Seq < h.lb.Seq) {
		return
	}
	h.take(*l)
}

func (h *Hall) take(l Lobby) {
	h.lb = &l
	if t := l.Table; t != nil {
		h.last = t.With
	}
	if a := l.Asked; a != nil && a.State != AskOpen && a.State != AskYes {
		h.note = h.askNote(a)
	}
	h.wanted()
}

// wanted asks the first device that can play the wanted game, the last partner first.
func (h *Hall) wanted() {
	if h.want == nil || h.lb == nil || h.phase != hOn || len(h.ops) > 0 ||
		(h.lb.Asked != nil && h.lb.Asked.State == AskOpen) || h.lb.Table != nil {
		return
	}
	best := 0
	for _, p := range h.lb.People {
		if p.ID == h.lb.Me || p.State != PersonHere || p.Proto != LobbyProto || !has(p.Games, h.want.Game) {
			continue
		}
		if best == 0 || p.ID == h.last {
			best = p.ID
		}
	}
	if best != 0 {
		q := *h.want
		q.To, h.want = best, nil
		h.ops = append(h.ops, hallOp{kind: "ask", ask: q})
	}
}

func has(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

func (h *Hall) name(id int) string {
	if h.lb != nil {
		for _, p := range h.lb.People {
			if p.ID == id {
				return p.Name
			}
		}
	}
	if n, ok := h.answer[id]; ok {
		return n
	}
	return "The other tablet"
}

func (h *Hall) askNote(a *Ask) string {
	n := h.name(a.To)
	switch a.State {
	case AskNo:
		return n + " says: not now."
	case AskLate:
		return "The question ran out."
	case AskGone:
		return n + " left."
	}
	return ""
}

// Ticket gives a seat that a "yes" brought and that this tablet has not taken yet.
func (h *Hall) Ticket() *Table {
	if h.lb == nil || h.lb.Table == nil || h.lb.Table.Ticket == nil || h.taken[h.lb.Table.Ticket.Token] {
		return nil
	}
	t := *h.lb.Table
	h.taken[t.Ticket.Token] = true
	h.want = nil
	return &t
}

// Think returns the next network step, or nil while nothing is due. held tells whether the step is the held
// lobby request (the helper stops only that one when the hall must rest).
func (h *Hall) Think() (job func(ctx context.Context) func(), held bool) {
	wait := backoff[min(h.fail, len(backoff)-1)]
	cl, set := h.cl, h.set
	switch h.phase {
	case hOff, hOffline:
		return nil, false
	case hHello:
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
					h.phase, h.fail = hEnter, 0
				case set.Start != "" && !h.tapped && refused(err):
					h.phase = hStart
				default:
					h.failed()
				}
			}
		}, false
	case hStart:
		return func(ctx context.Context) func() {
			c, cancel := context.WithTimeout(ctx, 3*time.Minute)
			defer cancel()
			err := Tap(c, set.Start)
			if err == nil {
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
				h.tapped = true
				if err == nil {
					h.phase, h.fail = hEnter, 0
				} else {
					h.phase = hHello
					h.failed()
				}
			}
		}, false
	case hEnter:
		q := EnterReq{Name: set.Name, Key: set.Key, Proto: LobbyProto, Games: append([]string{}, h.games...)}
		return func(ctx context.Context) func() {
			if !sleep(ctx, wait) {
				return nil
			}
			c, cancel := context.WithTimeout(ctx, 15*time.Second)
			defer cancel()
			e, err := cl.Enter(c, q)
			if ctx.Err() != nil {
				return nil
			}
			return func() {
				if re := roomErr(err); re != nil && re.Status < 500 && re.Status != http.StatusTooManyRequests {
					h.phase, h.note, h.cl = hOff, re.Text, nil
					cl.CloseIdle()
					return
				}
				if err != nil {
					h.failed()
					return
				}
				h.phase, h.fail, h.since0 = hOn, 0, false
				h.take(e.Lobby)
			}
		}, false
	}
	// hOn
	if len(h.ops) > 0 {
		op := h.ops[0]
		return func(ctx context.Context) func() {
			c, cancel := context.WithTimeout(ctx, 15*time.Second)
			defer cancel()
			var l Lobby
			var err error
			switch op.kind {
			case "ask":
				l, err = cl.Ask(c, op.ask)
			case "answer":
				l, err = cl.Answer(c, op.answer)
			default:
				l, err = cl.TakeBack(c, op.back)
			}
			if ctx.Err() != nil {
				return nil
			}
			return func() {
				re := roomErr(err)
				switch {
				case err == nil:
					h.ops, h.fail = h.ops[1:], 0
					if op.kind == "ask" && l.Asked != nil {
						h.answer[l.Asked.To] = h.name(l.Asked.To)
					}
					h.take(l)
				case re != nil && re.Status == http.StatusGone && strings.Contains(re.Text, "no longer in the game room"):
					h.ops, h.phase = nil, hEnter // the room forgot this tablet (it restarted): the key takes the place back
				case re != nil && re.Status < 500:
					h.ops, h.fail = h.ops[1:], 0
					h.note, h.since0 = re.Text, true
					if op.kind == "answer" && op.answer.Yes && op.of != nil && re.Status == http.StatusGone &&
						re.Text == "The question ran out." {
						h.late = op.of
					}
					if op.kind == "ask" && op.ask.To != 0 && re.Status == http.StatusTooManyRequests {
						h.note = "Wait a minute before the next question."
					}
				default:
					h.failed() // the same op goes again: answer is idempotent, a repeated ask or take back is refused
				}
			}
		}, false
	}
	if h.Rest {
		return nil, false
	}
	var since uint64
	if h.lb != nil && !h.since0 {
		since = h.lb.Seq
	}
	old, failNow, pace := h.lb, h.fail, &h.pace
	return func(ctx context.Context) func() {
		d := wait
		if since != 0 { // the first look (since 0) is free, as for a table
			d = max(d, pace.wait(clock()))
		}
		if !sleep(ctx, d) {
			return nil
		}
		c, cancel := context.WithTimeout(ctx, Hold+20*time.Second)
		defer cancel()
		l, err := cl.Lobby(c, since)
		if ctx.Err() != nil {
			return nil // a tap, Leave or the table took over: no token taken
		}
		if err == nil && since != 0 {
			pace.spend(clock())
		}
		if err == nil && old != nil && since != 0 && l.Seq == old.Seq && failNow == 0 && sameLobby(&l, old) {
			return nil // the hold ran out with nothing new
		}
		return func() {
			re := roomErr(err)
			switch {
			case err == nil:
				h.fail, h.since0 = 0, false
				h.take(l)
			case re != nil && re.Status == http.StatusGone:
				h.phase, h.ops = hEnter, nil
			case re != nil && re.Status < 500 && re.Status != http.StatusTooManyRequests:
				h.phase, h.note, h.cl = hOff, re.Text, nil
				cl.CloseIdle()
			default:
				h.failed()
			}
		}
	}, true
}

// sameLobby: nothing a person sees changed (who is away changes without a new seq).
func sameLobby(a, b *Lobby) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}

func (h *Hall) failed() {
	h.fail++
	if h.fail >= len(backoff) {
		h.phase = hOffline
		if h.cl != nil {
			h.cl.CloseIdle()
		}
	}
}

// ---- What the screen gets (message 161) ----

type HallPerson struct {
	ID    int      `json:"id"`
	Name  string   `json:"name"`
	Sign  int      `json:"sign"`
	State string   `json:"state"`
	Me    bool     `json:"me"`
	Games []string `json:"games"` // games both this tablet and that one have
	Old   string   `json:"old"`   // why no question is possible: the versions differ
}

type HallAsk struct {
	ID    int    `json:"id"`
	With  int    `json:"with"`
	Name  string `json:"name"`
	Game  string `json:"game"`
	Text  string `json:"text"` // "Ben starts."
	State string `json:"state,omitempty"`
}

type HallView struct {
	State  string       `json:"state"` // noroom, off, connecting, starting, on, offline
	Text   string       `json:"text"`
	Label  string       `json:"label"`
	Name   string       `json:"name"`
	People []HallPerson `json:"people"`
	Asked  *HallAsk     `json:"asked"` // this tablet's open question
	Want   string       `json:"want"`  // a game waiting for someone to come
	Asks   []HallAsk    `json:"asks"`  // questions to this tablet
	Late   *HallAsk     `json:"late"`  // a yes came too late: the card offers [Ask Ben]
	Note   string       `json:"note"`
	Last   int          `json:"last"`  // the last partner's id
	Games  []string     `json:"games"` // games this tablet plays on two tablets
	Trying bool         `json:"trying"`
}

func upper(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[n:]
}

func firstText(first, asker, other string, mine bool) string {
	switch first {
	case FirstMe:
		if mine {
			return "You start."
		}
		return asker + " starts."
	case FirstYou:
		if mine {
			return other + " starts."
		}
		return "You start."
	}
	return "Chance decides who starts."
}

// View is the screen's whole picture of the lobby.
func (h *Hall) View() HallView {
	label := h.set.Label
	if label == "" {
		label = DefaultLabel
	}
	v := HallView{State: h.phase, Label: label, Name: h.set.Name, People: []HallPerson{}, Asks: []HallAsk{}, Note: h.note,
		Last: h.last, Games: append([]string{}, h.games...), Trying: h.fail > 0 && h.phase != hOffline}
	switch h.phase {
	case hOff:
		if h.set.Address == "" {
			v.State = "noroom"
		}
	case hHello, hEnter:
		v.State, v.Text = "connecting", "Connecting to "+label+" …"
	case hStart:
		v.State, v.Text = "starting", "Starting "+label+" …"
	case hOffline:
		v.Text = upper(label) + " does not answer."
	}
	if h.want != nil {
		v.Want = h.want.Game
	}
	if a := h.late; a != nil && h.phase == hOn {
		n := h.name(a.From)
		v.Late = &HallAsk{ID: a.ID, With: a.From, Name: n, Game: a.Game, Text: "The question ran out."}
	}
	if h.phase != hOn || h.lb == nil {
		return v
	}
	l := h.lb
	for _, p := range l.People {
		hp := HallPerson{ID: p.ID, Name: p.Name, Sign: p.Sign, State: p.State, Me: p.ID == l.Me, Games: []string{}}
		for _, g := range p.Games {
			if has(h.games, g) {
				hp.Games = append(hp.Games, g)
			}
		}
		if !hp.Me {
			switch {
			case p.Proto < LobbyProto:
				hp.Old = p.Name + "'s Games is an older version. Update it to play together."
			case p.Proto > LobbyProto:
				hp.Old = "Games on this tablet is an older version. Update it to play together."
			}
		}
		v.People = append(v.People, hp)
	}
	if a := l.Asked; a != nil && a.State == AskOpen {
		n := h.name(a.To)
		v.Asked = &HallAsk{ID: a.ID, With: a.To, Name: n, Game: a.Game, Text: firstText(a.First, h.set.Name, n, true),
			State: a.State}
	}
	for _, a := range l.Asks {
		n := h.name(a.From)
		v.Asks = append(v.Asks, HallAsk{ID: a.ID, With: a.From, Name: n, Game: a.Game, Text: firstText(a.First, n, "", false)})
	}
	return v
}

// ---- Paired: a table the lobby made ----

// Paired is a together game: a Remote at a lobby table, with the names, signs and rounds of the two people.
type Paired struct {
	*Remote
	tb   Table
	gone bool // the lobby shows that this over table no longer runs: its request fetches the end once
}

type pairedSave struct {
	V     int             `json:"v"`
	With  int             `json:"with"`
	Names []string        `json:"names"`
	Signs []int           `json:"signs"`
	Wins  []int           `json:"wins"`
	Opts  json.RawMessage `json:"opts,omitempty"`
}

func (s *pairedSave) check() error {
	t := Table{Seat: 0, Game: "x", With: s.With, Names: s.Names, Signs: s.Signs, Wins: s.Wins, Opts: s.Opts}
	l := Lobby{Me: MaxID, People: []Person{{ID: MaxID, Name: "x", State: PersonHere, Proto: 1, Games: []string{}}}, Asks: []Ask{},
		Table: &t}
	if s.V != 1 || s.With == MaxID {
		return errors.New("bad together save")
	}
	return l.check()
}

// Seat makes a together game from the seat ticket that a lobby answer brought.
func Seat(def kit.Def, set Settings, t Table) (*Paired, error) {
	if def.CheckView == nil || def.ID != t.Game || t.Ticket == nil {
		return nil, kit.Errorf("this game can not be played on two tablets")
	}
	cl, err := NewClient(set.Address)
	if err != nil {
		return nil, err
	}
	cl.SetToken(t.Ticket.Token)
	r := &Remote{set: set, cl: cl, game: def.ID, check: def.CheckView, intent: "join", seat: t.Seat,
		token: t.Ticket.Token, phase: phPlay, since0: true}
	t.Ticket = nil
	return &Paired{Remote: r, tb: t}, nil
}

// IsPairedSave tells whether a save file holds a together game.
func IsPairedSave(data []byte) bool {
	var m map[string]json.RawMessage
	if len(data) > MaxBody || json.Unmarshal(data, &m) != nil {
		return false
	}
	_, ok := m["together"]
	return ok
}

func (p *Paired) Save() ([]byte, error) {
	b, err := p.Remote.Save()
	if err != nil {
		return nil, err
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	m["together"], err = json.Marshal(pairedSave{V: 1, With: p.tb.With, Names: p.tb.Names, Signs: p.tb.Signs,
		Wins: p.tb.Wins, Opts: p.tb.Opts})
	if err != nil {
		return nil, err
	}
	return json.Marshal(m)
}

// LoadPaired resumes a together game from its save. The bytes come from a file: hostile.
func LoadPaired(data []byte, def kit.Def, set Settings) (*Paired, error) {
	var s struct {
		Link     json.RawMessage `json:"link"`
		Together pairedSave      `json:"together"`
	}
	if err := decode(data, MaxBody, &s); err != nil {
		return nil, err
	}
	if err := s.Together.check(); err != nil {
		return nil, err
	}
	r, err := Load(append(append([]byte(`{"link":`), s.Link...), '}'), def, set)
	if err != nil {
		return nil, err
	}
	if r.seat >= PairSeats { // a lobby table has two seats; link.MaxSeats is for games with a code
		return nil, errors.New("bad save")
	}
	t := s.Together
	return &Paired{Remote: r, tb: Table{Game: def.ID, Seat: r.seat, With: t.With, Names: t.Names, Signs: t.Signs,
		Wins: t.Wins, Opts: t.Opts}}, nil
}

// Live tells whether the table runs: its view request is this tablet's one request. A round with its result
// is not live: the table's request stops and the lobby's takes over, so Again from the other reaches this
// tablet (the table's held answer shows only what the board shows, not the lobby).
func (p *Paired) Live() bool {
	return p.phase == phPlay && (p.st == nil || p.st.Ended == "") && !p.leaving && !p.over()
}

// Leaving tells whether the end of the game is on its way to the room: leaving the page does not cancel it.
func (r *Remote) Leaving() bool { return r.leaving }

// Holds: a game with a code runs and holds its own view request. While it is on screen the lobby rests (M1).
func (r *Remote) Holds() bool {
	return r.phase == phPlay && !r.leaving && (r.st == nil || r.st.Ended == "")
}

func (p *Paired) over() bool { return p.st != nil && p.st.Over }

// Done tells whether the together game is behind the reader: its round has its result or it ended, and no end
// is on its way to the room. The tablet's own game of the same kind may then come back (helper, soloBack).
func (p *Paired) Done() bool { return !p.leaving && (p.phase == phEnded || p.over()) }

// With is the other device's id; Opts the options Again asks with.
func (p *Paired) With() int             { return p.tb.With }
func (p *Paired) Opts() json.RawMessage { return p.tb.Opts }

// Lobby is the lobby the table's last answer brought (nil if none).
func (p *Paired) Lobby() *Lobby {
	if p.st == nil {
		return nil
	}
	return p.st.Lobby
}

// TableGone reads a lobby answer while the round is over: when it no longer shows this table (the other chose
// another game or ended it), the table's request runs once more. The room answers an ended table at once, so
// the end card says "Anna chose another game." and no request is held. It tells whether that request is due.
func (p *Paired) TableGone(l *Lobby) bool {
	if l == nil || p.gone || !p.over() || p.leaving || p.phase != phPlay || p.st.Ended != "" {
		return false
	}
	if t := l.Table; t != nil && t.Game == p.tb.Game && t.With == p.tb.With {
		return false
	}
	p.gone = true
	return true
}

// Think is the Remote's step; after it, the rounds come from the lobby the table's answer carried.
func (p *Paired) Think() func(ctx context.Context) func() {
	if p.over() && !p.leaving && p.pending == nil && !p.gone {
		return nil // the round is over: the lobby's request runs (Live)
	}
	job := p.Remote.Think()
	if job == nil {
		return nil
	}
	return func(ctx context.Context) func() {
		apply := job(ctx)
		if apply == nil {
			return nil
		}
		return func() {
			apply()
			if l := p.Lobby(); l != nil && l.Table != nil && l.Table.Game == p.tb.Game && l.Table.With == p.tb.With {
				p.tb.Wins = l.Table.Wins // the rounds of this pair, counted by the room
			}
		}
	}
}

// View is the game's view with the people at the table in "link": names, signs and rounds per seat, and the
// end text in the words of the person who reads it.
func (p *Paired) View() any {
	out := p.Remote.View().(map[string]json.RawMessage)
	var lv map[string]any
	if json.Unmarshal(out["link"], &lv) != nil {
		lv = map[string]any{}
	}
	other := p.tb.Names[1-p.tb.Seat]
	lv["together"] = true
	lv["names"], lv["signs"], lv["wins"], lv["seat"], lv["with"] = p.tb.Names, p.tb.Signs, p.tb.Wins, p.tb.Seat, other
	why := ""
	if p.st != nil {
		why = p.st.Why
	}
	lv["why"] = why
	lv["over"] = p.over() // the round has its result (kit.Ender): New and the band follow it in every game
	switch lv["state"] {
	case "away":
		lv["text"], lv["hint"] = other+" is away", "Ask "+other+" to wake the tablet"
	case "ended":
		if p.st != nil && p.st.Ended != "" {
			switch why {
			case WhyLeft:
				lv["text"] = other + " ended the game."
			case WhyAnother:
				lv["text"] = other + " chose another game."
			case WhyIdle:
				lv["text"] = "Both tablets slept more than 20 minutes. The game ended."
			case WhyAge:
				lv["text"] = "This game ran for 4 hours. The room ends a game after 4 hours."
			case WhyClosed:
				lv["text"] = "The game room stopped."
			case WhyAgain:
				lv["text"] = "The next round starts."
			}
		}
	}
	b, _ := json.Marshal(lv)
	out["link"] = b
	return out
}

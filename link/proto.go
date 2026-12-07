// Package link is the wire between a device and the game room (room/, cmd gamesroom): the messages, their
// strict parsers, the address rules, and the tablet's side of a linked game (Remote).
//
// The protocol is plain HTTP/1.1 with small JSON bodies. The room serves it; the tablet helper and the
// browser page are clients. Every byte from the network is hostile: each parser below takes only known
// fields, checks every number's range and refuses oversized input.
//
//	GET  /api/hello              -> Hello
//	POST /api/new  {game, opts}  -> Ticket (seat 0, token, code while a seat is open)
//	POST /api/join {code}        -> Ticket
//	GET  /api/view?since=N       -> State; held up to Hold until the table changes past N
//	POST /api/act  {n, act}      -> State; n counts the seat's actions, so a resend is applied once
//	POST /api/leave              -> State; ends the table for every seat (a kit.Crowd game: only the opener)
//	GET  /api/rules?game=ID      -> the game's rules as plain text
//
// A ticket's token goes in "Authorization: Bearer <token>". A refusal is {error} with a 4xx status.
package link

import (
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"time"

	"gamespaper/kit"
)

// Limits of the protocol.
const (
	Version  = 1
	MaxBody  = 2048      // a request body
	MaxOpts  = 512       // a game's options or one action
	MaxReply = 256 << 10 // a reply body
	MaxSeats = 6         // seats of one table: 2 for most games, up to 6 for a kit.Crowd game (Poker)
	MaxActs  = 1_000_000 // the highest action number of one seat
	Hold     = 90 * time.Second
)

// Ended: why a table is over.
const (
	EndedLeft   = "left"   // a player ended the game
	EndedClosed = "closed" // the room closed it (no players for a while, or too old)
)

// Peer words in State.Peers, one per seat.
const (
	PeerWaiting = "waiting" // nobody has taken the seat yet
	PeerHere    = "here"
	PeerAway    = "away" // the seat's device has not asked for a while
	PeerLeft    = "left"
)

var (
	gameRe  = regexp.MustCompile(`^[a-z][a-z0-9]{0,23}$`)
	codeRe  = regexp.MustCompile(`^[0-9]{6}$`)
	tokenRe = regexp.MustCompile(`^[0-9a-f]{32}$`)
)

func ValidGame(s string) bool  { return gameRe.MatchString(s) }
func ValidCode(s string) bool  { return codeRe.MatchString(s) }
func ValidToken(s string) bool { return tokenRe.MatchString(s) }

type GameInfo struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type Hello struct {
	Room  string     `json:"room"` // always "gamesroom"
	V     int        `json:"v"`
	Games []GameInfo `json:"games"`
}

type NewReq struct {
	Game string          `json:"game"`
	Opts json.RawMessage `json:"opts,omitempty"`
}

type JoinReq struct {
	Code string `json:"code"`
}

type ActReq struct {
	N   int             `json:"n"`
	Act json.RawMessage `json:"act"`
}

type Ticket struct {
	Seat  int    `json:"seat"`
	Token string `json:"token"`
	Game  string `json:"game"`
	Code  string `json:"code,omitempty"`
}

// State is one seat's look at its table.
type State struct {
	Seq      uint64          `json:"seq"`
	Game     string          `json:"game"`
	Seat     int             `json:"seat"`
	Seats    int             `json:"seats"`
	Code     string          `json:"code,omitempty"` // only for seat 0, while a seat is open
	Peers    []string        `json:"peers"`
	Ended    string          `json:"ended,omitempty"`
	N        int             `json:"n"` // the last action number of this seat that the room took
	Thinking bool            `json:"thinking"`
	View     json.RawMessage `json:"view"`
	// Lobby: at a table the lobby made, this seat's device's look at the lobby (questions, names, rounds), so
	// the game's one held request also brings an "Again" from the other. Absent at a table made with a code.
	Lobby *Lobby `json:"lobby,omitempty"`
	// Over, only at a table the lobby made: the round has its result. The table's request stops there and the
	// lobby's request carries the evening on (Again, a question, the next ticket): one request per tablet.
	Over bool `json:"over,omitempty"`
	// Why, only at a table the lobby made: why it ended, so the screen can say it with names (Why*).
	Why string `json:"why,omitempty"`
}

// Why a table of the lobby ended (State.Why).
const (
	WhyLeft    = "left"    // the other ended it in the middle of a round
	WhyAnother = "another" // the other chose another game after a round
	WhyAgain   = "again"   // both said yes to a new game: the next table follows at once
	WhyIdle    = "idle"    // both devices were away for 20 minutes
	WhyAge     = "age"     // the table reached the room's longest time (4 hours)
	WhyClosed  = "closed"  // the room stopped
)

func validWhy(s string) bool {
	switch s {
	case "", WhyLeft, WhyAnother, WhyAgain, WhyIdle, WhyAge, WhyClosed:
		return true
	}
	return false
}

type Problem struct {
	Error string `json:"error"`
}

func decode(b []byte, limit int, v any) error {
	if len(b) > limit {
		return errors.New("message too large")
	}
	if len(bytes.TrimSpace(b)) == 0 {
		return errors.New("empty message")
	}
	return kit.Decode(b, v)
}

// object checks that raw is one JSON object of at most limit bytes.
func object(raw json.RawMessage, limit int) error {
	raw = bytes.TrimSpace(raw)
	if len(raw) > limit {
		return errors.New("too large")
	}
	if len(raw) == 0 || raw[0] != '{' {
		return errors.New("not an object")
	}
	var m map[string]json.RawMessage
	return json.Unmarshal(raw, &m)
}

func ParseNew(b []byte) (NewReq, error) {
	var r NewReq
	if err := decode(b, MaxBody, &r); err != nil {
		return r, err
	}
	if !ValidGame(r.Game) {
		return r, errors.New("bad game")
	}
	if len(r.Opts) == 0 {
		r.Opts = json.RawMessage("{}")
	}
	if err := object(r.Opts, MaxOpts); err != nil {
		return r, errors.New("bad options: " + err.Error())
	}
	return r, nil
}

func ParseJoin(b []byte) (JoinReq, error) {
	var r JoinReq
	if err := decode(b, MaxBody, &r); err != nil {
		return r, err
	}
	if !ValidCode(r.Code) {
		return r, errors.New("a code is six digits")
	}
	return r, nil
}

// ParseAct reads an action. The action itself is a JSON object for the game; the game checks its fields.
// It never names a file, a path or a command: a game action has no such field.
func ParseAct(b []byte) (ActReq, error) {
	var r ActReq
	if err := decode(b, MaxBody, &r); err != nil {
		return r, err
	}
	if r.N < 1 || r.N > MaxActs {
		return r, errors.New("bad action number")
	}
	if err := object(r.Act, MaxOpts); err != nil {
		return r, errors.New("bad action: " + err.Error())
	}
	return r, nil
}

func ParseTicket(b []byte) (Ticket, error) {
	var t Ticket
	if err := decode(b, MaxBody, &t); err != nil {
		return t, err
	}
	if t.Seat < 0 || t.Seat >= MaxSeats || !ValidToken(t.Token) || !ValidGame(t.Game) || (t.Code != "" && !ValidCode(t.Code)) {
		return t, errors.New("bad ticket")
	}
	return t, nil
}

func ParseHello(b []byte) (Hello, error) {
	var h Hello
	if err := decode(b, MaxBody*4, &h); err != nil {
		return h, err
	}
	if h.Room != "gamesroom" || h.V != Version || len(h.Games) > 64 {
		return h, errors.New("not a game room of this version")
	}
	for _, g := range h.Games {
		if !ValidGame(g.ID) || len(g.Title) > 60 {
			return h, errors.New("bad game in hello")
		}
	}
	return h, nil
}

// ParseState reads a reply of the room.
func ParseState(b []byte) (State, error) {
	var s State
	if err := decode(b, MaxReply, &s); err != nil {
		return s, err
	}
	if !ValidGame(s.Game) || s.Seats < 1 || s.Seats > MaxSeats || s.Seat < 0 || s.Seat >= s.Seats ||
		len(s.Peers) != s.Seats || (s.Code != "" && !ValidCode(s.Code)) || s.N < 0 || s.N > MaxActs ||
		(s.Ended != "" && s.Ended != EndedLeft && s.Ended != EndedClosed) {
		return s, errors.New("bad state")
	}
	for _, p := range s.Peers {
		if p != PeerWaiting && p != PeerHere && p != PeerAway && p != PeerLeft {
			return s, errors.New("bad peer")
		}
	}
	if err := object(s.View, MaxReply); err != nil {
		return s, errors.New("bad view: " + err.Error())
	}
	if !validWhy(s.Why) {
		return s, errors.New("bad state")
	}
	if s.Lobby != nil {
		if err := s.Lobby.check(); err != nil {
			return s, err
		}
	}
	return s, nil
}

func ParseProblem(b []byte) (Problem, error) {
	var p Problem
	if err := decode(b, MaxBody, &p); err != nil {
		return p, err
	}
	if len(p.Error) > 300 {
		return p, errors.New("bad problem")
	}
	return p, nil
}

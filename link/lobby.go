package link

// The lobby: devices that want to play together enter it once with their name, see who else is there, and ask
// each other for a game. A "yes" makes a table; both devices get a seat ticket and play as with a code.
//
//	POST /api/lobby/enter    {name, key, proto, games} -> Entry (lobby token and the lobby)
//	GET  /api/lobby?since=N                          -> Lobby; held up to Hold until it changes past N
//	POST /api/lobby/ask      {to, game, opts, first} -> Lobby
//	POST /api/lobby/answer   {ask, yes}              -> Lobby (with Seat on yes)
//	POST /api/lobby/takeback {ask}                   -> Lobby
//	POST /api/lobby/leave                            -> {}
//
// The lobby token goes in "Authorization: Bearer <token>", like a seat's token. A table that the lobby made
// carries the same lobby in every State (State.Lobby): a device holds the table's request while its table runs,
// else the lobby's, never both. The key is the install's own (Settings.Key): an enter with a known key takes
// over that device's place (the same id and rounds), so a restart or a lost leave leaves no second "Anna".

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Limits of the lobby.
const (
	MaxLobby    = 8  // devices in the lobby
	MaxName     = 12 // runes of a name a person types
	MaxRoomName = 15 // runes of a name the room gives back ("Anna 2")
	MaxID       = 1 << 30
	MaxGames    = 64 // games one device names at enter; as many as a room names in its hello (ParseHello)
	// LobbyProto is the version of the lobby's rules. Two devices play together only with the same number, and
	// the room's own (its games are those of its version). 2 since the room and the tablets after 0.6.0: a view
	// of War changed, and a tablet names more than 32 games.
	LobbyProto = 2
)

// The texts when the room and a tablet run other versions. A tablet of 0.6.0 shows the room's text as it comes.
const (
	TabletOlder = "Games on this tablet is older than the game room. Update Games on this tablet to play together."
	RoomOlder   = "The game room is older than Games on this tablet. Update the game room to play together."
	OtherOlder  = "Games on the other tablet is older than the game room. Update Games on that tablet to play together."
	// oldRoomTooMany: how a room of 0.6.0 (at most 32 games at enter) refuses this tablet's list.
	oldRoomTooMany = "The room did not understand: too many games."
)

// First: who starts a game that a question asks for, seen from the asker.
const (
	FirstMe     = "me"
	FirstYou    = "you"
	FirstChance = "chance"
	// FirstTurn only in a question: the one who did not start the pair's last game starts (Again). The room
	// turns it into me or you (chance for a first game).
	FirstTurn = "turn"
)

// States of a question (Ask.State).
const (
	AskOpen = "open"
	AskYes  = "yes"
	AskNo   = "no"   // "Not now"
	AskLate = "late" // no answer in time
	AskGone = "gone" // the asked device left the lobby
	AskBack = "back" // the asker took it back
)

// States of a person (Person.State).
const (
	PersonHere    = "here"
	PersonAway    = "away"    // no open request and none in the last 30 s: the tablet sleeps or lost its Wi-Fi
	PersonPlaying = "playing" // at a table with someone else
)

var nameRe = regexp.MustCompile(`^[\p{Latin}0-9]+(?:[ -][\p{Latin}0-9]+)*$`)

// CleanName trims spaces and joins runs of spaces: what a person typed becomes a name, or an error.
func CleanName(s string) (string, error) {
	s = strings.Join(strings.Fields(s), " ")
	if !ValidName(s, MaxName) {
		return "", errors.New("a name has 1 to 12 letters, digits, spaces or hyphens")
	}
	return s, nil
}

// ValidName: 1 to max runes of Latin letters and digits, single spaces or hyphens between them.
func ValidName(s string, max int) bool {
	return len(s) <= 4*max && utf8.RuneCountInString(s) <= max && nameRe.MatchString(s)
}

type EnterReq struct {
	Name  string   `json:"name"`
	Key   string   `json:"key"`   // 128 random bits as 32 hex digits, made once per install
	Proto int      `json:"proto"` // LobbyProto of the device
	Games []string `json:"games"` // the games this device can play on two tablets
}

type AskReq struct {
	To    int             `json:"to"`
	Game  string          `json:"game"`
	Opts  json.RawMessage `json:"opts,omitempty"`
	First string          `json:"first"`
}

type AnswerReq struct {
	Ask int  `json:"ask"`
	Yes bool `json:"yes"`
}

type TakeBackReq struct {
	Ask int `json:"ask"`
}

// Person is one device in the lobby, as another device sees it.
type Person struct {
	ID    int      `json:"id"`
	Name  string   `json:"name"`
	Sign  int      `json:"sign"` // 0..MaxLobby-1: the sign beside the name (disc, square, ...), so it reads without colour
	State string   `json:"state"`
	Proto int      `json:"proto"`
	Games []string `json:"games"` // the games of this device that the room and the device that looks have too
}

// Ask is one question.
type Ask struct {
	ID    int    `json:"id"`
	From  int    `json:"from"`
	To    int    `json:"to"`
	Game  string `json:"game"`
	First string `json:"first"` // seen from the asker
	State string `json:"state"`
	// Opts: the game's options, so that "Again" and "Ask Ben" (after a question ran out) ask with the same ones.
	Opts json.RawMessage `json:"opts,omitempty"`
}

// Table: this device's seat at the table its last "yes" made, while the table runs.
type Table struct {
	// Ticket: until the seat's first view request (or the table's end), so a lost reply loses no seat.
	Ticket *Ticket  `json:"ticket,omitempty"`
	Game   string   `json:"game"`
	Seat   int      `json:"seat"`
	With   int      `json:"with"`  // the other device's id
	Names  []string `json:"names"` // per seat
	Signs  []int    `json:"signs"` // per seat
	Wins   []int    `json:"wins"`  // rounds won per seat this evening, in this game, by this pair of devices
	// Opts: the options of the question that made the table, so that Again asks with the same ones.
	Opts json.RawMessage `json:"opts,omitempty"`
}

// Lobby is one device's look at the lobby.
type Lobby struct {
	Seq    uint64   `json:"seq"`
	Me     int      `json:"me"`
	People []Person `json:"people"` // everyone, this device too
	Asked  *Ask     `json:"asked,omitempty"`
	Asks   []Ask    `json:"asks"` // open questions to this device
	Table  *Table   `json:"table,omitempty"`
}

// Entry is the answer to enter.
type Entry struct {
	Token string `json:"token"`
	Lobby Lobby  `json:"lobby"`
}

func ParseEnter(b []byte) (EnterReq, error) {
	var r EnterReq
	if err := decode(b, MaxBody, &r); err != nil {
		return r, err
	}
	if !ValidName(r.Name, MaxName) {
		return r, errors.New("a name has 1 to 12 letters, digits, spaces or hyphens")
	}
	if !ValidToken(r.Key) || r.Proto < 1 || r.Proto > 999 || r.Games == nil {
		return r, errors.New("bad entry")
	}
	if err := validGames(r.Games); err != nil {
		return r, err
	}
	return r, nil
}

func validGames(g []string) error {
	if len(g) > MaxGames {
		return errors.New("too many games")
	}
	seen := map[string]bool{}
	for _, id := range g {
		if !ValidGame(id) || seen[id] {
			return errors.New("bad game")
		}
		seen[id] = true
	}
	return nil
}

func validFirst(s string) bool { return s == FirstMe || s == FirstYou || s == FirstChance }

func ParseAsk(b []byte) (AskReq, error) {
	var r AskReq
	if err := decode(b, MaxBody, &r); err != nil {
		return r, err
	}
	if r.To < 1 || r.To > MaxID || !ValidGame(r.Game) || (!validFirst(r.First) && r.First != FirstTurn) {
		return r, errors.New("bad question")
	}
	if len(r.Opts) == 0 {
		r.Opts = json.RawMessage("{}")
	}
	if err := object(r.Opts, MaxOpts); err != nil {
		return r, errors.New("bad options: " + err.Error())
	}
	return r, nil
}

func ParseAnswer(b []byte) (AnswerReq, error) {
	var r AnswerReq
	if err := decode(b, MaxBody, &r); err != nil {
		return r, err
	}
	if r.Ask < 1 || r.Ask > MaxID {
		return r, errors.New("bad answer")
	}
	return r, nil
}

func ParseTakeBack(b []byte) (TakeBackReq, error) {
	var r TakeBackReq
	if err := decode(b, MaxBody, &r); err != nil {
		return r, err
	}
	if r.Ask < 1 || r.Ask > MaxID {
		return r, errors.New("bad question")
	}
	return r, nil
}

// check reads one lobby from the room: every name, id, game, state and number in range, before anything uses it.
func (l *Lobby) check() error {
	bad := errors.New("bad lobby")
	if l.Me < 1 || l.Me > MaxID || len(l.People) < 1 || len(l.People) > MaxLobby || len(l.Asks) > MaxLobby {
		return bad
	}
	ids := map[int]bool{}
	for _, p := range l.People {
		if p.ID < 1 || p.ID > MaxID || ids[p.ID] || !ValidName(p.Name, MaxRoomName) || p.Sign < 0 || p.Sign >= MaxLobby ||
			(p.State != PersonHere && p.State != PersonAway && p.State != PersonPlaying) || p.Proto < 1 || p.Proto > 999 ||
			p.Games == nil || validGames(p.Games) != nil {
			return bad
		}
		ids[p.ID] = true
	}
	if !ids[l.Me] {
		return bad
	}
	ask := func(a *Ask) bool {
		switch a.State {
		case AskOpen, AskYes, AskNo, AskLate, AskGone, AskBack:
		default:
			return false
		}
		return a.ID >= 1 && a.ID <= MaxID && a.From >= 1 && a.From <= MaxID && a.To >= 1 && a.To <= MaxID &&
			a.From != a.To && ValidGame(a.Game) && validFirst(a.First) && (len(a.Opts) == 0 || object(a.Opts, MaxOpts) == nil)
	}
	// My question may name a device that left since (state "gone"); a question to me comes from someone here.
	if l.Asked != nil && (!ask(l.Asked) || l.Asked.From != l.Me) {
		return bad
	}
	for i := range l.Asks {
		a := &l.Asks[i]
		if !ask(a) || a.To != l.Me || a.State != AskOpen || !ids[a.From] {
			return bad
		}
	}
	if t := l.Table; t != nil {
		if k := t.Ticket; k != nil && (k.Seat != t.Seat || !ValidToken(k.Token) || k.Game != t.Game || k.Code != "") {
			return bad
		}
		if len(t.Opts) != 0 && object(t.Opts, MaxOpts) != nil {
			return bad
		}
		if t.Seat < 0 || t.Seat >= PairSeats || !ValidGame(t.Game) || t.With < 1 || t.With > MaxID || t.With == l.Me || len(t.Names) != PairSeats || len(t.Signs) != PairSeats ||
			len(t.Wins) != PairSeats {
			return bad
		}
		for i := range PairSeats {
			if !ValidName(t.Names[i], MaxRoomName) || t.Signs[i] < 0 || t.Signs[i] >= MaxLobby || t.Wins[i] < 0 ||
				t.Wins[i] > 9999 {
				return bad
			}
		}
	}
	return nil
}

// PairSeats is the seats of a table the lobby makes: always two tablets. A table of more seats (kit.Crowd,
// link.MaxSeats) is made only with a code.
const PairSeats = 2

func ParseLobby(b []byte) (Lobby, error) {
	var l Lobby
	if err := decode(b, MaxBody*8, &l); err != nil {
		return l, err
	}
	return l, l.check()
}

func ParseEntry(b []byte) (Entry, error) {
	var e Entry
	if err := decode(b, MaxBody*8, &e); err != nil {
		return e, err
	}
	if !ValidToken(e.Token) {
		return e, errors.New("bad entry")
	}
	return e, e.Lobby.check()
}

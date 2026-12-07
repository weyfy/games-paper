// Package duo links a board game for two of this app through the game room (room/) without a change to its
// rules. The room runs the game in its own two-player mode ("two") and lets each seat act only for its side,
// only with the actions the game allows here (no undo, no hint). After each game the players may play again;
// the sides swap, so each player moves first in turn.
//
// A seat's view is the game's own view with two more keys: "save", the game's save, and "duo", the match
// (see Part). The tablet trusts none of it: CheckView loads the save with the game's own Load, which treats
// its bytes as hostile, builds the view from it and refuses a view that differs in one byte. So a hostile
// room can send only a position that the game's own rules accept. These games hide nothing from a player:
// the save holds no secret. A game with hidden things (a hand, face-down cards) can not use this package.
package duo

import (
	"bytes"
	"encoding/json"
	"math/rand/v2"
	"slices"

	"gamespaper/kit"
)

// Entry is what one game tells the adapter.
type Entry struct {
	// Two turns the options of a linked game into the game's own options for two players. nil: the linked
	// options are exactly {"mode":"linked"} and the game starts with {"mode":"two"}.
	Two func(opts json.RawMessage) (json.RawMessage, error)
	// Turn is the side to move in a game of this package: 0 (it moves first) or 1; -1 once the game is over.
	Turn func(g kit.Game) int
	// Winner is the side that won a game that is over, or -1 for a draw.
	Winner func(g kit.Game) int
	// Acts are the action keys a player may send. Leave out undo, hints and settings.
	Acts []string

	newGame func(opts json.RawMessage, rnd *rand.Rand) (kit.Game, error)
	load    func(data []byte) (kit.Game, error)
}

// Limits of a match.
const (
	MaxAct   = 512    // one action (as link.MaxOpts)
	MaxGames = 10_000 // games in one match; then Again is refused
)

// Def links def: New starts a match for {"mode":"linked"}, Load also reads a match's save, and CheckView checks
// a view from the room. The game's own New and Load stay as they are for a game on one tablet.
func Def(def kit.Def, e Entry) kit.Def {
	e.newGame, e.load = def.New, def.Load
	def.New = func(opts json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
		if !linked(opts) {
			return e.newGame(opts, rnd)
		}
		return newMatch(e, opts, rnd)
	}
	def.Load = func(data []byte) (kit.Game, error) {
		if isSave(data) {
			return loadMatch(e, data)
		}
		return e.load(data)
	}
	def.CheckView = func(raw json.RawMessage) error { return checkView(e, raw) }
	// The "Who plays?" cards: the game's own ways on one tablet (against the tablet and two people unless the
	// game says otherwise), then two tablets.
	if def.Ways == nil {
		def.Ways = []string{kit.WayTablet, kit.WayTwo}
	}
	if !slices.Contains(def.Ways, kit.WayTablets) {
		def.Ways = append(slices.Clone(def.Ways), kit.WayTablets)
	}
	return def
}

// linked tells whether new-game options ask for a match ("mode": "linked").
func linked(opts json.RawMessage) bool {
	var o struct {
		Mode string `json:"mode"`
	}
	return len(opts) <= MaxAct && json.Unmarshal(opts, &o) == nil && o.Mode == "linked"
}

// isSave tells whether a save is a match's save: an object with the key "duo".
func isSave(data []byte) bool {
	var m map[string]json.RawMessage
	if len(data) > kit.MaxSave || json.Unmarshal(data, &m) != nil {
		return false
	}
	_, ok := m["duo"]
	return ok
}

func (e Entry) two(opts json.RawMessage) (json.RawMessage, error) {
	if e.Two != nil {
		return e.Two(opts)
	}
	var o struct {
		Mode string `json:"mode"`
	}
	if err := kit.Decode(opts, &o); err != nil || o.Mode != "linked" {
		return nil, kit.Errorf("bad options")
	}
	return json.RawMessage(`{"mode":"two"}`), nil
}

// Pass is a Two for options that the linked game takes as they are: {"mode":"linked"} plus the keys named
// here. The game's own New checks their values.
func Pass(keys ...string) func(json.RawMessage) (json.RawMessage, error) {
	return func(opts json.RawMessage) (json.RawMessage, error) {
		var o map[string]json.RawMessage
		if err := kit.Decode(opts, &o); err != nil || string(o["mode"]) != `"linked"` {
			return nil, kit.Errorf("bad options")
		}
		for k := range o {
			ok := k == "mode"
			for _, x := range keys {
				ok = ok || k == x
			}
			if !ok {
				return nil, kit.Errorf("bad options")
			}
		}
		o["mode"] = json.RawMessage(`"two"`)
		return json.Marshal(o)
	}
}

// match is a linked game in the room: two seats, one game of the game's own at a time.
type match struct {
	e     Entry
	Opts  json.RawMessage `json:"opts"`  // the game's own options for each game of the match
	Swap  bool            `json:"swap"`  // seat 1 plays side 0 (it moves first) in this game
	Wins  [2]int          `json:"wins"`  // games won per seat, before this game
	Draws int             `json:"draws"` // drawn games before this game
	Again [2]bool         `json:"again"`
	g     kit.Game
	rnd   *rand.Rand
}

type save struct {
	Duo  match           `json:"duo"`
	Game json.RawMessage `json:"game"`
}

func newMatch(e Entry, opts json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	if len(opts) > MaxAct {
		return nil, kit.Errorf("bad options")
	}
	two, err := e.two(opts)
	if err != nil {
		return nil, err
	}
	g, err := e.newGame(two, rnd)
	if err != nil {
		return nil, err
	}
	m := &match{e: e, Opts: two, g: g, rnd: rnd}
	if e.Turn(g) != 0 {
		return nil, kit.Errorf("the game does not start with the first side")
	}
	return m, nil
}

func loadMatch(e Entry, data []byte) (kit.Game, error) {
	var s save
	if err := kit.Decode(data, &s); err != nil {
		return nil, err
	}
	m := s.Duo
	bad := kit.Errorf("bad file")
	if len(m.Opts) > MaxAct || len(m.Opts) == 0 || m.Wins[0] < 0 || m.Wins[1] < 0 || m.Draws < 0 ||
		m.Wins[0]+m.Wins[1]+m.Draws >= MaxGames || isSave(s.Game) {
		return nil, bad
	}
	g, err := e.load(s.Game)
	if err != nil {
		return nil, err
	}
	m.e, m.g, m.rnd = e, g, kit.Rand(uint64(m.Wins[0]+m.Wins[1]+m.Draws), uint64(len(data)))
	if !m.over() && (m.Again[0] || m.Again[1]) {
		return nil, bad
	}
	return &m, nil
}

func (m *match) Save() ([]byte, error) {
	b, err := m.g.Save()
	if err != nil {
		return nil, err
	}
	return json.Marshal(save{Duo: *m, Game: b})
}

func (m *match) Seats() int { return 2 }

// FirstSeat is the seat that moves first in this game (kit.Starter): the lobby seats the starting tablet there.
func (m *match) FirstSeat() int { return m.side(0) }

// Outcome tells the room whether this game is over and which seat won it, -1 for a draw (kit.Ender).
func (m *match) Outcome() (bool, int) {
	if !m.over() {
		return false, -1
	}
	if w := m.e.Winner(m.g); w >= 0 {
		return true, m.side(w)
	}
	return true, -1
}

// side is the side seat plays in this game.
func (m *match) side(seat int) int {
	if m.Swap {
		return 1 - seat
	}
	return seat
}

func (m *match) over() bool { return m.e.Turn(m.g) < 0 }

// result of this game for seat: "" while it runs, else win, loss or draw.
func (m *match) result(seat int) string {
	if !m.over() {
		return ""
	}
	switch w := m.e.Winner(m.g); {
	case w < 0:
		return "draw"
	case w == m.side(seat):
		return "win"
	}
	return "loss"
}

// wins per seat, this game counted once it is over.
func (m *match) wins() ([2]int, int) {
	w, d := m.Wins, m.Draws
	for s := 0; s < 2; s++ {
		if m.result(s) == "win" {
			w[s]++
		}
	}
	if m.result(0) == "draw" {
		d++
	}
	return w, d
}

func (m *match) View() any                     { return m.ViewFor(0) }
func (m *match) Act(raw json.RawMessage) error { return m.ActFor(0, raw) }

func (m *match) ActFor(seat int, raw json.RawMessage) error {
	if seat < 0 || seat > 1 {
		return kit.Errorf("no such seat")
	}
	if len(raw) > MaxAct {
		return kit.Errorf("unknown action")
	}
	var a map[string]json.RawMessage
	if err := kit.Decode(raw, &a); err != nil || len(a) == 0 {
		return kit.Errorf("unknown action")
	}
	if v, ok := a["again"]; ok {
		if len(a) != 1 || string(v) != "true" {
			return kit.Errorf("unknown action")
		}
		return m.again(seat)
	}
	for k := range a {
		if !m.allowed(k) {
			return kit.Errorf("not in a game on two devices")
		}
	}
	switch t := m.e.Turn(m.g); {
	case t < 0:
		return kit.Errorf("the game is over")
	case t != m.side(seat):
		return kit.Errorf("wait for the other player")
	}
	return m.g.Act(raw)
}

func (m *match) allowed(k string) bool {
	for _, x := range m.e.Acts {
		if k == x {
			return true
		}
	}
	return false
}

// again: a seat wants another game; when both want it, it starts with the sides swapped.
func (m *match) again(seat int) error {
	if !m.over() {
		return kit.Errorf("the game is still on")
	}
	m.Again[seat] = true
	if !m.Again[0] || !m.Again[1] {
		return nil
	}
	w, d := m.wins()
	if w[0]+w[1]+d >= MaxGames {
		return kit.Errorf("this match is long enough: start a new one")
	}
	g, err := m.e.newGame(m.Opts, m.rnd)
	if err != nil {
		return err
	}
	m.g, m.Wins, m.Draws, m.Again, m.Swap = g, w, d, [2]bool{}, !m.Swap
	return nil
}

// Part is the "duo" part of a seat's view.
type Part struct {
	Side      int    `json:"side"`   // the side this seat plays: 0 moves first
	Mine      bool   `json:"mine"`   // this seat moves now
	Over      bool   `json:"over"`   // the game is over
	Result    string `json:"result"` // "", win, loss, draw (this game)
	Me        int    `json:"me"`     // games won in the match, this one counted
	They      int    `json:"they"`
	Draws     int    `json:"draws"`
	Again     bool   `json:"again"`     // this seat asked for another game
	TheyAgain bool   `json:"theyAgain"` // the other seat did
	Status    string `json:"status"`
}

func (m *match) part(seat int) Part {
	w, d := m.wins()
	p := Part{Side: m.side(seat), Over: m.over(), Result: m.result(seat), Me: w[seat], They: w[1-seat], Draws: d,
		Again: m.Again[seat], TheyAgain: m.Again[1-seat]}
	p.Mine = !p.Over && m.e.Turn(m.g) == p.Side
	p.Status = p.status()
	return p
}

// status is the line for the bar; it follows from the other fields alone.
func (p Part) status() string {
	switch {
	case p.Result == "win":
		return "You win."
	case p.Result == "loss":
		return "They win."
	case p.Result == "draw":
		return "A draw."
	case p.Mine:
		return "Your turn."
	}
	return "Their turn. Wait a moment."
}

// ViewFor is the game's own view with "save" and "duo" (see the package comment).
func (m *match) ViewFor(seat int) any {
	out, err := view(m.g)
	if err != nil {
		return map[string]any{}
	}
	out["duo"], _ = json.Marshal(m.part(seat))
	return out
}

// view is the game's view as keys, with its save under "save".
func view(g kit.Game) (map[string]json.RawMessage, error) {
	b, err := json.Marshal(g.View())
	if err != nil {
		return nil, err
	}
	var out map[string]json.RawMessage
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	if _, ok := out["duo"]; ok {
		return nil, kit.Errorf("the view has a key duo")
	}
	if _, ok := out["save"]; ok {
		return nil, kit.Errorf("the view has a key save")
	}
	if _, ok := out["link"]; ok {
		return nil, kit.Errorf("the view has a reserved key")
	}
	s, err := g.Save()
	if err != nil {
		return nil, err
	}
	out["save"], err = json.Marshal(json.RawMessage(s)) // compact, as the room sends it
	return out, err
}

// checkView is the tablet's check of a view from the room: the save must load with the game's own Load, the
// view must be exactly the view of that game, and the duo part must agree with it.
func checkView(e Entry, raw json.RawMessage) error {
	bad := kit.Errorf("bad view")
	var got map[string]json.RawMessage
	if err := kit.Decode(raw, &got); err != nil {
		return err
	}
	pr, ok := got["duo"]
	if !ok {
		return bad
	}
	var p Part
	if err := kit.Decode(pr, &p); err != nil {
		return err
	}
	s, ok := got["save"]
	if !ok || isSave(s) {
		return bad
	}
	g, err := e.load(s)
	if err != nil {
		return err
	}
	want, err := view(g)
	if err != nil {
		return bad
	}
	if len(want)+1 != len(got) {
		return bad
	}
	for k, w := range want {
		if !bytes.Equal(got[k], w) {
			return bad
		}
	}
	// The duo part: in range, and true to the game in the save.
	if p.Side != 0 && p.Side != 1 || p.Me < 0 || p.They < 0 || p.Draws < 0 || p.Me+p.They+p.Draws > MaxGames {
		return bad
	}
	t := e.Turn(g)
	if p.Over != (t < 0) || p.Mine != (t >= 0 && t == p.Side) || (p.Again || p.TheyAgain) && !p.Over {
		return bad
	}
	r := ""
	if t < 0 {
		switch w := e.Winner(g); {
		case w < 0:
			r = "draw"
		case w == p.Side:
			r = "win"
		default:
			r = "loss"
		}
	}
	if p.Result != r || p.Status != p.status() {
		return bad
	}
	return nil
}

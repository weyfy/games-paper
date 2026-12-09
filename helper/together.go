package main

// Playing together (docs/play-together.md): the helper runs the lobby job (link.Hall) beside the games, under
// the same lock. Exactly one request per device: the table's view request while a together game runs on
// screen, else the lobby's. Nothing runs before Connect or after Leave.

import (
	"context"
	"encoding/json"

	"gamespaper/games/crosstiles"
	"gamespaper/games/dicecore"
	"gamespaper/games/doppelkopf"
	"gamespaper/games/mystery"
	"gamespaper/games/skat"
	"gamespaper/kit"
	"gamespaper/kit/table"
	"gamespaper/link"
)

const (
	inLobby   = 61  // {do: connect|leave|retry|wake|ask|again|answer|takeback|askback|name, to, game, opts, first, ask, yes, name}
	outLobby  = 161 // link.HallView: the lobby as this tablet sees it
	outOpenUp = 162 // {game}: open this game's page (a "yes" made a table)
)

type lobbyMsg struct {
	Do    string          `json:"do"`
	To    int             `json:"to,omitempty"`
	Game  string          `json:"game,omitempty"`
	Opts  json.RawMessage `json:"opts,omitempty"`
	First string          `json:"first,omitempty"`
	Ask   int             `json:"ask,omitempty"`
	Yes   bool            `json:"yes,omitempty"`
	Name  string          `json:"name,omitempty"`
}

// tablets lists the games this build plays on two tablets.
func tablets(defs []kit.Def) []string {
	var ids []string
	for _, d := range defs {
		for _, w := range d.Ways {
			if w == kit.WayTablets && d.CheckView != nil {
				ids = append(ids, d.ID)
			}
		}
	}
	return ids
}

func (s *server) lobby(body string) {
	var m lobbyMsg
	if err := kit.Decode([]byte(body), &m); err != nil {
		s.out(outNotice, notice{"The screen sent a message the helper does not read.", true})
		return
	}
	h := s.hall
	var err error
	switch m.Do {
	case "connect":
		if h.Settings().Key == "" {
			next := s.room
			next.Key = link.NewKey()
			if err = link.SaveSettings(s.st.dir, next); err == nil {
				s.room = link.LoadSettings(s.st.dir)
				h.SetSettings(s.room)
			}
		}
		if err == nil {
			s.stopHall()
			err = h.Connect()
		}
	case "leave":
		s.leaveHall()
	case "retry":
		h.Retry()
	case "wake":
		s.wake()
	case "ask":
		if _, ok := s.defs[m.Game]; !ok {
			err = kit.Errorf("this game is not in this build")
		} else {
			err = h.Ask(link.AskReq{To: m.To, Game: m.Game, Opts: m.Opts, First: m.First})
		}
	case "again": // the end card's Again: the same game, the same options, the other starts
		if p := s.paired(m.Game); p != nil {
			err = h.Ask(link.AskReq{To: p.With(), Game: m.Game, Opts: p.Opts(), First: link.FirstTurn})
		} else {
			err = kit.Errorf("the game ended")
		}
	case "answer":
		err = h.Answer(m.Ask, m.Yes)
	case "takeback":
		h.TakeBack()
	case "askback": // [Ask Ben] after a yes came too late
		err = h.AskBack()
	case "name":
		var n string
		if n, err = link.CleanName(m.Name); err == nil {
			next := s.room
			next.Name = n
			if err = link.SaveSettings(s.st.dir, next); err == nil {
				s.room = link.LoadSettings(s.st.dir)
				h.SetSettings(s.room)
			}
		}
	default:
		err = kit.Errorf("unknown lobby message")
	}
	if err != nil {
		s.out(outNotice, notice{err.Error(), false})
	}
	s.hallThink()
	s.sendLobby()
}

// paired is the together game of id, if one is open.
func (s *server) paired(id string) *link.Paired {
	if e := s.games[id]; e != nil {
		if p, ok := e.g.(*link.Paired); ok {
			return p
		}
	}
	return nil
}

// rest: a running together game is on screen (its own request carries the lobby), or a running game with a
// code (its request is the tablet's one request; the lobby's questions wait until it ends or the page closes).
func (s *server) rest() bool {
	e := s.games[s.page]
	if e == nil {
		return false
	}
	switch g := e.g.(type) {
	case *link.Paired:
		return g.Live()
	case *link.Remote:
		return g.Holds()
	}
	return false
}

// hallThink starts the lobby's next step, like think for a game.
func (s *server) hallThink() {
	h := s.hall
	h.Rest = s.rest()
	if s.hallHeld && (h.Rest || h.Pending()) {
		s.stopHall() // the table's request takes over, or a tap goes at once: never two at once
	}
	if s.hallBusy {
		return
	}
	job, held := h.Think()
	if job == nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.hallBusy, s.hallHeld, s.hallCancel = true, held, cancel
	seq := s.hallSeq
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer s.rescueHall() // a fault in the lobby: the lobby starts its next step, the games go on
		apply := job(ctx)
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.hallSeq != seq || ctx.Err() != nil {
			return
		}
		s.hallBusy, s.hallHeld, s.hallCancel = false, false, nil
		cancel()
		if apply != nil {
			apply()
			s.tickets()
			// The end card's table ended on the other side: its request fetches why, once.
			if p := s.paired(s.page); p != nil && p.TableGone(s.hall.Lobby()) {
				s.think(s.page, s.games[s.page])
			}
		}
		s.hallThink()
		if apply != nil {
			s.sendLobby()
		}
	}()
}

// rescueHall is deferred directly in the lobby's step (recover works only there). The step ends, the games go
// on (rescue.go), and the lobby starts its next step at once: it does not stay still until the next tap. A fault
// counts as a failed request, so a fault that comes again and again ends in "offline", not in a loop.
func (s *server) rescueHall() {
	p := recover()
	if p == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fault("", p)
	s.hall.Fault()
	defer func() {
		if p := recover(); p != nil { // the next step faults at once: it waits for the next message
			s.fault("", p)
		}
	}()
	s.hallThink()
	s.sendLobby()
}

func (s *server) stopHall() {
	if s.hallCancel != nil {
		s.hallCancel()
	}
	s.hallSeq++
	s.hallBusy, s.hallHeld, s.hallCancel = false, false, nil
}

// leaveHall: Leave and the end of the app. The room hears it within one second; nothing is left running.
func (s *server) leaveHall() {
	s.stopHall()
	if tell := s.hall.Leave(); tell != nil {
		s.wg.Add(1)
		go func() { defer s.wg.Done(); defer s.rescue(""); tell() }()
	}
}

// wake: the first touch after a long quiet (the screen decides: 70 s without a lobby message). The held
// requests ask again at once; kept connections, maybe dead after the sleep, close.
func (s *server) wake() {
	if s.hall.On() {
		s.stopHall()
		s.hall.Wake()
	}
	if p := s.paired(s.page); p != nil && p.Live() {
		e := s.games[s.page]
		s.stopThinking(e)
		p.Act(json.RawMessage(`{"link":"wake"}`))
		p.Pause()
		s.think(s.page, e)
	}
}

// tickets opens the table that a "yes" made: the game's page shows it at once.
func (s *server) tickets() {
	t := s.hall.Ticket()
	if t == nil {
		return
	}
	def, ok := s.defs[t.Game]
	if !ok {
		return
	}
	set := s.room
	p, err := link.Seat(def, set, *t)
	if err != nil {
		s.out(outNotice, notice{err.Error(), true})
		return
	}
	e := s.games[def.ID]
	if e == nil {
		e = &entry{}
		s.games[def.ID] = e
	}
	s.stopThinking(e)
	if !s.keepSolo(def.ID, e) {
		return
	}
	if old, ok := e.g.(*link.Paired); ok && old != p {
		old.Pause()
	}
	e.seq++
	e.busy = false
	e.left = false
	e.g = p
	s.persist(def.ID, e)
	if s.page != "" && s.page != def.ID {
		if o := s.games[s.page]; o != nil {
			s.stopThinking(o)
			if o.g != nil {
				s.persist(s.page, o)
			}
		}
	}
	s.page = def.ID
	s.hall.Rest = true
	if s.hallHeld {
		s.stopHall()
	}
	s.think(def.ID, e)
	s.sendView(def.ID, e)
	s.out(outOpenUp, map[string]string{"game": def.ID})
}

// keepSolo: a lobby game takes the place of the tablet's own game of the same kind. The own game's save moves to
// <id>.solo.json and comes back when the lobby game is done (soloBack); the screen asks nothing. A lobby game in
// that place already (Again, or the next question) is not kept: its save only holds its seat. It tells whether
// the lobby game may take the place.
func (s *server) keepSolo(id string, e *entry) bool {
	if s.st.hasSolo(id) {
		return true // kept already, for the lobby game before this one
	}
	if e.g != nil {
		if _, ok := e.g.(*link.Paired); ok {
			return true
		}
		s.persist(id, e)
	} else if data, err := s.st.load(id); err == nil && link.IsPairedSave(data) {
		return true
	}
	if !s.st.has(id) {
		return true
	}
	if err := s.st.keepSolo(id); err != nil {
		s.out(outNotice, notice{"The game on this tablet could not be kept, so the game together did not open: " + err.Error(), true})
		return false
	}
	e.saved = nil
	return true
}

// soloBack brings the tablet's own game back from <id>.solo.json once the lobby game in its place is done and
// the reader went back to the list, or New replaces the lobby game (force). The entry goes, so the page opens
// the own game from its save. A lobby game's save without an entry (the helper started again) loads first: it
// may still run. It tells whether the own game came back.
func (s *server) soloBack(id string, force bool) bool {
	if !s.st.hasSolo(id) {
		return false
	}
	e := s.games[id]
	switch {
	case e == nil:
		if s.st.has(id) {
			return false
		}
	case e.busy:
		return false
	case e.g == nil:
	default:
		p, ok := e.g.(*link.Paired)
		if !ok || !force && !p.Done() {
			return false
		}
	}
	if err := s.st.soloBack(id); err != nil {
		s.out(outNotice, notice{"The game on this tablet did not come back: " + err.Error(), true})
		return false
	}
	if e != nil {
		s.stopThinking(e)
		if p, ok := e.g.(*link.Paired); ok {
			p.Pause()
		}
		e.seq++
		delete(s.games, id)
	}
	return true
}

// fromGame: after a together game's step, its lobby (questions, Again, the next ticket) goes to the hall.
func (s *server) fromGame(e *entry) {
	p, ok := e.g.(*link.Paired)
	if !ok {
		if _, code := e.g.(*link.Remote); code {
			s.hallThink() // a game with a code started or ended: the lobby rests or comes back
		}
		return
	}
	if l := p.Lobby(); l != nil {
		s.hall.Take(l)
		s.tickets()
		s.sendLobby()
	}
	s.hallThink()
}

// inviteAsk is a question to this tablet with the line the invite card says before the yes (docs/play-together.md):
// with real dice on two tablets each player types their own throw, and the tablets cannot check it.
type inviteAsk struct {
	link.HallAsk
	Notice string `json:"notice"`
}

// lobbyView is the lobby as the screen gets it: the hall's view, its questions with their notice.
type lobbyView struct {
	link.HallView
	Asks []inviteAsk `json:"asks"`
}

func (s *server) sendLobby() {
	v := s.hall.View()
	lv := lobbyView{HallView: v, Asks: make([]inviteAsk, 0, len(v.Asks))}
	for _, a := range v.Asks {
		lv.Asks = append(lv.Asks, inviteAsk{HallAsk: a, Notice: s.askNotice(a.ID)})
	}
	s.out(outLobby, lv)
}

// askNotice: the question's options come from the asking tablet through the room; a dice game with real dice
// says so, a card game with home rules names the ones picked, and Crossword tiles names its language and length.
// The room carries the options as they are (room/lobby.go): no room change.
func (s *server) askNotice(id int) string {
	l := s.hall.Lobby()
	if l == nil {
		return ""
	}
	for _, a := range l.Asks {
		if a.ID != id || len(a.Opts) == 0 {
			continue
		}
		var o struct {
			Dice string `json:"dice"`
		}
		if json.Unmarshal(a.Opts, &o) == nil && o.Dice == table.DiceReal {
			return dicecore.RealTwo
		}
		switch a.Game {
		case "doppelkopf":
			return doppelkopf.HomeRules(a.Opts)
		case "skat":
			return skat.HomeRules(a.Opts)
		case "mystery":
			return mystery.HomeRules(a.Opts)
		case "crosstiles":
			return crosstiles.AskLine(a.Opts)
		}
	}
	return ""
}

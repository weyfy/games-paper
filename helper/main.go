// Games helper: the AppLoad backend of the app "Games". It holds the rules of every game, the chess engine
// and the save files; the QML screen only draws views and sends taps. It exits with the app. It never listens
// on the network: a linked game (link/) makes outgoing requests to a game room, only while its page is open.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"sync"
	"time"

	"gamespaper/kit"
	"gamespaper/link"
)

// Screen -> helper.
const (
	inReady = 1 // {}
	inOpen  = 2 // {game}: the saved game, else a new one with the defaults
	inNew   = 3 // {game, opts}
	inAct   = 4 // {game, act}
	inLeave = 5 // {game}: save, stop the tablet's thinking
	// 60 to 69 (and 160 to 169 below) are for games that talk to a server.
	inRoom = 60 // {address}: the game room's address, "host:port" or "" (link/)
	// 6, 7, 8 (and 106): records and tonight's sheet, records.go.
)

// Helper -> screen.
const (
	outList   = 101 // {games: [{id, title, blurb, saved}]}
	outView   = 102 // {game, seq, busy, thinking, view}
	outNotice = 105 // {text, error}
	outRoom   = 160 // {address, start}: the game room settings; start tells whether the helper can start it
	// 61, 161 and 162: playing together (together.go).
)

const defaultDir = "/home/root/.local/share/gamespaper"

type entry struct {
	g        kit.Game
	seq      uint64 // changes with every change of the game; a late result of older work is dropped
	busy     bool   // a new game is being made
	thinking bool
	cancel   context.CancelFunc
	saved    []byte // the bytes last written: an unchanged game is not written again
	left     bool   // the reader went back to the list from this game (soloBack)
}

type server struct {
	mu    sync.Mutex
	defs  map[string]kit.Def
	order []kit.Def
	st    store
	games map[string]*entry
	out   func(typ uint32, v any)
	seed  uint64
	fixed bool // the actor's --seed: each new game draws from the seed alone, not from the clock
	wg    sync.WaitGroup
	room  link.Settings
	saves int // save files written (tests count them)
	// Playing together (together.go): the lobby job, its running step, and the game page on screen.
	hall       *link.Hall
	hallBusy   bool
	hallHeld   bool // the running step is the held lobby request
	hallCancel context.CancelFunc
	hallSeq    uint64
	page       string
	// Records and tonight's sheet (records.go): loaded on first use; now is the clock (tests set it).
	rs  *recState
	now func() time.Time
}

func newServer(defs []kit.Def, dir string, out func(uint32, any)) *server {
	s := &server{defs: map[string]kit.Def{}, order: defs, st: newStore(dir), games: map[string]*entry{}, out: out,
		seed: uint64(time.Now().UnixNano())}
	for _, d := range defs {
		s.defs[d.ID] = d
	}
	s.hall = link.NewHall(link.Settings{}, tablets(defs))
	return s
}

type listItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Blurb string `json:"blurb"`
	Saved bool   `json:"saved"`
	// Ways: tablet (against the tablet), two (two people, one tablet), tablets (two tablets), from kit.Def.
	Ways []string `json:"ways"`
}

type viewMsg struct {
	Game     string `json:"game"`
	Seq      uint64 `json:"seq"`
	Busy     bool   `json:"busy"`
	Thinking bool   `json:"thinking"`
	View     any    `json:"view"`
}

type notice struct {
	Text  string `json:"text"`
	Error bool   `json:"error"`
}

type request struct {
	Game string          `json:"game"`
	Opts json.RawMessage `json:"opts,omitempty"`
	Act  json.RawMessage `json:"act,omitempty"`
	Back bool            `json:"back,omitempty"` // leave: back to the list (not the rules reader)
}

func (s *server) handle(typ uint32, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	game := "" // the game whose code runs: a fault stops only it (rescue.go)
	defer func() {
		if p := recover(); p != nil {
			s.fault(game, p)
		}
	}()
	if typ == inReady {
		s.sendList()
		s.sendRoom()
		s.sendLobby()
		s.sendRecords(nil)
		return
	}
	switch typ {
	case inEnd:
		s.ended(body)
		return
	case inTonight:
		s.tonight(body)
		return
	case inRecords:
		s.recordsMsg(body)
		return
	}
	if typ == inRoom {
		s.setRoom(body)
		return
	}
	if typ == inLobby {
		if !s.hall.On() {
			s.hall.SetSettings(s.room)
		}
		s.lobby(body)
		return
	}
	var r request
	if err := kit.Decode([]byte(body), &r); err != nil {
		s.out(outNotice, notice{"The screen sent a message the helper does not read.", true})
		return
	}
	def, ok := s.defs[r.Game]
	if !ok {
		s.out(outNotice, notice{"This game is not in this build.", true})
		return
	}
	game = def.ID
	switch typ {
	case inOpen:
		if e := s.games[def.ID]; e == nil || e.left {
			s.soloBack(def.ID, false)
		}
		e := s.games[def.ID]
		if e != nil {
			e.left = false
		}
		if e == nil {
			e = &entry{}
			s.games[def.ID] = e
			if data, err := s.st.load(def.ID); err == nil {
				if g, err := s.loadGame(def, data); err == nil {
					e.g = g
				} else {
					s.out(outNotice, notice{"The saved game did not load. " + keptText(s.st.setAside(def.ID)), true})
				}
			} else if !os.IsNotExist(err) {
				s.out(outNotice, notice{"The save file did not read. " + keptText(s.st.setAside(def.ID)), true})
			}
		}
		if e.g == nil && !e.busy {
			s.startNew(def, e, nil)
		}
		if c, ok := e.g.(kit.Clocked); ok {
			c.Resume()
		}
		s.page = def.ID
		s.sendView(def.ID, e)
		s.think(def.ID, e)
		s.hallThink()
	case inNew:
		s.soloBack(def.ID, true) // New takes the place of the lobby game, as it would of the tablet's own one
		e := s.games[def.ID]
		if e == nil {
			e = &entry{}
			s.games[def.ID] = e
		}
		if link.Wants(r.Opts) {
			s.startLinked(def, e, r.Opts)
		} else {
			s.startNew(def, e, r.Opts)
		}
		s.sendView(def.ID, e)
	case inAct:
		e := s.games[def.ID]
		if e == nil || e.g == nil || e.busy {
			s.out(outNotice, notice{"Wait a moment: the game is not ready.", false})
			return
		}
		s.stopThinking(e)
		if err := e.g.Act(r.Act); err != nil {
			s.out(outNotice, notice{err.Error(), false})
		} else {
			e.seq++
			s.persist(def.ID, e)
		}
		s.think(def.ID, e)
		s.sendView(def.ID, e)
	case inLeave:
		if e := s.games[def.ID]; e != nil {
			// The end of a linked game on its way (End it, then back to the list) finishes: it is one short
			// request with its own limit, and the other tablet reads why. Everything else stops.
			if l, ok := e.g.(interface{ Leaving() bool }); !ok || !l.Leaving() {
				s.stopThinking(e)
			}
			if c, ok := e.g.(kit.Clocked); ok {
				c.Pause()
			}
			if e.g != nil {
				s.persist(def.ID, e)
			}
			e.left = r.Back
		}
		if r.Back {
			s.soloBack(def.ID, false)
		}
		if s.page == def.ID {
			s.page = ""
		}
		if r.Back && s.hall.Asking(def.ID) { // back to the list: the question is taken back (not for Rules)
			s.hall.TakeBack()
		}
		s.hallThink()
		s.sendLobby()
	}
}

// startNew makes the game in the background: puzzle generators can take a moment on the tablet.
func (s *server) startNew(def kit.Def, e *entry, opts json.RawMessage) {
	s.stopThinking(e)
	e.seq++
	e.busy = true
	seq := e.seq
	s.seed++
	mix := uint64(time.Now().UnixNano())
	if s.fixed {
		mix = s.seed ^ 0x6a09e667f3bcc908
	}
	rnd := kit.Rand(s.seed, mix)
	if len(opts) == 0 {
		opts = json.RawMessage("{}")
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer s.rescue(def.ID) // runs after the Unlock below: it takes the lock itself
		g, err := def.New(opts, rnd)
		s.mu.Lock()
		defer s.mu.Unlock()
		if e.seq != seq {
			return
		}
		e.busy = false
		if err != nil {
			s.out(outNotice, notice{err.Error(), true})
			if e.g == nil { // the first New of this game failed: the page leaves "Making the game" and shows New
				s.sendView(def.ID, e)
				return
			}
		} else {
			e.g = g
			e.seq++
			s.persist(def.ID, e)
		}
		s.think(def.ID, e)
		s.sendView(def.ID, e)
	}()
}

func (s *server) think(id string, e *entry) {
	t, ok := e.g.(kit.Thinker)
	if !ok || e.busy || e.thinking {
		return
	}
	job := t.Think()
	if job == nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	e.thinking, e.cancel = true, cancel
	seq := e.seq
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer s.rescue(id) // runs after the Unlock below: it takes the lock itself
		apply := job(ctx)
		s.mu.Lock()
		defer s.mu.Unlock()
		if e.seq != seq || ctx.Err() != nil {
			return
		}
		e.thinking, e.cancel = false, nil
		if apply != nil {
			apply()
			e.seq++
			s.persist(id, e)
			s.fromGame(e)
		}
		s.think(id, e)
		// No result and the next job already runs (a linked game's held request ran out): the screen
		// shows the same as before, so it gets no message and draws nothing.
		if apply != nil || !e.thinking {
			s.sendView(id, e)
		}
	}()
}

func (s *server) stopThinking(e *entry) {
	if e.cancel != nil {
		e.cancel()
	}
	if e.thinking {
		e.seq++
	}
	e.thinking, e.cancel = false, nil
}

func (s *server) persist(id string, e *entry) {
	data, err := e.g.Save()
	if err == nil && bytes.Equal(data, e.saved) {
		return
	}
	if err == nil {
		err = s.st.save(id, data)
	}
	if err == nil {
		e.saved = data
		s.saves++
	}
	if err != nil && !errors.Is(err, errHeld) {
		s.out(outNotice, notice{"The game was not saved: " + err.Error(), true})
	}
}

func (s *server) sendList() {
	items := make([]listItem, 0, len(s.order))
	for _, d := range s.order {
		ways := d.Ways
		if ways == nil {
			ways = []string{}
		}
		items = append(items, listItem{d.ID, d.Title, d.Blurb, s.st.has(d.ID), ways})
	}
	s.out(outList, map[string]any{"games": items})
}

func (s *server) sendView(id string, e *entry) {
	m := viewMsg{Game: id, Seq: e.seq, Busy: e.busy, Thinking: e.thinking}
	if e.g != nil {
		m.View = e.g.View()
	}
	s.out(outView, m)
}

// stop ends every background job and saves every open game.
func (s *server) stop() {
	s.mu.Lock()
	ids := make([]string, 0, len(s.games))
	for id := range s.games {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		e := s.games[id]
		s.stopThinking(e)
		e.seq++
		if c, ok := e.g.(kit.Clocked); ok {
			c.Pause()
		}
		if e.g != nil && !e.busy {
			s.persist(id, e)
		}
	}
	s.leaveHall()
	s.mu.Unlock()
	s.wg.Wait()
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: entry <AppLoad socket path> | entry --check | entry --set DIR key=value ... | entry --actor "+actorPlans+" ...")
		os.Exit(2)
	}
	if os.Args[1] == "--set" && len(os.Args) >= 3 {
		if err := setSettings(os.Args[2], os.Args[3:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "games: --set:", err)
			os.Exit(1)
		}
		return
	}
	if os.Args[1] == "--actor" {
		os.Exit(actorMain(os.Args[2:], os.Stdin, os.Stdout, os.Stderr))
	}
	if os.Args[1] == "--check" {
		if err := selfCheck(registry(), os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "games: check:", err)
			os.Exit(1)
		}
		return
	}
	c, err := dialAppLoad(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "games: connect:", err)
		os.Exit(1)
	}
	dir := os.Getenv("GAMESPAPER_DATA")
	if dir == "" {
		dir = defaultDir
	}
	s := newServer(registry(), dir, func(typ uint32, v any) {
		b, err := json.Marshal(v)
		if err == nil {
			err = c.send(typ, string(b))
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "games: send:", err)
		}
	})
	s.loadRoom()
	buf := make([]byte, maxPacket)
	for {
		typ, body, err := c.recv(buf)
		if err != nil || typ == msgSystemTerminate {
			s.stop()
			return
		}
		if typ > 1000 {
			continue // AppLoad's own messages
		}
		s.handle(typ, body)
	}
}

// loadGame reads a save: a linked game's save holds only its seat in the room (link/), else the game's own.
func (s *server) loadGame(def kit.Def, data []byte) (kit.Game, error) {
	if link.IsPairedSave(data) {
		return link.LoadPaired(data, def, s.room)
	}
	if link.IsSave(data) {
		return link.Load(data, def, s.room)
	}
	return def.Load(data)
}

// startLinked makes a linked game: the rules run in the game room; Think makes the connection.
func (s *server) startLinked(def kit.Def, e *entry, opts json.RawMessage) {
	g, err := link.Start(def, opts, s.room)
	if err != nil {
		s.out(outNotice, notice{err.Error(), true})
		return
	}
	s.stopThinking(e)
	e.seq++
	e.busy = false
	e.g = g
	s.persist(def.ID, e)
	s.think(def.ID, e)
}

// loadRoom reads room.json at start; the lobby gets the same settings, so the Together tab knows the room.
func (s *server) loadRoom() {
	s.room = link.LoadSettings(s.st.dir)
	s.hall.SetSettings(s.room)
}

func (s *server) sendRoom() {
	s.out(outRoom, map[string]any{"address": s.room.Address, "start": s.room.Start != "", "name": s.room.Name})
}

// setRoom takes the room address from the screen and keeps it in room.json.
func (s *server) setRoom(body string) {
	var m struct {
		Address string `json:"address"`
	}
	if err := kit.Decode([]byte(body), &m); err != nil {
		s.out(outNotice, notice{"The screen sent a message the helper does not read.", true})
		return
	}
	next := s.room
	next.Address = m.Address
	if err := link.SaveSettings(s.st.dir, next); err != nil {
		s.out(outNotice, notice{err.Error(), true})
		return
	}
	s.room = link.LoadSettings(s.st.dir)
	if !s.hall.On() {
		s.hall.SetSettings(s.room)
	}
	s.sendRoom()
	s.sendLobby()
}

// Games helper: the AppLoad backend of the app "Games". It holds the rules of every game, the chess engine
// and the save files; the QML screen only draws views and sends taps. It uses no network and exits with the app.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"sync"
	"time"

	"gamespaper/kit"
)

// Screen -> helper.
const (
	inReady = 1 // {}
	inOpen  = 2 // {game}: the saved game, else a new one with the defaults
	inNew   = 3 // {game, opts}
	inAct   = 4 // {game, act}
	inLeave = 5 // {game}: save, stop the tablet's thinking
	// 60 to 69 (and 160 to 169 below) are kept free for a game that talks to a server (the drawing game). Not built.
)

// Helper -> screen.
const (
	outList   = 101 // {games: [{id, title, blurb, saved}]}
	outView   = 102 // {game, seq, busy, thinking, view}
	outNotice = 105 // {text, error}
)

const defaultDir = "/home/root/.local/share/gamespaper"

type entry struct {
	g        kit.Game
	seq      uint64 // changes with every change of the game; a late result of older work is dropped
	busy     bool   // a new game is being made
	thinking bool
	cancel   context.CancelFunc
}

type server struct {
	mu    sync.Mutex
	defs  map[string]kit.Def
	order []kit.Def
	st    store
	games map[string]*entry
	out   func(typ uint32, v any)
	seed  uint64
	wg    sync.WaitGroup
}

func newServer(defs []kit.Def, dir string, out func(uint32, any)) *server {
	s := &server{defs: map[string]kit.Def{}, order: defs, st: store{dir: dir}, games: map[string]*entry{}, out: out,
		seed: uint64(time.Now().UnixNano())}
	for _, d := range defs {
		s.defs[d.ID] = d
	}
	return s
}

type listItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Blurb string `json:"blurb"`
	Saved bool   `json:"saved"`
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
}

func (s *server) handle(typ uint32, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if typ == inReady {
		s.sendList()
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
	switch typ {
	case inOpen:
		e := s.games[def.ID]
		if e == nil {
			e = &entry{}
			s.games[def.ID] = e
			if data, err := s.st.load(def.ID); err == nil {
				if g, err := def.Load(data); err == nil {
					e.g = g
				} else {
					s.st.setAside(def.ID)
					s.out(outNotice, notice{"The saved game did not load. It is kept as " + def.ID + ".json.bad.", true})
				}
			} else if !os.IsNotExist(err) {
				s.st.setAside(def.ID)
				s.out(outNotice, notice{"The save file did not read. It is kept as " + def.ID + ".json.bad.", true})
			}
		}
		if e.g == nil && !e.busy {
			s.startNew(def, e, nil)
		}
		if c, ok := e.g.(kit.Clocked); ok {
			c.Resume()
		}
		s.sendView(def.ID, e)
		s.think(def.ID, e)
	case inNew:
		e := s.games[def.ID]
		if e == nil {
			e = &entry{}
			s.games[def.ID] = e
		}
		s.startNew(def, e, r.Opts)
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
			s.stopThinking(e)
			if c, ok := e.g.(kit.Clocked); ok {
				c.Pause()
			}
			if e.g != nil {
				s.persist(def.ID, e)
			}
		}
	}
}

// startNew makes the game in the background: puzzle generators can take a moment on the tablet.
func (s *server) startNew(def kit.Def, e *entry, opts json.RawMessage) {
	s.stopThinking(e)
	e.seq++
	e.busy = true
	seq := e.seq
	s.seed++
	rnd := kit.Rand(s.seed, uint64(time.Now().UnixNano()))
	if len(opts) == 0 {
		opts = json.RawMessage("{}")
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		g, err := def.New(opts, rnd)
		s.mu.Lock()
		defer s.mu.Unlock()
		if e.seq != seq {
			return
		}
		e.busy = false
		if err != nil {
			s.out(outNotice, notice{err.Error(), true})
			if e.g == nil {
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
		}
		s.think(id, e)
		s.sendView(id, e)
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
	if err == nil {
		err = s.st.save(id, data)
	}
	if err != nil {
		s.out(outNotice, notice{"The game was not saved: " + err.Error(), true})
	}
}

func (s *server) sendList() {
	items := make([]listItem, 0, len(s.order))
	for _, d := range s.order {
		items = append(items, listItem{d.ID, d.Title, d.Blurb, s.st.has(d.ID)})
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
	s.mu.Unlock()
	s.wg.Wait()
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: entry <AppLoad socket path> | entry --check")
		os.Exit(2)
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

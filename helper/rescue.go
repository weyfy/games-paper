package main

import (
	"fmt"
	"os"
	"runtime/debug"
)

// A fault in one game (a panic in its code) must not end the helper, and with it every game (T's O3).
// rescue stops the panic where a game's code runs: the screen's message (handle), the making of a new game
// (startNew) and the tablet's or the room's move (think). The game's save goes aside as <id>.json.bad, the
// game is dropped from memory, the player reads a notice, and every other game goes on. The next Open or
// New of that game starts a fresh one.
//
// rescue is deferred directly in a background job (defer s.rescue(id)): recover works only there. A panic
// while the job holds s.mu has already let it go (that Unlock is deferred later, so it runs first); rescue
// takes the lock itself. handle recovers inline, under its lock.
func (s *server) rescue(id string) {
	p := recover()
	if p == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fault(id, p)
}

func (s *server) fault(id string, p any) {
	fmt.Fprintf(os.Stderr, "games: fault in %q: %v\n%s", id, p, debug.Stack())
	if id == "" { // the lobby's own code: its step ends; the next one starts on the next message
		s.stopHall()
		s.out(outNotice, notice{"Something went wrong. The games go on.", true})
		return
	}
	if e := s.games[id]; e != nil {
		s.stopThinking(e)
		e.seq++ // a job still on its way finds a changed seq and does nothing
		delete(s.games, id)
	}
	s.st.setAside(id)
	if s.page == id {
		s.out(outView, viewMsg{Game: id})
	}
	s.out(outNotice, notice{"This game ran into a fault and stopped. Its save is kept as " + id +
		".json.bad. Tap New for a fresh game. The other games go on.", true})
	s.sendList()
}

package blunder

// api.go is the games-paper addition to the vendored Blunder engine (not part of upstream Blunder):
// a small, safe way in for the Games helper. Engine holds one search state; use it from one goroutine
// at a time; Stop may come from any goroutine.

import (
	"errors"
	"math"
	"sync"
	"sync/atomic"
)

var initOnce sync.Once

// Init fills Blunder's tables once per process.
func Init() {
	initOnce.Do(func() {
		InitBitboards()
		InitTables()
		InitZobrist()
		InitEvalBitboards()
		InitSearchTables()
	})
}

// Engine is one Blunder search with its own hash table.
type Engine struct {
	s     Search
	abort atomic.Bool
}

// New makes an engine with a hash table of ttMB megabytes.
func New(ttMB uint64) *Engine {
	Init()
	e := &Engine{}
	e.s.TT.Resize(ttMB, SearchEntrySize)
	e.s.Timer.Abort = &e.abort
	return e
}

// Stop ends a running search soon; the search returns its best move so far.
func (e *Engine) Stop() { e.abort.Store(true) }

// SetPosition sets the board from a FEN and moves in UCI notation (e2e4, e7e8q).
// The caller checks legality first; a move Blunder finds illegal is still an error here.
func (e *Engine) SetPosition(fen string, moves []string) error {
	if len(moves) > 400 {
		return errors.New("too many moves for the engine's history")
	}
	e.s.Setup(fen)
	for _, m := range moves {
		if len(m) < 4 || len(m) > 5 {
			return errors.New("bad move " + m)
		}
		mv := moveFromCoord(&e.s.Pos, m)
		if !e.s.Pos.DoMove(mv) {
			return errors.New("illegal move " + m)
		}
		e.s.AddHistory(e.s.Pos.Hash)
		e.s.Pos.StatePly--
	}
	return nil
}

// Best searches to maxDepth plies, for at most moveTime milliseconds (0 = no time limit) and maxNodes nodes
// (0 = no limit). It returns the move in UCI notation and the last full iteration's score in centipawns.
func (e *Engine) Best(maxDepth uint8, moveTime int64, maxNodes uint64) (string, int) {
	e.abort.Store(false)
	if maxNodes == 0 {
		maxNodes = math.MaxUint64
	}
	timeLeft := InfiniteTime
	if moveTime > 0 {
		timeLeft = NoValue
	}
	e.s.Timer.Setup(timeLeft, NoValue, moveTime, 0, maxDepth, maxNodes)
	e.s.lastScore = 0
	m := e.s.Search()
	if m == NullMove {
		return "", 0
	}
	return m.String(), int(e.s.lastScore)
}

// Scored is one move of the root with its score for the side to move, in centipawns.
type Scored struct {
	Move  string
	Score int
}

// RootScores scores every legal move of the position with a search of depth plies (1 = the move and the
// captures that follow it). The weaker levels of the Games app choose among these.
func (e *Engine) RootScores(depth int8) []Scored {
	e.abort.Store(false)
	e.s.Timer.Setup(InfiniteTime, NoValue, NoValue, 0, MaxDepth, math.MaxUint64)
	e.s.Timer.Start(e.s.Pos.Ply)
	e.s.side = e.s.Pos.SideToMove
	e.s.totalNodes = 0
	moves := genMoves(&e.s.Pos)
	var out []Scored
	for i := uint8(0); i < moves.Count; i++ {
		mv := moves.Moves[i]
		if !e.s.Pos.DoMove(mv) {
			e.s.Pos.UndoMove(mv)
			continue
		}
		e.s.AddHistory(e.s.Pos.Hash)
		pv := PVLine{}
		score := -e.s.negamax(depth-1, 1, -Inf, Inf, &pv, false, mv, NullMove, false)
		e.s.RemoveHistory()
		e.s.Pos.UndoMove(mv)
		if e.s.Timer.Stop {
			return nil
		}
		out = append(out, Scored{mv.String(), int(score)})
	}
	return out
}

// Nodes is the node count of the last search.
func (e *Engine) Nodes() uint64 { return e.s.totalNodes }

// LegalMoves lists Blunder's legal moves of the set position in UCI notation (tests compare it with ../rules).
func (e *Engine) LegalMoves() []string {
	moves := genMoves(&e.s.Pos)
	var out []string
	for i := uint8(0); i < moves.Count; i++ {
		mv := moves.Moves[i]
		if e.s.Pos.DoMove(mv) {
			out = append(out, mv.String())
		}
		e.s.Pos.UndoMove(mv)
	}
	return out
}

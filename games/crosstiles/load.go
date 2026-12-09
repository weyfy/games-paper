package crosstiles

import (
	"encoding/json"
	"errors"
	"slices"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// UnmarshalJSON reads a board of exactly N squares: a save with another board size is refused (a plain array
// would drop extra squares or fill missing ones with empty squares).
func (b *board) UnmarshalJSON(data []byte) error {
	var xs []int
	if err := json.Unmarshal(data, &xs); err != nil {
		return err
	}
	if len(xs) != N {
		return errors.New("the board has another size")
	}
	copy(b[:], xs)
	return nil
}

// load rebuilds a game from a save. The bytes come from a file: every number and every length is checked, the
// tiles must add up to the language's set, and every word on the board must be in the word list.
func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.Check(levels, true); err != nil {
		return nil, err
	}
	if err := g.valid(); err != nil {
		return nil, err
	}
	g.rnd = cards.Reseed()
	return g, nil
}

var errSave = kit.Errorf("bad save")

// valid checks a state from outside.
func (g *state) valid() error {
	if g.Lang != "de" && g.Lang != "en" {
		return errSave
	}
	nl := len(alphabets[g.Lang])
	bad := func(ok bool) bool { return !ok }
	if bad(g.First >= 0 && g.First <= 1 && g.Turn >= 0 && g.Turn <= 1 && g.Moves >= 0 && g.Moves <= maxMoves &&
		g.Turns >= 0 && g.Turns <= maxMoves && g.Idle >= 0 && g.Idle <= R.Passes &&
		g.Final >= -1 && g.Final <= 2*R.LastTurns && len(g.Lines) <= R.MaxLines) {
		return errSave
	}
	// The tiles: board, racks and bag together are exactly the game's set.
	var want, have [32]int
	wantBlanks, haveBlanks := 0, 0
	for _, t := range bagFor(g.Lang, g.Short) {
		if t == blankTile {
			wantBlanks++
		} else {
			want[t]++
		}
	}
	tile := func(t int) bool {
		switch {
		case t == blankTile:
			haveBlanks++
		case t >= 0 && t < nl:
			have[t]++
		default:
			return false
		}
		return true
	}
	if len(g.Bag) > len(bagFor(g.Lang, g.Short)) {
		return errSave
	}
	for _, t := range g.Bag {
		if !tile(t) {
			return errSave
		}
	}
	for s := 0; s < 2; s++ {
		if len(g.Racks[s]) > R.Rack || len(g.Bag) > 0 && len(g.Racks[s]) != R.Rack {
			return errSave
		}
		for _, t := range g.Racks[s] {
			if !tile(t) {
				return errSave
			}
		}
	}
	for _, x := range g.Board {
		switch {
		case x == 0:
		case x > 0 && x <= nl:
			have[x-1]++
		case x < 0 && x >= -nl:
			haveBlanks++
		default:
			return errSave
		}
	}
	if have != want || haveBlanks != wantBlanks {
		return errSave
	}
	// The board: joined to the centre, and every run of two or more tiles a word of the list.
	if err := g.boardOK(); err != nil {
		return err
	}
	// The bag empty: the last turns run; else none.
	if len(g.Bag) > 0 && g.Final != -1 || len(g.Bag) == 0 && !g.Over && g.Final < 1 {
		return errSave
	}
	// Tiles put this turn: only by the seat on turn, from its rack, each once, on free squares.
	for s := 0; s < 2; s++ {
		if len(g.Pend[s]) > 0 && (s != g.Turn || g.Over || g.Mode == cards.Same && g.Cover) || len(g.Pend[s]) > len(g.Racks[s]) {
			return errSave
		}
		tiles, sqs := map[int]bool{}, map[int]bool{}
		for _, p := range g.Pend[s] {
			if p.Tile < 0 || p.Tile >= len(g.Racks[s]) || tiles[p.Tile] || p.Sq < 0 || p.Sq >= N || sqs[p.Sq] ||
				g.Board[p.Sq] != 0 || p.L < 0 || p.L >= nl {
				return errSave
			}
			if t := g.Racks[s][p.Tile]; t != blankTile && t != p.L {
				return errSave
			}
			tiles[p.Tile], sqs[p.Sq] = true, true
		}
	}
	for _, l := range g.Lines {
		if !l.ok(g.Lang) {
			return errSave
		}
	}
	for s := 0; s < 2; s++ {
		if g.Scores[s] < -maxScore || g.Scores[s] > maxScore || g.Left[s] < 0 || g.Left[s] > 10*R.Rack {
			return errSave
		}
	}
	// Four turns in a row without a tile end the game.
	if g.Idle >= R.Passes && !g.Over {
		return errSave
	}
	// The scores: a lay never takes points, so a score is at least 0 until the end takes the tiles left on the
	// rack off (Left, their points); and each tile on the board counted its points once when it was laid.
	onBoard := 0
	for sq := range N {
		if g.Board[sq] > 0 {
			onBoard += g.vals()[g.Board[sq]-1]
		}
	}
	for s := 0; s < 2; s++ {
		if g.Over && g.Left[s] != rackPoints(g.vals(), g.Racks[s]) || g.Scores[s]+g.Left[s] < 0 {
			return errSave
		}
	}
	if g.Scores[0]+g.Left[0]+g.Scores[1]+g.Left[1] < onBoard {
		return errSave
	}
	if g.Cover && g.Mode != cards.Same || g.Cover && g.Over {
		return errSave
	}
	if g.Winner < -1 || g.Winner > 1 || !g.Over && (g.Winner != -1 || g.Left != [2]int{}) ||
		g.Over && g.Winner != kit.Lead(g.Scores[0], g.Scores[1]) {
		return errSave
	}
	return nil
}

// rackPoints: the points of the tiles of a rack (a blank has none).
func rackPoints(vals []int, rack []int) int {
	n := 0
	for _, t := range rack {
		if t != blankTile {
			n += vals[t]
		}
	}
	return n
}

// boardOK: the tiles on the board touch each other and the centre, and every run of two or more is a word.
func (g *state) boardOK() error {
	b := &g.Board
	if b.empty() {
		return nil
	}
	if !b.filled(centre) {
		return errSave
	}
	seen := map[int]bool{centre: true}
	todo := []int{centre}
	for len(todo) > 0 {
		sq := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		for d := 0; d < 2; d++ {
			for _, k := range []int{-1, 1} {
				if q := inLine(sq, d, k); q >= 0 && b.filled(q) && !seen[q] {
					seen[q] = true
					todo = append(todo, q)
				}
			}
		}
	}
	d := dictFor(g.Lang)
	for sq := 0; sq < N; sq++ {
		if !b.filled(sq) {
			continue
		}
		if !seen[sq] {
			return errSave
		}
		for dir := 0; dir < 2; dir++ {
			if q := inLine(sq, dir, -1); q >= 0 && b.filled(q) {
				continue // not the start of a run
			}
			var ls []uint8
			for q := sq; q >= 0 && b.filled(q); q = inLine(q, dir, 1) {
				ls = append(ls, b.letterAt(q))
			}
			if len(ls) >= 2 && !d.has(ls) {
				return kit.Errorf("bad save: a word on the board is not in the word list")
			}
		}
	}
	return nil
}

// ok: a line of a save or a view is one the game could have written.
func (l line) ok(lang string) bool {
	if l.Seat < 0 || l.Seat > 1 || !slices.Contains([]string{"lay", "swap", "pass"}, l.Kind) ||
		len(l.Words) != len(l.Points) || len(l.Words) > R.Rack+1 || l.Tiles < 0 || l.Tiles > R.Rack ||
		len(l.Sqs) > R.Rack || l.Total < 0 || l.Total > maxScore || l.Many < 0 || l.Cross < 0 {
		return false
	}
	for _, w := range l.Words {
		if !okWord(lang, w) {
			return false
		}
	}
	for _, p := range l.Points {
		if p < 0 || p > maxScore {
			return false
		}
	}
	for _, sq := range l.Sqs {
		if sq < 0 || sq >= N {
			return false
		}
	}
	return true
}

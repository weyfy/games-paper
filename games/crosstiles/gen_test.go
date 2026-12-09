package crosstiles

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"gamespaper/games/wordlists"
)

// smallDict: the words of the game's list of 2 to 6 letters made only of the letters in abc, every keep-th one,
// as a small dictionary for the slow search.
func smallDict(lang, abc string, keep int) (*dict, map[string]bool, []uint8) {
	var ws []string
	set := map[string]bool{}
	i := 0
	for _, w := range strings.Fields(wordlists.TileList(lang)) {
		if n := len([]rune(w)); n > 6 || strings.Trim(w, abc) != "" {
			continue
		}
		i++
		if i%keep == 0 {
			ws = append(ws, w)
			set[w] = true
		}
	}
	var ls []uint8
	for _, r := range abc {
		ls = append(ls, uint8(letterIndex(lang, r)))
	}
	return build(lang, strings.Join(ws, "\n")+"\n"), set, ls
}

// slowMoves: every move of rack on b, found the plain way: from every square, in both directions, every order of
// every choice of rack tiles on the next empty squares (a blank as each letter of abc), kept if the rules take it
// and the list holds each word. The keys of the moves.
func slowMoves(lang string, b *board, rack []int, set map[string]bool, abc []uint8) map[string]bool {
	vals := tables[lang].Values
	out := map[string]bool{}
	used := make([]bool, len(rack))
	var ps []put
	var grow func(sq, dir int)
	try := func() {
		r, err := words(b, ps, vals)
		if err != nil {
			return
		}
		for _, w := range r.Words {
			if !set[decode(lang, w.Letters)] {
				return
			}
		}
		out[key(ps)] = true
	}
	grow = func(sq, dir int) {
		// The next empty square from sq on.
		for sq >= 0 && b.filled(sq) {
			sq = inLine(sq, dir, 1)
		}
		if sq < 0 {
			return
		}
		for i, t := range rack {
			if used[i] {
				continue
			}
			used[i] = true
			letters := []uint8{uint8(max(t, 0))}
			if t == blankTile {
				letters = abc
			}
			for _, l := range letters {
				ps = append(ps, put{Sq: sq, L: l, Blank: t == blankTile})
				try()
				grow(inLine(sq, dir, 1), dir)
				ps = ps[:len(ps)-1]
			}
			used[i] = false
		}
	}
	for sq := 0; sq < N; sq++ {
		if b.filled(sq) {
			continue
		}
		for dir := 0; dir < 2; dir++ {
			grow(sq, dir)
		}
	}
	return out
}

// fastMoves: the keys of the moves the game's search finds (no cap).
func fastMoves(lang string, d *dict, b *board, rack []int) map[string]bool {
	out := map[string]bool{}
	newSearch(d, b, tables[lang].Values, rack, 1<<40).run(func(ps []put) { out[key(ps)] = true })
	return out
}

// randomRack: n tiles of the letters abc, each a blank with the chance pb.
func randomRack(rnd *rand.Rand, abc []uint8, n int, pb float64) []int {
	var r []int
	for range n {
		if rnd.Float64() < pb {
			r = append(r, blankTile)
		} else {
			r = append(r, int(abc[rnd.IntN(len(abc))]))
		}
	}
	return r
}

// randomBoard: a board after up to moves random moves of the search with racks of abc.
func randomBoard(rnd *rand.Rand, lang string, d *dict, abc []uint8, moves int) board {
	var b board
	for range rnd.IntN(moves + 1) {
		var all [][]put
		newSearch(d, &b, tables[lang].Values, randomRack(rnd, abc, 7, 0.1), 1<<40).run(func(ps []put) {
			all = append(all, slices.Clone(ps))
		})
		if len(all) == 0 {
			continue
		}
		for _, p := range all[rnd.IntN(len(all))] {
			b[p.Sq] = p.cell()
		}
	}
	return b
}

// The search finds exactly the moves of the slow, plain search, on 500 random positions (250 per language, small
// dictionaries, racks of 1 to 4 tiles, blanks too).
func TestSearchEqualsSlowSearch(t *testing.T) {
	rnd := rand.New(rand.NewPCG(6, 3))
	total, positions := 0, 0
	for _, c := range []struct{ lang, abc string }{{"en", "aeinorst"}, {"de", "aeinrstäu"}} {
		d, set, abc := smallDict(c.lang, c.abc, 3)
		if d.words < 100 {
			t.Fatalf("%s: small dictionary of %d words", c.lang, d.words)
		}
		for i := 0; i < 250; i++ {
			b := randomBoard(rnd, c.lang, d, abc, 8)
			rack := randomRack(rnd, abc, 1+rnd.IntN(4), 0.15)
			fast := fastMoves(c.lang, d, &b, rack)
			slow := slowMoves(c.lang, &b, rack, set, abc)
			positions++
			total += len(slow)
			for k := range slow {
				if !fast[k] {
					t.Fatalf("%s position %d, rack %v: the search misses a move the slow search finds (%v)", c.lang, i, rack, unkey(k))
				}
			}
			for k := range fast {
				if !slow[k] {
					t.Fatalf("%s position %d, rack %v: the search finds a move the slow search refuses (%v)", c.lang, i, rack, unkey(k))
				}
			}
		}
	}
	if total < 5000 {
		t.Fatalf("only %d moves on %d positions", total, positions)
	}
	t.Logf("%d positions, %d moves, all equal", positions, total)
}

func unkey(k string) []put {
	var ps []put
	for _, r := range k {
		x := int(r) - 1
		ps = append(ps, put{Sq: x >> 8, L: uint8(x >> 1 & 127), Blank: x&1 == 1})
	}
	return ps
}

// simpleScore counts a move a second, plain way: every row and column of the new board, each run of two or more
// tiles that holds a new tile is a word; its letters count (a blank nothing, a new letter on a letter square
// twice), each new plus square adds 5, each new word square doubles the word. Then 3, 8, 15 or 30 points more for
// 5, 6, 7 or 8 tiles and 2 for each word past the first.
func simpleScore(b *board, ps []put, vals []int) (int, []string) {
	nb := *b
	fresh := map[int]bool{}
	for _, p := range ps {
		nb[p.Sq] = p.cell()
		fresh[p.Sq] = true
	}
	total, n := 0, 0
	var ws []string
	score := func(sqs []int) {
		hasNew := false
		for _, q := range sqs {
			hasNew = hasNew || fresh[q]
		}
		if len(sqs) < 2 || !hasNew {
			return
		}
		sum, mul := 0, 1
		var w []byte
		for _, q := range sqs {
			l := nb.letterAt(q)
			w = append(w, 'a'+l)
			v := vals[l]
			if nb[q] < 0 {
				v = 0
			}
			if fresh[q] {
				switch squares[q] {
				case letter2:
					v *= 2
				case plus5:
					sum += 5
				case word2:
					mul *= 2
				}
			}
			sum += v
		}
		total += sum * mul
		n++
		ws = append(ws, string(w))
	}
	for line := 0; line < 13; line++ {
		for _, dir := range []int{0, 1} {
			var run []int
			for k := 0; k <= 13; k++ {
				sq := -1
				if k < 13 {
					if dir == 0 {
						sq = line*13 + k
					} else {
						sq = k*13 + line
					}
				}
				if sq >= 0 && nb[sq] != 0 {
					run = append(run, sq)
					continue
				}
				score(run)
				run = nil
			}
		}
	}
	total += map[int]int{5: 3, 6: 8, 7: 15, 8: 30}[len(ps)]
	total += 2 * max(n-1, 0)
	slices.Sort(ws)
	return total, ws
}

// The points of words equal the plain count of simpleScore for every move the search finds on 300 random positions
// with full racks of the whole list's letters.
func TestScoreEqualsSimpleCount(t *testing.T) {
	rnd := rand.New(rand.NewPCG(8, 1))
	n := 0
	for _, lang := range []string{"en", "de"} {
		d := dictFor(lang)
		vals := tables[lang].Values
		abc := []uint8{}
		for l := range alphabets[lang] {
			abc = append(abc, uint8(l))
		}
		bag := bagFor(lang, false)
		for i := 0; i < 150; i++ {
			b := randomBoard(rnd, lang, d, abc[:20], 10)
			rack := make([]int, R.Rack)
			for j := range rack {
				rack[j] = bag[rnd.IntN(len(bag))]
			}
			newSearch(d, &b, vals, rack, 300_000).run(func(ps []put) {
				r, err := words(&b, ps, vals)
				if err != nil {
					t.Fatalf("a found move is refused: %v", err)
				}
				want, ws := simpleScore(&b, ps, vals)
				var got []string
				for _, w := range r.Words {
					got = append(got, string(letterBytes(w.Letters)))
				}
				slices.Sort(got)
				if r.Total != want || !slices.Equal(got, ws) {
					t.Fatalf("%s: move %v scores %d %v, the plain count %d %v", lang, ps, r.Total, got, want, ws)
				}
				n++
			})
		}
	}
	if n < 20000 {
		t.Fatalf("only %d moves", n)
	}
	t.Logf("%d moves, all equal", n)
}

func letterBytes(ls []uint8) []byte {
	out := make([]byte, len(ls))
	for i, l := range ls {
		out[i] = 'a' + l
	}
	return out
}

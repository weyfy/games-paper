package delta

import (
	"math/rand/v2"
	"slices"
)

// The board: 24 six-sided tiles in rows that fan out to the sea. Row 0 meets the sea at the river mouth; the
// rows above go up the river and get narrower. Each tile has a place in half-tile steps (X2); a tile touches
// the tiles beside it in its row (X2 two apart) and those in the next rows one half step away.

// N is the number of tiles.
const N = 24

type spot struct {
	Row int
	X2  int // the centre, in half tile widths from the left edge of the widest row
}

var (
	spots  []spot    // tile places, row by row from the mouth, left to right
	near   [N][]int  // the tiles each tile touches
	edges  [][2]int  // the channels between two tiles, as tile pairs a < b, in a fixed order
	edgeOf [N][]int  // the channels around each tile
	starts [2][2]int // the start tiles of each seat (a hut each), mirror images
	left   []int     // the tiles of the left half; mirror gives the right half
	middle []int     // the middle tile of each row with an odd count: on nobody's side
)

func init() {
	for r, n := range R.Rows {
		widest := R.Rows[0]
		first := widest - n + 1 // the row is centred over the widest row
		for i := 0; i < n; i++ {
			spots = append(spots, spot{r, first + 2*i})
		}
	}
	if len(spots) != N {
		panic("delta: the rows do not make 24 tiles")
	}
	for a := 0; a < N; a++ {
		for b := a + 1; b < N; b++ {
			dr, dx := spots[b].Row-spots[a].Row, spots[b].X2-spots[a].X2
			if dr == 0 && (dx == 2 || dx == -2) || (dr == 1 || dr == -1) && (dx == 1 || dx == -1) {
				near[a] = append(near[a], b)
				near[b] = append(near[b], a)
				edgeOf[a] = append(edgeOf[a], len(edges))
				edgeOf[b] = append(edgeOf[b], len(edges))
				edges = append(edges, [2]int{a, b})
			}
		}
	}
	// Seat 0 starts near the left bank, seat 1 near the right bank: the second tile of the mouth row and the
	// tile above it.
	starts[0] = [2]int{at(0, 1), at(1, 1)}
	starts[1] = [2]int{at(0, R.Rows[0]-2), at(1, R.Rows[1]-2)}
	for t, x := range spots {
		switch {
		case mirror(t) == t:
			middle = append(middle, t)
		case x.X2 < R.Rows[0]:
			left = append(left, t)
		}
	}
	if 2*len(left)+len(middle) != N || starts[1] != [2]int{mirror(starts[0][0]), mirror(starts[0][1])} {
		panic("delta: the board is not a mirror image")
	}
}

// at is the tile number of row r, place i.
func at(r, i int) int {
	t := 0
	for k := 0; k < r; k++ {
		t += R.Rows[k]
	}
	return t + i
}

// mirror is the tile at the same place seen from the other bank.
func mirror(t int) int {
	s := spots[t]
	for u, x := range spots {
		if x.Row == s.Row && x.X2 == 2*R.Rows[0]-s.X2 {
			return u
		}
	}
	return t
}

// edgeIndex: the channel between tiles a and b, or -1.
func edgeIndex(a, b int) int {
	if a > b {
		a, b = b, a
	}
	for _, e := range edgeOf[a] {
		if edges[e] == [2]int{a, b} {
			return e
		}
	}
	return -1
}

// pairs: the six ways to choose two seasons of four, as bit sets (spring is bit 0).
var pairs = []int{0b0011, 0b0101, 0b1001, 0b0110, 0b1010, 0b1100}

// land is the face of a tile: its good and the seasons it pays (a bit set).
type land struct {
	Good    int `json:"good"`
	Seasons int `json:"seasons"`
}

// faces: the 24 faces there are: each good once with each pair of seasons. A deal uses 13 of them (mirrorDeal).
func faces() []land {
	var out []land
	for g := 0; g < 4; g++ {
		for _, p := range pairs {
			out = append(out, land{g, p})
		}
	}
	return out
}

// maxDeals caps the shuffles of a deal; the test TestDealIsFair shows that a fair deal comes long before.
const maxDeals = 400

// deal lays the faces out: a fair deal (fair) from rnd. It returns the tries it took. Each try lays a mirrored
// board (mirrorDeal); the rest of fair is left to the shuffle.
func deal(rnd *rand.Rand) ([N]land, int) {
	for try := 1; ; try++ {
		b := mirrorDeal(rnd)
		if fair(b) || try == maxDeals {
			return b, try
		}
	}
}

// mirrorDeal: a board that is its own mirror image. Each tile of the left half and its mirror tile on the right
// share a face; the middle tiles have faces of their own. One good, drawn, lies on both middle tiles and on two
// mirrored pairs, each other good on three pairs, so each good is on six tiles; no face is on more than one pair
// or middle tile (sameFaces checks a save the same way). Each good pays in every season: the middle good on three
// tiles a season (two pairs of seasons that make up the year on the pairs, the other two on the middle tiles),
// each other good on two or four (its three pairs of seasons cover the year, none of the four seasons three times).
func mirrorDeal(rnd *rand.Rand) [N]land {
	m := rnd.IntN(4)
	var two, one []land
	for g := 0; g < 4; g++ {
		var ps []int
		if g == m {
			// pairs[i] and pairs[5-i] make up the year.
			i := rnd.IntN(3)
			j := (i + 1 + rnd.IntN(2)) % 3
			ps = []int{pairs[i], pairs[5-i], pairs[j], pairs[5-j]}
		} else {
			for {
				ps = slices.Clone(pairs)
				rnd.Shuffle(len(ps), func(i, j int) { ps[i], ps[j] = ps[j], ps[i] })
				ps = ps[:3]
				if evenYear(ps) {
					break
				}
			}
		}
		n := 3
		if g == m {
			for _, p := range ps[2:] {
				one = append(one, land{g, p})
			}
			n = 2
		}
		for _, p := range ps[:n] {
			two = append(two, land{g, p})
		}
	}
	rnd.Shuffle(len(two), func(i, j int) { two[i], two[j] = two[j], two[i] })
	var b [N]land
	for i, t := range left {
		b[t], b[mirror(t)] = two[i], two[i]
	}
	for i, t := range middle {
		b[t] = one[i]
	}
	return b
}

// evenYear: three pairs of seasons that hold every season once or twice.
func evenYear(ps []int) bool {
	for q := 0; q < 4; q++ {
		n := 0
		for _, p := range ps {
			n += p >> q & 1
		}
		if n < 1 || n > 2 {
			return false
		}
	}
	return true
}

// sameFaces tells whether a board is laid as mirrorDeal lays it: a valid face on every tile, each tile the same
// as its mirror tile, the faces of the left half and the middle tiles all different, and each good on six tiles.
func sameFaces(b [N]land) bool {
	seen := map[land]bool{}
	var count [4]int
	for t, x := range b {
		if x.Good < 0 || x.Good > 3 || !slices.Contains(pairs, x.Seasons) || b[mirror(t)] != x {
			return false
		}
		count[x.Good]++
		if spots[t].X2 <= R.Rows[0] {
			if seen[x] {
				return false
			}
			seen[x] = true
		}
	}
	return count == [4]int{N / 4, N / 4, N / 4, N / 4}
}

// fair tells whether a deal starts both seats alike:
//   - the two start tiles of a seat pay two different goods, and in each season both seats' start tiles pay the
//     same number of goods;
//   - among the open tiles that touch a seat's start tiles, each seat finds at least three kinds of goods, and
//     of each good the two seats find counts at most one apart.
func fair(b [N]land) bool {
	var paid [2][4]int
	var found [2][4]int
	for s := 0; s < 2; s++ {
		a, c := starts[s][0], starts[s][1]
		if b[a].Good == b[c].Good {
			return false
		}
		for _, t := range starts[s] {
			for q := 0; q < 4; q++ {
				if b[t].Seasons&(1<<q) != 0 {
					paid[s][q]++
				}
			}
		}
		seen := map[int]bool{}
		for _, t := range starts[s] {
			for _, u := range near[t] {
				if spots[u].Row < R.OpenRows && !slices.Contains(starts[s][:], u) && !seen[u] {
					seen[u] = true
					found[s][b[u].Good]++
				}
			}
		}
		kinds := 0
		for g := 0; g < 4; g++ {
			if found[s][g] > 0 {
				kinds++
			}
		}
		if kinds < 3 {
			return false
		}
	}
	for g := 0; g < 4; g++ {
		if paid[0][g] != paid[1][g] || found[0][g]-found[1][g] > 1 || found[1][g]-found[0][g] > 1 {
			return false
		}
	}
	return true
}

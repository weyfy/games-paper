package dicesheets

import (
	"fmt"
	"math"
	"os"
	"testing"
	"time"

	"gamespaper/kit"
)

// play fills one sheet with a policy: level 0 writes at random.
func play(level int, rolls [Rounds][3]int, seed uint64) [Cells]int {
	r := kit.Rand(seed, 7)
	var sheet [Cells]int
	for _, d := range rolls {
		var m move
		if level == 0 {
			ms := moves(&sheet, d)
			m = ms[r.IntN(len(ms))]
		} else {
			m, _ = choose(sheet, d, level, r)
		}
		sheet[m.cell] = m.n
	}
	return sheet
}

// TestTune is simulated play for tuning the points of the patterns (score.go). It runs only when asked:
// DICESHEETS_TUNE=1 go test -timeout 30m -run Tune -v ./games/dicesheets/
func TestTune(t *testing.T) {
	if os.Getenv("DICESHEETS_TUNE") == "" {
		t.Skip("tuning runs only when asked")
	}
	keep := Points
	defer func() { Points, potential = keep, buildPotential() }()
	// The tables tried last (in the order pair, run of 3, three alike, run of 4, four alike). Earlier rounds
	// tried a "two pairs" pattern at 3 and 4 points: good play made it in 2 to 4 % of the lines, so it went.
	configs := [][kinds]int{
		{0, 1, 2, 4, 6, 8},
		{0, 1, 3, 5, 6, 8},
		{0, 1, 2, 5, 6, 10}, // chosen
		{0, 2, 3, 5, 6, 8},
	}
	for _, c := range configs {
		Points, potential = c, buildPotential()
		fmt.Printf("points %v (pair, run3, three, run4, four)\n", c[1:])
		games := map[int]int{0: 1500, 1: 1500, 2: 1500, 3: 80}
		sheets := map[int][][Cells]int{}
		for _, level := range []int{0, 1, 2, 3} {
			var sum, sq float64
			var freq [kinds]int
			n := games[level]
			start := time.Now()
			for i := range n {
				r := kit.Rand(uint64(i), 99)
				var rolls [Rounds][3]int
				for k := range rolls {
					rolls[k] = roll3(r)
				}
				sheet := play(level, rolls, uint64(i))
				sheets[level] = append(sheets[level], sheet)
				s := float64(total(&sheet))
				sum, sq = sum+s, sq+s*s
				for l := range 8 {
					freq[lineScore(&sheet, l)]++
				}
			}
			mean := sum / float64(n)
			fmt.Printf("  level %d: mean %4.1f sd %3.1f (%v a game) ", level, mean, math.Sqrt(sq/float64(n)-mean*mean),
				(time.Since(start) / time.Duration(n)).Round(time.Microsecond))
			for k := 1; k < kinds; k++ {
				fmt.Printf(" %s %.0f%%", Names[k], 100*float64(freq[k])/float64(8*n))
			}
			fmt.Println()
		}
		// Head to head on the same rolls: the first n games of each level used the same rolls (seed i).
		for _, p := range [][2]int{{1, 0}, {2, 1}, {3, 2}} {
			w, l := 0, 0
			for i := range games[3] {
				a, b := total(&sheets[p[0]][i]), total(&sheets[p[1]][i])
				if a > b {
					w++
				} else if a < b {
					l++
				}
			}
			fmt.Printf("  level %d against %d, same rolls: won %d, lost %d of %d\n", p[0], p[1], w, l, games[3])
		}
	}
}

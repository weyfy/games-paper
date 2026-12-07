package tenthousand

// The scoring table (rules.md has it for the players). Every combination counts only inside one throw.
//
//	one 1                         100
//	one 5                          50
//	three 1s                     1000
//	three 2s, 3s, 4s, 5s, 6s      200, 300, 400, 500, 600
//	four alike                   1000
//	five alike                   2000
//	six alike                    3000
//	three pairs (six dice)       1500 (four alike and a pair count as three pairs)
//	1 2 3 4 5 6 (six dice)       2500
//
// Dice set aside must all score. A set of dice scores the best way it can be split into these combinations.

// Counts is how many dice show each face: Counts[f] for f = 1..6; Counts[0] stays 0.
type Counts [7]int

func countsOf(d []int) Counts {
	var c Counts
	for _, x := range d {
		c[x]++
	}
	return c
}

func (c Counts) n() int { return c[1] + c[2] + c[3] + c[4] + c[5] + c[6] }

func (c Counts) key() int {
	k := 0
	for f := 1; f <= 6; f++ {
		k = k*7 + c[f]
	}
	return k
}

var scoreMemo = func() []int {
	m := make([]int, 7*7*7*7*7*7)
	for i := range m {
		m[i] = -2
	}
	return m
}()

// init fills the memo for every set of at most six dice, so that later calls only read it (games run in
// parallel in the helper).
func init() {
	var walk func(f int, c Counts)
	walk = func(f int, c Counts) {
		if c.n() > 6 {
			return
		}
		if f > 6 {
			Score(c)
			return
		}
		for x := 0; x <= 6; x++ {
			c[f] = x
			walk(f+1, c)
		}
	}
	walk(1, Counts{})
}

// Score is the points of dice that are set aside together from one throw, or -1 when a die among them does
// not score.
func Score(c Counts) int {
	if c.n() > 6 {
		return -1
	}
	k := c.key()
	if s := scoreMemo[k]; s != -2 {
		return s
	}
	s := score(c)
	scoreMemo[k] = s
	return s
}

func kindValue(f, k int) int {
	switch k {
	case 3:
		if f == 1 {
			return 1000
		}
		return f * 100
	case 4:
		return 1000
	case 5:
		return 2000
	}
	return 3000
}

func score(c Counts) int {
	n := c.n()
	if n == 0 {
		return 0
	}
	best := -1
	if n == 6 {
		straight, pairs := true, 0
		for f := 1; f <= 6; f++ {
			if c[f] != 1 {
				straight = false
			}
			if c[f]%2 != 0 {
				pairs = -100
			}
			pairs += c[f] / 2
		}
		if straight {
			best = 2500
		}
		if pairs == 3 {
			best = max(best, 1500)
		}
	}
	for f := 1; f <= 6; f++ {
		for k := 3; k <= c[f]; k++ {
			r := c
			r[f] -= k
			if s := Score(r); s >= 0 {
				best = max(best, kindValue(f, k)+s)
			}
		}
	}
	for _, f := range []int{1, 5} {
		if c[f] > 0 {
			r := c
			r[f]--
			if s := Score(r); s >= 0 {
				v := 100
				if f == 5 {
					v = 50
				}
				best = max(best, v+s)
			}
		}
	}
	return best
}

// bestKeeps is a throw's best keep per number of dice kept: Scores(c)[m] is the most points from keeping m of the
// dice, -1 when no m dice score together. [0] is 0.
func bestKeeps(c Counts) [7]int {
	var out [7]int
	for i := range out {
		out[i] = -1
	}
	out[0] = 0
	var walk func(f int, k Counts)
	walk = func(f int, k Counts) {
		if f > 6 {
			if m := k.n(); m > 0 {
				out[m] = max(out[m], Score(k))
			}
			return
		}
		for x := 0; x <= c[f]; x++ {
			k[f] = x
			walk(f+1, k)
		}
	}
	walk(1, Counts{})
	return out
}

// Scoring tells whether a throw has any die that scores (else the turn is lost).
func Scoring(c Counts) bool {
	b := bestKeeps(c)
	for m := 1; m <= 6; m++ {
		if b[m] > 0 {
			return true
		}
	}
	return false
}

// takes gives the points of every subset of the throw by bit mask (bit i: die i), -1 when it does not score;
// mask 0 gives -1 (nothing kept).
func takes(d []int) []int {
	out := make([]int, 1<<len(d))
	out[0] = -1
	for m := 1; m < len(out); m++ {
		var c Counts
		for i, x := range d {
			if m&(1<<i) != 0 {
				c[x]++
			}
		}
		out[m] = Score(c)
	}
	return out
}

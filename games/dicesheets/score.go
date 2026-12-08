package dicesheets

// The sheet: 4 x 4 cells, cell = row*4 + col. Eight lines score: four rows and four columns. A line scores its
// best pattern; the order of the numbers in a line does not count.

// Line patterns and their points (tuned by simulated play: tune_test.go).
const (
	Nothing = iota
	Pair
	RunThree
	ThreeAlike
	RunFour
	FourAlike
	kinds
)

// Points of each pattern. Simulated play chose them (tune_test.go): every pattern shows up in good play, and
// each level of the tablet beats the one below it on the same rolls. A "two pairs" pattern was tried and
// dropped: good play hardly ever made it.
var Points = [kinds]int{Nothing: 0, Pair: 1, RunThree: 2, ThreeAlike: 5, RunFour: 6, FourAlike: 10}

// Names of the patterns on the screen.
var Names = [kinds]string{Nothing: "", Pair: "Pair", RunThree: "Run of 3", ThreeAlike: "Three alike",
	RunFour: "Run of 4", FourAlike: "Four alike"}

// lines lists the cells of each line: rows 0..3, then columns 0..3.
var lines = func() (ls [8][4]int) {
	for i := range 4 {
		for j := range 4 {
			ls[i][j] = i*4 + j
			ls[4+i][j] = j*4 + i
		}
	}
	return
}()

// lineOf gives the two lines of a cell: its row and its column.
func lineOf(cell int) (row, col int) { return cell / 4, 4 + cell%4 }

// pattern of four numbers 1..6.
func pattern(ns [4]int) int {
	var c [7]int
	for _, n := range ns {
		c[n]++
	}
	return patternOf(c)
}

func patternOf(c [7]int) int {
	pair, three, four := false, false, false
	for n := 1; n <= 6; n++ {
		switch c[n] {
		case 2:
			pair = true
		case 3:
			three = true
		case 4:
			four = true
		}
	}
	run := 0
	for n, r := 1, 0; n <= 6; n++ {
		if c[n] > 0 {
			r++
			run = max(run, r)
		} else {
			r = 0
		}
	}
	best := Nothing
	consider := func(k int, ok bool) {
		if ok && Points[k] > Points[best] {
			best = k
		}
	}
	consider(Pair, pair)
	consider(RunThree, run >= 3)
	consider(ThreeAlike, three)
	consider(RunFour, run >= 4)
	consider(FourAlike, four)
	return best
}

// lineScore: the pattern of a full line, or -1 while a cell is free.
func lineScore(sheet *[16]int, l int) int {
	var ns [4]int
	for j, cell := range lines[l] {
		if sheet[cell] == 0 {
			return -1
		}
		ns[j] = sheet[cell]
	}
	return pattern(ns)
}

// total of a sheet: the points of its full lines.
func total(sheet *[16]int) int {
	t := 0
	for l := range 8 {
		if k := lineScore(sheet, l); k >= 0 {
			t += Points[k]
		}
	}
	return t
}

// potential: the expected points of a line when its free cells fill with numbers at random, by the counts of its
// written numbers (key: base 5 digits of the counts of 1..6).
var potential = buildPotential()

func buildPotential() []float64 {
	p := make([]float64, 15625)
	var fill func(c [7]int, free int) (sum float64, n int)
	fill = func(c [7]int, free int) (float64, int) {
		if free == 0 {
			return float64(Points[patternOf(c)]), 1
		}
		s, m := 0.0, 0
		for v := 1; v <= 6; v++ {
			c[v]++
			a, b := fill(c, free-1)
			c[v]--
			s, m = s+a, m+b
		}
		return s, m
	}
	var walk func(c [7]int, v, used int)
	walk = func(c [7]int, v, used int) {
		if v > 6 {
			s, m := fill(c, 4-used)
			p[key(c)] = s / float64(m)
			return
		}
		for k := 0; used+k <= 4; k++ {
			c[v] = k
			walk(c, v+1, used+k)
		}
	}
	walk([7]int{}, 1, 0)
	return p
}

func key(c [7]int) int {
	k := 0
	for v := 6; v >= 1; v-- {
		k = k*5 + c[v]
	}
	return k
}

func lineKey(sheet *[16]int, l int) int {
	var c [7]int
	for _, cell := range lines[l] {
		c[sheet[cell]]++ // c[0] counts free cells and is not in the key
	}
	return key(c)
}

// gain: how much writing n in cell raises the potential of its row and column.
func gain(sheet *[16]int, cell, n int) float64 {
	r, c := lineOf(cell)
	before := potential[lineKey(sheet, r)] + potential[lineKey(sheet, c)]
	sheet[cell] = n
	after := potential[lineKey(sheet, r)] + potential[lineKey(sheet, c)]
	sheet[cell] = 0
	return after - before
}

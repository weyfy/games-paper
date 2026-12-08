package conquest

import "strings"

// The map: an own archipelago of 34 regions on 7 isles, drawn on a grid of hexagons. A region's neighbours are
// the regions of its isle that share an edge with it, and the regions at the other end of its sea lanes. The
// sea between the isles has no regions. The grid has ten columns and eight rows; every odd row stands half a
// hexagon to the right (pointy tops).

// Cols and Rows are the size of the grid.
const (
	Cols = 10
	Rows = 8
)

// grid: one letter per region, the letter of its isle; a dot is open sea.
var grid = []string{
	"AAA...BB..",
	"AA...BBB..",
	".A.......C",
	"....DD..CC",
	"EE.DDD..C.",
	"EE........",
	"E..FF...GG",
	"..FF...GGG",
}

// isleDef: the isles in the order of their letters, with the names of their regions in reading order and the
// sea cell where the isle's name stands on the map.
type isleDef struct {
	letter   byte
	name     string
	regions  []string
	labelCol int
	labelRow int
}

var isleDefs = []isleDef{
	{'A', "Fern", []string{"Oak", "Brook", "Cliff", "Cove", "Dell", "Elm"}, 0, 2},
	{'B', "Gull", []string{"Ford", "Glen", "Heath", "Holm", "Knoll"}, 8, 0},
	{'C', "Ember", []string{"Lea", "Marsh", "Mere", "Moor"}, 9, 4},
	{'D', "Moss", []string{"Ness", "Pike", "Pool", "Rill", "Rock"}, 6, 4},
	{'E', "Reed", []string{"Scar", "Shaw", "Strand", "Tarn", "Tor"}, 1, 6},
	{'F', "Flint", []string{"Vale", "Weir", "Wold", "Wick"}, 4, 7},
	{'G', "Salt", []string{"Bay", "Bluff", "Crag", "Dune", "Fell"}, 7, 6},
}

// laneDefs: the sea lanes, each between two regions of different isles, by region name.
var laneDefs = [][2]string{
	{"Cliff", "Heath"}, // Fern – Gull
	{"Elm", "Shaw"},    // Fern – Reed
	{"Holm", "Pike"},   // Gull – Moss
	{"Knoll", "Lea"},   // Gull – Ember
	{"Pike", "Marsh"},  // Moss – Ember
	{"Moor", "Bay"},    // Ember – Salt
	{"Pool", "Shaw"},   // Moss – Reed
	{"Rill", "Weir"},   // Moss – Flint
	{"Weir", "Crag"},   // Flint – Salt
	{"Tor", "Wold"},    // Reed – Flint
}

// Region is one region of the map.
type Region struct {
	Name string
	Isle int
	Col  int
	Row  int
	Nb   []int // neighbours, by index, from the lowest
}

// Isle is one isle: its regions and its harbours (regions with a sea lane). Holding the whole isle brings one
// army more per harbour at the start of each turn.
type Isle struct {
	Name     string
	Regions  []int
	Harbours int
	LabelCol int
	LabelRow int
}

var (
	// Regions lists the regions in reading order of the grid.
	Regions []Region
	// Isles lists the isles.
	Isles []Isle
	// Lanes lists the sea lanes by region index, each with the lower index first.
	Lanes [][2]int
	// N is the number of regions.
	N int
)

// hexNb gives the six cells round a cell of the grid (odd rows shifted right).
func hexNb(c, r int) [][2]int {
	if r%2 == 0 {
		return [][2]int{{c + 1, r}, {c - 1, r}, {c - 1, r - 1}, {c, r - 1}, {c - 1, r + 1}, {c, r + 1}}
	}
	return [][2]int{{c + 1, r}, {c - 1, r}, {c, r - 1}, {c + 1, r - 1}, {c, r + 1}, {c + 1, r + 1}}
}

func init() {
	at := map[[2]int]int{}
	next := make([]int, len(isleDefs))
	for _, d := range isleDefs {
		Isles = append(Isles, Isle{Name: d.name, LabelCol: d.labelCol, LabelRow: d.labelRow})
	}
	for r, row := range grid {
		for c := range len(row) {
			ch := row[c]
			if ch == '.' {
				continue
			}
			k := strings.IndexByte("ABCDEFG", ch)
			d := isleDefs[k]
			Regions = append(Regions, Region{Name: d.regions[next[k]], Isle: k, Col: c, Row: r})
			next[k]++
			at[[2]int{c, r}] = len(Regions) - 1
			Isles[k].Regions = append(Isles[k].Regions, len(Regions)-1)
		}
	}
	N = len(Regions)
	byName := map[string]int{}
	for i, rg := range Regions {
		byName[rg.Name] = i
	}
	nb := make([]map[int]bool, N)
	for i := range nb {
		nb[i] = map[int]bool{}
	}
	for i, rg := range Regions {
		for _, p := range hexNb(rg.Col, rg.Row) {
			if j, ok := at[p]; ok && Regions[j].Isle == rg.Isle {
				nb[i][j] = true
			}
		}
	}
	harbour := make([]bool, N)
	for _, l := range laneDefs {
		a, b := byName[l[0]], byName[l[1]]
		nb[a][b], nb[b][a] = true, true
		harbour[a], harbour[b] = true, true
		Lanes = append(Lanes, [2]int{min(a, b), max(a, b)})
	}
	for i := range Regions {
		for j := range N {
			if nb[i][j] {
				Regions[i].Nb = append(Regions[i].Nb, j)
			}
		}
		if harbour[i] {
			Isles[Regions[i].Isle].Harbours++
		}
	}
}

// IsNb tells whether regions a and b are neighbours.
func IsNb(a, b int) bool {
	if a < 0 || a >= N || b < 0 || b >= N {
		return false
	}
	for _, x := range Regions[a].Nb {
		if x == b {
			return true
		}
	}
	return false
}

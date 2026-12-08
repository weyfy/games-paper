package racetrack

import (
	"fmt"
	"math"
	"math/rand/v2"
	"time"

	"gamespaper/kit"
)

// Size: the paper has Size x Size dots. A track is the set of dots within its width of a centre line.
const Size = 24

type pt struct{ X, Y int }

func (p pt) add(q pt) pt { return pt{p.X + q.X, p.Y + q.Y} }

func inside(p pt) bool { return p.X >= 0 && p.X < Size && p.Y >= 0 && p.Y < Size }

func idx(p pt) int { return p.Y*Size + p.X }

// shape: a centre line and a half width, in dot units. The start is at the first point, the flag at the last.
type shape struct {
	name string
	w    float64
	line [][2]float64
}

// The tracks of this app, drawn for it.
var shapes = []shape{
	{"Big bend", 2.2, [][2]float64{{3, 22}, {3, 10}, {6, 4}, {12, 2}, {18, 4}, {21, 10}, {21, 21}}},
	{"Snake", 1.6, [][2]float64{{2, 3}, {17, 3}, {20, 6}, {20, 9}, {17, 12}, {7, 12}, {4, 15}, {4, 18}, {7, 21}, {21, 21}}},
	{"Hairpins", 1.4, [][2]float64{{2, 21}, {2, 5}, {4, 2}, {7, 2}, {9, 5}, {9, 18}, {11, 21}, {14, 21}, {16, 18}, {16, 5}, {18, 2}, {21, 2}, {21, 9}}},
	{"Spiral", 1.5, [][2]float64{{2, 22}, {2, 2}, {21, 2}, {21, 21}, {7, 21}, {7, 7}, {16, 7}, {16, 16}, {12, 16}}},
	{"Zigzag", 1.6, [][2]float64{{2, 2}, {5, 20}, {9, 20}, {12, 3}, {16, 3}, {19, 20}, {22, 20}}},
	{"Steps", 1.6, [][2]float64{{2, 22}, {2, 16}, {8, 16}, {8, 10}, {14, 10}, {14, 4}, {21, 4}, {21, 12}}},
}

// Hand: the number of drawn tracks; their ids are "t1" .. "t6".
var Hand = len(shapes)

// Track is a track on the dots: which dots are on it, which carry the flag, where the cars start, and for every
// dot the count of single steps to the flag (the tablet's map; -1 where the flag can not be reached).
type Track struct {
	ID    string
	Name  string
	W     float64
	On    [Size * Size]bool
	Fin   [Size * Size]bool
	Start pt
	Dist  [Size * Size]int
	arc   [Size * Size]float64 // the distance along the centre line of the dot's nearest point
}

func (t *Track) on(p pt) bool { return inside(p) && t.On[idx(p)] }

// segDist: distance of (x, y) from the segment a-b, and how far along it the nearest point lies (0..1).
func segDist(x, y float64, a, b [2]float64) (float64, float64) {
	dx, dy := b[0]-a[0], b[1]-a[1]
	l2 := dx*dx + dy*dy
	f := 0.0
	if l2 > 0 {
		f = math.Max(0, math.Min(1, ((x-a[0])*dx+(y-a[1])*dy)/l2))
	}
	px, py := a[0]+f*dx-x, a[1]+f*dy-y
	return math.Hypot(px, py), f
}

// build lays a shape on the dots.
func build(id string, s shape) *Track {
	t := &Track{ID: id, Name: s.name, W: s.w}
	first, last := s.line[0], s.line[len(s.line)-1]
	best := math.Inf(1)
	for y := range Size {
		for x := range Size {
			fx, fy := float64(x), float64(y)
			d, at := math.Inf(1), 0.0
			run := 0.0
			for i := 0; i+1 < len(s.line); i++ {
				a, b := s.line[i], s.line[i+1]
				l := math.Hypot(b[0]-a[0], b[1]-a[1])
				e, f := segDist(fx, fy, a, b)
				if e < d-1e-9 {
					d, at = e, run+f*l
				}
				run += l
			}
			if d > s.w+1e-9 {
				continue
			}
			i := y*Size + x
			t.On[i], t.arc[i] = true, at
			t.Fin[i] = math.Hypot(fx-last[0], fy-last[1]) <= s.w+0.5
			if e := math.Hypot(fx-first[0], fy-first[1]); !t.Fin[i] && e < best-1e-9 {
				best, t.Start = e, pt{x, y}
			}
		}
	}
	t.flood()
	return t
}

// flood: single steps (to any of the eight dots around) from every track dot to the flag.
func (t *Track) flood() {
	var q []pt
	for i := range t.Dist {
		t.Dist[i] = -1
		if t.Fin[i] {
			t.Dist[i] = 0
			q = append(q, pt{i % Size, i / Size})
		}
	}
	for len(q) > 0 {
		p := q[0]
		q = q[1:]
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				n := pt{p.X + dx, p.Y + dy}
				if t.on(n) && t.Dist[idx(n)] < 0 {
					t.Dist[idx(n)] = t.Dist[idx(p)] + 1
					q = append(q, n)
				}
			}
		}
	}
}

// touches: two neighbouring track dots that lie far apart along the centre line. There a car could cut from one
// part of the track to another without leaving the dots; a good track has none.
func (t *Track) touches() bool {
	far := 4*t.W + 4
	for y := range Size {
		for x := range Size {
			p := pt{x, y}
			if !t.on(p) {
				continue
			}
			for dy := 0; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					n := pt{x + dx, y + dy}
					if (dy == 0 && dx <= 0) || !t.on(n) {
						continue
					}
					if math.Abs(t.arc[idx(p)]-t.arc[idx(n)]) > far {
						return true
					}
				}
			}
		}
	}
	return false
}

// good: the car can start and reach the flag, the way is long enough, and no part touches another.
func (t *Track) good() bool {
	return t.on(t.Start) && !t.Fin[idx(t.Start)] && t.Dist[idx(t.Start)] >= 16 && !t.touches()
}

const dateFmt = "2006-01-02"

var now = time.Now

// TodayID: the id of today's track, "d" and the date, for example "d20261208".
func TodayID() string { return "d" + now().Format("20060102") }

// trackOf gives the track of an id: "t1" .. "t6" or a day "dYYYYMMDD".
func trackOf(id string) (*Track, error) {
	var n int
	if len(id) == 2 && id[0] == 't' && id[1] >= '1' && int(id[1]-'0') <= Hand {
		n = int(id[1] - '0')
		return build(id, shapes[n-1]), nil
	}
	if len(id) == 9 && id[0] == 'd' {
		d, err := time.Parse("20060102", id[1:])
		if err == nil && d.Year() >= 2000 && d.Year() <= 2999 {
			return daily(id, d), nil
		}
	}
	return nil, kit.Errorf("no such track")
}

// Tries: how many drafts today's track may take before a drawn track stands in (a test shows that none does).
const Tries = 60

// daily draws the track of a day: a path through a 4 x 4 field of squares that never comes back to a square,
// its corners cut, the line shaken by a dot here and there. A draft that fails good() is drawn again.
func daily(id string, d time.Time) *Track {
	t, _ := dailyTry(id, d)
	return t
}

// dailyTry: the day's track and the draft that stood (-1: none did, a drawn track stands in).
func dailyTry(id string, d time.Time) (*Track, int) {
	seed := uint64(d.Year()*10000 + int(d.Month())*100 + d.Day())
	for try := range Tries {
		r := kit.Rand(seed, uint64(try)+0x7ac)
		s := draft(r)
		s.name = "Today's track"
		if t := build(id, s); t.good() {
			return t, try
		}
	}
	s := shapes[int(seed%uint64(Hand))]
	s.name = "Today's track"
	return build(id, s), -1
}

func draft(r *rand.Rand) shape {
	cells := walk(r, 8+r.IntN(5))
	var line [][2]float64
	for _, c := range cells {
		x := float64(3 + 6*c.X + r.IntN(3) - 1)
		y := float64(3 + 6*c.Y + r.IntN(3) - 1)
		line = append(line, [2]float64{x, y})
	}
	// Cut the corners: a corner point gives way to two points a bit before and after it.
	cut := [][2]float64{line[0]}
	for i := 1; i+1 < len(line); i++ {
		a, b, c := line[i-1], line[i], line[i+1]
		if r.IntN(3) == 0 {
			cut = append(cut, b)
			continue
		}
		k := 1.5 + float64(r.IntN(2))
		cut = append(cut, toward(b, a, k), toward(b, c, k))
	}
	cut = append(cut, line[len(line)-1])
	return shape{w: []float64{1.3, 1.5, 1.6}[r.IntN(3)], line: cut}
}

// toward: the point k dot units from a in the direction of b.
func toward(a, b [2]float64, k float64) [2]float64 {
	dx, dy := b[0]-a[0], b[1]-a[1]
	l := math.Hypot(dx, dy)
	if l == 0 {
		return a
	}
	return [2]float64{math.Round((a[0]+dx/l*k)*2) / 2, math.Round((a[1]+dy/l*k)*2) / 2}
}

// walk: a path of n squares in the 4 x 4 field, each next to the one before, none twice (a search that steps
// back from a dead end).
func walk(r *rand.Rand, n int) []pt {
	for {
		start := pt{r.IntN(4), r.IntN(4)}
		path := []pt{start}
		used := map[pt]bool{start: true}
		var grow func() bool
		grow = func() bool {
			if len(path) == n {
				return true
			}
			p := path[len(path)-1]
			ds := []pt{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
			r.Shuffle(len(ds), func(i, j int) { ds[i], ds[j] = ds[j], ds[i] })
			for _, d := range ds {
				q := p.add(d)
				if q.X < 0 || q.X > 3 || q.Y < 0 || q.Y > 3 || used[q] {
					continue
				}
				used[q] = true
				path = append(path, q)
				if grow() {
					return true
				}
				path = path[:len(path)-1]
				delete(used, q)
			}
			return false
		}
		if grow() {
			return path
		}
	}
}

// roundDiv: a / b rounded, halves away from zero (b > 0).
func roundDiv(a, b int) int {
	if a < 0 {
		return -((-a*2 + b) / (2 * b))
	}
	return (a*2 + b) / (2 * b)
}

// drive moves a car from p with speed v along the straight line, looked at in half steps of its longer part.
// The first dot of the line off the track is a crash: the car stays on the last dot of the line on the track.
// The first flag dot ends the race at the part k / n of the line.
func (t *Track) drive(p, v pt) (end pt, crash, fin bool, k, n int) {
	m := max(abs(v.X), abs(v.Y))
	if m == 0 {
		return p, false, false, 0, 0
	}
	n = 2 * m
	end = p
	for i := 1; i <= n; i++ {
		q := pt{p.X + roundDiv(v.X*i, n), p.Y + roundDiv(v.Y*i, n)}
		if !t.on(q) {
			return end, true, false, 0, 0
		}
		end = q
		if t.Fin[idx(q)] {
			return end, false, true, i, n
		}
	}
	return end, false, false, 0, 0
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

// rows: the track as text, one string a row: '#' track, 'F' flag, 'S' start, '.' paper.
func (t *Track) rows() []string {
	out := make([]string, Size)
	for y := range Size {
		b := make([]byte, Size)
		for x := range Size {
			i := y*Size + x
			switch {
			case pt{x, y} == t.Start:
				b[x] = 'S'
			case t.Fin[i]:
				b[x] = 'F'
			case t.On[i]:
				b[x] = '#'
			default:
				b[x] = '.'
			}
		}
		out[y] = string(b)
	}
	return out
}

func (t *Track) String() string { return fmt.Sprintf("%s %q", t.ID, t.Name) }

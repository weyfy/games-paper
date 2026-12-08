package racetrack

import (
	"encoding/json"
	"regexp"

	"gamespaper/kit"
)

// carView: a car on the paper: where it stands, its speed, the dots of its moves (x, y, 1 after a crash).
type carView struct {
	X       int      `json:"x"`
	Y       int      `json:"y"`
	DX      int      `json:"dx"`
	DY      int      `json:"dy"`
	Path    [][3]int `json:"path"`
	Done    bool     `json:"done"`
	Crashes int      `json:"crashes"`
	Wait    int      `json:"wait"` // moves it still misses after a crash
}

// ring: a dot the car can reach this move, by pick: 0 on the track, 1 a crash, 2 the flag.
type ring struct {
	X    int `json:"x"`
	Y    int `json:"y"`
	DX   int `json:"dx"`
	DY   int `json:"dy"`
	Kind int `json:"kind"`
}

// view is what one seat sees: the track, both cars, and the nine rings of its own car. The other car's pick of
// this move does not show; only that it is in.
type view struct {
	Mode      string    `json:"mode"` // "" alone, "tablet", "linked"
	Level     int       `json:"level"`
	Track     string    `json:"track"` // the id: a separate record for each track
	Name      string    `json:"name"`
	Rows      []string  `json:"rows"` // '#' track, 'F' flag, 'S' start, '.' paper
	Moves     int       `json:"moves"`
	Max       int       `json:"max"`
	Mine      carView   `json:"mine"`
	Theirs    *carView  `json:"theirs"` // the other car; none alone
	Rings     []ring    `json:"rings"`  // empty when the race is over, my pick is in or my car waits
	In        bool      `json:"in"`     // I picked this move
	Picked    int       `json:"picked"` // my pick 0..8 while I wait, else -1
	OtherIn   bool      `json:"otherIn"`
	Over      bool      `json:"over"`
	Fewest    int       `json:"fewest"` // at the end: the fewest moves from the start (0 when unknown)
	Result    string    `json:"result"` // at the end with two cars: win, loss or draw
	Wins      [2]int    `json:"wins"`   // mine, theirs
	Again     bool      `json:"again"`
	TheyAgain bool      `json:"theyAgain"`
	Rules     [6]string `json:"rules"`
}

// Rules on the screen: six short sentences.
var screenRules = [6]string{
	"Each move your speed changes by at most one dot across and one dot down.",
	"The rings show the nine dots you can reach. Tap one.",
	"Your car keeps its speed: brake in time before a bend.",
	"A line off the track is a crash: the car stops at the edge and misses two moves.",
	"The first car on a flag dot wins.",
	"Both cars pick, then both move.",
}

func viewCar(c *car) carView {
	v := carView{X: c.P.X, Y: c.P.Y, DX: c.V.X, DY: c.V.Y, Done: c.Done, Crashes: c.Crash, Wait: c.Wait, Path: make([][3]int, len(c.Path))}
	for i, s := range c.Path {
		v.Path[i] = [3]int{s.At.X, s.At.Y, 0}
		if s.Crash {
			v.Path[i][2] = 1
		}
	}
	return v
}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat >= g.Seats() {
		seat = 0
	}
	c := &g.cars[seat]
	v := view{Level: g.Level, Track: g.Track, Name: g.trk.Name, Rows: g.trk.rows(), Moves: g.moves(), Max: MaxMoves,
		Mine: viewCar(c), Rings: []ring{}, In: g.In[seat], Picked: -1, Over: g.over(), Again: g.Again[seat], Rules: screenRules}
	if g.In[seat] {
		v.Picked = g.Pick[seat]
	}
	if !v.Over && !v.In && c.Wait == 0 {
		for p := range 9 {
			a := acc(p)
			nv := c.V.add(a)
			to := c.P.add(nv)
			_, crash, fin, _, _ := g.trk.drive(c.P, nv)
			r := ring{X: to.X, Y: to.Y, DX: a.X, DY: a.Y}
			switch {
			case fin:
				r.Kind = 2
			case crash:
				r.Kind = 1
			}
			v.Rings = append(v.Rings, r)
		}
	}
	if v.Over {
		v.Fewest = g.fewest()
	}
	if g.Mode == "alone" {
		return v
	}
	v.Mode = g.Mode
	o := 1 - seat
	oc := viewCar(&g.cars[o])
	v.Theirs = &oc
	v.OtherIn, v.TheyAgain, v.Wins = g.In[o], g.Again[o], [2]int{g.Wins[seat], g.Wins[o]}
	if v.Over {
		switch w := g.winner(); w {
		case seat:
			v.Result = "win"
		case o:
			v.Result = "loss"
		default:
			v.Result = "draw"
		}
	}
	return v
}

// fewest: the fewest moves from the start to the flag (level 3's search, worked out once a game).
func (g *state) fewest() int {
	if g.best == 0 {
		g.best = -1
		if n, ok := shortest(g.trk); ok {
			g.best = n
		}
	}
	return max(g.best, 0)
}

var idRx = regexp.MustCompile(`^(t[1-9]|d2[0-9]{3}[01][0-9][0-3][0-9])$`)

// CheckView checks a view from the game room before the screen draws it.
func CheckView(raw json.RawMessage) error {
	var v view
	if err := kit.Decode(raw, &v); err != nil {
		return err
	}
	bad := (v.Mode != "" && v.Mode != "tablet" && v.Mode != "linked") || v.Level < 0 || v.Level > levels ||
		(v.Mode == "tablet") != (v.Level > 0) || !idRx.MatchString(v.Track) || len(v.Name) == 0 || len(v.Name) > 40 ||
		len(v.Rows) != Size || v.Moves < 0 || v.Moves > MaxMoves || v.Max != MaxMoves || v.Picked < -1 || v.Picked > 8 ||
		v.In != (v.Picked >= 0) || v.Fewest < 0 || v.Fewest > MaxMoves || (!v.Over && v.Fewest != 0) ||
		v.Wins[0] < 0 || v.Wins[1] < 0 || v.Wins[0] > maxWin || v.Wins[1] > maxWin ||
		(v.Mode == "") != (v.Theirs == nil) ||
		(v.Mode == "" && (v.OtherIn || v.TheyAgain || v.Result != "" || v.Wins != [2]int{})) ||
		(v.Over && (v.In || v.OtherIn || len(v.Rings) != 0)) || (!v.Over && (v.Again || v.TheyAgain || v.Result != "")) ||
		(!v.Over && !v.In && v.Mine.Wait == 0) != (len(v.Rings) == 9) || (len(v.Rings) != 0 && len(v.Rings) != 9) ||
		(v.In && v.Mine.Wait > 0) || v.Rules != screenRules
	starts := 0
	for _, r := range v.Rows {
		bad = bad || len(r) != Size
		for _, c := range []byte(r) {
			bad = bad || (c != '.' && c != '#' && c != 'S' && c != 'F')
			if c == 'S' {
				starts++
			}
		}
	}
	bad = bad || starts != 1
	cars := []carView{v.Mine}
	if v.Theirs != nil {
		cars = append(cars, *v.Theirs)
	}
	for _, c := range cars {
		bad = bad || !inside(pt{c.X, c.Y}) || len(c.Path) < 1 || len(c.Path) > v.Moves+1 || c.Wait < 0 || c.Wait > Penalty || c.Crashes < 0 || c.Crashes > MaxMoves || abs(c.DX) > 2*MaxMoves || abs(c.DY) > 2*MaxMoves
		for _, s := range c.Path {
			bad = bad || !inside(pt{s[0], s[1]}) || s[2] < 0 || s[2] > 1
		}
	}
	for _, r := range v.Rings {
		bad = bad || r.Kind < 0 || r.Kind > 2 || r.DX < -1 || r.DX > 1 || r.DY < -1 || r.DY > 1 ||
			abs(r.X) > 4*MaxMoves || abs(r.Y) > 4*MaxMoves
	}
	switch v.Result {
	case "":
		bad = bad || (v.Over && v.Mode != "")
	case "win", "loss", "draw":
	default:
		bad = true
	}
	if bad {
		return kit.Errorf("bad view")
	}
	return nil
}

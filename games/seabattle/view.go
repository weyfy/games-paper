package seabattle

type shipView struct {
	Len  int  `json:"len"`
	At   int  `json:"at"`  // -1 when not placed
	Dir  int  `json:"dir"` // 0 across, 1 down
	Sunk bool `json:"sunk"`
}

// view is what one seat sees. The other seat's ships show only where this seat hit them, or after the end.
type view struct {
	Phase     string     `json:"phase"` // place, wait (my fleet is ready), play, over
	Mode      string     `json:"mode"`
	Level     int        `json:"level"`
	Seat      int        `json:"seat"`
	MyTurn    bool       `json:"myTurn"`
	Mine      []int8     `json:"mine"`   // my grid: 0 water, 1 ship, 2 their miss, 3 hit, 4 sunk
	Theirs    []int8     `json:"theirs"` // their grid: 0 unknown, 1 miss, 2 hit, 3 sunk, 4 known water, 5 ship not found
	Ships     []shipView `json:"ships"`  // my fleet
	Left      []int      `json:"left"`   // lengths of their ships afloat
	MyLeft    []int      `json:"myLeft"` // lengths of my ships afloat
	Ready     bool       `json:"ready"`
	TheyReady bool       `json:"theyReady"`
	LastIn    []int      `json:"lastIn"`  // their shots of their last turn, on my grid
	LastOut   int        `json:"lastOut"` // my last shot, -1 if none
	Shots     int        `json:"shots"`   // my shots this round
	Result    string     `json:"result"`  // "", "win" or "loss"
	Again     bool       `json:"again"`
	TheyAgain bool       `json:"theyAgain"`
	Score     [2]int     `json:"score"` // rounds won: mine, theirs
	Status    string     `json:"status"`
}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat > 1 {
		seat = 0
	}
	o := 1 - seat
	v := view{Mode: g.Mode, Level: g.Level, Seat: seat, Ready: g.Ready[seat], TheyReady: g.Ready[o],
		Again: g.Again[seat], TheyAgain: g.Again[o], Score: [2]int{g.Wins[seat], g.Wins[o]}, LastOut: -1,
		Mine: make([]int8, Cells), Theirs: make([]int8, Cells), LastIn: []int{}, Ships: []shipView{},
		Left: []int{}, MyLeft: []int{}}
	switch {
	case g.winner >= 0:
		v.Phase = "over"
		v.Result = "loss"
		if g.winner == seat {
			v.Result = "win"
		}
	case g.playing():
		v.Phase = "play"
		v.MyTurn = g.turn == seat
	case g.Ready[seat]:
		v.Phase = "wait"
	default:
		v.Phase = "place"
	}
	for n := range Cells {
		if i := g.occ[seat][n]; i > 0 {
			switch {
			case g.shotAt[o][n] && g.sunkShip(seat, int(i-1)):
				v.Mine[n] = ownSunk
			case g.shotAt[o][n]:
				v.Mine[n] = ownHit
			default:
				v.Mine[n] = ownShip
			}
		} else if g.shotAt[o][n] {
			v.Mine[n] = ownMiss
		}
	}
	know, left := g.knowledge(seat)
	for n := range Cells {
		v.Theirs[n] = know[n]
		if v.Phase == "over" && know[n] == unknown && g.occ[o][n] > 0 {
			v.Theirs[n] = revealed
		}
	}
	v.Left = append(v.Left, left...)
	for i, sh := range g.Fleets[seat] {
		v.Ships = append(v.Ships, shipView{Len: fleet[i], At: sh.At, Dir: sh.Dir, Sunk: g.sunkShip(seat, i)})
		if !g.sunkShip(seat, i) {
			v.MyLeft = append(v.MyLeft, fleet[i])
		}
	}
	// My last shot, and the other side's last turn: its shots since my last shot.
	for k := len(g.Shots) - 1; k >= 0; k-- {
		if g.Shots[k].S == seat {
			v.LastOut = g.Shots[k].N
			break
		}
	}
	v.LastIn = lastRun(g.Shots, o)
	for _, sh := range g.Shots {
		if sh.S == seat {
			v.Shots++
		}
	}
	v.Status = g.status(seat, v)
	return v
}

// lastRun: the cells of the newest unbroken run of shots by seat s, if no shot of the other seat follows it.
func lastRun(shots []shot, s int) []int {
	out := []int{}
	for k := len(shots) - 1; k >= 0 && shots[k].S == s; k-- {
		out = append(out, shots[k].N)
	}
	return out
}

func (g *state) status(seat int, v view) string {
	they := "They"
	if g.Mode == "tablet" {
		they = "The tablet"
	}
	switch v.Phase {
	case "place":
		if g.Mode == "linked" && g.Ready[1-seat] {
			return "Place your fleet. The other player is ready."
		}
		return "Place your fleet: drag a ship onto your grid, or tap Random fleet."
	case "wait":
		return "Your fleet is ready. Waiting for the other player."
	case "over":
		if v.Result == "win" {
			return "You win: their whole fleet is sunk."
		}
		return they + " sank your whole fleet."
	}
	if v.MyTurn {
		if len(v.LastIn) > 0 {
			return "Your turn: tap a cell on their grid."
		}
		if v.LastOut >= 0 && v.Theirs[v.LastOut] == hit {
			return "A hit! Shoot again."
		}
		if v.LastOut >= 0 && v.Theirs[v.LastOut] == sunk {
			return "Sunk! Shoot again."
		}
		return "Your turn: tap a cell on their grid."
	}
	if g.Mode == "tablet" {
		return "The tablet shoots."
	}
	return "Their turn."
}

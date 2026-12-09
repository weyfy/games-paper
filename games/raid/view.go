package raid

import (
	"fmt"
	"slices"
	"strings"
)

// target is one move the seat may make: from F to T (view cells); K 0 a plain move, 1 a meeting, 2 a light.
type target struct {
	F int `json:"f"`
	T int `json:"t"`
	K int `json:"k"`
}

// view is what one seat sees, in its own view cells (its own rows at the bottom). The other side's ranks
// show only where a meeting or a light showed them, or after the end.
type view struct {
	Phase     string   `json:"phase"` // place, wait (my set-up is ready), play, over
	Mode      string   `json:"mode"`
	Level     int      `json:"level"`
	Seat      int      `json:"seat"`
	MyTurn    bool     `json:"myTurn"`
	Mine      []int    `json:"mine"`   // 64 cells: -1 none, else the rank of my boat
	Known     []bool   `json:"known"`  // 64 cells: my boat there showed its rank to the other side
	Theirs    []int    `json:"theirs"` // 64 cells: -1 none, 8 a back, else a rank that showed
	Fog       []int    `json:"fog"`
	Targets   []target `json:"targets"`
	Last      []int    `json:"last"` // the last move: from, to; empty before the first
	LastMine  bool     `json:"lastMine"`
	Lines     []string `json:"lines"`     // the meetings and lights of the last two moves, oldest first
	Lost      []int    `json:"lost"`      // the ranks of my lost boats, low first
	TheirLost []int    `json:"theirLost"` // the ranks of their lost boats; 8 for one lost in the fog
	Left      int      `json:"left"`      // my boats afloat, the lighthouse included
	TheirLeft int      `json:"theirLeft"`
	Moves     int      `json:"moves"` // moves of both sides so far
	Cap       int      `json:"cap"`
	Ready     bool     `json:"ready"`
	TheyReady bool     `json:"theyReady"`
	Result    string   `json:"result"` // "", "win", "loss" or "draw"
	End       []string `json:"end"`    // after the end: how it ended and the count, one line each (the page says what the board shows)
	Start     []int    `json:"start"`  // after the end: both set-ups as they began, 64 cells; mine 0..7, theirs 10..17
	Again     bool     `json:"again"`
	TheyAgain bool     `json:"theyAgain"`
	Score     [2]int   `json:"score"` // rounds won: mine, theirs
	Status    string   `json:"status"`
}

func (g *state) View() any { return g.ViewFor(0) }

func (g *state) ViewFor(seat int) any {
	if seat < 0 || seat > 1 {
		seat = 0
	}
	o := 1 - seat
	v := view{Mode: g.Mode, Level: g.Level, Seat: seat, Ready: g.Ready[seat], TheyReady: g.Ready[o],
		Again: g.Again[seat], TheyAgain: g.Again[o], Score: [2]int{g.Wins[seat], g.Wins[o]},
		Mine: make([]int, Cells), Known: make([]bool, Cells), Theirs: make([]int, Cells), Fog: []int{},
		Targets: []target{}, Last: []int{}, Lines: []string{}, Lost: []int{}, TheirLost: []int{}, End: []string{},
		Start: []int{}, Moves: len(g.Steps), Cap: table.Cap, Left: g.count(seat), TheirLeft: g.count(o)}
	switch {
	case g.winner >= 0:
		v.Phase = "over"
		v.Result = "draw"
		if g.winner == seat {
			v.Result = "win"
		} else if g.winner == o {
			v.Result = "loss"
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
		v.Mine[n], v.Theirs[n] = -1, -1
	}
	for n := range Cells {
		s, i := g.who(n)
		w := turned(seat, n)
		switch {
		case s == seat:
			v.Mine[w] = g.rank(s, i)
			v.Known[w] = g.shown[s][i]
		case s == o && (g.shown[s][i] || v.Phase == "over"):
			v.Theirs[w] = g.rank(s, i)
		case s == o:
			v.Theirs[w] = back
		}
	}
	for _, n := range table.Fog {
		v.Fog = append(v.Fog, turned(seat, n))
	}
	slices.Sort(v.Fog)
	for _, st := range g.legal(seat) {
		k := 0
		if ts, _ := g.who(st.T); ts >= 0 {
			k = 1
			if _, a := g.who(st.F); g.rank(seat, a) == lantern {
				k = 2
			}
		}
		v.Targets = append(v.Targets, target{turned(seat, st.F), turned(seat, st.T), k})
	}
	if n := len(g.Steps); n > 0 {
		st := g.Steps[n-1]
		v.Last = []int{turned(seat, st.F), turned(seat, st.T)}
		v.LastMine = st.S == seat
	}
	for k := max(0, len(g.events)-2); k < len(g.events); k++ {
		if l := g.line(seat, g.events[k]); l != "" {
			v.Lines = append(v.Lines, l)
		}
	}
	for i := range Boats {
		if g.pos[seat][i] < 0 {
			v.Lost = append(v.Lost, g.rank(seat, i))
		}
		if g.pos[o][i] < 0 {
			r := back
			if g.shown[o][i] || v.Phase == "over" {
				r = g.rank(o, i)
			}
			v.TheirLost = append(v.TheirLost, r)
		}
	}
	slices.Sort(v.Lost)
	slices.Sort(v.TheirLost)
	if v.Phase == "over" {
		v.End = g.endLines(seat)
		v.Start = make([]int, Cells)
		for n := range Cells {
			v.Start[n] = -1
		}
		for s := range 2 {
			for _, b := range g.Setups[s] {
				r := b.Rank
				if s == o {
					r += 10
				}
				v.Start[turned(seat, b.At)] = r
			}
		}
	}
	v.Status = g.status(seat, v)
	return v
}

// The other side as a line names it: the page puts in a name at a table of two tablets.
func (g *state) other() string {
	if g.Mode == "tablet" {
		return "the tablet"
	}
	return "the other player"
}

func capital(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// line is one plain sentence about a meeting or a light, as seat sees it; "" for a plain move.
func (g *state) line(seat int, e event) string {
	mineMoved := e.S == seat
	// mover and met: the two boats as this seat may name them.
	ranked := func(r int) string { return fmt.Sprintf("%s (%d)", name(r), r) }
	var mover, met string
	open := !e.Fog || e.Did == didTake
	switch {
	case mineMoved:
		mover = "Your " + ranked(e.AR)
		if open {
			met = "a " + ranked(e.DR)
		} else {
			met = "a boat in the fog"
		}
	default:
		if open {
			mover = capital(g.other()) + "'s " + ranked(e.AR)
			met = "your " + ranked(e.DR)
		} else {
			mover = "A boat of " + g.other()
			met = "your " + ranked(e.DR) + " in the fog"
		}
	}
	var out string
	switch e.Did {
	case didMove:
		return ""
	case didTake:
		if mineMoved {
			return "Your " + ranked(e.AR) + " reached the lighthouse."
		}
		return capital(g.other()) + "'s " + ranked(e.AR) + " reached your lighthouse."
	case didLight:
		out = mover + " lit " + met + "."
	case didMeet:
		out = mover + " met " + met + "."
		ownA, ownD := "your "+name(e.AR), "the "+name(e.DR)
		if !mineMoved {
			ownA, ownD = capital(g.other())+"'s boat", "your "+name(e.DR)
			if open {
				ownA = capital(g.other()) + "'s " + name(e.AR)
			}
		} else if !open {
			ownD = "the other boat"
		}
		switch e.Res {
		case attackerStays:
			out += " " + capital(ownD) + " sank."
		case defenderStays:
			out += " " + capital(ownA) + " sank."
		default:
			out += " Both sank."
		}
	}
	switch e.Teach {
	case teachHigher:
		out += " The higher rank stays."
	case teachEqual:
		out += " Equal ranks both sink."
	case teachFire:
		out += " A fireship sinks with the boat it meets."
	case teachFog:
		out += " In the fog no rank shows."
	case teachLight:
		out += " A lit rank shows on both tablets."
	}
	return out
}

// endLines tell a learner how the game ended and what each side lost.
func (g *state) endLines(seat int) []string {
	o := 1 - seat
	var out []string
	n := len(g.Steps)
	switch g.end {
	case endLighthouse:
		e := g.events[len(g.events)-1]
		if e.S == seat {
			out = append(out, fmt.Sprintf("Your %s (%d) reached the lighthouse on move %d.", name(e.AR), e.AR, n))
		} else {
			out = append(out, fmt.Sprintf("%s's %s (%d) reached your lighthouse on move %d.", capital(g.other()), name(e.AR), e.AR, n))
		}
	case endStuck:
		if g.winner == seat {
			out = append(out, fmt.Sprintf("On move %d %s had no boat left that could move.", n, g.other()))
		} else {
			out = append(out, fmt.Sprintf("On move %d you had no boat left that could move.", n))
		}
	case endCap, endLanterns:
		if g.end == endLanterns {
			out = append(out, fmt.Sprintf("Only lanterns are left: no boat can sink another, so the game stops on move %d. The side with more boats afloat wins; with as many, the higher sum of ranks.", n))
		} else {
			out = append(out, fmt.Sprintf("The game stops after %d moves. The side with more boats afloat wins; with as many, the higher sum of ranks.", table.Cap))
		}
		out = append(out, fmt.Sprintf("Boats afloat: you %d, %s %d. Sum of ranks: you %d, %s %d.",
			g.count(seat), g.other(), g.count(o), g.rankSum(seat), g.other(), g.rankSum(o)))
	}
	lost := func(s int) string {
		var r []int
		for i := range Boats {
			if g.pos[s][i] < 0 {
				r = append(r, g.rank(s, i))
			}
		}
		if len(r) == 0 {
			return "none"
		}
		slices.Sort(r)
		w := make([]string, len(r))
		for k, x := range r {
			w[k] = fmt.Sprint(x)
		}
		return fmt.Sprintf("%d (%s)", len(r), strings.Join(w, " "))
	}
	out = append(out, "Boats lost: you "+lost(seat)+", "+g.other()+" "+lost(o)+".")
	return out
}

func (g *state) status(seat int, v view) string {
	switch v.Phase {
	case "place":
		if g.Mode == "linked" && g.Ready[1-seat] {
			return "Set up your boats. The other player is ready."
		}
		return "Set up your boats: tap two to swap them, then Ready."
	case "wait":
		return "Your boats are ready. Waiting for the other player."
	case "over":
		switch v.Result {
		case "win":
			return "You win."
		case "loss":
			return capital(g.other()) + " wins."
		}
		return "A draw."
	}
	if v.MyTurn {
		return "Your turn: tap a boat, then where it goes."
	}
	if g.Mode == "tablet" {
		return "The tablet moves."
	}
	return "Their turn."
}

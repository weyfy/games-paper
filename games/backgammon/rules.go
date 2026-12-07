package backgammon

// The rules on one position, seen from the player to move ("me"). Index 0 is "borne off", 1 to 24 are the
// points in my numbering (I move from 24 down to 1; my home board is 1 to 6), 25 is the bar. Op holds the
// other player's checkers on my points; their bar is OpBar, their borne-off checkers OpOff.

// Checkers per player.
const Checkers = 15

// Pos is one position from the mover's side.
type Pos struct {
	Me    [26]int8
	Op    [25]int8 // Op[i]: the other player's checkers on my point i (1..24); Op[0] is unused
	OpBar int8
	OpOff int8
}

// Step is one checker moved by one die: From 25 is the bar, To 0 is off.
type Step struct {
	From, To, Die int8
}

// Start is the opening position, the same for both players.
func Start() Pos {
	var p Pos
	for _, s := range [][2]int8{{24, 2}, {13, 5}, {8, 3}, {6, 5}} {
		p.Me[s[0]] = s[1]
		p.Op[25-s[0]] = s[1]
	}
	return p
}

// Flip gives the position from the other player's side.
func (p Pos) Flip() Pos {
	var q Pos
	for i := 1; i <= 24; i++ {
		q.Me[i] = p.Op[25-i]
		q.Op[25-i] = p.Me[i]
	}
	q.Me[25], q.Me[0] = p.OpBar, p.OpOff
	q.OpBar, q.OpOff = p.Me[25], p.Me[0]
	return q
}

// Home tells whether all my checkers are in my home board or off, so that I may bear off.
func (p *Pos) Home() bool {
	for i := 7; i <= 25; i++ {
		if p.Me[i] > 0 {
			return false
		}
	}
	return true
}

// Can tells whether a checker of mine on from can move by die d, and where to.
func (p *Pos) Can(from, d int8) (int8, bool) {
	if from < 1 || from > 25 || d < 1 || d > 6 || p.Me[from] == 0 {
		return 0, false
	}
	if p.Me[25] > 0 && from != 25 {
		return 0, false // a checker on the bar enters first
	}
	t := from - d
	if t >= 1 {
		return t, p.Op[t] < 2
	}
	if !p.Home() {
		return 0, false
	}
	if t == 0 {
		return 0, true
	}
	// A die higher than needed bears off only from the highest point I hold.
	for i := from + 1; i <= 6; i++ {
		if p.Me[i] > 0 {
			return 0, false
		}
	}
	return 0, true
}

// Apply moves one checker; it hits a lone checker of the other player and tells so.
func (p *Pos) Apply(s Step) (hit bool) {
	p.Me[s.From]--
	p.Me[s.To]++
	if s.To >= 1 && p.Op[s.To] == 1 {
		p.Op[s.To] = 0
		p.OpBar++
		return true
	}
	return false
}

// Won tells whether all my checkers are off.
func (p *Pos) Won() bool { return p.Me[0] == Checkers }

// Turn gives the dice of a roll as the list to play: a double plays four times.
func Turn(a, b int8) []int8 {
	if a == b {
		return []int8{a, a, a, a}
	}
	return []int8{a, b}
}

func without(left []int8, d int8) []int8 {
	out := make([]int8, 0, len(left))
	done := false
	for _, x := range left {
		if x == d && !done {
			done = true
			continue
		}
		out = append(out, x)
	}
	return out
}

type useKey struct {
	p    Pos
	left [4]int8
}

func keyOf(p Pos, left []int8) useKey {
	k := useKey{p: p}
	copy(k.left[:], left)
	if len(left) == 2 && left[0] > left[1] {
		k.left[0], k.left[1] = left[1], left[0]
	}
	return k
}

// most is the largest number of the dice in left that can still be played from p.
func most(p Pos, left []int8, memo map[useKey]int) int {
	if len(left) == 0 {
		return 0
	}
	k := keyOf(p, left)
	if n, ok := memo[k]; ok {
		return n
	}
	best := 0
	tried := [7]bool{}
	for _, d := range left {
		if tried[d] {
			continue
		}
		tried[d] = true
		for from := int8(25); from >= 1 && best < len(left); from-- {
			to, ok := p.Can(from, d)
			if !ok {
				continue
			}
			q := p
			q.Apply(Step{from, to, d})
			best = max(best, 1+most(q, without(left, d), memo))
		}
	}
	memo[k] = best
	return best
}

// Steps lists the legal next steps with the dice still to play. The rules: play as many dice as possible; when
// only one of two different dice can be played, play the higher one if it can be played. A step is legal when
// the rest of the dice can still be played to that most. No step: the turn is over.
func (p Pos) Steps(left []int8) []Step {
	return p.steps(left, map[useKey]int{})
}

func (p Pos) steps(left []int8, memo map[useKey]int) []Step {
	best := most(p, left, memo)
	if best == 0 {
		return nil
	}
	var out []Step
	tried := [7]bool{}
	for _, d := range left {
		if tried[d] {
			continue
		}
		tried[d] = true
		for from := int8(25); from >= 1; from-- {
			to, ok := p.Can(from, d)
			if !ok {
				continue
			}
			q := p
			q.Apply(Step{from, to, d})
			if 1+most(q, without(left, d), memo) == best {
				out = append(out, Step{from, to, d})
			}
		}
	}
	if best == 1 && len(left) == 2 && left[0] != left[1] {
		hi := max(left[0], left[1])
		var keep []Step
		for _, s := range out {
			if s.Die == hi {
				keep = append(keep, s)
			}
		}
		if len(keep) > 0 {
			out = keep
		}
	}
	return out
}

// Play is one full use of the dice: its steps and the position after.
type Play struct {
	Steps []Step
	After Pos
}

// Plays lists every legal full play of the dice in left, each final position once. With no legal step the list
// holds the one empty play.
func (p Pos) Plays(left []int8) []Play {
	memo := map[useKey]int{}
	seen := map[useKey]bool{}
	ends := map[Pos]bool{}
	var out []Play
	var walk func(q Pos, left []int8, steps []Step)
	walk = func(q Pos, left []int8, steps []Step) {
		k := keyOf(q, left)
		if seen[k] {
			return
		}
		seen[k] = true
		next := q.steps(left, memo)
		if len(next) == 0 {
			if !ends[q] {
				ends[q] = true
				out = append(out, Play{Steps: steps, After: q})
			}
			return
		}
		for _, s := range next {
			r := q
			r.Apply(s)
			walk(r, without(left, s.Die), append(append([]Step(nil), steps...), s))
		}
	}
	walk(p, left, nil)
	return out
}

// Pips gives the steps my checkers still have to go.
func (p *Pos) Pips() int {
	n := 0
	for i := 1; i <= 25; i++ {
		n += i * int(p.Me[i])
	}
	return n
}

// OpPips gives the steps the other player's checkers still have to go.
func (p *Pos) OpPips() int {
	n := 25 * int(p.OpBar)
	for i := 1; i <= 24; i++ {
		n += (25 - i) * int(p.Op[i])
	}
	return n
}

// Contact tells whether a checker of mine still has to pass one of the other player's.
func (p *Pos) Contact() bool {
	if p.Me[25] > 0 || p.OpBar > 0 {
		return true
	}
	back := 0 // my rearmost checker
	for i := 24; i >= 1; i-- {
		if p.Me[i] > 0 {
			back = i
			break
		}
	}
	for i := 1; i < back; i++ {
		if p.Op[i] > 0 {
			return true
		}
	}
	return false
}

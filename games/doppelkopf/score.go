package doppelkopf

import "strconv"

// row: one game on the evening's list. It holds the facts of the game; its score is worked out from them.
type row struct {
	Dealer int          `json:"dealer"`
	Type   string       `json:"type"`
	Kind   string       `json:"kind"`
	Solo   int          `json:"solo"`   // the player alone (solo, silent wedding, wedding alone), -1
	Duty   bool         `json:"duty"`   // a compulsory solo
	Forced bool         `json:"forced"` // forced at the end of the list
	Re     [places]bool `json:"re"`     // the Re party
	Pts    [2]int       `json:"pts"`    // card points of Re and Kontra
	Tricks [2]int       `json:"tricks"` // tricks of Re and Kontra
	Ann    [2]int       `json:"ann"`    // the announcements of Re and Kontra, 0 to 5
	Doko   [2]int       `json:"doko"`   // tricks of 40 card points or more, by the party that took them
	Fox    [2]int       `json:"fox"`    // foxes caught, by the party that caught them
	Karl   [2]int       `json:"karl"`   // the jack of clubs took the last trick: 1 for that party
	Score  [places]int  `json:"score"`
}

// rowNow: the row of the game just played.
func (g *state) rowNow() row {
	r := row{Dealer: g.Dealer, Type: g.Type, Kind: g.Kind, Solo: -1, Duty: g.Duty, Forced: g.Forced, Ann: g.Ann}
	if g.alone() {
		for p := range places {
			if g.re(p) {
				r.Solo = p
			}
		}
	}
	for p := range places {
		r.Re[p] = g.re(p)
	}
	special := r.special()
	for i, t := range g.Tricks {
		w := g.party(t.Win)
		pts := points(t.Cards)
		r.Pts[w] += pts
		r.Tricks[w]++
		if !special {
			continue
		}
		if pts >= 40 {
			r.Doko[w]++
		}
		for j, c := range t.Cards {
			if c == aceDiamonds && g.party((t.Lead+j)%places) != w {
				r.Fox[w]++
			}
		}
		if i == len(g.Tricks)-1 && t.Cards[best(g.Kind, g.Set.Second, t.Cards)] == jackClubs {
			r.Karl[w] = 1
		}
	}
	r.Score = rowScore(r)
	return r
}

// special: the special points count in the normal game (the wedding with a partner and poverty play as one),
// not in a game played alone.
func (r row) special() bool { return r.Solo < 0 && r.Type != typeSolo }

// goal: what party x needs to win, by the announcements: card points (pts > 0), every trick (all), or one
// trick (one).
func goal(ann [2]int, x int) (pts int, all, one bool) {
	own, opp := ann[x], ann[1-x]
	switch {
	case own == 5:
		return 0, true, false
	case own >= 2:
		return [...]int{0, 0, 151, 181, 211}[own], false, false
	case opp == 5:
		return 0, false, true
	case opp >= 2:
		return [...]int{0, 0, 90, 60, 30}[opp], false, false
	case x == 0 && own == 0 && opp == 1:
		return 120, false, false // only Kontra was said: Re wins with 120
	case x == 1 && own == 1 && opp == 0:
		return 121, false, false // only Kontra was said: Kontra needs 121
	case x == 0:
		return 121, false, false
	}
	return 120, false, false
}

// reached: party x reached its goal.
func (r row) reached(x int) bool {
	pts, all, one := goal(r.Ann, x)
	switch {
	case all:
		return r.Tricks[1-x] == 0
	case one:
		return r.Tricks[x] >= 1
	}
	return r.Pts[x] >= pts
}

// winner: 0 Re, 1 Kontra, -1 when neither party reached its goal.
func (r row) winner() int {
	switch {
	case r.reached(0):
		return 0
	case r.reached(1):
		return 1
	}
	return -1
}

// point: one line of the count: a reason, its game points and the party they count for.
type point struct {
	What string
	N    int
	To   int
}

var annWords = [...]string{"", "", "no 90", "no 60", "no 30", "black"}

// partyName: Re or Kontra.
func partyName(x int) string {
	if x == 0 {
		return "Re"
	}
	return "Kontra"
}

// annName: the word of announcement k of party x.
func annName(x, k int) string {
	if k == 1 {
		return partyName(x)
	}
	return annWords[k]
}

// points: the game points line by line. With a winner every line counts for it, save the special points; with
// none (both missed an announced goal) only the points for playing the other under 90, 60, 30 or black, the
// points for reaching a mark against an announcement, and the special points count, each for its party.
func (r row) points() []point {
	w := r.winner()
	out := []point{}
	to := func(x int) int {
		if w >= 0 {
			return w
		}
		return x
	}
	if w >= 0 {
		out = append(out, point{"won", 1, w})
	}
	for x := range 2 {
		if w >= 0 && x != w {
			continue
		}
		y := 1 - x
		for _, lim := range []int{90, 60, 30} {
			if r.Pts[y] < lim {
				out = append(out, point{"under " + strconv.Itoa(lim), 1, x})
			}
		}
		if r.Tricks[y] == 0 {
			out = append(out, point{"black", 1, x})
		}
	}
	if w >= 0 {
		for x := range 2 {
			if r.Ann[x] >= 1 {
				out = append(out, point{partyName(x) + " said", 2, w})
			}
		}
		for x := range 2 {
			for k := 2; k <= r.Ann[x]; k++ {
				out = append(out, point{partyName(x) + " said " + annWords[k], 1, w})
			}
		}
	}
	for x := range 2 {
		y := 1 - x
		for _, m := range []struct{ k, mark int }{{2, 120}, {3, 90}, {4, 60}, {5, 30}} {
			if r.Ann[y] >= m.k && r.Pts[x] >= m.mark {
				out = append(out, point{partyName(x) + " " + strconv.Itoa(m.mark) + " against " + annWords[m.k], 1, to(x)})
			}
		}
	}
	if r.special() {
		if w == 1 {
			out = append(out, point{"against the club queens", 1, 1})
		}
		for x := range 2 {
			for range r.Doko[x] {
				out = append(out, point{"Doppelkopf for " + partyName(x), 1, x})
			}
			for range r.Fox[x] {
				out = append(out, point{"fox caught by " + partyName(x), 1, x})
			}
			if r.Karl[x] > 0 {
				out = append(out, point{"Karlchen for " + partyName(x), 1, x})
			}
		}
	}
	return out
}

// value: the game points of the Re party: its lines less the Kontra party's.
func (r row) value() int {
	v := 0
	for _, p := range r.points() {
		if p.To == 0 {
			v += p.N
		} else {
			v -= p.N
		}
	}
	return v
}

// rowScore: each place's score: the game's value for each player of Re, less for each of Kontra; alone, three
// times the value for the soloist and the single value against each of the three.
func rowScore(r row) [places]int {
	v := r.value()
	var s [places]int
	for p := range places {
		switch {
		case r.Solo >= 0 && p == r.Solo:
			s[p] = 3 * v
		case r.Re[p]:
			s[p] = v
		default:
			s[p] = -v
		}
	}
	return s
}

var kindNames = map[string]string{kindDiamonds: "Diamond solo", kindHearts: "Heart solo", kindSpades: "Spade solo",
	kindClubs: "Club solo", kindQueens: "Queen solo", kindJacks: "Jack solo", kindFleshless: "Fleshless solo"}

// gameName: the name of a game on the list and the screen.
func gameName(typ, kind string, alone bool) string {
	switch typ {
	case typeSolo:
		return kindNames[kind]
	case typeWedding:
		if alone {
			return "Wedding alone"
		}
		return "Wedding"
	case typePoverty:
		return "Poverty"
	case typeNormal:
		if alone {
			return "Silent wedding"
		}
		return "Normal game"
	}
	return ""
}

func rowName(r row) string {
	n := gameName(r.Type, r.Kind, r.Solo >= 0)
	if r.Duty {
		n += ", compulsory"
	}
	return n
}

// countLine: the count's sum in one line, for the party that won (or Re): "won 1, under 90 1, Re said 2 = 4".
func countLine(r row) string {
	lead := max(r.winner(), 0)
	s, v := "", 0
	for i, p := range r.points() {
		n := p.N
		if p.To != lead {
			n = -n
		}
		v += n
		if i > 0 {
			s += ", "
		}
		s += p.What + " " + strconv.Itoa(n)
	}
	if s == "" {
		return "no game points"
	}
	return s + " = " + strconv.Itoa(v)
}

func signed(n int) string {
	if n > 0 {
		return "+" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

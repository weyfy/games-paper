package skat

import (
	"strconv"
	"strings"
)

// row is one deal on the evening's list. It keeps what the count needs, not the cards: the score is worked out
// again from it (rowScore), so a save can not hold a score the deal did not make.
type row struct {
	Dealer int          `json:"dealer"`
	Decl   int          `json:"decl"` // the declarer, -1 when all passed (thrown in, or Ramsch)
	Game   game         `json:"game"`
	Bid    int          `json:"bid"`
	Mat    int          `json:"mat"` // matadors
	With   bool         `json:"with"`
	Pts    [places]int  `json:"pts"`  // card points each place took (the declarer's with the Skat)
	Took   [places]bool `json:"took"` // the place took a trick
	Kontra int          `json:"kontra"`
	Ramsch bool         `json:"ramsch"`
	Bock   bool         `json:"bock"` // the deal was in a Bock round
	Score  [places]int  `json:"score"`
}

// outcome of a declarer's row.
func (r row) outcome() outcome {
	o := outcome{DeclPts: r.Pts[r.Decl], DeclTook: r.Took[r.Decl]}
	for p := range places {
		if p != r.Decl && r.Took[p] {
			o.DefTook = true
		}
	}
	return o
}

// tally of a declarer's row.
func (r row) tally() tally { return valueOf(r.Game, r.Bid, r.Mat, r.With, r.outcome()) }

// rowScore: the list's change for each place. A declarer's game: its score (won +value, lost -2 value), times
// 2 for Kontra, 4 for Re, 2 in a Bock round. Ramsch: the most card points lose that many, twice when a player
// took no trick (Jungfrau), twice again in a Bock round; equal most points all lose.
func rowScore(r row) [places]int {
	var s [places]int
	mul := 1
	if r.Bock {
		mul = 2
	}
	switch {
	case r.Decl >= 0:
		s[r.Decl] = r.tally().Score * mul << r.Kontra
	case r.Ramsch:
		top := max(r.Pts[0], r.Pts[1], r.Pts[2])
		if jungfrau(r) {
			mul *= 2
		}
		for p := range places {
			if r.Pts[p] == top {
				s[p] = -top * mul
			}
		}
	}
	return s
}

func jungfrau(r row) bool { return !r.Took[0] || !r.Took[1] || !r.Took[2] }

// bockAfter: the deal starts a Bock round (the switch): a game worth 100 or more, or 60 to 60.
func bockAfter(r row) bool {
	if r.Decl < 0 {
		return false
	}
	return r.tally().Value >= 100 || r.Game.Kind != kindNull && r.Pts[r.Decl] == 60
}

// bockQueue: the Bock deals still owed after the rows (rounds queue up).
func bockQueue(rows []row, on bool) int {
	q := 0
	for _, r := range rows {
		if q > 0 {
			q--
		}
		if on && bockAfter(r) {
			q += bockRun
		}
	}
	return q
}

// rowNow: the deal just ended, as a row of the list.
func (g *state) rowNow() row {
	r := row{Dealer: g.Dealer, Decl: g.Declarer, Game: g.Game, Bid: g.Bid, Kontra: g.Kontra, Ramsch: g.Ramsch,
		Bock: bockQueue(g.List, g.Set.Bock) > 0}
	r.Pts, r.Took = g.cardPts(), g.took()
	if r.Decl >= 0 {
		r.Mat, r.With = matadors(r.Game.Kind, g.twelve())
	} else if !r.Ramsch {
		r.Game, r.Bid = game{}, 0
	}
	r.Score = rowScore(r)
	return r
}

// totals: the list's total of each place.
func (g *state) listTotals() [places]int {
	var t [places]int
	for _, r := range g.List {
		for p := range places {
			t[p] += r.Score[p]
		}
	}
	return t
}

// tourTotals: the list's totals with the tournament points: a won game +50, a lost one -50, and 40 to each
// defender of a lost game.
func (g *state) tourTotals() [places]int {
	t := g.listTotals()
	for _, r := range g.List {
		if r.Decl < 0 {
			continue
		}
		if r.tally().Won {
			t[r.Decl] += tourWin
			continue
		}
		t[r.Decl] -= tourWin
		for p := range places {
			if p != r.Decl {
				t[p] += tourLoss
			}
		}
	}
	return t
}

// totals: what ranks the players: the tournament totals with that switch, else the list.
func (g *state) totals() [places]int {
	if g.Set.Tour {
		return g.tourTotals()
	}
	return g.listTotals()
}

// games: the games each place won and lost as declarer.
func (g *state) games() (won, lost [places]int) {
	for _, r := range g.List {
		if r.Decl < 0 {
			continue
		}
		if r.tally().Won {
			won[r.Decl]++
		} else {
			lost[r.Decl]++
		}
	}
	return
}

// gameName: a declaration in words, "Clubs hand schneider announced", "Null ouvert".
func gameName(d game) string {
	if d.Kind == "" {
		return ""
	}
	d = d.normal()
	parts := []string{strings.ToUpper(d.Kind[:1]) + d.Kind[1:]}
	if d.Hand && !(d.Ouvert && d.Kind != kindNull) {
		parts = append(parts, "hand")
	}
	switch {
	case d.Ouvert:
		parts = append(parts, "ouvert")
	case d.Schwarz:
		parts = append(parts, "schwarz announced")
	case d.Schneider:
		parts = append(parts, "schneider announced")
	}
	return strings.Join(parts, " ")
}

// rowName: what a row of the list says in the game column.
func rowName(r row) string {
	switch {
	case r.Ramsch:
		return "Ramsch"
	case r.Decl < 0:
		return "All passed"
	}
	return gameName(r.Game)
}

// rowLine: the count of a row in words: "with 2, game 3, hand 4, times clubs 12 = 48; Kontra: 96".
func rowLine(r row) string {
	switch {
	case r.Ramsch:
		top := max(r.Pts[0], r.Pts[1], r.Pts[2])
		s := "Most card points: " + strconv.Itoa(top) + " lose " + strconv.Itoa(top)
		if jungfrau(r) {
			s += ", twice for a player without a trick"
		}
		if r.Bock {
			s += ", twice for Bock"
		}
		return s
	case r.Decl < 0:
		return "The deal is thrown in."
	}
	t := r.tally()
	s := t.line(r.Game.Kind)
	n := t.Value
	if !t.Won {
		s += "; lost counts twice: " + strconv.Itoa(2*n)
		n *= 2
	}
	if r.Kontra > 0 {
		n *= 2
		s += "; Kontra " + strconv.Itoa(n)
	}
	if r.Kontra > 1 {
		n *= 2
		s += "; Re " + strconv.Itoa(n)
	}
	if r.Bock {
		n *= 2
		s += "; Bock " + strconv.Itoa(n)
	}
	return s
}

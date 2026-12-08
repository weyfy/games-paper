package conquest

import (
	"encoding/json"
	"errors"
	"slices"

	"gamespaper/kit"
)

// The view: everything is open, nothing is hidden from any seat. Each seat's view names that seat (you) and
// holds the choices only that seat may make now (can). At one tablet, the choices are those of the person the
// game waits for. The map's fixed parts (names, grid places, neighbours, lanes) come with every view, so the
// page holds no copy of the map.

type viewPlayer struct {
	Colour  int  `json:"colour"`
	Tablet  bool `json:"tablet"`
	Level   int  `json:"level"`
	Out     bool `json:"out"`
	Regions int  `json:"regions"`
	Armies  int  `json:"armies"`
	Isles   int  `json:"isles"`
}

type viewRegion struct {
	Name   string `json:"name"`
	Isle   int    `json:"isle"`
	Col    int    `json:"col"`
	Row    int    `json:"row"`
	Nb     []int  `json:"nb"`
	Owner  int    `json:"owner"`
	Armies int    `json:"armies"`
	Placed int    `json:"placed"`
}

type viewIsle struct {
	Name     string `json:"name"`
	Harbours int    `json:"harbours"` // the armies the whole isle brings
	Size     int    `json:"size"`
	Col      int    `json:"col"` // where its name stands
	Row      int    `json:"row"`
	Owner    int    `json:"owner"` // the seat holding all of it, or -1
}

type viewCan struct {
	Seat   int    `json:"seat"`   // whose choices these are, or -1
	Place  bool   `json:"place"`  // tap own regions to place armies
	Attack bool   `json:"attack"` // battles and the move are open
	Throw  int    `json:"throw"`  // real dice to type now, or 0
	Side   string `json:"side"`   // the throw: "attack" or "defence"
}

type view struct {
	Mode    string       `json:"mode"`
	Dice    string       `json:"dice"`
	Length  string       `json:"length"`
	You     int          `json:"you"` // the device's seat in a linked game; -1 at one tablet
	Turn    int          `json:"turn"`
	Due     int          `json:"due"`
	Phase   string       `json:"phase"`
	Round   int          `json:"round"`
	Rounds  int          `json:"rounds"` // the last tide
	Goal    int          `json:"goal"`   // whole isles that win at once
	Left    int          `json:"left"`
	Gain    []int        `json:"gain"`
	Players []viewPlayer `json:"players"`
	Regions []viewRegion `json:"regions"`
	Isles   []viewIsle   `json:"isles"`
	Lanes   [][2]int     `json:"lanes"`
	Fight   *fight       `json:"fight"`
	Last    *last        `json:"last"`
	Moved   []int        `json:"moved"`
	Can     viewCan      `json:"can"`
	Log     []string     `json:"log"`
	Over    bool         `json:"over"`
	Won     int          `json:"won"`
	Tie     bool         `json:"tie"`
	Why     string       `json:"why"`
	Rank    []int        `json:"rank"`
}

// View is the view at one tablet.
func (g *state) View() any { return g.ViewFor(-1) }

// ViewFor is what device seat dev sees; -1 at one tablet.
func (g *state) ViewFor(dev int) any {
	if g.Mode != modeLinked {
		dev = -1
	}
	lr := lengths[g.Length]
	v := view{Mode: g.Mode, Dice: g.Dice, Length: g.Length, You: dev, Turn: g.Turn, Due: g.due(), Phase: g.Phase,
		Round: g.Round, Rounds: lr.Rounds, Goal: lr.Goal, Left: g.Left, Gain: slices.Clone(g.Gain),
		Lanes: slices.Clone(Lanes), Moved: slices.Clone(g.Moved), Log: slices.Clone(g.Log),
		Over: g.Phase == phOver, Won: g.Won, Tie: g.Tie, Why: g.Why, Rank: []int{}}
	if v.Over {
		v.Rank = g.rank()
	}
	if f := g.Fight; f != nil {
		c := *f
		c.Att, c.Def = slices.Clone(f.Att), slices.Clone(f.Def)
		v.Fight = &c
	}
	if l := g.Last; l != nil {
		c := *l
		c.Att, c.Def = slices.Clone(l.Att), slices.Clone(l.Def)
		v.Last = &c
	}
	for i, p := range g.Ps {
		v.Players = append(v.Players, viewPlayer{Colour: p.Colour, Tablet: p.Tablet, Level: p.Level, Out: p.Out,
			Regions: g.regionsOf(i), Armies: g.armiesOf(i), Isles: g.islesOf(i)})
	}
	for i, r := range Regions {
		v.Regions = append(v.Regions, viewRegion{Name: r.Name, Isle: r.Isle, Col: r.Col, Row: r.Row, Nb: slices.Clone(r.Nb),
			Owner: g.Owner[i], Armies: g.Armies[i], Placed: g.Placed[i]})
	}
	for k, is := range Isles {
		v.Isles = append(v.Isles, viewIsle{Name: is.Name, Harbours: is.Harbours, Size: len(is.Regions), Col: is.LabelCol,
			Row: is.LabelRow, Owner: g.isleOwner(k)})
	}
	v.Can = g.choices(dev)
	return v
}

// choices are the choices of the seat the game waits for, when this device (or this tablet) acts for it.
func (g *state) choices(dev int) viewCan {
	c := viewCan{Seat: -1, Side: ""}
	s := g.due()
	if s < 0 || g.Ps[s].Tablet || g.Mode == modeLinked && s != dev {
		return c
	}
	c.Seat = s
	switch f := g.Fight; {
	case f != nil && len(f.Att) < f.A:
		c.Throw, c.Side = f.A, "attack"
	case f != nil:
		c.Throw, c.Side = f.D, "defence"
	case g.Phase == phPlace:
		c.Place = true
	case g.Phase == phAttack:
		c.Attack = true
	}
	return c
}

// CheckView tests a view that came from the room (the other device's helper): every number in range, every
// list of the right length. The page then draws it without further checks.
func CheckView(raw json.RawMessage) error {
	var v view
	if err := kit.Decode(raw, &v); err != nil {
		return errors.New("not an Isles view")
	}
	bad := errors.New("an Isles view out of range")
	n := len(v.Players)
	seat := func(s int, none bool) bool { return s >= 0 && s < n || none && s == -1 }
	lr, okLen := lengths[v.Length]
	dice := func(xs []int, most int) bool {
		if xs == nil || len(xs) > most {
			return false
		}
		for _, x := range xs {
			if x < 1 || x > 6 {
				return false
			}
		}
		return true
	}
	switch {
	case v.Mode != modeHere && v.Mode != modeLinked, v.Dice != "real" && v.Dice != "tablet", !okLen,
		n < rules.Min || n > rules.Max, !seat(v.You, true), v.Mode == modeHere && v.You != -1,
		!seat(v.Turn, false), !seat(v.Due, true), !slices.Contains([]string{phPlace, phAttack, phOver}, v.Phase),
		v.Round < 1 || v.Round > lr.Rounds, v.Rounds != lr.Rounds, v.Goal != lr.Goal,
		v.Left < 0 || v.Left > maxArmies, len(v.Gain) != 4,
		len(v.Regions) != N, len(v.Isles) != len(Isles), len(v.Lanes) != len(Lanes),
		v.Moved == nil || len(v.Moved) != 0 && len(v.Moved) != 3, v.Log == nil || len(v.Log) > maxLog,
		!seat(v.Won, true), v.Over != (v.Won >= 0), v.Over != (v.Phase == phOver), v.Tie && !v.Over,
		!slices.Contains([]string{"", "last", "isles", "tide"}, v.Why),
		v.Rank == nil || len(v.Rank) != 0 && len(v.Rank) != n,
		!seat(v.Can.Seat, true), v.Can.Throw < 0 || v.Can.Throw > MaxAttack, !slices.Contains([]string{"", "attack", "defence"}, v.Can.Side):
		return bad
	}
	for _, x := range v.Gain {
		if x < 0 || x > maxArmies {
			return bad
		}
	}
	for _, p := range v.Players {
		if p.Colour < 0 || p.Colour >= 6 || p.Level < 0 || p.Level > 3 || p.Tablet != (p.Level > 0) ||
			p.Regions < 0 || p.Regions > N || p.Armies < 0 || p.Armies > N*maxArmies || p.Isles < 0 || p.Isles > len(Isles) {
			return bad
		}
	}
	for i, r := range v.Regions {
		if len(r.Name) == 0 || len(r.Name) > 20 || r.Isle < 0 || r.Isle >= len(Isles) || r.Col < 0 || r.Col >= Cols ||
			r.Row < 0 || r.Row >= Rows || len(r.Nb) == 0 || len(r.Nb) > 8 || !seat(r.Owner, false) ||
			r.Armies < 1 || r.Armies > maxArmies || r.Placed < 0 || r.Placed > maxArmies {
			return bad
		}
		for _, x := range r.Nb {
			if x < 0 || x >= N || x == i {
				return bad
			}
		}
	}
	for _, is := range v.Isles {
		if len(is.Name) == 0 || len(is.Name) > 20 || is.Harbours < 0 || is.Harbours > N || is.Size < 1 || is.Size > N ||
			is.Col < 0 || is.Col >= Cols || is.Row < 0 || is.Row >= Rows || !seat(is.Owner, true) {
			return bad
		}
	}
	for _, l := range v.Lanes {
		if !region(l[0]) || !region(l[1]) || l[0] == l[1] {
			return bad
		}
	}
	for _, x := range v.Moved {
		if x < 0 || x > maxArmies {
			return bad
		}
	}
	if len(v.Moved) == 3 && (!region(v.Moved[0]) || !region(v.Moved[1])) {
		return bad
	}
	for _, l := range v.Log {
		if len(l) > 200 {
			return bad
		}
	}
	for _, s := range v.Rank {
		if !seat(s, false) {
			return bad
		}
	}
	if f := v.Fight; f != nil && (!region(f.From) || !region(f.To) || f.A < 1 || f.A > MaxAttack || f.D < 1 || f.D > MaxDefence ||
		!dice(f.Att, MaxAttack) || !dice(f.Def, MaxDefence)) {
		return bad
	}
	if l := v.Last; l != nil && (!region(l.From) || !region(l.To) || !seat(l.By, false) || !seat(l.Against, false) ||
		!dice(l.Att, MaxAttack) || len(l.Att) == 0 || !dice(l.Def, MaxDefence) || len(l.Def) == 0 ||
		l.AttLoss < 0 || l.AttLoss > MaxDefence || l.DefLoss < 0 || l.DefLoss > MaxAttack) {
		return bad
	}
	return nil
}

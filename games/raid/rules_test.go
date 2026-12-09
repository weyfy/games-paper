package raid

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// pc is one boat of a test position: its side and rank.
type pc struct{ s, r int }

// position builds a game in play where only the boats given float (board cells), with seat turn to move.
func position(t testing.TB, turn int, boats map[int]pc) *state {
	t.Helper()
	g := newLinked(t, 7, 0, 0, 0)
	var used [2][Boats]bool
	g.at = [Cells]int8{}
	for s := range 2 {
		for i := range Boats {
			g.pos[s][i] = -1
		}
	}
	for n, b := range boats {
		i := -1
		for j, x := range g.Setups[b.s] {
			if x.Rank == b.r && !used[b.s][j] {
				i = j
				break
			}
		}
		if i < 0 {
			t.Fatalf("no free boat of rank %d for side %d", b.r, b.s)
		}
		used[b.s][i] = true
		g.pos[b.s][i] = n
		g.at[n] = int8(1 + b.s*Boats + i)
		g.moved[b.s][i] = !home(b.s, n)
	}
	g.turn = turn
	g.seen = map[uint64]int{g.key(turn): 1}
	return g
}

// board lists the boats of a game as cell -> side and rank.
func board(g *state) map[int]pc {
	out := map[int]pc{}
	for n := range Cells {
		if s, i := g.who(n); s >= 0 {
			out[n] = pc{s, g.rank(s, i)}
		}
	}
	return out
}

// The cells of the meeting cases: in open water, away from the fog.
const (
	from   = 43 // row 5, column 3
	to     = 35 // row 4, column 3
	lh0    = 63
	lh1    = 0
	spare0 = 56
	spare1 = 7
)

// outcome is what the rules say happens when rank a moves onto rank d (rules.md, "Your turn").
func outcome(a, d int) string {
	switch {
	case a == lantern:
		return "light"
	case d == lighthouse:
		return "take"
	case a == fireship:
		return "both"
	case a > d:
		return "mover stays"
	case a < d:
		return "met stays"
	}
	return "both"
}

type ruleCase struct {
	name   string
	boats  map[int]pc
	turn   int
	steps  [][2]int // moves before the one tested, all allowed
	f, t   int
	refuse string // a part of the refusal; "" when the move is allowed
	after  map[int]pc
	winner int // -1 while the game runs
	end    int
	shown  *bool // whether the two boats' ranks show afterwards
	line   string
	padTo  int  // the moves made before, for the cap
	out    bool // the seat not on turn tries the move
}

func yes() *bool { b := true; return &b }
func no() *bool  { b := false; return &b }

// with adds the lighthouses and a spare skiff for each side to a set of boats.
func with(m map[int]pc) map[int]pc {
	out := map[int]pc{lh0: {0, lighthouse}, lh1: {1, lighthouse}, spare0: {0, 3}, spare1: {1, 3}}
	for n, b := range m {
		out[n] = b
	}
	return out
}

// ruleCases follows the rule table: every pair of ranks in a meeting, the fireship and the lantern each way,
// the fog, the move rules, the set-up rules (TestSetupRules), each end, the repeat rule and the cap.
func ruleCases() []ruleCase {
	var cs []ruleCase
	for _, a := range []int{fireship, lantern, 3, 4, 5, 6, 7} {
		for d := 0; d <= topRank; d++ {
			c := ruleCase{name: fmt.Sprintf("%s (%d) moves onto %s (%d)", name(a), a, name(d), d),
				boats: with(map[int]pc{from: {0, a}, to: {1, d}}), f: from, t: to, winner: -1}
			if d == lighthouse {
				delete(c.boats, lh1)
			}
			after := with(nil)
			if d == lighthouse {
				delete(after, lh1)
			}
			switch outcome(a, d) {
			case "light":
				after[from], after[to] = pc{0, a}, pc{1, d}
				c.shown = yes()
			case "take":
				after[to] = pc{0, a}
				c.winner, c.end = 0, endLighthouse
			case "mover stays":
				after[to] = pc{0, a}
				c.shown = yes()
			case "met stays":
				after[to] = pc{1, d}
				c.shown = yes()
			case "both":
				c.shown = yes()
			}
			c.after = after
			cs = append(cs, c)
		}
	}
	// The fireship each way, the lantern each way, by name.
	cs = append(cs,
		ruleCase{name: "a fireship that is met sinks", boats: with(map[int]pc{from: {0, 3}, to: {1, fireship}}),
			f: from, t: to, after: with(map[int]pc{to: {0, 3}}), winner: -1, shown: yes(), line: "Your skiff (3) met a fireship (1). The fireship sank. The higher rank stays."},
		ruleCase{name: "a fireship that meets the galleon sinks with it", boats: with(map[int]pc{from: {0, fireship}, to: {1, 7}}),
			f: from, t: to, after: with(nil), winner: -1, shown: yes(), line: "Your fireship (1) met a galleon (7). Both sank. A fireship sinks with the boat it meets."},
		ruleCase{name: "a lantern that is met sinks to a skiff", boats: with(map[int]pc{from: {0, 3}, to: {1, lantern}}),
			f: from, t: to, after: with(map[int]pc{to: {0, 3}}), winner: -1, shown: yes()},
		ruleCase{name: "a lantern can not light a rank that shows", boats: with(map[int]pc{from: {0, lantern}, to: {1, 5}}),
			steps: [][2]int{{from, to}, {spare1, spare1 - 1}}, f: from, t: to, refuse: "shows already"},
		ruleCase{name: "the line of a light", boats: with(map[int]pc{from: {0, lantern}, to: {1, 6}}),
			f: from, t: to, after: with(map[int]pc{from: {0, lantern}, to: {1, 6}}), winner: -1, shown: yes(),
			line: "Your lantern (2) lit a schooner (6). A lit rank shows on both tablets."},
		ruleCase{name: "the line of a meeting", boats: with(map[int]pc{from: {0, 4}, to: {1, 5}}),
			f: from, t: to, after: with(map[int]pc{to: {1, 5}}), winner: -1, shown: yes(),
			line: "Your cutter (4) met a sloop (5). Your cutter sank. The higher rank stays."},
	)
	// The fog: cell 36 (row 4, column 4) is fog, 44 below it and 28 above it are open water.
	cs = append(cs,
		ruleCase{name: "a meeting in the fog shows no rank", boats: with(map[int]pc{44: {0, 5}, 36: {1, 4}}),
			f: 44, t: 36, after: with(map[int]pc{36: {0, 5}}), winner: -1, shown: no(),
			line: "Your sloop (5) met a boat in the fog. The other boat sank. In the fog no rank shows."},
		ruleCase{name: "a meeting in the fog keeps the rank rule", boats: with(map[int]pc{44: {0, 3}, 36: {1, 6}}),
			f: 44, t: 36, after: with(map[int]pc{36: {1, 6}}), winner: -1, shown: no()},
		ruleCase{name: "equal ranks in the fog both sink", boats: with(map[int]pc{44: {0, 4}, 36: {1, 4}}),
			f: 44, t: 36, after: with(nil), winner: -1, shown: no()},
		ruleCase{name: "a fireship in the fog sinks with its boat", boats: with(map[int]pc{44: {0, fireship}, 36: {1, 7}}),
			f: 44, t: 36, after: with(nil), winner: -1, shown: no()},
		ruleCase{name: "a meeting out of the fog shows both ranks", boats: with(map[int]pc{36: {0, 5}, 28: {1, 4}}),
			f: 36, t: 28, after: with(map[int]pc{28: {0, 5}}), winner: -1, shown: yes()},
		ruleCase{name: "a lantern can not light a boat in the fog", boats: with(map[int]pc{44: {0, lantern}, 36: {1, 4}}),
			f: 44, t: 36, refuse: "in the fog"},
		ruleCase{name: "a lantern in the fog lights a boat outside it", boats: with(map[int]pc{36: {0, lantern}, 28: {1, 4}}),
			f: 36, t: 28, after: with(map[int]pc{36: {0, lantern}, 28: {1, 4}}), winner: -1, shown: yes()},
		ruleCase{name: "a boat may enter the fog", boats: with(map[int]pc{44: {0, 4}}),
			f: 44, t: 36, after: with(map[int]pc{36: {0, 4}}), winner: -1},
	)
	// The move rules.
	mv := func(name string, f, t int, refuse string) ruleCase {
		return ruleCase{name: name, boats: with(map[int]pc{43: {0, 4}, 42: {0, 5}}), f: f, t: t, refuse: refuse, winner: -1}
	}
	cs = append(cs,
		mv("a boat moves ahead", 43, 35, ""),
		mv("a boat moves back", 43, 51, ""),
		mv("a boat moves to the side", 43, 44, ""),
		mv("no move across a corner", 43, 36, "one cell, straight"),
		mv("no move of two cells", 43, 27, "one cell, straight"),
		mv("no move off the board", 63-7, 64, "no such cell"),
		mv("no move onto an own boat", 43, 42, "your own boat"),
		mv("the lighthouse never moves", lh0, lh0-1, "never moves"),
		mv("no move of the other side's boat", spare1, spare1+8, "not your boat"),
		mv("no move from an empty cell", 20, 21, "not your boat"),
		ruleCase{name: "no move out of turn", boats: with(map[int]pc{43: {0, 4}}), turn: 1, out: true, f: 43, t: 35, refuse: "your turn"},
		ruleCase{name: "no move along a row's end", boats: with(map[int]pc{47: {0, 4}}), f: 47, t: 48, refuse: "one cell, straight"},
	)
	// The ends.
	cs = append(cs,
		ruleCase{name: "the side that can not move loses", boats: map[int]pc{lh0: {0, 0}, lh1: {1, 0}, 43: {0, 6}, 35: {1, 4}, spare0: {0, 3}},
			f: 43, t: 35, after: map[int]pc{lh0: {0, 0}, lh1: {1, 0}, 35: {0, 6}, spare0: {0, 3}}, winner: 0, end: endStuck, shown: yes()},
		ruleCase{name: "both last boats sink: the side to move loses", boats: map[int]pc{lh0: {0, 0}, lh1: {1, 0}, 43: {0, 4}, 35: {1, 4}, spare0: {0, 3}},
			f: 43, t: 35, after: map[int]pc{lh0: {0, 0}, lh1: {1, 0}, spare0: {0, 3}}, winner: 0, end: endStuck, shown: yes()},
		ruleCase{name: "the cap: more boats afloat wins", boats: with(map[int]pc{43: {0, 4}, 44: {0, 5}, 12: {1, 7}}), padTo: table.Cap - 1,
			f: 43, t: 35, after: with(map[int]pc{35: {0, 4}, 44: {0, 5}, 12: {1, 7}}), winner: 0, end: endCap},
		ruleCase{name: "the cap: with as many boats, the higher sum of ranks wins", boats: with(map[int]pc{43: {0, 4}, 12: {1, 7}}), padTo: table.Cap - 1,
			turn: 1, f: 12, t: 13, after: with(map[int]pc{43: {0, 4}, 13: {1, 7}}), winner: 1, end: endCap},
		ruleCase{name: "the cap: as many boats and the same sum is a draw", boats: with(map[int]pc{43: {0, 4}, 12: {1, 4}}), padTo: table.Cap - 1,
			f: 43, t: 35, after: with(map[int]pc{35: {0, 4}, 12: {1, 4}}), winner: 2, end: endCap},
		ruleCase{name: "only lanterns, one against one: a draw at once", boats: map[int]pc{lh0: {0, 0}, lh1: {1, 0}, 43: {0, lantern}, 20: {1, lantern}},
			f: 43, t: 35, after: map[int]pc{lh0: {0, 0}, lh1: {1, 0}, 35: {0, lantern}, 20: {1, lantern}}, winner: 2, end: endLanterns},
		ruleCase{name: "only lanterns, two against one: the side with two wins at once", boats: map[int]pc{lh0: {0, 0}, lh1: {1, 0}, 43: {0, lantern}, 44: {0, lantern}, 20: {1, lantern}},
			turn: 1, f: 20, t: 28, after: map[int]pc{lh0: {0, 0}, lh1: {1, 0}, 43: {0, lantern}, 44: {0, lantern}, 28: {1, lantern}}, winner: 0, end: endLanterns},
		ruleCase{name: "a meeting that sinks both last boats leaves only lanterns: the count", boats: map[int]pc{lh0: {0, 0}, lh1: {1, 0}, 43: {0, 4}, 35: {1, 4}, 50: {0, lantern}, 10: {1, lantern}, 11: {1, lantern}},
			f: 43, t: 35, after: map[int]pc{lh0: {0, 0}, lh1: {1, 0}, 50: {0, lantern}, 10: {1, lantern}, 11: {1, lantern}}, winner: 1, end: endLanterns, shown: yes()},
		ruleCase{name: "a fireship that sinks the last other boat leaves only lanterns: the count", boats: map[int]pc{lh0: {0, 0}, lh1: {1, 0}, 43: {0, fireship}, 35: {1, 7}, 50: {0, lantern}, 10: {1, lantern}},
			f: 43, t: 35, after: map[int]pc{lh0: {0, 0}, lh1: {1, 0}, 50: {0, lantern}, 10: {1, lantern}}, winner: 2, end: endLanterns, shown: yes()},
		ruleCase{name: "only the lighthouses are left: the count, a draw", boats: map[int]pc{lh0: {0, 0}, lh1: {1, 0}, 43: {0, 4}, 35: {1, 4}},
			f: 43, t: 35, after: map[int]pc{lh0: {0, 0}, lh1: {1, 0}}, winner: 2, end: endLanterns, shown: yes()},
		ruleCase{name: "lanterns and one skiff: the game runs on", boats: map[int]pc{lh0: {0, 0}, lh1: {1, 0}, 43: {0, lantern}, 20: {1, lantern}, spare0: {0, 3}},
			f: 43, t: 35, after: map[int]pc{lh0: {0, 0}, lh1: {1, 0}, 35: {0, lantern}, 20: {1, lantern}, spare0: {0, 3}}, winner: -1},
		ruleCase{name: "one move before the cap the game runs on", boats: with(map[int]pc{43: {0, 4}, 12: {1, 7}}), padTo: table.Cap - 2,
			f: 43, t: 35, after: with(map[int]pc{35: {0, 4}, 12: {1, 7}}), winner: -1},
	)
	// The repeat rule: two boats go back and forth; the third time a position would stand, the move is refused.
	rep := map[int]pc{lh0: {0, 0}, lh1: {1, 0}, 50: {0, 4}, 10: {1, 4}}
	there := [][2]int{{50, 42}, {10, 18}, {42, 50}, {18, 10}}
	cs = append(cs,
		ruleCase{name: "a position may stand a second time", boats: rep, steps: there[:3],
			turn: 1, f: 18, t: 10, after: rep, winner: -1},
		ruleCase{name: "no move makes a position stand a third time", boats: rep, steps: append(append([][2]int{}, there...), there[:3]...),
			turn: 1, f: 18, t: 10, refuse: "third time"},
		ruleCase{name: "another move is still allowed there", boats: rep, steps: append(append([][2]int{}, there...), there[:3]...),
			turn: 1, f: 18, t: 19, after: map[int]pc{lh0: {0, 0}, lh1: {1, 0}, 50: {0, 4}, 19: {1, 4}}, winner: -1},
	)
	return cs
}

func TestRuleCases(t *testing.T) {
	cs := ruleCases()
	if len(cs) < 50 {
		t.Fatalf("only %d rule cases", len(cs))
	}
	names := map[string]bool{}
	for _, c := range cs {
		if names[c.name] {
			t.Fatalf("two cases named %q", c.name)
		}
		names[c.name] = true
		t.Run(c.name, func(t *testing.T) {
			g := position(t, 0, c.boats)
			for _, st := range c.steps {
				if err := g.move(g.turn, st[0], st[1]); err != nil {
					t.Fatalf("step %v: %v", st, err)
				}
			}
			for len(g.Steps) < c.padTo {
				g.Steps = append(g.Steps, step{})
			}
			if len(c.steps) == 0 {
				g.turn = c.turn
				g.seen = map[uint64]int{g.key(g.turn): 1}
			} else if g.turn != c.turn {
				t.Fatalf("seat %d to move, the case says %d", g.turn, c.turn)
			}
			before, _ := g.Save()
			mover, ts, met := -1, -1, -1
			if c.f >= 0 && c.f < Cells && c.t >= 0 && c.t < Cells {
				_, mover = g.who(c.f)
				ts, met = g.who(c.t)
			}
			seat := c.turn
			if c.out {
				seat = 1 - seat
			}
			err := g.move(seat, c.f, c.t)
			if c.refuse != "" {
				if err == nil || !strings.Contains(err.Error(), c.refuse) {
					t.Fatalf("want a refusal with %q, got %v", c.refuse, err)
				}
				if after, _ := g.Save(); string(after) != string(before) {
					t.Fatal("a refused move changed the game")
				}
				return
			}
			if err != nil {
				t.Fatalf("refused: %v", err)
			}
			if got := board(g); c.after != nil && fmt.Sprint(got) != fmt.Sprint(c.after) {
				t.Fatalf("board\n got %v\nwant %v", got, c.after)
			}
			if g.winner != c.winner || (c.winner >= 0 && g.end != c.end) {
				t.Fatalf("winner %d end %d, want %d %d", g.winner, g.end, c.winner, c.end)
			}
			if c.shown != nil {
				if g.shown[c.turn][mover] != *c.shown || (ts >= 0 && g.shown[ts][met] != *c.shown) {
					t.Fatalf("shown %v %v, want %v", g.shown[c.turn][mover], g.shown[ts][met], *c.shown)
				}
			}
			if c.line != "" {
				if l := g.line(c.turn, g.events[len(g.events)-1]); l != c.line {
					t.Fatalf("line %q, want %q", l, c.line)
				}
			}
		})
	}
}

// TestRuleTable: the table that holds every number keeps the frame of the game.
func TestRuleTable(t *testing.T) {
	sum := 0
	for i, k := range table.Kinds {
		if k.Rank != i || k.Count < 1 || k.Name == "" {
			t.Fatalf("kind %d: %+v", i, k)
		}
		sum += k.Count
	}
	if sum != Boats || Boats != 2*N || table.Kinds[lighthouse].Count != 1 || len(table.Kinds) != topRank+1 {
		t.Fatalf("%d boats per side, %d cells in two rows", sum, 2*N)
	}
	for _, n := range table.Fog {
		if n/N < 2 || n/N > N-3 || !fog[Cells-1-n] {
			t.Fatalf("fog cell %d is not in the open middle, or has no twin", n)
		}
	}
	if table.Cap < 100 || table.Repeat < 1 {
		t.Fatal("cap or repeat out of range")
	}
	// The numbers in rules.md follow the table.
	for _, k := range table.Kinds {
		if !strings.Contains(Rules, fmt.Sprintf("%d %s", k.Rank, k.Name)) {
			t.Fatalf("rules.md does not name %d %s", k.Rank, k.Name)
		}
	}
	for _, s := range []string{fmt.Sprintf("After %d moves", table.Cap), fmt.Sprintf("%d fog cells", len(table.Fog))} {
		if !strings.Contains(strings.ReplaceAll(Rules, "Eight", "8"), s) {
			t.Fatalf("rules.md does not say %q", s)
		}
	}
}

// TestRulesPageTells: the page tells the rules the code keeps that a reader can not guess: the draw at the
// cap, the lantern and a rank that shows already, who moves first, what a position is, and the end when
// only lanterns are left (review M-1, M-3).
func TestRulesPageTells(t *testing.T) {
	for _, s := range []string{
		"of both sides together", "else a draw",
		"nor a rank that shows already",
		"you move first", "The first side changes each round",
		"A position: the cells each side holds, and whose turn",
		"With only lighthouses and lanterns left, this count decides at once",
	} {
		if !strings.Contains(Rules, s) {
			t.Errorf("rules.md does not say %q", s)
		}
	}
}

// TestSetupRules: a set-up action keeps 16 boats, the counts per rank and the own two rows.
func TestSetupRules(t *testing.T) {
	g0 := newLinked(t, 3, 0, 0, 1)
	good := func(s int) []boat {
		out := make([]boat, Boats)
		for k, b := range g0.Setups[s] {
			out[k] = boat{turned(s, b.At), b.Rank}
		}
		return out
	}
	cases := []struct {
		name   string
		edit   func(b []boat) []boat
		refuse string
	}{
		{"a set-up of 16 boats in the own rows", func(b []boat) []boat { return b }, ""},
		{"a boat too many", func(b []boat) []boat { return append(b, boat{40, 3}) }, "16 boats"},
		{"a boat too few", func(b []boat) []boat { return b[1:] }, "16 boats"},
		{"a rank twice too often", func(b []boat) []boat {
			for k := range b {
				if b[k].Rank == 3 {
					b[k].Rank = 7
					break
				}
			}
			return b
		}, "of rank"},
		{"two lighthouses", func(b []boat) []boat {
			for k := range b {
				if b[k].Rank == 3 {
					b[k].Rank = 0
					break
				}
			}
			return b
		}, "of rank"},
		{"a boat outside the own rows", func(b []boat) []boat { b[0].At = 40; return b }, "own two rows"},
		{"a boat off the board", func(b []boat) []boat { b[0].At = 64; return b }, "own two rows"},
		{"two boats on one cell", func(b []boat) []boat { b[1].At = b[0].At; return b }, "one cell"},
		{"a rank that does not exist", func(b []boat) []boat { b[0].Rank = 9; return b }, "no such rank"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for seat := range 2 {
				g := newLinked(t, 3, 0, 0, 1)
				g.Ready = [2]bool{}
				g.rebuild()
				b, _ := json.Marshal(map[string]any{"setup": c.edit(good(seat))})
				before, _ := g.Save()
				err := g.ActFor(seat, b)
				if c.refuse == "" {
					if err != nil {
						t.Fatal(err)
					}
					continue
				}
				if err == nil || !strings.Contains(err.Error(), c.refuse) {
					t.Fatalf("seat %d: want %q, got %v", seat, c.refuse, err)
				}
				if after, _ := g.Save(); string(after) != string(before) {
					t.Fatal("a refused set-up changed the game")
				}
			}
		})
	}
}

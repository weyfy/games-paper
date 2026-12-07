package deephalls

import (
	"encoding/json"
	"fmt"
	"testing"
)

func act(g *state, s string) error { return g.Act(json.RawMessage(s)) }

func goAct(p pos) string { return fmt.Sprintf(`{"go":[%d,%d]}`, p.X, p.Y) }

func has(g *state, kind string) bool {
	for _, p := range g.Pack {
		if p == kind {
			return true
		}
	}
	return false
}

// known is the map as the player knows it: unseen tiles are walls, water too.
func known(g *state) []byte {
	t := []byte(g.Map)
	for i := range t {
		if g.Seen[i] != '1' || t[i] == tWater {
			t[i] = tWall
		}
	}
	return t
}

// firstTimer is a test player who plays like a careful beginner. It strikes a foe next to it, drinks when low,
// lets a foe in sight come to it, rests when hurt, picks up what it sees, walks to the nearest unknown edge,
// and takes the stairs when nothing is left to explore. It only uses what the screen shows.
type beginner struct{ patience int }

func firstTimer(g *state) string { return (&beginner{}).next(g) }

func (b *beginner) next(g *state) string {
	v := g.visible()
	me := g.me()
	low := g.HP*100 <= g.MaxHP*40
	var adj, inSight []int
	for k, f := range g.Foes {
		p := pos{f.X, f.Y}
		if !v[p.i()] {
			continue
		}
		inSight = append(inSight, k)
		if near(p, me) && canStep(g.mapBytes(), me, p) {
			adj = append(adj, k)
		}
	}
	if low && has(g, "potion") && len(inSight) > 0 {
		return `{"use":"potion"}`
	}
	if len(adj) > 0 {
		best := adj[0]
		for _, k := range adj {
			if g.Foes[k].HP < g.Foes[best].HP {
				best = k
			}
		}
		return goAct(pos{g.Foes[best].X, g.Foes[best].Y})
	}
	if len(inSight) > 0 && b.patience < 8 {
		b.patience++
		f := g.Foes[inSight[0]]
		if has(g, "spark") && foeKinds[f.Kind].Harm >= 3 {
			return `{"use":"spark"}`
		}
		if f.Awake && g.Mend == 0 && g.LevelTurn%4 != 0 {
			return goAct(me) // wait for it to come
		}
		return goAct(pos{f.X, f.Y})
	}
	if len(inSight) == 0 {
		b.patience = 0
	}
	if g.HP*100 < g.MaxHP*70 && len(inSight) == 0 {
		return `{"rest":true}`
	}
	t := known(g)
	d := steps(t, me, true)
	pick := func(ok func(i int) bool) (pos, bool) {
		best := -1
		for i := range t {
			if d[i] > 0 && ok(i) && (best < 0 || d[i] < d[best]) {
				best = i
			}
		}
		return at(best), best >= 0
	}
	if p, ok := pick(func(i int) bool { return g.itemAt(at(i)) >= 0 }); ok {
		k := g.itemAt(p)
		if packKind(g.Items[k].Kind) && len(g.Pack) >= packMax {
			// a full pack: leave it
		} else {
			return goAct(p)
		}
	}
	frontier := func(i int) bool {
		if g.Map[i] == tFoundTrap {
			return false
		}
		for _, n := range around(at(i)) {
			if n.in() && g.Seen[n.i()] != '1' {
				return true
			}
		}
		return false
	}
	if p, ok := pick(frontier); ok {
		return goAct(p)
	}
	if g.Map[me.i()] == tStairs {
		return `{"down":true}`
	}
	if p, ok := pick(func(i int) bool { return g.Map[i] == tStairs }); ok {
		return goAct(p)
	}
	if has(g, "light") {
		return `{"use":"light"}`
	}
	return goAct(me)
}

// playOut plays a run to its end and fails the test when an action is refused or the run does not end.
func playOut(t testing.TB, g *state, player func(*state) string) {
	for n := 0; g.Over == ""; n++ {
		if n > 3*maxTurns {
			t.Fatalf("dungeon %d does not end", g.Seed)
		}
		a := player(g)
		if err := act(g, a); err != nil {
			// The player may ask for a thing the rules refuse (a full pack, a rest at full health): then wait.
			if err2 := act(g, goAct(g.me())); err2 != nil {
				t.Fatalf("dungeon %d: %s: %v, then %v", g.Seed, a, err, err2)
			}
		}
	}
}

// The difficulty holds: a careful first-time player wins at least 30 % on easy and under 10 % on hard. The
// hero changes with the dungeon number, so every hero plays a third of the dungeons.
func TestBalance(t *testing.T) {
	n := 500
	if testing.Short() {
		n = 60
	}
	var rates []float64
	for diff := 0; diff < 3; diff++ {
		wins, depth := 0, 0
		heroWins, heroRuns := map[string]int{}, map[string]int{}
		for seed := 1; seed <= n; seed++ {
			h := heroes[seed%len(heroes)].ID
			g := fresh(seed, diff, h, []Run{})
			playOut(t, g, (&beginner{}).next)
			heroRuns[h]++
			if g.Over == "win" {
				wins++
				heroWins[h]++
			}
			depth += g.Depth
		}
		r := 100 * float64(wins) / float64(n)
		rates = append(rates, r)
		line := fmt.Sprintf("%s over %d dungeons: wins %.1f %%, mean depth %.1f;", diffNames[diff], n, r, float64(depth)/float64(n))
		for _, h := range heroes {
			line += fmt.Sprintf(" %s %d/%d", h.Name, heroWins[h.ID], heroRuns[h.ID])
		}
		t.Log(line)
	}
	if !testing.Short() && (rates[0] < 30 || rates[2] >= 10) {
		t.Errorf("easy %.1f %%, hard %.1f %%: want at least 30 %% and under 10 %%", rates[0], rates[2])
	}
}

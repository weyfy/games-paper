package torchdeck

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"testing"

	"gamespaper/kit"
)

// The balance of the rules: a careful simple player wins 15 to 45 % of 2000 dungeons; a player who picks at
// random wins under 5 %.

func (g *state) clone() *state {
	c := *g
	c.Deck = append([]int(nil), g.Deck...)
	c.Room = append([]int(nil), g.Room...)
	c.Gone = append([]int(nil), g.Gone...)
	c.Hall = nil
	return &c
}

// move is one legal action of the player.
type move struct {
	card  int // a room place, or -1
	way   string
	slip  bool
	flask bool
}

func (m move) json() json.RawMessage {
	switch {
	case m.slip:
		return json.RawMessage(`{"slip":true}`)
	case m.flask:
		return json.RawMessage(`{"flask":true}`)
	}
	return json.RawMessage(fmt.Sprintf(`{"card":%d,"way":%q}`, m.card, m.way))
}

func (g *state) moves() []move {
	var ms []move
	if g.Over != "" {
		return nil
	}
	if g.CanSlip() {
		ms = append(ms, move{card: -1, slip: true})
	}
	if g.Flask != noCard && g.Torch < MaxTorch {
		ms = append(ms, move{card: -1, flask: true})
	}
	for i := range g.Room {
		for _, w := range g.Ways(i) {
			ms = append(ms, move{card: i, way: w})
		}
	}
	return ms
}

func (g *state) apply(m move) {
	switch {
	case m.slip:
		g.slip()
	case m.flask:
		g.drinkFlask()
	default:
		g.take(m.card, m.way)
	}
}

// worth is the careful player's measure of a position: the torch, plus the blade and the flask in reserve.
func (g *state) worth() float64 {
	switch g.Over {
	case "win":
		return 1000 + float64(g.Torch)
	case "loss":
		return -1000 + float64(len(g.Gone))
	}
	w := float64(g.Torch)
	if g.Blade != noCard {
		w += 0.5 * float64(min(g.Edge, 10))
	}
	if g.Flask != noCard {
		w += 0.8 * float64(OilGain(Value(g.Flask)))
	}
	return w
}

// planRoom finds the best way through the room by trying every order and every way: the value at the next room.
func (g *state) planRoom(rooms int) (float64, move) {
	best, bestMove := -1e9, move{card: -1}
	for _, m := range g.moves() {
		if m.slip {
			continue
		}
		c := g.clone()
		c.apply(m)
		var v float64
		if c.Over != "" || c.Rooms != rooms {
			v = c.worth()
		} else {
			v, _ = c.planRoom(rooms)
		}
		if v > best {
			best, bestMove = v, m
		}
	}
	return best, bestMove
}

// careful plays one step: it slips past a room that would cost much more than the slip, else it takes the
// room in its best order.
func careful(g *state) move {
	face, m := g.planRoom(g.Rooms)
	if g.CanSlip() {
		loss := g.worth() - face
		if face < -500 || loss > float64(SlipCost)+5 {
			return move{card: -1, slip: true}
		}
	}
	return m
}

func randomPlayer(rnd *rand.Rand) func(g *state) move {
	return func(g *state) move {
		ms := g.moves()
		return ms[rnd.IntN(len(ms))]
	}
}

func playOut(t testing.TB, g *state, pick func(*state) move) {
	for steps := 0; g.Over == ""; steps++ {
		if steps > maxTurns {
			t.Fatalf("dungeon %d: no end after %d steps", g.Seed, steps)
		}
		m := pick(g)
		if err := g.Act(m.json()); err != nil {
			t.Fatalf("dungeon %d: a legal move failed: %v %+v", g.Seed, err, m)
		}
	}
}

func winRate(t testing.TB, n int, pick func(seed int) func(*state) move) float64 {
	wins := 0
	for seed := 1; seed <= n; seed++ {
		g := fresh(seed, nil)
		playOut(t, g, pick(seed))
		if g.Over == "win" {
			wins++
		}
	}
	return float64(wins) / float64(n)
}

func TestBalance(t *testing.T) {
	n := 2000
	if testing.Short() {
		n = 300
	}
	c := winRate(t, n, func(int) func(*state) move { return careful })
	r := winRate(t, n, func(seed int) func(*state) move { return randomPlayer(kit.Rand(uint64(seed), 5)) })
	t.Logf("over %d dungeons: careful player wins %.1f %%, random player %.1f %%", n, 100*c, 100*r)
	if c < 0.15 || c > 0.45 {
		t.Errorf("the careful player wins %.1f %%; want 15 to 45 %%", 100*c)
	}
	if r >= 0.05 {
		t.Errorf("the random player wins %.1f %%; want under 5 %%", 100*r)
	}
}

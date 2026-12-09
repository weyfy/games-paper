package mystery

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"gamespaper/kit"
)

// wrongFor: an answer place p may name that is not the answer.
func wrongFor(g *state, p int) []int {
	w := slices.Clone(g.Key[:])
	w[2] = firsts[2] + (w[2]-firsts[2]+1)%nWhat
	if g.checkGuess(event{By: p, Guess: w, Shown: -1}) != nil {
		return nil
	}
	return w
}

// TestOutPersonNeverActs: alone at the tablet, the person names two wrong answers at once and is out. The
// tablet seats then play the game to its end; the person is never asked to show a card, and no act of the
// person is needed. The show step never waits for a seat that is out.
func TestOutPersonNeverActs(t *testing.T) {
	ends, outGames := map[string]int{}, 0
	for i := range 120 {
		places, level := 3+i%2, 1+(i/2)%3
		g := newRandom(t, fmt.Sprintf(`{"mode":"tablet","level":%d,"places":%d}`, level, places), uint64(i)+3)
		for step := 0; !g.over(); step++ {
			if step > 400 {
				t.Fatalf("game %d: no end", i)
			}
			if g.d.step == stepShow {
				// before the person is out it shows a card itself; once out, never
				e := g.Log[len(g.Log)-1]
				if e.To != 0 || g.out(0) {
					t.Fatalf("game %d: a show step for place %d, the person out %v", i, e.To, g.out(0))
				}
				act(t, g, 0, fmt.Sprintf(`{"show":%d}`, g.heldOf(e)[0]))
				continue
			}
			if think(g) {
				continue
			}
			if g.d.turn != 0 || g.out(0) {
				t.Fatalf("game %d: stands at place %d", i, g.d.turn)
			}
			raw, _ := json.Marshal(map[string][]int{"answer": wrongFor(g, 0)})
			if err := g.ActFor(0, raw); err != nil {
				t.Fatalf("game %d: %v", i, err)
			}
		}
		if g.d.winner == 0 {
			t.Fatalf("game %d: the person won with wrong answers", i)
		}
		if g.out(0) {
			outGames++
		}
		ends[g.d.end]++
	}
	// a tablet seat may name the answer before the person's second wrong answer
	t.Logf("ends: %v; the person out in %d of 120", ends, outGames)
	if outGames < 100 {
		t.Fatalf("the person out in only %d of 120 games", outGames)
	}

	// On two tablets: the second person is out; the first person and the tablet seats ask it with lanterns.
	// The game never waits for the out person, and its page names each card the tablet showed for it.
	shown := 0
	for i := range 40 {
		g := newRandom(t, []string{linked4, linked3}[i%2], uint64(i)+50)
		q := g.place(1)
		putOut(t, g, q, 0)
		r := kit.Rand(uint64(i), 1)
		for step := 0; !g.over() && step < 400; step++ {
			if g.d.step == stepShow {
				e := g.Log[len(g.Log)-1]
				if e.To == q {
					t.Fatalf("game %d: the out person is asked to show", i)
				}
				act(t, g, g.seatAt(e.To), fmt.Sprintf(`{"show":%d}`, g.heldOf(e)[0]))
				continue
			}
			if think(g) {
				continue
			}
			p := g.d.turn
			if p == q {
				t.Fatalf("game %d: the out person is on turn", i)
			}
			// the first person asks the out person, with a lantern while one is left
			k := g.knowFor(p)
			m := decide(k, 2, r, nil)
			if m.guess == nil {
				m.to, m.lantern = q, g.d.lanterns[p] > 0
			}
			if m.guess != nil {
				err := g.guess(p, m.guess)
				if err != nil {
					t.Fatal(err)
				}
			} else if err := g.ask(p, m.ask, m.to, m.lantern); err != nil {
				t.Fatal(err)
			}
			e := g.Log[len(g.Log)-1]
			if !e.question() || e.Shown < 0 {
				continue
			}
			shown++
			out, other := lastLine(t, g, 1), lastLine(t, g, 0)
			if want := g.name(e.By, q) + " saw the " + low(e.Shown) + "."; !strings.HasSuffix(out, want) {
				t.Fatalf("game %d: the out person reads %q, want %q", i, out, want)
			}
			if e.By != g.place(0) && !strings.HasSuffix(other, "One card shown.") {
				t.Fatalf("game %d: the other person reads %q", i, other)
			}
		}
	}
	if shown < 20 {
		t.Fatalf("%d cards shown for the out person in 40 games", shown)
	}
}

// TestTabletShowSpread: a tablet seat that holds two of three named cards, asked by this asker for the first
// time, shows each of the two at least 30 of 100 times, whatever their place in the question.
func TestTabletShowSpread(t *testing.T) {
	const deals = 1000
	var first, second int
	for i := range deals {
		g := newRandom(t, tab4, uint64(i)+1)
		h := g.Hands[1]
		ask := []int{h[0], h[len(h)-1], g.Hands[2][0]}
		if err := g.ask(0, ask, 1, true); err != nil {
			t.Fatal(err)
		}
		e := g.Log[0]
		if e.Count != 2 || g.d.step != stepAsk {
			t.Fatal(e)
		}
		switch e.Shown {
		case ask[0]:
			first++
		case ask[1]:
			second++
		default:
			t.Fatal(e)
		}
	}
	t.Logf("the first held card shown %d times, the second %d of %d", first, second, deals)
	if first*100 < 30*deals || second*100 < 30*deals {
		t.Fatalf("shown: first %d, second %d of %d", first, second, deals)
	}
}

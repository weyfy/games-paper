package crosstiles

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"gamespaper/games/wordlists"
	"gamespaper/kit"
)

// Balance runs: the tablet seat against itself. A short run is part of the tests (every game ends, the scores add
// up); CROSSTILES_SIM=n plays n games per pair of levels and logs the figures of the design file,
// CROSSTILES_RULES=n measures the own rules (docs/crosstiles-design.md).

type simStats struct {
	scores  [2]int
	winner  int
	first   int
	turns   int
	lays    [2]int
	idle    [2]int // swaps and passes
	noMove  [2]int // turns the seat had no move at all with the whole list
	tiles   [2]int
	many    [2]int // points of the bonus for many tiles
	cross   [2]int // points of the bonus for more words
	base    [2]int
	slowest [2]time.Duration
	taps    int         // taps a person makes for the moves: tile and square per tile, a letter per blank, Check-and-Lay
	laid    [2][]string // the words of each seat's moves
}

func simGame(lang string, short bool, p [2]level, seed uint64) simStats {
	g := &state{Lang: lang, Short: short, rnd: kit.Rand(seed, 11)}
	g.Mode, g.Level = "linked", 1
	g.start(false)
	g.First = g.rnd.IntN(2) // the sim draws who begins
	g.Turn = g.First
	rnd := kit.Rand(seed, 7)
	var st simStats
	st.first = g.First
	for !g.Over && st.turns < 400 {
		s := g.Turn
		k := g.knowFor(s)
		start := time.Now()
		var dec decision
		if p[s].child {
			dec = childChoose(k, rnd)
		} else {
			dec = chooseWith(k, p[s], rnd)
		}
		st.slowest[s] = max(st.slowest[s], time.Since(start))
		switch {
		case len(dec.Lay) > 0:
			r, err := words(&g.Board, dec.Lay, g.vals())
			if err != nil {
				panic(err)
			}
			st.lays[s]++
			st.tiles[s] += len(dec.Lay)
			st.taps += 2*len(dec.Lay) + 1
			for _, q := range dec.Lay {
				if q.Blank {
					st.taps++
				}
			}
			st.many[s] += r.Many
			st.cross[s] += r.Cross
			st.base[s] += r.Base
			for _, w := range r.Words {
				st.laid[s] = append(st.laid[s], decode(lang, w.Letters))
			}
		case len(dec.Swap) > 0:
			st.idle[s]++
			st.noMove[s] += b2i(noMoves(k, p[s]))
			st.taps += len(dec.Swap) + 2
		default:
			st.idle[s]++
			st.noMove[s] += b2i(noMoves(k, p[s]))
			st.taps++
		}
		g.apply(s, dec)
		st.turns++
	}
	st.scores, st.winner = g.Scores, g.Winner
	return st
}

// child: a person who knows the everyday words and their common forms (Fair's words), sees every move they
// make, and lays the best of them by points half the time, else any one of them; it swaps only without a move.
var child = level{words: wordsFair, child: true}

func childChoose(k know, rnd *rand.Rand) decision {
	cs, _, _ := best(k.Lang, dictOf(k.Lang, wordsFair), &k.Board, k.Rack, 1<<40, 1<<30, nil)
	if len(cs) > 0 {
		if rnd.IntN(2) == 0 {
			return decision{Lay: cs[0].ps}
		}
		return decision{Lay: cs[rnd.IntN(len(cs))].ps}
	}
	if k.Bag >= R.SwapMin {
		return decision{Swap: swapChoice(k, tables[k.Lang].Values)}
	}
	return decision{Pass: true}
}

// noMoves: the seat finds no move in the words it knows (easy: the everyday words, as a person might).
func noMoves(k know, p level) bool {
	d := dictOf(k.Lang, p.words)
	cs, _, _ := best(k.Lang, d, &k.Board, k.Rack, 1<<40, 1, nil)
	return len(cs) == 0
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// pairResult: n games of a against b, a in seat 0 in even games and in seat 1 in odd ones.
type pairResult struct {
	n, aWins, bWins, draws, firstWins, decided int
	score, turns, taps, idleA, idleB           float64
	scoreA, scoreB                             float64 // mean score of a and of b
	noMoveA, noMoveB, turnsA, turnsB           int
	slowA, slowB                               time.Duration
	manyA, crossA, baseA, manyB, crossB, baseB int
	lenTiles                                   float64
}

func playPair(lang string, short bool, a, b level, n int, seed uint64) pairResult {
	var pr pairResult
	games := make([]simStats, n)
	eachParallel(n, func(i int) {
		p := [2]level{a, b}
		if i%2 == 1 {
			p = [2]level{b, a}
		}
		games[i] = simGame(lang, short, p, seed+uint64(i))
	})
	for i, st := range games {
		flip := i%2 == 1
		ia, ib := 0, 1
		if flip {
			ia, ib = 1, 0
		}
		pr.n++
		switch st.winner {
		case -1:
			pr.draws++
		case ia:
			pr.aWins++
		default:
			pr.bWins++
		}
		if st.winner >= 0 {
			pr.decided++
			if st.winner == st.first {
				pr.firstWins++
			}
		}
		pr.score += float64(st.scores[0]+st.scores[1]) / 2
		pr.scoreA += float64(st.scores[ia]) / float64(n)
		pr.scoreB += float64(st.scores[ib]) / float64(n)
		pr.turns += float64(st.turns)
		pr.taps += float64(st.taps)
		pr.idleA += float64(st.idle[ia])
		pr.idleB += float64(st.idle[ib])
		pr.noMoveA += st.noMove[ia]
		pr.noMoveB += st.noMove[ib]
		pr.turnsA += st.lays[ia] + st.idle[ia]
		pr.turnsB += st.lays[ib] + st.idle[ib]
		pr.slowA, pr.slowB = max(pr.slowA, st.slowest[ia]), max(pr.slowB, st.slowest[ib])
		pr.manyA += st.many[ia]
		pr.crossA += st.cross[ia]
		pr.baseA += st.base[ia]
		pr.manyB += st.many[ib]
		pr.crossB += st.cross[ib]
		pr.baseB += st.base[ib]
		pr.lenTiles += float64(st.tiles[0]+st.tiles[1]) / float64(max(1, st.lays[0]+st.lays[1]))
	}
	return pr
}

func (pr pairResult) String() string {
	f := float64(pr.n)
	return fmt.Sprintf("%d-%d (%d draws) of %d; first player won %d of %d decided; mean score %.1f (%.1f/%.1f); turns %.1f; taps %.1f; "+
		"tiles per lay %.2f; idle per game %.2f/%.2f; no move %d of %d turns / %d of %d; slowest %v/%v",
		pr.aWins, pr.bWins, pr.draws, pr.n, pr.firstWins, pr.decided, pr.score/f, pr.scoreA, pr.scoreB, pr.turns/f, pr.taps/f, pr.lenTiles/f,
		pr.idleA/f, pr.idleB/f, pr.noMoveA, pr.turnsA, pr.noMoveB, pr.turnsB,
		pr.slowA.Round(time.Millisecond), pr.slowB.Round(time.Millisecond))
}

func envN(name string, def int) int {
	if n, err := strconv.Atoi(os.Getenv(name)); err == nil && n > 0 {
		return n
	}
	return def
}

// firstGames: the games per line of the first player's share in the long run.
const firstGames = 1000

// firstShareOK: from 200 decided games on, the first player wins 42 to 58 of 100 of them.
func firstShareOK(wins, decided int) bool {
	return decided < 200 || 100*wins >= 42*decided && 100*wins <= 58*decided
}

// The bounds of the first player's share: 42 to 58 of 100 from 200 decided games on.
func TestFirstShareBounds(t *testing.T) {
	for _, c := range []struct {
		wins, decided int
		ok            bool
	}{{84, 200, true}, {83, 200, false}, {116, 200, true}, {117, 200, false}, {450, 1000, true}, {560, 1000, true},
		{419, 1000, false}, {581, 1000, false}, {10, 199, true}} {
		if firstShareOK(c.wins, c.decided) != c.ok {
			t.Errorf("first player %d of %d decided: ok should be %v", c.wins, c.decided, c.ok)
		}
	}
}

// Every pair of levels plays games to the end in both languages and lengths; with CROSSTILES_SIM=n the balance
// figures (n games per pair: hard beats easy at least 85 of 100, middle stands between, the first player wins 42
// to 58 of 100 at equal levels, counted over firstGames games per line, whole game).
func TestSimGames(t *testing.T) {
	n := envN("CROSSTILES_SIM", 2)
	pairs := [][2]int{{3, 1}, {3, 2}, {2, 1}, {1, 1}, {2, 2}, {3, 3}}
	for _, lang := range []string{"de", "en"} {
		for _, short := range []bool{false, true} {
			for _, p := range pairs {
				pr := playPair(lang, short, levelsTable[p[0]], levelsTable[p[1]], n, uint64(100_000*p[0]+10_000*p[1]))
				if pr.turns/float64(pr.n) < 6 {
					t.Fatalf("%s short=%v %d vs %d: games of %.1f turns", lang, short, p[0], p[1], pr.turns/float64(pr.n))
				}
				t.Logf("%s short=%v level %d vs %d: %v", lang, short, p[0], p[1], pr)
				if n >= 200 && !short {
					share := 100 * pr.aWins / pr.n
					switch {
					case p == [2]int{3, 1} && share < 85:
						t.Errorf("%s: hard beats easy %d of 100", lang, share)
					case p[0] == p[1]:
						// The first player's share at equal levels counts firstGames games: these n and the rest on
						// other seeds. 1,000 games give it within about 3 points; the bounds are 42 to 58.
						fw, dc := pr.firstWins, pr.decided
						if rest := firstGames - n; rest > 0 {
							more := playPair(lang, short, levelsTable[p[0]], levelsTable[p[1]], rest, uint64(5_000_000+100_000*p[0]))
							fw, dc = fw+more.firstWins, dc+more.decided
						}
						t.Logf("%s level %d: the first player wins %d of %d decided in %d games (%.1f of 100)", lang, p[0], fw, dc,
							max(n, firstGames), 100*float64(fw)/float64(dc))
						if !firstShareOK(fw, dc) {
							t.Errorf("%s level %d: the first player wins %d of %d", lang, p[0], fw, dc)
						}
					}
				}
			}
		}
	}
}

// The steps between the levels, in both languages, whole and short game: a person who knows the everyday words
// and lays a good move half the time (child) wins 20 to 60 of 100 against Fair; Fair wins at least 75 of 100
// against Gentle and Strong at least 70 of 100 against Fair, each with the higher mean score. CROSSTILES_LEVELS=n
// plays n games per line and holds the bounds from 100 games on; without it a short form plays levelsShort games
// per line and holds wider bounds (see levelBounds).
const levelsShort = 100

func TestLevels(t *testing.T) {
	n := envN("CROSSTILES_LEVELS", levelsShort)
	lines := []struct {
		name   string
		a, b   level
		lo, hi int // a's wins of 100
	}{
		{"child against Fair", child, levelsTable[2], 20, 60},
		{"Fair against Gentle", levelsTable[2], levelsTable[1], 75, 100},
		{"Strong against Fair", levelsTable[3], levelsTable[2], 70, 100},
	}
	for _, lang := range []string{"de", "en"} {
		for _, short := range []bool{false, true} {
			for i, l := range lines {
				start := time.Now()
				pr := playPair(lang, short, l.a, l.b, n, uint64(20_000_000+1_000_000*i))
				wins := 100 * (float64(pr.aWins) + float64(pr.draws)/2) / float64(pr.n)
				t.Logf("%s short=%v %s: %v (%.0f of 100; %v)", lang, short, l.name, pr, wins, time.Since(start).Round(time.Second))
				lo, hi := levelBounds(n, l.lo, l.hi)
				if wins < lo || wins > hi {
					t.Errorf("%s short=%v %s: %.0f of 100, the bounds for %d games are %.0f to %.0f", lang, short, l.name, wins, n, lo, hi)
				}
				if l.hi == 100 && pr.scoreA <= pr.scoreB {
					t.Errorf("%s short=%v %s: mean score %.1f, not above %.1f", lang, short, l.name, pr.scoreA, pr.scoreB)
				}
			}
		}
	}
}

// levelBounds: the bounds of a share of wins for n games: as asked from 100 games on; for fewer games widened by
// three standard errors of a share near the bound (the short form must not fail by chance, and still fails when
// a level is far off).
func levelBounds(n, lo, hi int) (float64, float64) {
	if n >= 100 {
		return float64(lo), float64(hi)
	}
	w := 3 * 100 * 0.5 / math.Sqrt(float64(n))
	l, h := float64(lo)-w, float64(hi)+w
	if lo == 0 {
		l = 0
	}
	if hi == 100 {
		h = 100
	}
	return l, h
}

// The rare short words are words of the short list, and neither tablet level below Strong knows one.
func TestRareShort(t *testing.T) {
	short := map[string]bool{}
	for _, w := range wordlists.Short("en") {
		short[w] = true
	}
	for w := range rareShort {
		if !short[w] {
			t.Errorf("rare short word %q is not in short-en.txt", w)
		}
		for _, words := range []int{wordsEveryday, wordsFair} {
			if dictOf("en", words).hasWord(w) {
				t.Errorf("level words %d hold the rare short word %q", words, w)
			}
		}
	}
	if !dictOf("en", wordsEveryday).hasWord("cat") || !dictFor("en").hasWord("xi") {
		t.Error("cat is not an everyday word or xi is not in the game's list")
	}
}

// The words each level lays, for the design file: CROSSTILES_LAID=n plays n games of each level against itself per
// language (whole game) and logs 200 different laid words, drawn at random by how often they were laid.
func TestLaidWords(t *testing.T) {
	n := envN("CROSSTILES_LAID", 0)
	if n == 0 {
		t.Skip("CROSSTILES_LAID=n logs the words each level lays")
	}
	for _, lang := range []string{"de", "en"} {
		for lv := 1; lv <= levels; lv++ {
			games := make([]simStats, n)
			eachParallel(n, func(i int) {
				games[i] = simGame(lang, false, [2]level{levelsTable[lv], levelsTable[lv]}, uint64(30_000_000+1000*lv+i))
			})
			var all []string
			for _, g := range games {
				all = append(all, g.laid[0]...)
				all = append(all, g.laid[1]...)
			}
			rand.New(rand.NewPCG(uint64(lv), 41)).Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
			seen := map[string]bool{}
			var pick []string
			for _, w := range all {
				if !seen[w] && len(pick) < 200 {
					seen[w] = true
					pick = append(pick, w)
				}
			}
			slices.Sort(pick)
			t.Logf("laid %s level %d: %d words laid in %d games, %d different; sample of %d:", lang, lv, len(all), n, len(distinct(all)), len(pick))
			for i := 0; i < len(pick); i += 20 {
				t.Logf("laid %s level %d: %s", lang, lv, strings.Join(pick[i:min(i+20, len(pick))], " "))
			}
		}
	}
}

func distinct(ws []string) map[string]bool {
	m := map[string]bool{}
	for _, w := range ws {
		m[w] = true
	}
	return m
}

// The own rules matter: a hard player that counts the bonus for many tiles beats one that does not, and so for the
// bonus for more words; and the bonuses are a real share of the points (CROSSTILES_RULES=n games per measure).
func TestOwnRules(t *testing.T) {
	n := envN("CROSSTILES_RULES", 0)
	if n == 0 {
		t.Skip("CROSSTILES_RULES=n measures the own rules")
	}
	hard := levelsTable[3]
	noMany, noCross := hard, hard
	noMany.noMany, noCross.noCross = true, true
	for _, lang := range []string{"de", "en"} {
		pr := playPair(lang, false, hard, noMany, n, 7_000_000)
		t.Logf("%s: hard against hard without the bonus for many tiles: %v; many-tile points %d/%d of %d/%d", lang, pr,
			pr.manyA, pr.manyB, pr.baseA+pr.manyA+pr.crossA, pr.baseB+pr.manyB+pr.crossB)
		pr = playPair(lang, false, hard, noCross, n, 8_000_000)
		t.Logf("%s: hard against hard without the bonus for more words: %v; cross points %d/%d of %d/%d", lang, pr,
			pr.crossA, pr.crossB, pr.baseA+pr.manyA+pr.crossA, pr.baseB+pr.manyB+pr.crossB)
	}
}

// A second sample of the first player's share at equal levels, on other seeds (CROSSTILES_FIRST=n games per level
// and language, full games).
func TestFirstShare(t *testing.T) {
	n := envN("CROSSTILES_FIRST", 0)
	if n == 0 {
		t.Skip("CROSSTILES_FIRST=n measures the first player's share")
	}
	for _, lang := range []string{"de", "en"} {
		for lv := 1; lv <= 3; lv++ {
			pr := playPair(lang, false, levelsTable[lv], levelsTable[lv], n, uint64(9_000_000+1000*lv))
			t.Logf("%s level %d: first player won %d of %d decided (%.1f of 100); mean score %.1f; turns %.1f",
				lang, lv, pr.firstWins, pr.decided, 100*float64(pr.firstWins)/float64(pr.decided), pr.score/float64(pr.n), pr.turns/float64(pr.n))
		}
	}
}

// ruleEffect: hard against hard; on each turn the move is also chosen as if the bonus for many tiles, and as if
// the bonus for more words, did not exist; and at the end each game is counted again without each bonus. It
// gives how often a rule changes the move, and how often it changes the winner.
type ruleEffect struct {
	games, turns, moveMany, moveCross, flipMany, flipCross, manyMoves, crossMoves int
}

func measureRules(lang string, n int, seed uint64) ruleEffect {
	hard := levelsTable[3]
	noMany, noCross := hard, hard
	noMany.noMany, noCross.noCross = true, true
	var e ruleEffect
	for i := 0; i < n; i++ {
		g := &state{Lang: lang, rnd: kit.Rand(seed+uint64(i), 11)}
		g.Mode, g.Level = "linked", 1
		g.start(false)
		g.First = g.rnd.IntN(2) // the sim draws who begins
		g.Turn = g.First
		var many, cross [2]int
		for t := 0; !g.Over && t < 400; t++ {
			s := g.Turn
			k := g.knowFor(s)
			dec := chooseWith(k, hard, kit.Rand(seed+uint64(i), uint64(t)))
			e.turns++
			if js(chooseWith(k, noMany, kit.Rand(seed+uint64(i), uint64(t)))) != js(dec) {
				e.moveMany++
			}
			if js(chooseWith(k, noCross, kit.Rand(seed+uint64(i), uint64(t)))) != js(dec) {
				e.moveCross++
			}
			if len(dec.Lay) > 0 {
				r, _ := words(&g.Board, dec.Lay, g.vals())
				many[s] += r.Many
				cross[s] += r.Cross
				e.manyMoves += b2i(r.Many > 0)
				e.crossMoves += b2i(r.Cross > 0)
			}
			g.apply(s, dec)
		}
		e.games++
		if kit.Lead(g.Scores[0]-many[0], g.Scores[1]-many[1]) != g.Winner {
			e.flipMany++
		}
		if kit.Lead(g.Scores[0]-cross[0], g.Scores[1]-cross[1]) != g.Winner {
			e.flipCross++
		}
	}
	return e
}

func TestRuleEffect(t *testing.T) {
	n := envN("CROSSTILES_RULES", 0)
	if n == 0 {
		t.Skip("CROSSTILES_RULES=n measures the own rules")
	}
	for _, lang := range []string{"de", "en"} {
		e := measureRules(lang, n, 11_000_000)
		t.Logf("%s, %d games of hard against hard, %d turns: the bonus for many tiles is earned in %d moves, changes the move in %d turns (%.1f%%) and the winner in %d games (%.1f%%); the bonus for more words is earned in %d moves, changes the move in %d turns (%.1f%%) and the winner in %d games (%.1f%%)",
			lang, e.games, e.turns, e.manyMoves, e.moveMany, 100*float64(e.moveMany)/float64(e.turns), e.flipMany, 100*float64(e.flipMany)/float64(e.games),
			e.crossMoves, e.moveCross, 100*float64(e.moveCross)/float64(e.turns), e.flipCross, 100*float64(e.flipCross)/float64(e.games))
	}
}

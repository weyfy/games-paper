package crosstiles

import (
	"context"
	"math/rand/v2"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"gamespaper/games/wordlists"
	"gamespaper/kit/cards"
)

// know is all the tablet seat may know: the board, its own rack and the number of tiles in the bag. It never
// sees the other rack or the order of the bag.
type know struct {
	Lang  string
	Board board
	Rack  []int
	Bag   int
}

// decision: the tablet's move: tiles to lay, rack places to swap, or a pass.
type decision struct {
	Lay  []put
	Swap []int
	Pass bool
}

// level: how a level plays.
type level struct {
	words  int     // the words it lays: wordsAll, wordsEveryday or wordsFair
	cap    int     // search steps at most
	leave  float64 // weight of the tiles it keeps
	top    int     // picks at random among this many of its best moves (1: the best)
	noBest bool    // never its best move (easy)
	keep   int     // the search keeps this many of the best moves (at least top)
	// For the measures of sim_test.go only: a player that does not count a bonus when it chooses, and a person
	// who knows the everyday words and lays its best move half the time.
	noMany, noCross, child bool
}

// The words a level lays (the list that judges a lay is always the whole one).
const (
	wordsAll      = iota // the whole list of the language
	wordsEveryday        // the everyday words: answers of the drawing and guessing games, the short hand list
	wordsFair            // the everyday words and their forms with a common ending
)

// Caps: the search stops after this many steps (rules_test.go and think_test.go measure the time).
var levelsTable = [levels + 1]level{
	{},
	{words: wordsEveryday, cap: 40_000, leave: 0, noBest: true, keep: 24},
	{words: wordsFair, cap: 60_000, leave: 0, top: 6, keep: 6},
	{words: wordsAll, cap: 1_500_000, leave: 1, top: 1, keep: 1},
}

// cand is one move the search kept, with its points and its worth to the seat.
type cand struct {
	ps    []put
	score int
	many  int // the bonus for many tiles in score
	cross int // the bonus for more words in score
	worth float64
	order int // the how-manieth move the search found
}

// better: a ranks before b: more worth, and on equal worth the one found first.
func better(a, b *cand) bool {
	if a.worth != b.worth {
		return a.worth > b.worth
	}
	return a.order < b.order
}

// worthFunc: a move's worth to the seat, from its points, its bonuses and its tiles (the slice is the search's
// own: read it, do not keep it).
type worthFunc func(score, many, cross int, ps []put) float64

// best finds the moves of rack on b with dictionary d (at most cap steps) and keeps the keep best of them by
// worth (nil: the points) in a small heap: the search holds no more than keep moves at any time and makes the
// word list of a move only when the move would be kept. A move with a word the rude list bars is never kept; a
// move of one tile shows up once (not across and down). It gives the kept moves best first, the number of moves
// found, and full false when the cap stopped the search.
func best(lang string, d *dict, b *board, rack []int, cap, keep int, worth worthFunc) (out []cand, found int, full bool) {
	vals := tables[lang].Values
	s := newSearch(d, b, vals, rack, cap)
	var r result
	var h []cand // a heap: the worst kept move at h[0]
	var text []rune
	full = s.run(func(ps []put) {
		if len(ps) == 1 && s.dir == 1 && b.filled2(ps[0].Sq, 0) {
			return // a single tile with a tile beside it was found across already
		}
		if wordsTo(&r, b, ps, vals) != nil {
			return
		}
		found++
		c := cand{score: r.Total, many: r.Many, cross: r.Cross, worth: float64(r.Total), order: found}
		if worth != nil {
			c.worth = worth(r.Total, r.Many, r.Cross, ps)
		}
		if len(h) >= keep && (keep <= 0 || !better(&c, &h[0])) {
			return
		}
		for _, w := range r.Words {
			text = text[:0]
			for _, l := range w.Letters {
				text = append(text, alphabets[lang][l])
			}
			if rudeWord(lang, string(text)) {
				return
			}
		}
		if len(h) < keep {
			c.ps = slices.Clone(ps)
			h = append(h, c)
			for i := len(h) - 1; i > 0; {
				up := (i - 1) / 2
				if !better(&h[up], &h[i]) {
					break
				}
				h[i], h[up] = h[up], h[i]
				i = up
			}
			return
		}
		c.ps = append(h[0].ps[:0], ps...)
		h[0] = c
		for i := 0; ; {
			w := i
			for _, j := range []int{2*i + 1, 2*i + 2} {
				if j < len(h) && better(&h[w], &h[j]) {
					w = j
				}
			}
			if w == i {
				break
			}
			h[i], h[w] = h[w], h[i]
			i = w
		}
	})
	slices.SortFunc(h, func(x, y cand) int {
		if better(&x, &y) {
			return -1
		}
		return 1
	})
	return h, found, full
}

// wordsOf: the words a move makes, as text (for tests and the record of a move).
func wordsOf(lang string, b *board, ps []put) []string {
	r, err := words(b, ps, tables[lang].Values)
	if err != nil {
		return nil
	}
	var out []string
	for _, w := range r.Words {
		out = append(out, decode(lang, w.Letters))
	}
	return out
}

// key: a move as text, the same for the same tiles in any order.
func key(ps []put) string {
	xs := make([]int, len(ps))
	for i, p := range ps {
		x := p.Sq<<8 | int(p.L)<<1
		if p.Blank {
			x |= 1
		}
		xs[i] = x
	}
	slices.Sort(xs)
	var b strings.Builder
	for _, x := range xs {
		b.WriteString(string(rune(x + 1)))
	}
	return b.String()
}

// choose: the tablet's move at a level.
func choose(k know, lv int, rnd *rand.Rand) decision { return chooseWith(k, levelsTable[lv], rnd) }

func chooseWith(k know, p level, rnd *rand.Rand) decision {
	d := dictOf(k.Lang, p.words)
	vals := tables[k.Lang].Values
	worth := func(score, many, cross int, ps []put) float64 {
		var buf [16]int
		w := float64(score) + p.leave*leaveWorth(k, restInto(buf[:0], k.Rack, ps), vals)
		if p.noMany {
			w -= float64(many)
		}
		if p.noCross {
			w -= float64(cross)
		}
		return w
	}
	cs, n, _ := best(k.Lang, d, &k.Board, k.Rack, p.cap, max(p.keep, p.top, 1), worth)
	if len(cs) > 0 {
		switch {
		case p.noBest:
			// Easy: one of its better moves (of the better half when it found few), never the best when there
			// are two or more.
			if len(cs) == 1 {
				return decision{Lay: cs[0].ps}
			}
			hi := max(2, min(len(cs), n/2))
			return decision{Lay: cs[1+rnd.IntN(hi-1)].ps}
		default:
			best := cs[rnd.IntN(min(p.top, len(cs)))]
			// Hard swaps a poor rack rather than lay a poor move while the bag is full enough.
			if p.top == 1 && k.Bag >= R.SwapMin && best.worth < 6 {
				if sw := swapChoice(k, vals); len(sw) > 0 && leaveWorth(k, keepAfter(k.Rack, sw), vals) > best.worth+4 {
					return decision{Swap: sw}
				}
			}
			return decision{Lay: best.ps}
		}
	}
	if k.Bag >= R.SwapMin {
		return decision{Swap: swapChoice(k, vals)}
	}
	return decision{Pass: true}
}

// rest: the rack without the tiles of a move.
func rest(rack []int, ps []put) []int { return restInto(nil, rack, ps) }

// restInto: rest into the room of buf.
func restInto(buf, rack []int, ps []put) []int {
	out := append(buf[:0], rack...)
	for _, p := range ps {
		t := int(p.L)
		if p.Blank {
			t = blankTile
		}
		if i := slices.Index(out, t); i >= 0 {
			out = slices.Delete(out, i, i+1)
		}
	}
	return out
}

func keepAfter(rack, swap []int) []int {
	var out []int
	for i, t := range rack {
		if !slices.Contains(swap, i) {
			out = append(out, t)
		}
	}
	return out
}

// vowels per language, by letter number.
func isVowel(lang string, l int) bool {
	return strings.ContainsRune("aeiouäöü", alphabets[lang][l])
}

// leaveWorth: what the tiles kept are worth for the next turns. A blank is worth much; a letter less the more
// points it has (rare letters are hard to place); doubles and too many or too few vowels cost. With the bag
// empty the tiles kept only cost their points at the end.
func leaveWorth(k know, keep []int, vals []int) float64 {
	if k.Bag == 0 {
		w := 0.0
		for _, t := range keep {
			if t != blankTile {
				w -= float64(vals[t])
			}
		}
		return w
	}
	w := 0.0
	var count [32]int
	v, c := 0, 0
	for _, t := range keep {
		if t == blankTile {
			w += 7
			continue
		}
		w += 2 - 0.5*float64(vals[t])
		count[t]++
		if count[t] > 1 {
			w -= 2
		}
		if isVowel(k.Lang, t) {
			v++
		} else {
			c++
		}
	}
	if n := v + c; n > 0 {
		ideal := 0.4 * float64(n)
		diff := float64(v) - ideal
		if diff < 0 {
			diff = -diff
		}
		w -= 2 * diff
	}
	return w
}

// swapChoice: the rack places to swap: every tile but the blanks and the best few that fit together.
func swapChoice(k know, vals []int) []int {
	keep := []int{}
	best := leaveWorth(k, nil, vals)
	// Greedy: keep a tile while it makes the kept tiles worth more.
	order := make([]int, len(k.Rack))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		return leaveWorth(k, []int{k.Rack[order[a]]}, vals) > leaveWorth(k, []int{k.Rack[order[b]]}, vals)
	})
	for _, i := range order {
		try := append(slices.Clone(keep), i)
		tiles := []int{}
		for _, j := range try {
			tiles = append(tiles, k.Rack[j])
		}
		if w := leaveWorth(k, tiles, vals); w > best {
			best, keep = w, try
		}
	}
	var sw []int
	for i := range k.Rack {
		if !slices.Contains(keep, i) {
			sw = append(sw, i)
		}
	}
	return sw
}

// ---- The words of Gentle and Fair ----

var (
	smallMu sync.Mutex
	small   = map[string]*dict{}
)

// dictOf: the tree of the words a level lays.
func dictOf(lang string, words int) *dict {
	switch words {
	case wordsEveryday:
		return levelDict(lang, false)
	case wordsFair:
		return levelDict(lang, true)
	}
	return dictFor(lang)
}

// everydayFor: the words Gentle lays.
func everydayFor(lang string) *dict { return levelDict(lang, false) }

// endings: the common endings Fair adds to an everyday word; the form counts only when the game's list holds it
// (German: plurals, cases, verb forms and the feminine -in; English: plurals, past, -ing, -er and -est, -y, -ly).
var endings = map[string][]string{
	"de": {"e", "en", "n", "er", "ern", "es", "s", "st", "t", "te", "ten", "in", "nen"},
	"en": {"s", "es", "d", "ed", "r", "er", "ers", "st", "est", "ing", "y", "ly"},
}

// rareShort: words of the English short list (short-en.txt) a person may lay but Gentle and Fair never lay: old,
// poetic, technical or dialect words, Greek letters and other names of letters, and bits of phrases.
var rareShort = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(`adz alb ani auk bur chi col cox cud cur dun ell ems eon erg eta fen fey fop gad
		gen gob haw hew hie hob hoc hod ken lam lat lea lee lei lox mas maw meg mew mil mo mos nos nu nub ohs ova pap
		pas pis ply poi pol pyx qua rho roe rue sac sic sod sol sop sot tam thy ti tog tor tun ump wen xi yaw yea yew
		yip yon zed mu em ism`) {
		m[w] = true
	}
	return m
}()

// levelDict: the everyday words of a language, the answers of the drawing and guessing games (wordlists de.txt
// and en.txt, German ß written ss) and the hand list of short words (wordlists.Short) without rareShort; with forms, also each
// answer with one of its endings. Only words the game's list holds.
func levelDict(lang string, forms bool) *dict {
	name := lang + "/everyday"
	if forms {
		name = lang + "/fair"
	}
	smallMu.Lock()
	defer smallMu.Unlock()
	if d := small[name]; d != nil {
		return d
	}
	full := dictFor(lang)
	var ws []string
	add := func(w string) {
		if full.hasWord(w) {
			ws = append(ws, w)
		}
	}
	for _, w := range wordlists.Words(lang, 2, 13) {
		w = strings.ReplaceAll(w, "ß", "ss")
		add(w)
		if forms {
			for _, e := range endings[lang] {
				add(w + e)
			}
		}
	}
	for _, w := range wordlists.Short(lang) {
		if !rareShort[w] {
			add(w)
		}
	}
	sort.Strings(ws)
	ws = slices.Compact(ws)
	d := build(lang, strings.Join(ws, "\n"))
	small[name] = d
	return d
}

// ---- Rude words: the tablet never lays one ----

// rudeWord: a word a stem of the rude list catches and its allow list does not hold (wordlists.Barred).
func rudeWord(lang, w string) bool { return wordlists.Barred(lang, w) }

// ---- The tablet's turn (kit.Thinker) ----

// Pause: the least time the tablet's move takes on the screen.
var Pause = cards.Pause

func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != cards.Tablet || g.Over || g.Turn != 1 {
		return nil
	}
	k := g.knowFor(1)
	lv := g.Level
	rnd := rand.New(rand.NewPCG(g.rnd.Uint64(), g.rnd.Uint64()))
	n := g.Moves
	return func(ctx context.Context) func() {
		start := time.Now()
		dec := choose(k, lv, rnd)
		if !cards.Wait(ctx, Pause-time.Since(start)) {
			return nil
		}
		return func() {
			if g.Moves != n || g.Over || g.Turn != 1 {
				return
			}
			g.apply(1, dec)
		}
	}
}

// knowFor: what seat s may know.
func (g *state) knowFor(s int) know {
	return know{Lang: g.Lang, Board: g.Board, Rack: slices.Clone(g.Racks[s]), Bag: len(g.Bag)}
}

// apply plays a decision for seat s; a move the rules refuse (never one from choose: a test plays them) turns
// into a pass.
func (g *state) apply(s int, dec decision) {
	g.clearPend(s)
	switch {
	case len(dec.Lay) > 0:
		used := map[int]bool{}
		for _, p := range dec.Lay {
			want := int(p.L)
			if p.Blank {
				want = blankTile
			}
			i := -1
			for j, t := range g.Racks[s] {
				if t == want && !used[j] {
					i = j
					break
				}
			}
			if i < 0 {
				g.pass(s)
				g.Moves++
				return
			}
			used[i] = true
			g.Pend[s] = append(g.Pend[s], pend{Tile: i, Sq: p.Sq, L: int(p.L)})
		}
		r, why := g.judge(g.puts(s))
		if why != "" {
			g.pass(s)
		} else {
			g.lay(s, r)
		}
	case len(dec.Swap) > 0 && g.whySwap(s, dec.Swap) == "":
		g.swap(s, dec.Swap)
	default:
		g.pass(s)
	}
	g.Moves++
}

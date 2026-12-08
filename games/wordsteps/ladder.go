package wordsteps

import (
	"hash/fnv"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"unicode/utf8"

	"gamespaper/games/wordlists"
)

// A ladder runs from a start word to a goal word of the same length. Both come from the answer lists
// (wordlists.Words). The steps between are words of the step list: for five letters the check list of five
// letters (wordlists.IsWord); for four letters the four-letter answer words. The check list of four letters came
// later and is not used here: it would change every ladder of the day. The goal is minSteps to maxSteps steps away from the start on the shortest way.
const (
	minSteps = 3
	maxSteps = 6
)

// isStep reports whether w may stand on a ladder of n letters in lang.
func isStep(lang string, n int, w string) bool {
	if utf8.RuneCountInString(w) != n || !wordlists.Valid(lang, w) {
		return false
	}
	if n == wordlists.CheckLen {
		return wordlists.IsWord(lang, w)
	}
	_, ok := fours(lang)[w]
	return ok
}

var (
	listOnce sync.Once
	fourSet  map[string]map[string]bool
	ends     map[string][]string // lang + len → start and goal words, in list order
)

func readLists() {
	listOnce.Do(func() {
		fourSet = map[string]map[string]bool{}
		ends = map[string][]string{}
		for _, lang := range []string{"de", "en"} {
			fourSet[lang] = map[string]bool{}
			for _, w := range wordlists.Words(lang, 4, 4) {
				if wordlists.Valid(lang, w) {
					fourSet[lang][w] = true
				}
			}
			for _, n := range []int{4, 5} {
				var out []string
				for _, w := range wordlists.Words(lang, n, n) {
					if wordlists.Valid(lang, w) && !slices.Contains(out, w) {
						out = append(out, w)
					}
				}
				ends[lang+strconv.Itoa(n)] = out
			}
		}
	})
}

// has is isStep for a word of n letters of the alphabet (the search makes only such words).
func has(lang string, n int, w string) bool {
	if n == wordlists.CheckLen {
		return wordlists.IsWord(lang, w)
	}
	return fours(lang)[w]
}

func fours(lang string) map[string]bool { readLists(); return fourSet[lang] }

// endWords are the words a ladder may start or end with.
func endWords(lang string, n int) []string { readLists(); return ends[lang+strconv.Itoa(n)] }

// isEnd reports whether w may be a start or goal word.
func isEnd(lang string, n int, w string) bool {
	return slices.Contains(endWords(lang, n), w) && isStep(lang, n, w)
}

// oneApart reports whether a and b have the same length and differ in exactly one letter.
func oneApart(a, b string) bool {
	ra, rb := []rune(a), []rune(b)
	if len(ra) != len(rb) {
		return false
	}
	d := 0
	for i := range ra {
		if ra[i] != rb[i] {
			d++
		}
	}
	return d == 1
}

// next lists the step words one letter away from w.
// Next gives the words one step from w (for the random players of the helper's tests).
func Next(lang string, n int, w string) []string { return next(lang, n, w) }

func next(lang string, n int, w string) []string {
	var out []string
	r := []rune(w)
	for i := range r {
		old := r[i]
		for _, c := range wordlists.Alphabet(lang) {
			if c == old {
				continue
			}
			r[i] = c
			if s := string(r); has(lang, n, s) {
				out = append(out, s)
			}
		}
		r[i] = old
	}
	return out
}

// graph is the step list of one language and length as numbers: the words in byte order, and for each the
// numbers of the words one step away, in the order next gives them. A search over it finds the same ways as a
// search over the words (the same first way to each word), only without making and looking up each next word.
type graph struct {
	words []string
	adj   [][]int32
}

var (
	graphMu sync.Mutex
	graphs  = map[string]*graph{}
)

// stepGraph builds the graph of lang and n once.
func stepGraph(lang string, n int) *graph {
	key := lang + strconv.Itoa(n)
	graphMu.Lock()
	defer graphMu.Unlock()
	if gr := graphs[key]; gr != nil {
		return gr
	}
	var ws []string
	if n == wordlists.CheckLen {
		ws = wordlists.CheckWords(lang, n)
	} else {
		for w := range fours(lang) {
			ws = append(ws, w)
		}
	}
	// A rude word (wordlists.IsRude) is no step of the graph: no way the game shows passes through it, and no
	// goal is one. The player may still type it (isStep).
	ws = slices.DeleteFunc(ws, func(w string) bool {
		return utf8.RuneCountInString(w) != n || !wordlists.Valid(lang, w) || wordlists.IsRude(lang, w)
	})
	slices.Sort(ws)
	ws = slices.Compact(ws)
	gr := &graph{words: ws, adj: make([][]int32, len(ws))}
	for i, w := range ws {
		for _, x := range next(lang, n, w) {
			if j := gr.id(x); j >= 0 {
				gr.adj[i] = append(gr.adj[i], j)
			}
		}
	}
	graphs[key] = gr
	return gr
}

// id is the number of w, or -1.
func (gr *graph) id(w string) int32 {
	if i, ok := slices.BinarySearch(gr.words, w); ok {
		return int32(i)
	}
	return -1
}

// searches counts the searches (the tests see whether one ran).
var searches atomic.Int64

// reach is a search from start up to maxSteps steps: each word found and the word before it.
type reach struct {
	dist map[string]int
	from map[string]string
	n    int // words looked at
}

func search(lang string, n int, start string) reach {
	searches.Add(1)
	gr := stepGraph(lang, n)
	r := reach{dist: map[string]int{start: 0}, from: map[string]string{}}
	dist := make([]int8, len(gr.words))
	from := make([]int32, len(gr.words))
	for i := range dist {
		dist[i] = -1
	}
	var q []int32
	// The start may be a word of no step list (a goal of an older list): its own next words come first.
	s := gr.id(start)
	if s >= 0 {
		dist[s], from[s] = 0, -1
		q = append(q, s)
	} else {
		r.n++
		for _, x := range next(lang, n, start) {
			if j := gr.id(x); j >= 0 && dist[j] < 0 {
				dist[j], from[j] = 1, -2 // -2: the start
				q = append(q, j)
			}
		}
	}
	for len(q) > 0 {
		w := q[0]
		q = q[1:]
		r.n++
		if int(dist[w]) >= maxSteps {
			continue
		}
		for _, x := range gr.adj[w] {
			if dist[x] < 0 {
				dist[x], from[x] = dist[w]+1, w
				q = append(q, x)
			}
		}
	}
	for i, d := range dist {
		if d <= 0 {
			continue
		}
		w := gr.words[i]
		r.dist[w] = int(d)
		if from[i] == -2 {
			r.from[w] = start
		} else {
			r.from[w] = gr.words[from[i]]
		}
	}
	return r
}

// way is one shortest way to goal, start and goal included; nil when goal is not in reach.
func (r reach) way(goal string) []string {
	if _, ok := r.dist[goal]; !ok {
		return nil
	}
	out := []string{goal}
	for w := goal; ; {
		p, ok := r.from[w]
		if !ok {
			break
		}
		out = append(out, p)
		w = p
	}
	slices.Reverse(out)
	return out
}

// goals are the end words minSteps to maxSteps steps from the search's start, in list order.
func (r reach) goals(lang string, n int) []string {
	var out []string
	for _, w := range endWords(lang, n) {
		if d, ok := r.dist[w]; ok && d >= minSteps && d <= maxSteps {
			out = append(out, w)
		}
	}
	return out
}

// Ladder is one start and goal, and the count of steps of the shortest way.
type Ladder struct {
	Start, Goal string
	Short       int
	Way         []string // one shortest way, start and goal included
}

// Pick gives ladder k of a language and length. Every ladder the game gives comes from here: the start is the
// end word k mod the count, or the next one that has a goal in range; the goal is one of its goals.
func Pick(lang string, n int, k uint64) (Ladder, bool) {
	ws := endWords(lang, n)
	if len(ws) == 0 {
		return Ladder{}, false
	}
	m := uint64(len(ws))
	for i := uint64(0); i < m; i++ {
		s := ws[(k+i)%m]
		if !isStep(lang, n, s) || wordlists.IsRude(lang, s) {
			continue
		}
		gr, f := ladders(lang, n, int((k+i)%m), s)
		if f == nil {
			continue
		}
		j := int((k / m) % uint64(len(f.goals)))
		way := make([]string, 0, maxSteps+1)
		for _, x := range f.ways[j*(maxSteps+1) : (j+1)*(maxSteps+1)] {
			if x >= 0 {
				way = append(way, gr.words[x])
			}
		}
		return Ladder{Start: s, Goal: way[len(way)-1], Short: len(way) - 1, Way: way}, true
	}
	return Ladder{}, false
}

// found is what Pick keeps of one start word's search: its goals in list order and one shortest way to each, as
// numbers of the step graph. The ways lie in one row, maxSteps+1 numbers each, -1 after the goal.
type found struct {
	goals []int32
	ways  []int32
}

// size is the bytes the entry holds (its two slices and their headers).
func (f *found) size() int { return 2*24 + 4*cap(f.goals) + 4*cap(f.ways) }

// maxFound bounds the table of searches Pick keeps; the oldest goes first. foundLargest is the largest entry over
// every start word (English, four letters; TestFoundTableIsBounded measures it), so the table holds at most
// 64 × 12,816 = 820,224 bytes, plus its keys.
const (
	maxFound     = 64
	foundLargest = 12_816
)

var (
	foundMu  sync.Mutex
	foundTab = map[string]*found{}
	foundAge []string              // the keys of foundTab, oldest first
	noLadder = map[string][]bool{} // lang + len → per end word: its search found no goal in range
)

// ladders gives the graph and the search result of start word s (end word number i): from the table, or from a
// new search that the table then keeps. nil: s has no goal in range.
func ladders(lang string, n, i int, s string) (*graph, *found) {
	gr := stepGraph(lang, n)
	ln := lang + strconv.Itoa(n)
	key := ln + " " + s
	foundMu.Lock()
	if noLadder[ln] == nil {
		noLadder[ln] = make([]bool, len(endWords(lang, n)))
	}
	f, bad := foundTab[key], noLadder[ln][i]
	foundMu.Unlock()
	if bad {
		return gr, nil
	}
	if f != nil {
		return gr, f
	}
	r := search(lang, n, s)
	gs := r.goals(lang, n)
	foundMu.Lock()
	defer foundMu.Unlock()
	if len(gs) == 0 {
		noLadder[ln][i] = true
		return gr, nil
	}
	f = &found{goals: make([]int32, len(gs)), ways: make([]int32, len(gs)*(maxSteps+1))}
	for j, g := range gs {
		f.goals[j] = gr.id(g)
		row := f.ways[j*(maxSteps+1) : (j+1)*(maxSteps+1)]
		for k := range row {
			row[k] = -1
		}
		for k, w := range r.way(g) {
			row[k] = gr.id(w)
		}
	}
	if _, ok := foundTab[key]; !ok {
		foundAge = append(foundAge, key)
	}
	foundTab[key] = f
	for len(foundAge) > maxFound {
		delete(foundTab, foundAge[0])
		foundAge = foundAge[1:]
	}
	return gr, f
}

// shortest is the count of steps of the shortest way from a to b, and one such way; 0 and nil when b is out of reach.
func shortest(lang string, n int, a, b string) (int, []string) {
	r := search(lang, n, a)
	w := r.way(b)
	if w == nil {
		return 0, nil
	}
	return len(w) - 1, w
}

// Daily is the number of today's ladder: the same on every tablet with the same date.
func Daily(lang string, n int, date string) uint64 {
	h := fnv.New64a()
	h.Write([]byte("word steps " + lang + " " + strconv.Itoa(n) + " " + date))
	return h.Sum64()
}

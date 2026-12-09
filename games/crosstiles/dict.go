package crosstiles

import (
	"strings"
	"sync"

	"gamespaper/games/wordlists"
)

// The word list of a language as a search tree (a trie in flat arrays). Node 0 is the root. The children of a
// node lie side by side, in letter order: node n's children are the nodes kid[n] to kid[n+1]-1 (the tree is
// built breadth first, so the ranges follow each other). letter[n] is the letter on the edge into node n, and
// bit n of end says a word ends at node n. The same tree checks a word and drives the search for moves.
type dict struct {
	lang   string
	kid    []uint32
	letter []uint8
	end    []uint64
	words  int
}

// alphabets: the letters of a tile, in tile order. German has ä, ö and ü as letters of their own and no ß.
var alphabets = map[string][]rune{
	"de": []rune("abcdefghijklmnopqrstuvwxyzäöü"),
	"en": []rune("abcdefghijklmnopqrstuvwxyz"),
}

// letterIndex: a letter's number in the language's alphabet, or -1.
func letterIndex(lang string, r rune) int {
	for i, x := range alphabets[lang] {
		if x == r {
			return i
		}
	}
	return -1
}

// encode turns a word into letter numbers; ok is false for a letter outside the alphabet.
func encode(lang, w string) ([]uint8, bool) {
	out := make([]uint8, 0, len(w))
	for _, r := range w {
		i := letterIndex(lang, r)
		if i < 0 {
			return nil, false
		}
		out = append(out, uint8(i))
	}
	return out, true
}

func decode(lang string, ls []uint8) string {
	var b strings.Builder
	a := alphabets[lang]
	for _, l := range ls {
		b.WriteRune(a[l])
	}
	return b.String()
}

var (
	dictMu sync.Mutex
	dicts  = map[string]*dict{}
)

// dictFor returns the language's tree; the first call for a language builds it from the embedded list.
func dictFor(lang string) *dict {
	dictMu.Lock()
	defer dictMu.Unlock()
	if d := dicts[lang]; d != nil {
		return d
	}
	d := build(lang, wordlists.TileList(lang))
	dicts[lang] = d
	return d
}

// loaded tells whether a language's tree is built (a test of the lazy load).
func loaded(lang string) bool {
	dictMu.Lock()
	defer dictMu.Unlock()
	return dicts[lang] != nil
}

// umlaut: the letter numbers of ä, ö and ü by the second byte of their UTF-8 form (the first is 0xC3).
var umlaut = [256]uint8{0xA4: 26, 0xB6: 27, 0xBC: 28}

// build makes the tree from a list of words in byte order (one per line). Byte order of the UTF-8 text is the
// order of the letter numbers, since ä, ö and ü come after z in both. A line with a letter outside the alphabet
// is skipped.
func build(lang, text string) *dict {
	// All words as letter numbers in one buffer.
	buf := make([]uint8, 0, len(text))
	offs := make([]uint32, 0, strings.Count(text, "\n")+2)
	for len(text) > 0 {
		line, rest, _ := strings.Cut(text, "\n")
		text = rest
		if line == "" {
			continue
		}
		start := len(buf)
		ok := true
		for i := 0; i < len(line); i++ {
			c := line[i]
			switch {
			case c >= 'a' && c <= 'z':
				buf = append(buf, c-'a')
			case c == 0xC3 && lang == "de" && i+1 < len(line) && umlaut[line[i+1]] != 0:
				buf = append(buf, umlaut[line[i+1]])
				i++
			default:
				ok = false
			}
			if !ok {
				break
			}
		}
		if !ok {
			buf = buf[:start]
			continue
		}
		offs = append(offs, uint32(start))
	}
	offs = append(offs, uint32(len(buf)))
	n := len(offs) - 1
	word := func(i int) []uint8 { return buf[offs[i]:offs[i+1]] }
	d := &dict{lang: lang, words: n}
	// Breadth first: each entry is a node with its range of words that share its prefix of depth letters.
	type span struct{ lo, hi, depth int32 }
	cur := []span{{0, int32(n), 0}}
	d.letter = append(d.letter, 0)
	d.kid = append(d.kid, 0)
	setEnd := func(node int) {
		for len(d.end) <= node/64 {
			d.end = append(d.end, 0)
		}
		d.end[node/64] |= 1 << (node % 64)
	}
	node := 0
	for len(cur) > 0 {
		var next []span
		for _, s := range cur {
			lo := int(s.lo)
			if lo < int(s.hi) && len(word(lo)) == int(s.depth) {
				setEnd(node)
				lo++
			}
			d.kid[node] = uint32(len(d.letter))
			for i := lo; i < int(s.hi); {
				l := word(i)[s.depth]
				j := i + 1
				for j < int(s.hi) && word(j)[s.depth] == l {
					j++
				}
				d.letter = append(d.letter, l)
				d.kid = append(d.kid, 0)
				next = append(next, span{int32(i), int32(j), s.depth + 1})
				i = j
			}
			node++
		}
		cur = next
	}
	d.kid = append(d.kid, uint32(len(d.letter)))
	for len(d.end) <= len(d.letter)/64 {
		d.end = append(d.end, 0)
	}
	return d
}

// child: the node under n by letter l, or -1.
func (d *dict) child(n int, l uint8) int {
	for c := d.kid[n]; c < d.kid[n+1]; c++ {
		if d.letter[c] == l {
			return int(c)
		}
		if d.letter[c] > l {
			break
		}
	}
	return -1
}

func (d *dict) isEnd(n int) bool { return d.end[n/64]&(1<<(n%64)) != 0 }

// has reports whether the letters are a word.
func (d *dict) has(ls []uint8) bool {
	n := 0
	for _, l := range ls {
		if n = d.child(n, l); n < 0 {
			return false
		}
	}
	return len(ls) >= 2 && d.isEnd(n)
}

// hasWord: a word as text.
func (d *dict) hasWord(w string) bool {
	ls, ok := encode(d.lang, w)
	return ok && d.has(ls)
}

// bytes: the memory the tree holds.
func (d *dict) bytes() int { return 4*len(d.kid) + len(d.letter) + 8*len(d.end) }

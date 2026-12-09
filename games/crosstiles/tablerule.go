package crosstiles

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// table: the tiles of a language: how many of each letter a whole game holds, and each letter's points.
type table struct {
	Counts []int
	Values []int
}

// tableRule computes a language's table from its word list (tools/crosstiles-tables.sh writes the result to
// tables.go; tables_test.go holds the two equal). The rule:
//   - f(l): how often letter l occurs in all words of the list, each word once.
//   - Counts: every letter once, and the other R.Letters minus the alphabet's size shared out in proportion to
//     f, by the largest remainder (on equal remainders the earlier letter first).
//   - Values: 1 + 1.5 * log2(f of the most common letter / f(l)), rounded half up, kept within 1 to 10. A letter
//     half as common is worth 1.5 points more.
func tableRule(lang, list string, letters int) table {
	alpha := alphabets[lang]
	f := make([]int, len(alpha))
	for _, w := range strings.Fields(list) {
		for _, r := range w {
			if i := letterIndex(lang, r); i >= 0 {
				f[i]++
			}
		}
	}
	total, most := 0, 0
	for _, x := range f {
		total += x
		most = max(most, x)
	}
	rest := letters - len(alpha)
	t := table{Counts: make([]int, len(alpha)), Values: make([]int, len(alpha))}
	type rem struct {
		i int
		r float64
	}
	var rems []rem
	shared := 0
	for i, x := range f {
		share := float64(rest) * float64(x) / float64(total)
		t.Counts[i] = 1 + int(share)
		shared += int(share)
		rems = append(rems, rem{i, share - math.Floor(share)})
	}
	sort.SliceStable(rems, func(a, b int) bool { return rems[a].r > rems[b].r })
	for k := 0; k < rest-shared; k++ {
		t.Counts[rems[k].i]++
	}
	for i, x := range f {
		v := 1 + int(math.Floor(1.5*math.Log2(float64(most)/float64(max(x, 1)))+0.5))
		t.Values[i] = min(10, max(1, v))
	}
	return t
}

// goTables is the text of tables.go for the tables of both languages and the bonus pattern of seed (pattern.go).
func goTables(ts map[string]table, seed uint64) string {
	var b strings.Builder
	b.WriteString("// Code made by tools/crosstiles-tables.sh from games/wordlists/tiles-de.txt and tiles-en.txt by the rule\n")
	b.WriteString("// of tablerule.go, and the bonus pattern by the draw of pattern.go. Do not edit; tables_test.go fails when\n")
	b.WriteString("// it differs from the rule's output.\n\n")
	b.WriteString("package crosstiles\n\n")
	b.WriteString("// tables: per language, in alphabet order, the tiles of each letter in a whole game and its points.\n")
	b.WriteString("var tables = map[string]table{\n")
	for _, lang := range []string{"de", "en"} {
		t := ts[lang]
		fmt.Fprintf(&b, "\t%q: {\n", lang)
		fmt.Fprintf(&b, "\t\t// %s\n", string(alphabets[lang]))
		fmt.Fprintf(&b, "\t\tCounts: %s,\n", ints(t.Counts))
		fmt.Fprintf(&b, "\t\tValues: %s,\n", ints(t.Values))
		b.WriteString("\t},\n")
	}
	b.WriteString("}\n\n")
	sq, ok := makePattern(seed)
	if !ok {
		panic("no pattern for the seed")
	}
	b.WriteString("// patternSeed: the seed of the bonus pattern's draw (pattern.go).\n")
	fmt.Fprintf(&b, "const patternSeed = %d\n\n", seed)
	b.WriteString("// patternTable: the draw of patternSeed, row by row: 0 plain, 1 letter2, 2 word2, 3 plus5.\n")
	b.WriteString("var patternTable = [N]int{\n")
	for r := 0; r < 13; r++ {
		s := make([]string, 13)
		for c := range s {
			s[c] = fmt.Sprint(sq[r*13+c])
		}
		fmt.Fprintf(&b, "\t%s,\n", strings.Join(s, ", "))
	}
	b.WriteString("}\n")
	return b.String()
}

func ints(xs []int) string {
	s := make([]string, len(xs))
	for i, x := range xs {
		s[i] = fmt.Sprint(x)
	}
	return "[]int{" + strings.Join(s, ", ") + "}"
}

// Code made by tools/crosstiles-tables.sh from games/wordlists/tiles-de.txt and tiles-en.txt by the rule
// of tablerule.go, and the bonus pattern by the draw of pattern.go. Do not edit; tables_test.go fails when
// it differs from the rule's output.

package crosstiles

// tables: per language, in alphabet order, the tiles of each letter in a whole game and its points.
var tables = map[string]table{
	"de": {
		// abcdefghijklmnopqrstuvwxyzäöü
		Counts: []int{4, 2, 2, 3, 10, 2, 3, 3, 4, 1, 2, 3, 3, 5, 2, 2, 1, 5, 5, 5, 3, 1, 2, 1, 1, 2, 2, 1, 1},
		Values: []int{3, 5, 5, 5, 1, 6, 5, 4, 3, 10, 5, 4, 5, 3, 5, 6, 10, 3, 3, 3, 5, 8, 7, 10, 10, 7, 7, 9, 8},
	},
	"en": {
		// abcdefghijklmnopqrstuvwxyz
		Counts: []int{5, 2, 3, 3, 7, 2, 3, 2, 6, 1, 1, 4, 3, 5, 4, 3, 1, 5, 6, 5, 3, 2, 1, 1, 2, 1},
		Values: []int{2, 5, 3, 3, 1, 6, 4, 4, 2, 10, 6, 3, 4, 2, 2, 4, 10, 2, 2, 2, 4, 6, 7, 9, 5, 8},
	},
}

// patternSeed: the seed of the bonus pattern's draw (pattern.go).
const patternSeed = 3

// patternTable: the draw of patternSeed, row by row: 0 plain, 1 letter2, 2 word2, 3 plus5.
var patternTable = [N]int{
	0, 1, 0, 0, 1, 0, 0, 2, 0, 0, 1, 0, 0,
	0, 0, 3, 0, 0, 2, 0, 0, 0, 3, 0, 0, 1,
	1, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 3, 0,
	0, 3, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 1, 0, 0, 0, 0, 0, 0, 1, 0, 0, 1,
	2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2,
	1, 0, 0, 1, 0, 0, 0, 0, 0, 0, 1, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 3, 0,
	0, 3, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 1,
	1, 0, 0, 3, 0, 0, 0, 2, 0, 0, 3, 0, 0,
	0, 0, 1, 0, 0, 2, 0, 0, 1, 0, 0, 1, 0,
}

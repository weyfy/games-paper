package crosstiles

import "encoding/json"

// Tile is one tile of a move as a player puts it: the rack place, the square and the letter number (for a blank,
// the letter it stands for).
type Tile struct {
	Rack, Sq, L int
}

// Moves gives the max best moves by points of a rack on a board, both as a view shows them (board cells 0, l+1
// or -(l+1); rack letter numbers, -1 for a blank), from a search of at most cap steps. It is for the helper's driver, which
// plays the game by its view: the moves come with the rack places to put.
func Moves(lang string, cells []int, rack []int, cap, max int) [][]Tile {
	if lang != "de" && lang != "en" || len(cells) != N || len(rack) > R.Rack {
		return nil
	}
	var b board
	nl := len(alphabets[lang])
	for i, x := range cells {
		if x < -nl || x > nl {
			return nil
		}
		b[i] = x
	}
	for _, t := range rack {
		if t != blankTile && (t < 0 || t >= nl) {
			return nil
		}
	}
	cs, _, _ := best(lang, dictFor(lang), &b, rack, cap, max, nil)
	var out [][]Tile
	for _, c := range cs {
		used := make([]bool, len(rack))
		var m []Tile
		for _, p := range c.ps {
			want := int(p.L)
			if p.Blank {
				want = blankTile
			}
			for i, t := range rack {
				if !used[i] && t == want {
					used[i] = true
					m = append(m, Tile{Rack: i, Sq: p.Sq, L: int(p.L)})
					break
				}
			}
		}
		out = append(out, m)
	}
	return out
}

// AskLine is the line the invite card on the other tablet shows before the yes: the game's language and length,
// for example "English words, short game." Options that do not read give "".
func AskLine(opts json.RawMessage) string {
	o := options{Lang: "de"} // as newGame reads them
	if json.Unmarshal(opts, &o) != nil {
		return ""
	}
	l := map[string]string{"de": "German", "en": "English"}[o.Lang]
	if l == "" {
		return ""
	}
	if o.Short {
		return l + " words, short game."
	}
	return l + " words, whole game."
}

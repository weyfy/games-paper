package crosstiles

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"gamespaper/kit/cards"
)

// The scenes of the pictures and of testdata/tst_page.qml, per language: each comes from games the tablet's own
// levels play, never typed in. Seat 0 is the person; in a game against the tablet the tablet is seat 1.
//
//	start    a new game, my turn, the board empty
//	check    mid-game, my tiles put this turn make words: the Check line shows them and their points
//	refused  mid-game, my tiles put make a word the list does not hold: the line says so
//	blank    mid-game, a blank on my rack (the page asks for its letter when it is put)
//	cover    one tablet for two, between turns: the cover page
//	linked   two tablets, mid-game, my turn
//	over     the end of a game against the tablet
func scenes(t testing.TB, lang string) map[string]*state {
	t.Helper()
	out := map[string]*state{}
	opts := func(mode string) string {
		return `{"mode":"` + mode + `","level":2,"lang":"` + lang + `"}`
	}
	// mid: a game played by level 2 on both sides for n turns, ending on seat 0's turn (seat 1 begins when n is odd).
	mid := func(mode string, seed uint64, n int) *state {
		first := `,"first":` + strconv.Itoa(n%2) + `}`
		for ; ; seed++ {
			var g *state
			if mode == "linked" {
				g = mk(t, strings.TrimSuffix(opts("tablet"), "}")+first, seed)
				g.Mode = cards.Linked // a linked game deals from a secure source; this deal stays seeded, so the scene repeats
			} else {
				g = mk(t, strings.TrimSuffix(opts(mode), "}")+first, seed)
			}
			rnd := rand.New(rand.NewPCG(seed, 2))
			for i := 0; i < n && !g.Over; i++ {
				g.apply(g.Turn, choose(g.knowFor(g.Turn), 2, rnd))
			}
			if !g.Over && g.Turn == 0 && len(g.Lines) > 0 && g.Lines[len(g.Lines)-1].Kind == "lay" {
				return g
			}
		}
	}
	for seed := uint64(1); ; seed++ {
		g := mk(t, opts("tablet"), seed)
		if g.Turn == 0 {
			out["start"] = g
			break
		}
	}
	// check: the best move of level 3 put whole, with at least two words.
	for seed := uint64(10); ; seed++ {
		g := mid("tablet", seed, 8)
		dec := choose(g.knowFor(0), 3, rand.New(rand.NewPCG(seed, 3)))
		if len(dec.Lay) < 3 {
			continue
		}
		if r, why := g.judge(dec.Lay); why != "" || len(r.Words) < 2 {
			continue
		}
		putAll(t, g, dec.Lay)
		out["check"] = g
		break
	}
	// refused: the letters of a good move put in another order, so that a word is not in the list.
	for seed := uint64(30); out["refused"] == nil; seed++ {
		g := mid("tablet", seed, 6)
		dec := choose(g.knowFor(0), 2, rand.New(rand.NewPCG(seed, 3)))
		if len(dec.Lay) < 3 || slices.ContainsFunc(dec.Lay, func(p put) bool { return p.Blank }) {
			continue
		}
		for i := 0; i < len(dec.Lay) && out["refused"] == nil; i++ {
			for j := i + 1; j < len(dec.Lay); j++ {
				ps := slices.Clone(dec.Lay)
				ps[i].L, ps[j].L = ps[j].L, ps[i].L
				if _, why := g.judge(ps); strings.Contains(why, "not in the word list") {
					putAll(t, g, ps)
					out["refused"] = g
					break
				}
			}
		}
	}
	// blank: a blank on my rack, traded with a letter of the bag or of the other rack.
	for seed := uint64(50); ; seed++ {
		g := mid("tablet", seed, 4)
		if slices.Contains(g.Racks[0], blankTile) {
			out["blank"] = g
			break
		}
		if i := slices.Index(g.Bag, blankTile); i >= 0 {
			g.Bag[i], g.Racks[0][3] = g.Racks[0][3], blankTile
			out["blank"] = g
			break
		}
		if i := slices.Index(g.Racks[1], blankTile); i >= 0 {
			g.Racks[1][i], g.Racks[0][3] = g.Racks[0][3], blankTile
			out["blank"] = g
			break
		}
	}
	out["cover"] = mid("same", 70, 7)
	out["linked"] = mid("linked", 90, 9)
	for seed := uint64(110); ; seed++ {
		g := mk(t, opts("tablet"), seed)
		rnd := rand.New(rand.NewPCG(seed, 2))
		for !g.Over {
			g.apply(g.Turn, choose(g.knowFor(g.Turn), 2, rnd))
		}
		if g.Left[0]+g.Left[1] > 0 {
			out["over"] = g
			break
		}
	}
	// idle: a game ended by turns in a row without a tile, after a few words.
	idle := mid("tablet", 130, 6)
	for !idle.Over {
		idle.apply(idle.Turn, decision{Pass: true})
	}
	out["idle"] = idle
	for name, g := range out {
		if g.Mode != cards.Same && g.Cover {
			t.Fatalf("%s %s: a cover outside one tablet for two", lang, name)
		}
		b, err := g.Save()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := load(b); err != nil {
			t.Fatalf("%s %s: the scene does not load: %v", lang, name, err)
		}
	}
	return out
}

// putAll puts the tiles of ps from seat 0's rack as pending tiles.
func putAll(t testing.TB, g *state, ps []put) {
	t.Helper()
	for _, p := range ps {
		want := int(p.L)
		if p.Blank {
			want = blankTile
		}
		j := slices.IndexFunc(g.Racks[0], func(x int) bool { return x == want })
		for j >= 0 && slices.ContainsFunc(g.Pend[0], func(q pend) bool { return q.Tile == j }) {
			k := slices.IndexFunc(g.Racks[0][j+1:], func(x int) bool { return x == want })
			if k < 0 {
				j = -1
				break
			}
			j += 1 + k
		}
		if j < 0 {
			t.Fatalf("tile %d is not on the rack %v", want, g.Racks[0])
		}
		g.Pend[0] = append(g.Pend[0], pend{Tile: j, Sq: p.Sq, L: int(p.L)})
	}
}

// TestShotSeeds writes the saves the pictures start from (tools/emulate.sh with GAMESPAPER_SEED):
// CROSSTILES_SEEDS=DIR writes DIR/<lang>-<scene>/crosstiles.json, and for the cover page _evenings.json with the
// names Anna and Ben. Without it the test does nothing.
func TestShotSeeds(t *testing.T) {
	dir := os.Getenv("CROSSTILES_SEEDS")
	if dir == "" {
		t.Skip("CROSSTILES_SEEDS names the folder for the seeds")
	}
	for _, lang := range []string{"de", "en"} {
		for name, g := range scenes(t, lang) {
			b, _ := g.Save()
			env, _ := json.Marshal(map[string]any{"v": 1, "game": "crosstiles", "state": json.RawMessage(b)})
			d := filepath.Join(dir, lang+"-"+name)
			if err := os.MkdirAll(d, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(d, "crosstiles.json"), env, 0o644); err != nil {
				t.Fatal(err)
			}
			if name == "cover" {
				os.WriteFile(filepath.Join(d, "_evenings.json"), []byte(`{"v":1,"pair":["Anna","Ben"],"evenings":[]}`), 0o644)
			}
		}
	}
}

// TestQmlViews: testdata/views.js holds seat 0's view of each scene, for testdata/tst_page.qml. It must be the
// views of this build; CROSSTILES_WRITE_VIEWS=1 writes it again.
func TestQmlViews(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("// Written by TestQmlViews (games/crosstiles/shots_test.go): seat 0's view of each scene. Do not edit.\n.pragma library\n\nvar views = {\n")
	for _, lang := range []string{"de", "en"} {
		sc := scenes(t, lang)
		for _, name := range []string{"start", "check", "refused", "blank", "cover", "linked", "over", "idle"} {
			b, err := json.Marshal(sc[name].ViewFor(0))
			if err != nil {
				t.Fatal(err)
			}
			sb.WriteString("    \"" + lang + "-" + name + "\": " + string(b) + ",\n")
		}
	}
	sb.WriteString("}\n")
	path := filepath.Join("testdata", "views.js")
	if os.Getenv("CROSSTILES_WRITE_VIEWS") == "1" {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(sb.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	have, err := os.ReadFile(path)
	if err != nil || string(have) != sb.String() {
		t.Fatalf("%s is not the views of this build; write it again: CROSSTILES_WRITE_VIEWS=1", path)
	}
}

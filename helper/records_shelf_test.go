package main

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"

	"gamespaper/kit"
)

// The puzzle shelf keeps a best per size (Dominosa: per set). The kinds of each best rule are exactly the sizes
// the game makes: a size the game makes and the rule does not list would keep no best, and nobody would see why.
func TestShelfKindsAreTheGamesSizes(t *testing.T) {
	defs := registry()
	for _, id := range []string{"pipes", "galaxies", "tents", "dominosa"} {
		rule, ok := bestRules[id]
		if !ok || len(rule.kinds) == 0 {
			t.Errorf("%s: no best rule with kinds", id)
			continue
		}
		at := slices.IndexFunc(defs, func(d kit.Def) bool { return d.ID == id })
		if at < 0 {
			t.Fatalf("%s is not in the registry", id)
		}
		made := []string{}
		for n := 1; n <= 12; n++ {
			opts := `{"` + rule.kind + `":` + strconv.Itoa(n) + `}`
			g, err := defs[at].New(json.RawMessage(opts), rand.New(rand.NewPCG(3, uint64(n))))
			if err != nil {
				continue
			}
			b, err := json.Marshal(g.View())
			if err != nil {
				t.Fatalf("%s %s: %v", id, opts, err)
			}
			var view map[string]any
			if err := json.Unmarshal(b, &view); err != nil {
				t.Fatalf("%s %s: %v", id, opts, err)
			}
			if f, _ := view[rule.kind].(float64); int(f) != n {
				t.Errorf("%s %s: the view says %v", id, opts, view[rule.kind])
			}
			made = append(made, strconv.Itoa(n))
		}
		if !slices.Equal(made, rule.kinds) {
			t.Errorf("%s: the game makes the kinds %v, the best rule keeps %v", id, made, rule.kinds)
		}
	}
}

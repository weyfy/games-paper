package conquest

import (
	"slices"
	"testing"
)

// The map: 28 to 36 regions in 5 to 7 isles; every region has a neighbour and is in one isle; the map is one
// piece; neighbours go both ways; each isle is one piece of land; every lane joins two isles.
func TestMap(t *testing.T) {
	if N < 28 || N > 36 {
		t.Errorf("%d regions; want 28 to 36", N)
	}
	if len(Isles) < 5 || len(Isles) > 7 {
		t.Errorf("%d isles; want 5 to 7", len(Isles))
	}
	in := make([]int, N)
	for k, is := range Isles {
		if len(is.Regions) == 0 || is.Harbours < 1 {
			t.Errorf("isle %s: %d regions, %d harbours", is.Name, len(is.Regions), is.Harbours)
		}
		for _, r := range is.Regions {
			in[r]++
			if Regions[r].Isle != k {
				t.Errorf("region %s is listed in isle %s but says isle %d", Regions[r].Name, is.Name, Regions[r].Isle)
			}
		}
		if got := reach(is.Regions[0], func(a, b int) bool { return Regions[b].Isle == k }); got != len(is.Regions) {
			t.Errorf("isle %s: %d of %d regions reach each other over land", is.Name, got, len(is.Regions))
		}
	}
	names := map[string]bool{}
	for i, r := range Regions {
		if in[i] != 1 {
			t.Errorf("region %s is in %d isles", r.Name, in[i])
		}
		if len(r.Nb) == 0 {
			t.Errorf("region %s has no neighbour", r.Name)
		}
		if names[r.Name] {
			t.Errorf("two regions named %s", r.Name)
		}
		names[r.Name] = true
		for _, x := range r.Nb {
			if x == i || !slices.Contains(Regions[x].Nb, i) {
				t.Errorf("%s and %s: not neighbours both ways", r.Name, Regions[x].Name)
			}
		}
	}
	if got := reach(0, func(a, b int) bool { return true }); got != N {
		t.Errorf("the map is not one piece: %d of %d regions reach the first", got, N)
	}
	for _, l := range Lanes {
		if Regions[l[0]].Isle == Regions[l[1]].Isle || !IsNb(l[0], l[1]) {
			t.Errorf("lane %s–%s does not join two isles", Regions[l[0]].Name, Regions[l[1]].Name)
		}
	}
	if IsNb(-1, 0) || IsNb(0, N) {
		t.Error("IsNb takes a region that does not exist")
	}
}

// reach counts the regions reached from r over neighbours that step allows.
func reach(r int, step func(a, b int) bool) int {
	seen := map[int]bool{r: true}
	todo := []int{r}
	for len(todo) > 0 {
		a := todo[0]
		todo = todo[1:]
		for _, b := range Regions[a].Nb {
			if !seen[b] && step(a, b) {
				seen[b] = true
				todo = append(todo, b)
			}
		}
	}
	return len(seen)
}

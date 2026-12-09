//go:build !race

package main

import (
	"encoding/json"
	"fmt"
	"testing"

	"gamespaper/kit"
)

// Night raid (games/raid) in the secrecy test: the save holds both set-ups and the moves, not where the boats
// stand or which ranks showed. raidTheirs replays the moves from the set-ups by the game's rules (written again
// here, short, so the check does not trust the game) and gives the other side's boats as seat may see them, in
// seat's view cells: -1 no boat, 8 a back, else a rank a meeting in the open or a light showed. The view's
// "theirs" must be exactly that; and no view holds the other set-up as saved.
func raidHidden(save, v view, seat int) ([]string, []string) {
	if v["phase"] == "over" {
		return nil, nil
	}
	want, err := raidTheirs(save, seat, arr(v, "fog"))
	if err != "" {
		return []string{"a mark: the save does not replay: " + err}, nil
	}
	never := []string{js(list(save["setups"])[1-seat])}
	got := arr(v, "theirs")
	if len(got) != 64 {
		return append(never, fmt.Sprintf("a mark: theirs has %d cells", len(got))), nil
	}
	for w := range 64 {
		if num(got[w]) != want[w] {
			never = append(never, fmt.Sprintf("a mark on cell %d: the view shows %d, the play showed %d", w, num(got[w]), want[w]))
		}
	}
	return never, nil
}

func raidTheirs(save view, seat int, fogView []any) ([]int, string) {
	turn := func(n int) int {
		if seat == 1 {
			return 63 - n
		}
		return n
	}
	fog := map[int]bool{}
	for _, x := range fogView {
		fog[turn(num(x))] = true
	}
	type rb struct {
		at, rank int
		shown    bool
	}
	var b [2][]rb
	for s, l := range list(save["setups"]) {
		for _, x := range list(l) {
			b[s] = append(b[s], rb{at: num(obj(x)["at"]), rank: num(obj(x)["rank"])})
		}
	}
	if len(b[0]) != 16 || len(b[1]) != 16 {
		return nil, "the set-ups do not hold 16 boats each"
	}
	who := func(n int) (int, int) {
		for s := range 2 {
			for i, x := range b[s] {
				if x.at == n {
					return s, i
				}
			}
		}
		return -1, -1
	}
	for k, x := range list(save["steps"]) {
		s, f, t := num(obj(x)["s"]), num(obj(x)["f"]), num(obj(x)["t"])
		as, ai := who(f)
		if as != s || s < 0 || s > 1 {
			return nil, fmt.Sprintf("step %d moves no boat of its side", k)
		}
		ds, di := who(t)
		switch {
		case ds < 0:
			b[s][ai].at = t
			continue
		case ds == s:
			return nil, fmt.Sprintf("step %d meets its own boat", k)
		}
		a, d := &b[s][ai], &b[ds][di]
		if a.rank == 2 { // a lantern lights the boat and stays
			a.shown, d.shown = true, true
			continue
		}
		if d.rank == 0 { // the lighthouse is taken: the game is over
			return nil, fmt.Sprintf("step %d takes the lighthouse, but the game runs", k)
		}
		if !fog[t] {
			a.shown, d.shown = true, true
		}
		switch {
		case a.rank == 1 || a.rank == d.rank:
			a.at, d.at = -1, -1
		case a.rank > d.rank:
			d.at, a.at = -1, t
		default:
			a.at = -1
		}
	}
	want := make([]int, 64)
	for n := range want {
		want[n] = -1
	}
	for _, x := range b[1-seat] {
		if x.at < 0 {
			continue
		}
		want[turn(x.at)] = 8
		if x.shown {
			want[turn(x.at)] = x.rank
		}
	}
	return want, ""
}

// The check itself sees a leak: one hidden rank put into a view is found.
func TestRaidSecrecyCheckSeesALeak(t *testing.T) {
	var def kit.Def
	for _, d := range registry() {
		if d.ID == "raid" {
			def = d
		}
	}
	if def.New == nil {
		t.Fatal("no raid in the registry")
	}
	g, err := def.New([]byte(`{"mode":"linked"}`), kit.Rand(1, 2))
	if err != nil {
		t.Fatal(err)
	}
	var save view
	b, _ := g.Save()
	if err := json.Unmarshal(b, &save); err != nil {
		t.Fatal(err)
	}
	var v view
	if err := json.Unmarshal([]byte(js(g.View())), &v); err != nil {
		t.Fatal(err)
	}
	if never, _ := raidHidden(save, v, 0); len(never) != 1 {
		t.Fatalf("a fresh view: %v", never)
	}
	theirs := arr(v, "theirs")
	for n, x := range theirs {
		if num(x) == 8 {
			theirs[n] = float64(5)
			break
		}
	}
	if never, _ := raidHidden(save, v, 0); len(never) != 2 {
		t.Fatalf("a rank put into a back was not found: %v", never)
	}
}

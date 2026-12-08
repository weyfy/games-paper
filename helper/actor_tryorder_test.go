package main

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// A seed repeats a run only if the try order does not hang on the order the driver gave its candidates in
// (drivers that walk a map give them in a new order each time): tryOrder sorts them before it shuffles.
func TestTryOrderIgnoresInputOrder(t *testing.T) {
	cs := []string{`{"from":"t0","n":1,"to":"t1"}`, `{"from":"t4","n":1,"to":"f0"}`, `{"draw":true}`, `{"hint":true}`,
		`{"from":"t2","n":2,"to":"t5"}`, `{"undo":true}`, `{"from":"w","n":1,"to":"t3"}`, `{"again":true}`}
	orders := [][]string{slices.Clone(cs)}
	rev := slices.Clone(cs)
	slices.Reverse(rev)
	orders = append(orders, rev)
	for k := 1; k < len(cs); k += 3 {
		orders = append(orders, append(slices.Clone(cs[k:]), cs[:k]...))
	}
	for seed := uint64(1); seed <= 20; seed++ {
		want := (&actor{rnd: rand.New(rand.NewPCG(seed, seed))}).tryOrder(slices.Clone(orders[0]))
		for i, o := range orders[1:] {
			got := (&actor{rnd: rand.New(rand.NewPCG(seed, seed))}).tryOrder(slices.Clone(o))
			if !slices.Equal(got, want) {
				t.Fatalf("seed %d, the same candidates in order %d: %v against %v", seed, i+1, got, want)
			}
		}
		// The plain moves come first; take back, again and the like after them.
		for i := 1; i < len(want); i++ {
			if calm(want[i]) && !calm(want[i-1]) {
				t.Fatalf("seed %d: a plain move after a take back or the like: %v", seed, want)
			}
		}
	}
}

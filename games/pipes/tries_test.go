package pipes

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"sync"
	"testing"
	"time"

	"gamespaper/kit"
)

var triesKinds, triesLevels = []int{5, 7, 9}, []string{"easy", "medium", "hard"}

// tries makes one puzzle and says how many drafts it took.
func tries(rnd *rand.Rand, k int, lv string) (int, error) {
	m, n, err := generate(rnd, k, lv)
	if err != nil {
		return 0, err
	}
	_, s, err := scramble(rnd, m)
	return max(n, s), err
}

// With a bound of 0 or 1 try, New gives the error and does not hang; a bound of 1 refuses most seeds of a
// hard kind, and lets through those whose first draft fits.
func TestBoundOnTries(t *testing.T) {
	defer func(m int) { maxTries = m }(maxTries)
	for _, bound := range []int{0, 1} {
		maxTries = bound
		for _, k := range triesKinds {
			for _, lv := range triesLevels {
				refused := 0
				for seed := range uint64(20) {
					done := make(chan error, 1)
					go func() {
						_, err := newGame(json.RawMessage(fmt.Sprintf(`{"size":%d,"level":%q}`, k, lv)), kit.Rand(seed, 5))
						done <- err
					}()
					select {
					case err := <-done:
						if errors.Is(err, errNoPuzzle) {
							refused++
						} else if err != nil || bound == 0 {
							t.Fatalf("bound %d, %d %s seed %d: %v", bound, k, lv, seed, err)
						}
					case <-time.After(10 * time.Second):
						t.Fatalf("bound %d, %d %s seed %d: New hangs", bound, k, lv, seed)
					}
				}
				if refused == 0 {
					t.Errorf("bound %d, %d %s: no seed of 20 refused", bound, k, lv)
				}
			}
		}
	}
	if errNoPuzzle.Error() != "could not make a puzzle, try again" {
		t.Errorf("the message: %q", errNoPuzzle)
	}
}

// TRIES_MEASURE=1: the largest count of tries over 2,000 seeds per kind and level (the bound stays 20 times
// above it; the numbers are in the bound's comment).
func TestTriesMeasure(t *testing.T) {
	if os.Getenv("TRIES_MEASURE") == "" {
		t.Skip("set TRIES_MEASURE=1")
	}
	for _, k := range triesKinds {
		for _, lv := range triesLevels {
			var mu sync.Mutex
			worst, sum := 0, 0
			seeds := make(chan uint64)
			var wg sync.WaitGroup
			for range 8 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for seed := range seeds {
						n, err := tries(kit.Rand(seed, 91), k, lv)
						if err != nil {
							t.Error(err)
						}
						mu.Lock()
						worst, sum = max(worst, n), sum+n
						mu.Unlock()
					}
				}()
			}
			for seed := range uint64(2000) {
				seeds <- seed
			}
			close(seeds)
			wg.Wait()
			t.Logf("%d %s: most tries %d, mean %.1f", k, lv, worst, float64(sum)/2000)
		}
	}
}

// The turning of the pieces has its own bound: with 0 tries it gives the error at once.
func TestScrambleBound(t *testing.T) {
	defer func(m int) { maxTries = m }(maxTries)
	sol, _, err := generate(kit.Rand(1, 5), 5, "easy")
	if err != nil {
		t.Fatal(err)
	}
	maxTries = 0
	done := make(chan error, 1)
	go func() {
		_, _, err := scramble(kit.Rand(1, 6), sol)
		done <- err
	}()
	select {
	case err := <-done:
		if !errors.Is(err, errNoPuzzle) {
			t.Fatalf("scramble with no tries: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("scramble hangs")
	}
}

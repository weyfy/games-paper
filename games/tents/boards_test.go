package tents

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"gamespaper/kit"
)

// The boards of 50 fixed seeds per kind and level, as the generator made them before it got its bound on tries
// (testdata/boards.txt, a short hash of each new game's save): the bound changes no board, so the puzzle of the
// day stays the same. BOARDS_WRITE=1 writes the list again.
func TestBoardsStayTheSame(t *testing.T) {
	var got strings.Builder
	for _, k := range []int{6, 8, 10} {
		for _, lv := range []string{"easy", "medium", "hard"} {
			for seed := range uint64(50) {
				g, err := newGame(json.RawMessage(fmt.Sprintf(`{"size":%d,"level":%q}`, k, lv)), kit.Rand(seed, 77))
				if err != nil {
					t.Fatalf("%d %s seed %d: %v", k, lv, seed, err)
				}
				b, _ := g.Save()
				h := sha256.Sum256(b)
				fmt.Fprintf(&got, "%d %s %d %x\n", k, lv, seed, h[:8])
			}
		}
	}
	if os.Getenv("BOARDS_WRITE") != "" {
		if err := os.WriteFile("testdata/boards.txt", []byte(got.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile("testdata/boards.txt")
	if err != nil {
		t.Fatal(err)
	}
	g, w := strings.Split(got.String(), "\n"), strings.Split(string(want), "\n")
	if len(g) != len(w) {
		t.Fatalf("%d boards, want %d", len(g)-1, len(w)-1)
	}
	bad := 0
	for i := range g {
		if g[i] != w[i] {
			if bad++; bad <= 5 {
				t.Errorf("board %q, want %q", g[i], w[i])
			}
		}
	}
	if bad > 0 {
		t.Errorf("%d boards changed", bad)
	}
}

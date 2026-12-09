package crosstiles

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

// The pattern in use is the draw of patternSeed, and it keeps the rules of pattern.go.
func TestPattern(t *testing.T) {
	b, ok := makePattern(patternSeed)
	if !ok || b != squares {
		t.Fatalf("the draw of seed %d is not the pattern in tables.go", patternSeed)
	}
	if err := patternRules(squares); err != nil {
		t.Fatal(err)
	}
	for _, sq := range []int{0, 12, 156, 168, centre, 6, 78, 90, 162, 14, 24} {
		if squares[sq] != plain {
			t.Fatalf("a bonus on square %d", sq)
		}
	}
}

// The rules refuse a pattern that breaks one of them.
func TestPatternRules(t *testing.T) {
	bad := map[string]func(b *[N]int){
		"a corner":    func(b *[N]int) { set4(b, 0, word2) },
		"a diagonal":  func(b *[N]int) { set4(b, 2*13+2, letter2) },
		"a mid edge":  func(b *[N]int) { set4(b, 6, plus5) },
		"one turned":  func(b *[N]int) { b[1*13+4] = word2 },
		"a neighbour": func(b *[N]int) { neighbour(b) },
	}
	for name, f := range bad {
		b := squares
		f(&b)
		if patternRules(b) == nil {
			t.Errorf("%s: the rules take it", name)
		}
	}
	// Two orbits that are each other's mirror image: the pattern has a mirror.
	var m [N]int
	set4(&m, 0*13+2, letter2)
	set4(&m, 2*13+0, letter2)
	if err := patternRules(m); err == nil || !strings.Contains(err.Error(), "mirror") {
		t.Errorf("a mirrored pattern: %v", err)
	}
}

func set4(b *[N]int, sq, k int) {
	for i := 0; i < 4; i, sq = i+1, turn(sq) {
		b[sq] = k
	}
}

// neighbour puts the kind of a bonus square on the free square next to it, with its turns.
func neighbour(b *[N]int) {
	for sq := 0; sq < N; sq++ {
		if b[sq] != plain && sq%13 < 11 && b[sq+1] == plain && !barredSpot(sq+1) {
			set4(b, sq+1, b[sq])
			return
		}
	}
}

// With CROSSTILES_PATTERNS=n the test prints the draws of seeds 1 to n, one line each: the seed and the 169 kinds
// row by row ("-" when the seed gives none).
func TestPatternDraws(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("CROSSTILES_PATTERNS"))
	if n == 0 {
		t.Skip("CROSSTILES_PATTERNS unset")
	}
	var out strings.Builder
	for seed := 1; seed <= n; seed++ {
		b, ok := makePattern(uint64(seed))
		if !ok {
			fmt.Fprintf(&out, "%d -\n", seed)
			continue
		}
		fmt.Fprintf(&out, "%d ", seed)
		for _, k := range b {
			out.WriteByte(byte('0' + k))
		}
		out.WriteByte('\n')
	}
	fmt.Print(out.String())
}

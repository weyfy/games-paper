package fifteen

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"gamespaper/kit"
)

// A random walk from the solved board is always solvable; one swap of two tiles never is.
func TestSolvableRule(t *testing.T) {
	for size := 3; size <= 5; size++ {
		rnd := kit.Rand(uint64(size), 1)
		g := &state{Size: size}
		for i := 0; i < size*size; i++ {
			g.Tiles = append(g.Tiles, (i+1)%(size*size))
		}
		for k := 0; k < 300; k++ {
			g.slide(rnd.IntN(size * size))
			if !Solvable(size, g.Tiles) {
				t.Fatalf("size %d: a walked board reads unsolvable: %v", size, g.Tiles)
			}
			bad := append([]int{}, g.Tiles...)
			i, j := 0, 1
			if bad[i] == 0 {
				i = 2
			} else if bad[j] == 0 {
				j = 2
			}
			bad[i], bad[j] = bad[j], bad[i]
			if Solvable(size, bad) {
				t.Fatalf("size %d: a swapped board reads solvable: %v", size, bad)
			}
		}
	}
}

func TestDealsAndPlay(t *testing.T) {
	for size := 3; size <= 5; size++ {
		g0, err := newGame(json.RawMessage(fmt.Sprintf(`{"size":%d}`, size)), kit.Rand(9, uint64(size)))
		if err != nil {
			t.Fatal(err)
		}
		g := g0.(*state)
		if !Solvable(size, g.Tiles) || solved(g.Tiles) {
			t.Fatal("bad deal")
		}
		start := append([]int{}, g.Tiles...)
		z := g.gap()
		// A tap at the far end of the gap's row slides the whole row.
		far := (z/size)*size + size - 1
		if far == z {
			far = (z / size) * size
		}
		if err := g.Act(json.RawMessage(fmt.Sprintf(`{"tap":%d}`, far))); err != nil {
			t.Fatal(err)
		}
		if g.gap() != far {
			t.Fatal("the gap did not move to the tap")
		}
		if err := g.Act(json.RawMessage(`{"undo":true}`)); err != nil || fmt.Sprint(g.Tiles) != fmt.Sprint(start) {
			t.Fatal("undo did not restore", err)
		}
	}
	if _, err := newGame(json.RawMessage(`{"size":6}`), kit.Rand(1, 1)); err == nil {
		t.Fatal("size 6 passed")
	}
}

func TestBadTapAndWin(t *testing.T) {
	g := &state{Size: 3, Tiles: []int{1, 2, 3, 4, 5, 6, 7, 0, 8}, History: []int{}}
	if g.Act(json.RawMessage(`{"tap":0}`)) == nil || g.Act(json.RawMessage(`{"tap":7}`)) == nil {
		t.Fatal("a tap off the gap's lines passed")
	}
	if err := g.Act(json.RawMessage(`{"tap":8}`)); err != nil {
		t.Fatal(err)
	}
	if v := g.View().(view); !v.Solved || !strings.HasPrefix(v.Status, "Solved") {
		t.Fatalf("not solved: %+v", v)
	}
	if g.Act(json.RawMessage(`{"tap":5}`)) == nil {
		t.Fatal("a move after the end passed")
	}
}

func TestSaveAndHostileFiles(t *testing.T) {
	g0, _ := newGame(json.RawMessage(`{"size":3}`), kit.Rand(2, 2))
	g := g0.(*state)
	z := g.gap()
	g.Act(json.RawMessage(fmt.Sprintf(`{"tap":%d}`, (z/3)*3+(z%3+1)%3)))
	data, _ := g.Save()
	if _, err := load(data); err != nil {
		t.Fatal(err)
	}
	for k, b := range []string{
		`{"size":3,"tiles":[1,2,3,4,5,6,8,7,0],"moves":0,"history":[]}`, // unsolvable
		`{"size":3,"tiles":[1,2,3,4,5,6,7,8,8],"moves":0,"history":[]}`,
		`{"size":3,"tiles":[1,2,3,4,5,6,7,8],"moves":0,"history":[]}`,
		`{"size":9,"tiles":[1,2,3,4,5,6,7,8,0],"moves":0,"history":[]}`,
		`{"size":3,"tiles":[1,2,3,4,5,6,7,8,0],"moves":0,"history":[0]}`, // 0 is not in line with the gap at 8
		`{"size":3,"tiles":[1,2,3,4,5,6,7,8,0],"moves":-1,"history":[]}`,
	} {
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("hostile file %d loaded", k)
		}
	}
}

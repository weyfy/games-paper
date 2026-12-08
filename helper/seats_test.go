package main

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

// Every game with seats (kit/table) takes a seat's fields from the JSON only, never from a default seat
// (P6's trap, kit/table.Seats). Seats that leave out side and colour must be refused: with the old pre-filled
// defaults they took the default side and colour and the game started. Seats that say everything start, and
// "{}" still gives the defaults. A new game with seats must join the list: the test finds them by their source.
func TestSeatsComeOnlyFromTheOptions(t *testing.T) {
	withSeats := map[string]bool{"snakes": true, "pairs": true, "ludo": true, "yacht": true, "backgammon": true, "market": true,
		"tenthousand": true, "pig": true, "hundred": true, "ship": true, "shutbox": true}
	withSeats["conquest"] = true // Isles, pack G5
	rnd := rand.New(rand.NewPCG(1, 2))
	found := 0
	for _, d := range registry() {
		src, err := os.ReadFile("../games/" + d.ID + "/" + d.ID + ".go")
		if err != nil {
			t.Fatal(err)
		}
		uses := strings.Contains(string(src), "[]table.Player") || strings.Contains(string(src), "dicecore.") // the dice games: dicecore.Setup
		if uses != withSeats[d.ID] {
			t.Errorf("%s: seats %v, but the list says %v; add it to this test", d.ID, uses, withSeats[d.ID])
		}
		if !uses {
			continue
		}
		found++
		if _, err := d.New(json.RawMessage(`{}`), rnd); err != nil {
			t.Errorf("%s: the defaults do not start: %v", d.ID, err)
		}
		if _, err := d.New(json.RawMessage(`{"players":[{},{}]}`), rnd); err == nil {
			t.Errorf("%s: two empty seats started a game: a default seat filled them", d.ID)
		}
		full := `{"players":[{"side":"near","colour":2},{"side":"far","colour":5,"tablet":true,"level":1}]}`
		g, err := d.New(json.RawMessage(full), rnd)
		if err != nil {
			t.Errorf("%s: two full seats: %v", d.ID, err)
			continue
		}
		b, err := g.Save()
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), `"colour":5`) || strings.Count(string(b), `"tablet":true`) < 1 {
			t.Errorf("%s: the seats did not arrive as sent: %.300s", d.ID, b)
		}
	}
	if found != len(withSeats) {
		t.Errorf("%d games with seats found, want %d", found, len(withSeats))
	}
}

package main

import "testing"

// pokerView: a poker table as one tablet sees it, at this seat, in this phase, with this tablet's place state.
func pokerView(seat int, phase, state string) view {
	seats := make([]any, 6)
	for i := range seats {
		seats[i] = map[string]any{"kind": "", "state": ""}
	}
	seats[0] = map[string]any{"kind": "person", "state": ""}
	seats[1] = map[string]any{"kind": "person", "state": ""}
	seats[2] = map[string]any{"kind": "computer", "state": ""}
	seats[seat] = map[string]any{"kind": "person", "state": state}
	return view{"phase": phase, "seat": float64(seat), "seats": seats, "link": map[string]any{"seat": float64(seat), "state": "play"}}
}

// The poker opener ends the game also when it has no chips left: it makes no more moves then, and the joiner
// and the tablet played on to the joiner's limit of 240 moves (a failed race run of TestActorCode).
func TestEnderOpenerOutOfChips(t *testing.T) {
	e := ender{id: "poker", resign: `{"end":true}`, budget: 80}
	if !e.due(pokerView(0, "play", "out"), 5) {
		t.Error("an opener without chips after 5 moves: the end is not due")
	}
	if !e.due(pokerView(0, "show", "out"), 5) {
		t.Error("an opener without chips after a hand: the end is not due")
	}
	for _, c := range []struct {
		seat         int
		phase, state string
		moves        int
	}{{0, "play", "", 79}, {0, "over", "out", 5}, {0, "lobby", "", 5}, {1, "play", "out", 5}, {1, "play", "", 200}} {
		if e.due(pokerView(c.seat, c.phase, c.state), c.moves) {
			t.Errorf("seat %d, %s, %q, %d moves: the end is due", c.seat, c.phase, c.state, c.moves)
		}
	}
	if !e.due(pokerView(0, "play", ""), 80) {
		t.Error("the opener at its budget: the end is not due")
	}
	chess := ender{id: "chess", resign: `{"resign":true}`, budget: 60}
	if chess.due(view{}, 59) || !chess.due(view{}, 60) {
		t.Error("chess: the resign is due only at the budget")
	}
	if none := (ender{id: "fourrow", budget: 80}); none.due(view{}, 500) {
		t.Error("a game without an own end: an end is due")
	}
}

// A refused end is asked again until the room takes it, then never again.
func TestEnderAsksAgain(t *testing.T) {
	e := ender{id: "poker", resign: `{"end":true}`, budget: 80}
	v := pokerView(0, "play", "")
	var sent []string
	answers := []bool{false, false, true}
	send := func(act string) bool {
		sent = append(sent, act)
		return answers[len(sent)-1]
	}
	got := []bool{e.try(v, 80, send), e.try(v, 81, send), e.try(v, 81, send), e.try(v, 82, send)}
	if len(sent) != 3 || got[0] || got[1] || !got[2] || got[3] {
		t.Errorf("sent %q, taken %v: want three tries, the third taken, then none", sent, got)
	}
	if e2 := (ender{id: "poker", resign: `{"end":true}`, budget: 80}); e2.try(v, 79, send) || len(sent) != 3 {
		t.Error("an end before the budget was sent")
	}
}

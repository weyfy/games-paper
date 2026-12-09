package cards

import "testing"

// Two packs: each card at most twice; the whole pack counts both copies.
func TestCheckCopies(t *testing.T) {
	d := Deck24()
	two := append(append([]Card{}, d...), d...)
	if err := CheckCopies(d, 2, true, two[:24], two[24:]); err != nil {
		t.Fatal(err)
	}
	if CheckCopies(d, 2, true, two[:24]) == nil {
		t.Fatal("half the pack passed as whole")
	}
	three := append(append([]Card{}, two...), d[0])
	if CheckCopies(d, 2, false, three) == nil {
		t.Fatal("three copies of a card passed")
	}
	if CheckCopies(d, 2, false, []Card{Of(7, Hearts)}) == nil {
		t.Fatal("a card not in the pack passed")
	}
	if CheckCopies(d, 0, false) == nil {
		t.Fatal("no copies passed")
	}
	if CheckListCopies([]Card{1, 1}, 5, 2) != nil || CheckListCopies([]Card{1, 1, 1}, 5, 2) == nil ||
		CheckListCopies([]Card{1, 2, 3}, 2, 2) == nil || CheckListCopies([]Card{60}, 5, 2) == nil {
		t.Fatal("CheckListCopies wrong")
	}
	if !HasAll([]Card{1, 1, 2}, []Card{1, 1}) || HasAll([]Card{1, 2}, []Card{1, 1}) || Count([]Card{3, 3, 4}, 3) != 2 {
		t.Fatal("HasAll or Count wrong")
	}
	c := Common{Phase: "play", Mode: Tablet, Hand: []Card{1, 1}}
	if c.CheckCommon(3) == nil || c.CheckCommonCopies(3, 2) != nil {
		t.Fatal("copies in a hand: CheckCommon must refuse, CheckCommonCopies allow")
	}
}

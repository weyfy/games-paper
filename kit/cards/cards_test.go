package cards

import (
	"encoding/json"
	"testing"

	"gamespaper/kit"
)

func TestEncodeEveryCard(t *testing.T) {
	seen := map[string]bool{}
	for c := Card(0); c < Size; c++ {
		b, err := json.Marshal(c)
		if err != nil || len(b) != 4 {
			t.Fatalf("%d: %s %v", c, b, err)
		}
		var back Card
		if err := json.Unmarshal(b, &back); err != nil || back != c {
			t.Fatalf("%s: back %d, %v", b, back, err)
		}
		if seen[string(b)] {
			t.Fatalf("%s twice", b)
		}
		seen[string(b)] = true
		if Of(c.Rank(), c.Suit()) != c {
			t.Fatalf("Of(%d) wrong", c)
		}
	}
	if Of(Queen, Hearts).String() != "QH" || Of(10, Clubs).String() != "TC" || Of(Ace, Spades).String() != "AS" {
		t.Fatal("letters wrong")
	}
	if _, err := json.Marshal(Card(52)); err == nil {
		t.Fatal("card 52 encoded")
	}
}

func TestDecodeIsStrict(t *testing.T) {
	for _, bad := range []string{`""`, `"Q"`, `"QHX"`, `"qh"`, `"1H"`, `"QX"`, `12`, `null`, `["QH"]`, "\"Q\\" + "u0048\""} {
		var c Card
		if err := json.Unmarshal([]byte(bad), &c); err == nil {
			t.Errorf("%s decoded as %v", bad, c)
		}
	}
	var hand []Card
	if err := kit.Decode([]byte(`["QH","QH"]`), &hand); err != nil || CheckList(hand, 52) == nil {
		t.Fatal("a card twice passed CheckList")
	}
	if CheckList([]Card{1, 2, 3}, 2) == nil {
		t.Fatal("too many cards passed")
	}
}

func TestDecks(t *testing.T) {
	for _, d := range []struct {
		deck []Card
		n    int
	}{{Deck52(), 52}, {Deck36(), 36}, {Deck32(), 32}, {Deck24(), 24}} {
		if len(d.deck) != d.n || Check(d.deck, true, d.deck) != nil {
			t.Fatalf("deck of %d: %d cards", d.n, len(d.deck))
		}
	}
	if Check(Deck24(), false, []Card{Of(2, Spades)}) == nil {
		t.Fatal("a 2 passed in the deck of 24")
	}
	d := Deck52()
	if Check(d, true, d[:51]) == nil || Check(d, true, d, []Card{d[0]}) == nil {
		t.Fatal("a missing or doubled card passed")
	}
}

func TestShuffleAndDraw(t *testing.T) {
	a, b := Deck52(), Deck52()
	Shuffle(a, Secure())
	Shuffle(b, Secure())
	if Check(Deck52(), true, a) != nil {
		t.Fatal("the shuffle lost a card")
	}
	same := 0
	for i := range a {
		if a[i] == b[i] {
			same++
		}
	}
	if same > 20 {
		t.Fatalf("two secure shuffles share %d places", same)
	}
	stock := append([]Card{}, a...)
	hand := Draw(&stock, 7)
	if len(hand) != 7 || len(stock) != 45 || hand[6] != a[51] {
		t.Fatal("draw takes from the top")
	}
	if len(Draw(&stock, 100)) != 45 || len(stock) != 0 || len(Draw(&stock, 1)) != 0 {
		t.Fatal("draw past the end")
	}
	h := []Card{1, 2, 3}
	if !Remove(&h, 2) || len(h) != 2 || Remove(&h, 2) {
		t.Fatal("remove")
	}
	if RemoveAll(&h, []Card{1, 9}) || len(h) != 2 {
		t.Fatal("RemoveAll changed the hand on a missing card")
	}
}

func TestLeaks(t *testing.T) {
	v, _ := json.Marshal(map[string]any{"hand": []Card{Of(Queen, Hearts)}, "status": "Play on QH or 7S."})
	if l := Leaks(v, []Card{Of(Queen, Hearts), Of(7, Spades)}); len(l) != 1 || l[0] != Of(Queen, Hearts) {
		t.Fatalf("leaks %v", l)
	}
	v, _ = json.Marshal(map[string]any{"status": "They played the seven of spades."})
	if l := Leaks(v, []Card{Of(Queen, Hearts), Of(7, Spades)}); len(l) != 1 || l[0] != Of(7, Spades) {
		t.Fatalf("leaks in words %v", l)
	}
	if Name(Of(10, Clubs)) != "ten of clubs" || RankName(Ace) != "ace" || SuitName(4) != "?" {
		t.Fatal("names")
	}
}

func TestOptions(t *testing.T) {
	m := Match{Mode: Same, Level: 1}
	if m.Check(3, false) == nil || m.Check(3, true) != nil {
		t.Fatal("same mode")
	}
	m = Match{Mode: Tablet, Level: 4}
	if m.Check(3, false) == nil {
		t.Fatal("level 4")
	}
	m = Match{Mode: Linked, Level: 1, Wins: [2]int{-1, 0}}
	if m.Check(3, false) == nil {
		t.Fatal("negative score")
	}
}

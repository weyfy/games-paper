package gofish

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

func mk(t *testing.T, opts string, seed uint64) *state {
	t.Helper()
	g, err := newGame(json.RawMessage(opts), kit.Rand(seed, 1))
	if err != nil {
		t.Fatal(err)
	}
	return g.(*state)
}

func refused(t *testing.T, g *state, seat int, a, want string) {
	t.Helper()
	before, _ := g.Save()
	err := g.ActFor(seat, json.RawMessage(a))
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("seat %d %s: got %v, want an error with %q", seat, a, err, want)
	}
	if after, _ := g.Save(); string(after) != string(before) {
		t.Fatalf("%s changed the game although it was refused", a)
	}
}

func act(t *testing.T, g *state, seat int, a string) {
	t.Helper()
	if err := g.ActFor(seat, json.RawMessage(a)); err != nil {
		t.Fatalf("seat %d %s: %v", seat, a, err)
	}
}

func parse(s string) []cards.Card {
	out := []cards.Card{}
	for _, f := range strings.Fields(s) {
		c, err := cards.Parse(f)
		if err != nil {
			panic(f)
		}
		out = append(out, c)
	}
	return out
}

func viewOf(t *testing.T, g *state, seat int) view {
	t.Helper()
	b, err := json.Marshal(g.ViewFor(seat))
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckView(b); err != nil {
		t.Fatalf("seat %d: the view fails its own check: %v\n%s", seat, err, b)
	}
	var v view
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// set puts a known deal in place: hands, the stock (top last) and the books; seat 0 is to ask.
func set(g *state, h0, h1, stock string, b0, b1 []int) {
	g.Hands = [2][]cards.Card{parse(h0), parse(h1)}
	g.Stock = parse(stock)
	g.Books = [2][]int{append([]int{}, b0...), append([]int{}, b1...)}
	g.Turn, g.First, g.Over, g.Winner, g.Moves = 0, 0, false, -1, 0
	g.Last, g.Fresh = [2]string{}, [2][]cards.Card{{}, {}}
	g.Holds, g.Denied = [2][]int{{}, {}}, [2][]int{{}, {}}
}

// all ranks but the given ones, as books.
func others(but ...int) []int {
	out := []int{}
	for r := 1; r <= 13; r++ {
		keep := true
		for _, b := range but {
			keep = keep && r != b
		}
		if keep {
			out = append(out, r)
		}
	}
	return out
}

// The secrecy test: in linked games played to the end and into the next deal, the encoded view of each seat
// never holds a face of the other hand or of the stock, at any stage: deal, play, end, again.
func TestSecrecy(t *testing.T) {
	dry := 0
	for n := range 40 {
		g := mk(t, `{"mode":"linked","level":1}`, uint64(n))
		steps, deals, ranDry := 0, 0, false
		check := func(stage string) {
			for seat := range 2 {
				b, err := json.Marshal(g.ViewFor(seat))
				if err != nil {
					t.Fatal(err)
				}
				hidden := append(append([]cards.Card{}, g.Stock...), g.Hands[1-seat]...)
				if leak := cards.Leaks(b, hidden); len(leak) > 0 {
					t.Fatalf("game %d, %s, step %d: seat %d sees %v\n%s", n, stage, steps, seat, leak, b)
				}
				if err := CheckView(b); err != nil {
					t.Fatalf("game %d step %d: seat %d view fails its own check: %v\n%s", n, steps, seat, err, b)
				}
			}
		}
		check("deal")
		for deals < 2 {
			if steps++; steps > maxMove {
				t.Fatalf("game %d does not end", n)
			}
			if g.Over {
				check("end")
				deals++
				for seat := range 2 {
					act(t, g, seat, `{"again":true}`)
					check("again")
				}
				continue
			}
			seat := g.Turn
			b, _ := json.Marshal(g.choose(seat, 1+(n+seat)%3))
			if err := g.ActFor(seat, b); err != nil {
				t.Fatalf("game %d: seat %d %s: %v", n, seat, b, err)
			}
			ranDry = ranDry || len(g.Stock) == 0 && !g.Over
			check("play")
		}
		if ranDry {
			dry++
		}
		piles := [][]cards.Card{g.Hands[0], g.Hands[1], g.Stock}
		for s := range 2 {
			for _, r := range g.Books[s] {
				piles = append(piles, cards.Deck(r))
			}
		}
		if err := cards.Check(cards.Deck52(), true, piles...); err != nil {
			t.Fatal(err)
		}
	}
	if dry == 0 {
		t.Fatal("no game played on with an empty stock")
	}
	t.Logf("40 linked games, 2 deals each, both views checked after every move; %d games played on with an empty stock", dry)
}

func TestAsk(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 1)
	set(g, "7S 7H 2C", "7D 9S 9H", "KD 5C 9D", nil, nil)
	refused(t, g, 1, `{"ask":9}`, "wait for your turn")
	refused(t, g, 0, `{"ask":9}`, "a rank you hold")
	refused(t, g, 0, `{"ask":14}`, "a rank you hold")
	refused(t, g, 0, `{"ask":0}`, "unknown action")
	refused(t, g, 0, `{"ask":7,"again":true}`, "unknown action")
	refused(t, g, 0, `{"again":true}`, "not over")
	// A hit: the other hands over every seven, and I ask again.
	act(t, g, 0, `{"ask":7}`)
	v := viewOf(t, g, 0)
	if g.Turn != 0 || len(g.Hands[0]) != 4 || len(g.Hands[1]) != 2 || len(v.Fresh) != 1 || v.Fresh[0] != parse("7D")[0] {
		t.Fatalf("after a hit: turn %d, hands %v, fresh %v", g.Turn, g.Hands, v.Fresh)
	}
	if v.Mine != "asked for sevens and got one" || viewOf(t, g, 1).Theirs != v.Mine || viewOf(t, g, 1).Mine != "gave one" {
		t.Fatalf("said: %q / %q", v.Mine, viewOf(t, g, 1).Mine)
	}
	// A miss: go fish; the fished card is a nine, not a two, so the turn passes.
	act(t, g, 0, `{"ask":2}`)
	if g.Turn != 1 || !cards.Has(g.Hands[0], parse("9D")[0]) || len(g.Stock) != 2 || g.Last[1] != "said go fish" {
		t.Fatalf("after a miss: turn %d, hands %v, last %q", g.Turn, g.Hands, g.Last)
	}
	if len(viewOf(t, g, 1).Fresh) != 0 || len(viewOf(t, g, 0).Fresh) != 1 {
		t.Fatal("the fished card is marked on the wrong screen")
	}

	// Seat 1 holds 9S 9H, asks for nines and gets the 9D seat 0 just fished; the mark goes with the card.
	act(t, g, 1, `{"ask":9}`)
	if len(g.Fresh[0]) != 0 || len(g.Fresh[1]) != 1 {
		t.Fatalf("marks after a card was given: %v", g.Fresh)
	}
	if len(g.Books[1]) != 0 || g.Turn != 1 {
		t.Fatalf("seat 1 holds three nines and asks again: books %v turn %d", g.Books, g.Turn)
	}
	g.Hands[0] = append(g.Hands[0], parse("9C")...)
	g.Holds[0] = []int{9}
	act(t, g, 1, `{"ask":9}`)
	// The book empties seat 1's hand: it draws the next stock card, 5C, and asks on.
	if len(g.Books[1]) != 1 || g.Books[1][0] != 9 || len(g.Hands[1]) != 1 || g.Hands[1][0] != parse("5C")[0] ||
		g.Turn != 1 || !strings.HasSuffix(g.Last[1], "booked the nines") {
		t.Fatalf("a book of nines: books %v hands %v last %q", g.Books, g.Hands, g.Last[1])
	}
	if len(g.Holds[0]) != 0 {
		t.Fatal("a booked rank stays in the memory")
	}
}

// An empty hand on the turn draws from the stock; an ask that misses with an empty stock passes the turn.
func TestEmpty(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 2)
	set(g, "7S", "7H 7D 7C 2S", "KS", nil, nil)
	act(t, g, 0, `{"ask":7}`)
	if len(g.Books[0]) != 1 || g.Turn != 0 || len(g.Hands[0]) != 1 || g.Hands[0][0] != parse("KS")[0] || len(g.Stock) != 0 {
		t.Fatalf("after a book that empties the hand: books %v hands %v stock %v", g.Books, g.Hands, g.Stock)
	}
	if v := viewOf(t, g, 0); len(v.Fresh) != 1 || v.Fresh[0] != parse("KS")[0] {
		t.Fatalf("the drawn card is not marked: %v", v.Fresh)
	}
	h := mk(t, `{"mode":"linked","level":1}`, 3)
	set(h, "5S", "6S", "", nil, nil)
	act(t, h, 0, `{"ask":5}`)
	if h.Turn != 1 || h.Last[0] != "asked for fives; the stock is empty" {
		t.Fatalf("a miss on an empty stock: turn %d, %q", h.Turn, h.Last[0])
	}
}

// The last book ends the game; more books win, and the next deal needs both players in a linked game.
func TestEnd(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 4)
	set(g, "5S 5H 6C", "6S 6H 6D 5D 5C", "", []int{1, 2, 3, 4, 7, 8}, []int{9, 10, 11, 12, 13})
	act(t, g, 0, `{"ask":6}`)
	if len(g.Books[0]) != 7 || g.Turn != 0 || g.Over {
		t.Fatalf("books %v turn %d", g.Books, g.Turn)
	}
	act(t, g, 0, `{"ask":5}`)
	if !g.Over || g.Winner != 0 || g.Wins != [2]int{1, 0} {
		t.Fatalf("the end: over %v winner %d wins %v", g.Over, g.Winner, g.Wins)
	}
	if v := viewOf(t, g, 1); v.Status != "They win, 8 books to 5." || v.Result != "loss" || v.MyTurn {
		t.Fatalf("the end card of seat 1: %q %q", v.Status, v.Result)
	}
	if v := viewOf(t, g, 0); v.Status != "You win, 8 books to 5." || v.Result != "win" {
		t.Fatalf("the end card of seat 0: %q %q", v.Status, v.Result)
	}
	refused(t, g, 0, `{"ask":5}`, "the game is over")
	act(t, g, 0, `{"again":true}`)
	if !g.Over {
		t.Fatal("one player alone starts the next linked deal")
	}
	act(t, g, 1, `{"again":true}`)
	if g.Over || g.Turn != 1 || len(g.Hands[0])+4*len(g.Books[0]) != 7 {
		t.Fatalf("the next deal: over %v turn %d hands %v", g.Over, g.Turn, g.Hands)
	}
	if g.Wins != [2]int{1, 0} {
		t.Fatal("the score is lost on the next deal")
	}
}

func TestHostileSave(t *testing.T) {
	g := mk(t, `{"mode":"tablet","level":3}`, 7)
	act(t, g, 0, fmt(`{"ask":%d}`, g.Hands[0][0].Rank()))
	good, _ := g.Save()
	if _, err := load(good); err != nil {
		t.Fatalf("a good save: %v", err)
	}
	h0 := g.Hands[0][0].String()
	s := string(good)
	bad := map[string]string{
		"twice":    strings.Replace(s, `"hands":[["`+h0+`"`, `"hands":[["`+h0+`","`+h0+`"`, 1),
		"lost":     strings.Replace(s, `"hands":[["`+h0+`",`, `"hands":[[`, 1),
		"unknown":  strings.Replace(s, `{`, `{"x":1,`, 1),
		"level":    strings.Replace(s, `"level":3`, `"level":7`, 1),
		"turn":     strings.Replace(s, `"turn":`, `"turn":2`, 1),
		"winner":   strings.Replace(s, `"winner":-1`, `"winner":0`, 1),
		"over":     strings.Replace(s, `"over":false`, `"over":true`, 1),
		"book":     strings.Replace(s, `"books":[[`, `"books":[[14,`, 1),
		"booked":   strings.Replace(s, `"books":[[`, `"books":[[`+itoa(g.Hands[0][0].Rank())+`,`, 1),
		"holds":    strings.Replace(s, `"holds":[[`, `"holds":[[0,`, 1),
		"denied":   strings.Replace(s, `"denied":[[`, `"denied":[[3,3,`, 1),
		"fresh":    strings.Replace(s, `"fresh":[[`, `"fresh":[["`+g.Stock[0].String()+`",`, 1),
		"card":     strings.Replace(s, `"`+h0+`"`, `"ZZ"`, 1),
		"last":     strings.Replace(s, `"last":["`, `"last":["`+strings.Repeat("a", 400), 1),
		"trailing": s + "{}",
		"empty":    `{}`,
	}
	for name, b := range bad {
		if b == s && name != "trailing" {
			t.Fatalf("%s: the case did not change the save", name)
		}
		if _, err := load([]byte(b)); err == nil {
			t.Errorf("%s: a broken save loads", name)
		}
	}
}

// A view from a room is hostile too: CheckView takes a good one and refuses broken ones.
func TestCheckView(t *testing.T) {
	g := mk(t, `{"mode":"linked","level":1}`, 8)
	set(g, "7S 7H 2C", "7D 9S 9H", "KD 5C 9D", []int{4}, []int{12})
	act(t, g, 0, `{"ask":7}`)
	good, _ := json.Marshal(g.ViewFor(0))
	if err := CheckView(good); err != nil {
		t.Fatalf("a good view: %v", err)
	}
	s := string(good)
	bad := []string{
		strings.Replace(s, `"books":[4]`, `"books":[4,12]`, 1),
		strings.Replace(s, `"books":[4]`, `"books":[7]`, 1),
		strings.Replace(s, `"books":[4]`, `"books":[0]`, 1),
		strings.Replace(s, `"asks":[`, `"asks":[5,`, 1),
		strings.Replace(s, `"fresh":["7D"]`, `"fresh":["5D"]`, 1),
		strings.Replace(s, `"hand":["`, `"hand":["4S","`, 1),
		strings.Replace(s, `"shown":[]`, `"shown":["5D"]`, 1),
		strings.Replace(s, `"theirCount":2`, `"theirCount":40`, 1),
		strings.Replace(s, `"status":"`, `"status":"`+strings.Repeat("a", 400), 1),
		strings.Replace(s, `"mine":"`, `"mine":"`+strings.Repeat("a", 400), 1),
		strings.Replace(s, `{`, `{"extra":1,`, 1),
		s + " x",
		strings.Repeat(" ", 70<<10),
	}
	for i, b := range bad {
		if b == s {
			t.Fatalf("case %d did not change the view", i)
		}
		if CheckView([]byte(b)) == nil {
			t.Errorf("case %d: a broken view passes", i)
		}
	}
}

// The higher levels win more games than level 1, and level 3 is not weaker than level 2. Go fish is mostly
// luck: the margins are small but steady (fixed seeds).
func TestLevels(t *testing.T) {
	const games = 2000
	wins := func(a, b int) int {
		won := 0
		for n := range games {
			g := mk(t, `{"mode":"tablet","level":1}`, uint64(1000+n))
			g.deal(n % 2)
			for steps := 0; !g.Over; steps++ {
				if steps > maxMove {
					t.Fatal("a game does not end")
				}
				lv := a
				if g.Turn == 1 {
					lv = b
				}
				if err := g.do(g.Turn, g.choose(g.Turn, lv)); err != nil {
					t.Fatal(err)
				}
			}
			if g.Winner == 1 {
				won++
			}
		}
		return won
	}
	two, three, top := wins(1, 2), wins(1, 3), wins(2, 3)
	t.Logf("of %d games: level 2 beats level 1 in %d, level 3 beats level 1 in %d, level 3 beats level 2 in %d", games, two, three, top)
	if two < games*54/100 || three < two || top < games/2 {
		t.Error("the levels are not in order")
	}
}

// The tablet asks, one ask per thought, and does not move when the game changed meanwhile.
func TestThink(t *testing.T) {
	old := cards.Pause
	cards.Pause = 0
	defer func() { cards.Pause = old }()
	g := mk(t, `{"mode":"tablet","level":3}`, 9)
	set(g, "8S 4H", "8H 8D 2S 3S 5S", "KD 4D", nil, nil)
	if g.Think() != nil {
		t.Fatal("the tablet thinks on the player's turn")
	}
	act(t, g, 0, `{"ask":8}`) // the player asks for eights: the tablet now knows the player holds them
	if g.Turn != 0 {
		t.Fatal("the player got the eights and asks again")
	}
	act(t, g, 0, `{"ask":4}`) // fishes 4D: a four, asks again
	act(t, g, 0, `{"ask":4}`) // misses, fishes KD
	if g.Turn != 1 {
		t.Fatalf("turn %d", g.Turn)
	}
	job := g.Think()
	if job == nil {
		t.Fatal("the tablet does not think on its turn")
	}
	job(context.Background())()
	if !strings.HasPrefix(g.Last[1], "asked for ") || g.Last[0] != "said go fish" {
		t.Fatalf("the tablet's ask: %q / %q", g.Last[1], g.Last[0])
	}
	// A move that comes after the game changed is dropped.
	g.Turn = 1
	job = g.Think()
	before := g.Last[1]
	g.Moves++
	if apply := job(context.Background()); apply != nil {
		apply()
	}
	if g.Last[1] != before {
		t.Fatal("a stale move applied")
	}
	if mk(t, `{"mode":"linked","level":1}`, 10).Think() != nil {
		t.Fatal("a linked game thinks")
	}
}

func fmt(f string, n int) string { return strings.Replace(f, "%d", itoa(n), 1) }

func itoa(n int) string { return strconv.Itoa(n) }

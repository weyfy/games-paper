package link_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"gamespaper/games/eights"
	"gamespaper/games/gofish"
	"gamespaper/games/rummy"
	"gamespaper/games/sixtysix"
	"gamespaper/games/war"
	"gamespaper/kit"
	"gamespaper/kit/cards"
	"gamespaper/link"
	"gamespaper/room"
)

// The whole path of a linked card game: a real room on the loopback address deals the cards, two tablets'
// helpers play through it with the game's own view check, and each screen gets only its own hand until the end.

func linkRoom(t *testing.T) string {
	t.Helper()
	link.NoPacing(t)
	r := room.New(room.Config{Hold: 100 * time.Millisecond, Games: []kit.Def{eights.Def(), sixtysix.Def(), rummy.Def(), gofish.Def(), war.Def()}})
	ln, err := room.Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := r.Server()
	go srv.Serve(ln)
	t.Cleanup(func() { r.Close(); srv.Close() })
	return ln.Addr().String()
}

func linkStep(r *link.Remote) {
	job := r.Think()
	if job == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if apply := job(ctx); apply != nil {
		apply()
	}
}

// cardView: the parts of a card game's view this test reads.
type cardView struct {
	Phase      string       `json:"phase"`
	MyTurn     bool         `json:"myTurn"`
	Result     string       `json:"result"`
	Hand       []cards.Card `json:"hand"`
	TheirCount int          `json:"theirCount"`
	Shown      []cards.Card `json:"shown"`
	Playable   []int        `json:"playable"`
	CanDraw    bool         `json:"canDraw"`
	Drew       bool         `json:"drew"`
	Fits       []int        `json:"fits"`
}

type linkedView struct {
	cardView
	Link struct {
		State   string `json:"state"`
		Code    string `json:"code"`
		Pending bool   `json:"pending"`
	} `json:"link"`
}

func linkSee(t *testing.T, r *link.Remote) (linkedView, []byte) {
	t.Helper()
	b, err := json.Marshal(r.View())
	if err != nil {
		t.Fatal(err)
	}
	var v linkedView
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v, b
}

func linkUntil(t *testing.T, r *link.Remote, ok func(linkedView) bool) linkedView {
	t.Helper()
	for range 20 {
		if v, _ := linkSee(t, r); ok(v) {
			return v
		}
		linkStep(r)
	}
	v, _ := linkSee(t, r)
	if !ok(v) {
		t.Fatalf("not reached: %+v", v.Link)
	}
	return v
}

// linkedDeal plays one deal of def between two tablets through a room; choose gives a seat's move from its view.
func linkedDeal(t *testing.T, def kit.Def, choose func(linkedView) string) {
	t.Helper()
	set := link.Settings{Address: linkRoom(t)}
	a, err := link.Start(def, json.RawMessage(`{"link":"host","opts":{"mode":"linked"}}`), set)
	if err != nil {
		t.Fatal(err)
	}
	va := linkUntil(t, a, func(v linkedView) bool { return v.Link.State == "waiting" })
	b, err := link.Start(def, json.RawMessage(`{"link":"join","code":"`+va.Link.Code+`"}`), set)
	if err != nil {
		t.Fatal(err)
	}
	rs := []*link.Remote{a, b}
	for _, r := range []*link.Remote{b, a} { // the guest joins first, then the host hears it
		linkUntil(t, r, func(v linkedView) bool { return v.Link.State == "play" && len(v.Hand) > 0 })
	}
	seen := [2][]cards.Card{} // every card each screen ever held in its own hand
	for move := 0; move < 600; move++ {
		var v [2]linkedView
		var raw [2][]byte
		for i, r := range rs {
			if err := r.Act(json.RawMessage(`{"link":"wake"}`)); err != nil {
				t.Fatal(err)
			}
			linkStep(r)
			v[i], raw[i] = linkSee(t, r)
			seen[i] = append(seen[i], v[i].Hand...)
		}
		// Both screens are live at once: the hand on one screen is never on the other.
		for i := range 2 {
			if v[1-i].Phase == "over" {
				continue
			}
			if l := cards.Leaks(raw[1-i], v[i].Hand); len(l) > 0 {
				t.Fatalf("move %d: seat %d's screen shows %v from seat %d's hand", move, 1-i, l, i)
			}
		}
		if v[0].Phase == "over" && v[1].Phase == "over" {
			for i := range 2 {
				if v[i].TheirCount != len(v[i].Shown) {
					t.Fatalf("seat %d at the end: %d cards counted, %d shown", i, v[i].TheirCount, len(v[i].Shown))
				}
			}
			if v[0].Result == v[1].Result && v[0].Result != "draw" {
				t.Fatalf("results %q and %q", v[0].Result, v[1].Result)
			}
			if move < 3 || len(seen[0]) < 7 || len(seen[1]) < 7 {
				t.Fatalf("over too soon: move %d", move)
			}
			t.Logf("over after %d rounds: %s and %s; seat 0 shows %d of seat 1's cards", move, v[0].Result, v[1].Result, len(v[0].Shown))
			return
		}
		for i, r := range rs {
			if !v[i].MyTurn || v[i].Link.Pending {
				continue
			}
			a := choose(v[i])
			if err := r.Act(json.RawMessage(a)); err != nil {
				t.Fatalf("%s: %v", a, err)
			}
			for k := 0; k < 5; k++ {
				if w, _ := linkSee(t, r); !w.Link.Pending {
					break
				}
				linkStep(r)
			}
		}
	}
	t.Fatal("the deal did not end")
}

func TestEightsLinkedThroughRoom(t *testing.T) {
	linkedDeal(t, eights.Def(), func(v linkedView) string {
		switch {
		case len(v.Playable) > 0:
			c := v.Hand[v.Playable[0]]
			if c.Rank() == 8 {
				return `{"play":"` + c.String() + `","suit":2}`
			}
			return `{"play":"` + c.String() + `"}`
		case v.CanDraw:
			return `{"draw":true}`
		}
		return `{"pass":true}`
	})
}

func TestSixtySixLinkedThroughRoom(t *testing.T) {
	linkedDeal(t, sixtysix.Def(), func(v linkedView) string {
		return `{"play":"` + v.Hand[v.Playable[len(v.Playable)-1]].String() + `"}`
	})
}

// A view that fails the game's check never reaches the screen: the tablet ends the game and shows no card.
func TestEightsBadViewIsRefused(t *testing.T) {
	set := link.Settings{Address: linkRoom(t)}
	d := eights.Def()
	d.CheckView = func(json.RawMessage) error { return errors.New("refused") }
	a, err := link.Start(d, json.RawMessage(`{"link":"host","opts":{"mode":"linked"}}`), set)
	if err != nil {
		t.Fatal(err)
	}
	for range 3 {
		linkStep(a) // hello, open, the first look at the table: refused
	}
	v, raw := linkSee(t, a)
	if v.Link.State != "ended" || len(v.Hand) != 0 || bytes.Contains(raw, []byte(`"hand"`)) {
		t.Fatalf("a refused view reached the screen: %s", raw)
	}
}

// Rummy: draw from the stock, lay a set of three or a card that fits a meld, else discard the highest card.
func TestRummyLinkedThroughRoom(t *testing.T) {
	linkedDeal(t, rummy.Def(), func(v linkedView) string {
		if !v.Drew {
			return `{"draw":true}`
		}
		for i, to := range v.Fits {
			if to >= 0 {
				return `{"lay":"` + v.Hand[i].String() + `","to":` + strconv.Itoa(to) + `}`
			}
		}
		for _, c := range v.Hand {
			var set []string
			for _, o := range v.Hand {
				if o.Rank() == c.Rank() && len(set) < 3 {
					set = append(set, `"`+o.String()+`"`)
				}
			}
			if len(set) == 3 {
				return `{"meld":[` + strings.Join(set, ",") + `]}`
			}
		}
		pick := v.Hand[0] // this player never takes a discard, so any card may go
		for _, c := range v.Hand {
			if min(c.Rank(), 10) > min(pick.Rank(), 10) {
				pick = c
			}
		}
		return `{"discard":"` + pick.String() + `"}`
	})
}

// Go fish: ask for the rank of the first card in the hand.
func TestGofishLinkedThroughRoom(t *testing.T) {
	linkedDeal(t, gofish.Def(), func(v linkedView) string {
		return `{"ask":` + strconv.Itoa(v.Hand[0].Rank()) + `}`
	})
}

// War with a hand of three: each seat lays one card of its hand face down, then both turn and the room fights the
// battle. Each screen holds its own hand and the faces turned up in the last battle, never the other hand or the
// other seat's face-down card; both screens agree on the piles, the taken cards and those faces.
func TestWarLinkedThroughRoom(t *testing.T) {
	type warView struct {
		linkedView
		MyPile    int          `json:"myPile"`
		TheirPile int          `json:"theirPile"`
		MyWon     int          `json:"myWon"`
		TheirWon  int          `json:"theirWon"`
		IChose    int          `json:"iChose"`
		TheyChose bool         `json:"theyChose"`
		MyUp      []cards.Card `json:"myUp"`
		TheirUp   []cards.Card `json:"theirUp"`
	}
	see := func(r *link.Remote) (warView, []byte) {
		_, b := linkSee(t, r)
		var v warView
		if err := json.Unmarshal(b, &v); err != nil {
			t.Fatal(err)
		}
		return v, b
	}
	set := link.Settings{Address: linkRoom(t)}
	a, err := link.Start(war.Def(), json.RawMessage(`{"link":"host","opts":{"mode":"linked"}}`), set)
	if err != nil {
		t.Fatal(err)
	}
	va := linkUntil(t, a, func(v linkedView) bool { return v.Link.State == "waiting" })
	b, err := link.Start(war.Def(), json.RawMessage(`{"link":"join","code":"`+va.Link.Code+`"}`), set)
	if err != nil {
		t.Fatal(err)
	}
	rs := []*link.Remote{a, b}
	for _, r := range []*link.Remote{b, a} {
		linkUntil(t, r, func(v linkedView) bool { return v.Link.State == "play" && v.TheirCount == 3 && len(v.Hand) == 3 })
	}
	for round := 0; round < 400; round++ {
		var v [2]warView
		var raw [2][]byte
		for i, r := range rs {
			if err := r.Act(json.RawMessage(`{"link":"wake"}`)); err != nil {
				t.Fatal(err)
			}
			linkStep(r)
			v[i], raw[i] = see(r)
		}
		for i := range 2 {
			open := append(append(append([]cards.Card{}, v[i].Hand...), v[i].MyUp...), v[i].TheirUp...)
			hidden := []cards.Card{}
			for _, c := range cards.Deck52() {
				if !cards.Has(open, c) {
					hidden = append(hidden, c)
				}
			}
			if l := cards.Leaks(raw[i], hidden); len(l) > 0 {
				t.Fatalf("round %d: seat %d's screen shows %v, neither its hand nor turned up", round, i, l)
			}
			if len(v[i].Hand) > 3 || v[i].TheirCount > 3 {
				t.Fatalf("round %d: seat %d holds %d cards, the other %d", round, i, len(v[i].Hand), v[i].TheirCount)
			}
		}
		if !v[0].Link.Pending && !v[1].Link.Pending && v[0].IChose < 0 && v[1].IChose < 0 &&
			(v[0].MyPile != v[1].TheirPile || v[0].MyWon != v[1].TheirWon || v[0].TheirWon != v[1].MyWon ||
				len(v[0].MyUp) != len(v[1].TheirUp) || v[0].TheirCount != len(v[1].Hand)) {
			t.Fatalf("round %d: the screens disagree: piles %d/%d, taken %d/%d, faces %v/%v",
				round, v[0].MyPile, v[1].TheirPile, v[0].MyWon, v[1].TheirWon, v[0].MyUp, v[1].TheirUp)
		}
		if v[0].Phase == "over" && v[1].Phase == "over" {
			if v[0].Result == v[1].Result && v[0].Result != "draw" || round < 2 {
				t.Fatalf("round %d: results %q and %q", round, v[0].Result, v[1].Result)
			}
			t.Logf("over after %d rounds: %s and %s, %d cards taken to %d", round, v[0].Result, v[1].Result, v[0].MyWon, v[1].MyWon)
			return
		}
		for i, r := range rs {
			if !v[i].MyTurn || v[i].Link.Pending || v[i].IChose >= 0 || len(v[i].Hand) == 0 {
				continue
			}
			if err := r.Act(json.RawMessage(`{"turn":true,"card":` + strconv.Itoa(round%len(v[i].Hand)) + `}`)); err != nil {
				t.Fatalf("turn: %v", err)
			}
			for k := 0; k < 5; k++ {
				if w, _ := linkSee(t, r); !w.Link.Pending {
					break
				}
				linkStep(r)
			}
		}
	}
	t.Fatal("the game did not end")
}

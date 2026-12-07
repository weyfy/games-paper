package poker_test

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gamespaper/games/poker"
	"gamespaper/kit"
	"gamespaper/kit/cards"
	"gamespaper/link"
	"gamespaper/room"
)

// The browser JSON: a real room deals linked games of people and computer players; every reply of
// /api/view and /api/act, as a browser gets it, passes the game's view check and names no card of
// another seat that the rules keep hidden.

type client struct {
	t      *testing.T
	r      *room.Room
	remote string
	token  string
	seat   int
	n      int
	log    *[]seen
}

func (c *client) do(method, path, body string) (int, []byte) {
	c.t.Helper()
	q := httptest.NewRequest(method, "http://poker-room.lan"+path, strings.NewReader(body))
	q.RemoteAddr = c.remote
	if method == http.MethodPost {
		q.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		q.Header.Set("Authorization", "Bearer "+c.token)
	}
	w := httptest.NewRecorder()
	c.r.ServeHTTP(w, q)
	b, _ := io.ReadAll(w.Result().Body)
	return w.Code, b
}

type seatJSON struct {
	Kind  string       `json:"kind"`
	State string       `json:"state"`
	Cards []cards.Card `json:"cards"`
	Hand  string       `json:"hand"`
	Ready bool         `json:"ready"`
}

type viewJSON struct {
	Phase    string     `json:"phase"`
	Seat     int        `json:"seat"`
	Seats    []seatJSON `json:"seats"`
	Hand     int        `json:"hand"`
	MyTurn   bool       `json:"myTurn"`
	CanCheck bool       `json:"canCheck"`
	CanCall  bool       `json:"canCall"`
	CanFold  bool       `json:"canFold"`
	Raises   []struct {
		Kind string `json:"kind"`
	} `json:"raises"`
}

type seen struct {
	seat int
	body []byte
	v    viewJSON
}

// look reads one reply: the room's state, the game's view check, the seat it is for.
func (c *client) look(code int, b []byte) (link.State, viewJSON) {
	c.t.Helper()
	if code != 200 {
		c.t.Fatalf("seat %d: status %d %s", c.seat, code, b)
	}
	var st link.State
	if err := json.Unmarshal(b, &st); err != nil {
		c.t.Fatal(err)
	}
	if err := poker.Def().CheckView(st.View); err != nil {
		c.t.Fatalf("seat %d: the view check fails: %v\n%s", c.seat, err, st.View)
	}
	var v viewJSON
	if err := json.Unmarshal(st.View, &v); err != nil {
		c.t.Fatal(err)
	}
	if v.Seat != c.seat || st.Seat != c.seat {
		c.t.Fatalf("seat %d got the view of seat %d", c.seat, v.Seat)
	}
	if strings.Contains(string(b), `"deck"`) {
		c.t.Fatalf("a reply names the deck: %s", b)
	}
	*c.log = append(*c.log, seen{c.seat, append([]byte{}, b...), v})
	return st, v
}

func (c *client) act(a string) {
	c.t.Helper()
	c.n++
	code, b := c.do(http.MethodPost, "/api/act", fmt.Sprintf(`{"n":%d,"act":%s}`, c.n, a))
	if code == http.StatusUnprocessableEntity {
		return // the table moved on between the look and the act (a seat away, a computer move)
	}
	c.look(code, b)
}

func move(v viewJSON, rnd *rand.Rand) string {
	r := rnd.IntN(100)
	switch {
	case r < 12 && v.CanFold:
		return `{"fold":true}`
	case r < 35 && len(v.Raises) > 0:
		return `{"raise":"` + v.Raises[rnd.IntN(len(v.Raises))].Kind + `"}`
	case v.CanCheck:
		return `{"check":true}`
	case v.CanCall:
		return `{"call":true}`
	}
	return `{"fold":true}`
}

func TestBrowserRepliesKeepSecrets(t *testing.T) {
	old := cards.Pause
	cards.Pause = 0
	t.Cleanup(func() { cards.Pause = old })
	rnd := rand.New(rand.NewPCG(31, 32))
	games := 12
	if testing.Short() {
		games = 3
	}
	hands, shows := 0, 0
	for k := 0; k < games; k++ {
		r := room.New(room.Config{Games: []kit.Def{poker.Def()}, Rules: map[string]string{"poker": poker.Rules},
			Hold: 20 * time.Millisecond, PerAddr: 16})
		var log []seen
		opener := &client{t: t, r: r, remote: fmt.Sprintf("[fd00::7%d]:1", k%10), log: &log}
		code, b := opener.do(http.MethodPost, "/api/new", `{"game":"poker","opts":{"mode":"linked","name":"Opener"}}`)
		if code != 200 {
			t.Fatalf("new: %d %s", code, b)
		}
		tk, err := link.ParseTicket(b)
		if err != nil || tk.Code == "" {
			t.Fatalf("ticket %s: %v", b, err)
		}
		opener.token = tk.Token
		people := []*client{opener}
		for i := 0; i < 1+k%5; i++ {
			c := &client{t: t, r: r, remote: fmt.Sprintf("[fd00::8%d]:1", i), log: &log}
			code, b := c.do(http.MethodPost, "/api/join", `{"code":"`+tk.Code+`"}`)
			if code != 200 {
				t.Fatalf("join: %d %s", code, b)
			}
			jt, _ := link.ParseTicket(b)
			c.token, c.seat = jt.Token, jt.Seat
			c.act(fmt.Sprintf(`{"sit":"Guest %d"}`, i+1))
			people = append(people, c)
		}
		bots := max(0, 6-len(people)-k%2)
		if len(people) == 1 {
			bots = max(bots, 1)
		}
		opener.act(fmt.Sprintf(`{"deal":{"bots":%d,"level":%d}}`, bots, 1+k%3))
		over := false
		for step := 0; step < 4000 && !over; step++ {
			acted := false
			for _, c := range people {
				_, v := c.look(c.do(http.MethodGet, "/api/view?since=0", ""))
				switch {
				case v.Phase == "over":
					over = true
				case v.Phase == "show" && !v.Seats[c.seat].Ready:
					c.act(`{"next":true}`)
					acted = true
				case v.MyTurn:
					c.act(move(v, rnd))
					acted = true
				}
			}
			if !acted && !over {
				// A computer player's turn: wait for the change with one held request.
				st, _ := opener.look(opener.do(http.MethodGet, "/api/view?since=0", ""))
				opener.look(opener.do(http.MethodGet, fmt.Sprintf("/api/view?since=%d", st.Seq), ""))
			}
		}
		if !over {
			t.Fatal("the linked game did not end")
		}
		h, s := checkSeen(t, log)
		hands, shows = hands+h, shows+s
		r.Close()
	}
	t.Logf("%d hands; %d with another seat's cards shown to a browser", hands, shows)
	if hands == 0 || shows == 0 {
		t.Fatal("no hand was played")
	}
}

// checkSeen compares every reply with the own cards each person saw for that hand: before the showdown no
// reply names another seat's cards; a folded hand is never named; a shown hand is the true one.
func checkSeen(t *testing.T, log []seen) (hands, shows int) {
	t.Helper()
	own := map[[2]int][]cards.Card{} // hand, seat -> the cards that seat saw as its own
	for _, s := range log {
		if c := s.v.Seats[s.seat].Cards; len(c) == 2 {
			key := [2]int{s.v.Hand, s.seat}
			if o, ok := own[key]; ok && (o[0] != c[0] || o[1] != c[1]) {
				t.Fatalf("seat %d saw two different hands in hand %d", s.seat, s.v.Hand)
			}
			own[key] = c
		}
	}
	shown := map[int]bool{}
	for _, s := range log {
		for j, sj := range s.v.Seats {
			if j == s.seat {
				continue
			}
			theirs := own[[2]int{s.v.Hand, j}]
			if len(theirs) == 0 {
				continue // a computer player: CheckView holds its cards to the showdown
			}
			named := cards.Leaks(s.body, theirs)
			switch {
			case len(named) == 0:
			case s.v.Phase == "play" || s.v.Phase == "lobby":
				t.Fatalf("seat %d sees seat %d's cards in play: %s", s.seat, j, s.body)
			case sj.State == "folded":
				t.Fatalf("seat %d sees the folded hand of seat %d: %s", s.seat, j, s.body)
			case len(sj.Cards) != 2 || sj.Cards[0] != theirs[0] || sj.Cards[1] != theirs[1]:
				t.Fatalf("seat %d sees seat %d's cards outside the shown hand: %s", s.seat, j, s.body)
			}
		}
		for j, sj := range s.v.Seats {
			if j != s.seat && len(sj.Cards) == 2 && s.v.Phase == "show" {
				shown[s.v.Hand] = true // a showdown with another seat's cards turned
			}
		}
		if s.v.Hand > hands {
			hands = s.v.Hand
		}
	}
	return hands, len(shown)
}

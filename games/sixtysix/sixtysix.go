// Package sixtysix is Sixty-six for two, the trick game with 24 cards (ace, ten, king, queen, jack, nine).
// Each player holds six cards; the card under the stock shows trumps. While the stock is open, any card may
// follow. When the stock is gone or closed, a player must follow suit and win the trick if possible, else
// trump if possible. Tricks score card points (ace 11, ten 10, king 4, queen 3, jack 2, nine 0); a king and
// queen of one suit, shown when leading, score 20, in trumps 40. The first to 66 wins the deal: 1 game point,
// 2 if the other has under 33, 3 if the other has no trick. The first to 7 game points wins the match.
//
// This tablet claims 66 at once for the player who reaches it, so no one can forget to claim.
// Against the tablet (three levels), or linked: the game room deals and gives each tablet only its own hand.
package sixtysix

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"strconv"
	"unicode/utf8"

	"gamespaper/kit"
	"gamespaper/kit/cards"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "sixtysix", Title: "Sixty-six",
		Blurb: "Tricks and trumps to 66. Against the tablet or two tablets.",
		New:   newGame, Load: load, CheckView: CheckView,
		Ways: []string{kit.WayTablet, kit.WayTablets}}
}

// Outcome tells the room whether the match is over and who won it (kit.Ender). A deal is not a round of the
// evening: at a table of two tablets the deals of a match stay on one table (Again deals the next one there), so
// the game points add up to 7; only the end of the match makes the table's round over.
func (g *state) Outcome() (bool, int) {
	if !g.Over || (g.Wins[0] < goal && g.Wins[1] < goal) {
		return false, -1
	}
	return true, kit.Lead(g.Wins[0], g.Wins[1])
}

const (
	levels  = 3
	handOf  = 6
	target  = 66 // card points that win a deal
	goal    = 7  // game points that win the match
	lastBon = 10 // the last trick, when the stock ran out without closing
	maxMove = 1000
)

type state struct {
	cards.Match
	Hands   [2][]cards.Card `json:"hands"`
	Stock   []cards.Card    `json:"stock"`   // face down; the last card is the top
	TrumpC  cards.Card      `json:"trumpC"`  // the card turned under the stock
	TrumpUp bool            `json:"trumpUp"` // that card is still there, face up (not drawn, not closed)
	Trump   int             `json:"trump"`
	Closed  int             `json:"closed"` // -1: open; else the seat that closed the stock
	Dealer  int             `json:"dealer"`
	Turn    int             `json:"turn"`
	Lead    int             `json:"lead"`    // who leads the trick on the table
	Table   []cards.Card    `json:"table"`   // the led card, while the trick is open
	Taken   [2][]cards.Card `json:"taken"`   // cards each seat won in tricks
	Points  [2]int          `json:"points"`  // card points and counted marriages
	Waiting [2]int          `json:"waiting"` // marriage points that count once the seat wins a trick
	Tricks  [2]int          `json:"tricks"`
	LastT   []cards.Card    `json:"lastT"` // the last finished trick: the led card, then the answer
	LastW   int             `json:"lastW"` // who won it
	Over    bool            `json:"over"`
	Winner  int             `json:"winner"`
	Game    int             `json:"game"` // game points the winner made this deal
	Why     string          `json:"why"`  // how the deal ended, in words
	Last    [2]string       `json:"last"`
	rnd     *rand.Rand
}

type options struct {
	cards.Options
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o := options{cards.Defaults()}
	if err := kit.Decode(raw, &o); err != nil {
		return nil, err
	}
	g := &state{Match: cards.Match{Mode: o.Mode, Level: o.Level}}
	if err := g.Check(levels, false); err != nil {
		return nil, err
	}
	g.rnd = g.Rand(rnd)
	g.deal(1)
	return g, nil
}

// deal shuffles and deals: six each, the next card turned for trumps; the other player leads.
func (g *state) deal(dealer int) {
	d := cards.Deck24()
	cards.Shuffle(d, g.rnd)
	g.Stock = d
	g.Hands = [2][]cards.Card{cards.Draw(&g.Stock, handOf), cards.Draw(&g.Stock, handOf)}
	g.TrumpC = cards.Draw(&g.Stock, 1)[0]
	g.TrumpUp, g.Trump, g.Closed = true, g.TrumpC.Suit(), -1
	g.Dealer, g.Lead, g.Turn = dealer, 1-dealer, 1-dealer
	g.Table, g.LastT, g.LastW = []cards.Card{}, []cards.Card{}, -1
	g.Taken = [2][]cards.Card{{}, {}}
	g.Points, g.Waiting, g.Tricks = [2]int{}, [2]int{}, [2]int{}
	g.Over, g.Winner, g.Game, g.Why, g.Moves = false, -1, 0, "", 0
	g.Last = [2]string{}
}

func load(data []byte) (kit.Game, error) {
	g := &state{}
	if err := kit.Decode(data, g); err != nil {
		return nil, err
	}
	if err := g.Check(levels, false); err != nil {
		return nil, err
	}
	// The turned trump card lies apart while it is up, or under a closed stock; once drawn it is in a hand.
	trump := []cards.Card{}
	if g.TrumpUp || g.Closed >= 0 {
		trump = []cards.Card{g.TrumpC}
	} else if !g.TrumpC.Valid() {
		return nil, kit.Errorf("bad save")
	}
	if err := cards.Check(cards.Deck24(), true, g.Hands[0], g.Hands[1], g.Stock, trump, g.Table, g.Taken[0], g.Taken[1]); err != nil {
		return nil, err
	}
	bad := g.Trump != g.TrumpC.Suit() || g.Closed < -1 || g.Closed > 1 || g.Dealer < 0 || g.Dealer > 1 ||
		g.Turn < 0 || g.Turn > 1 || g.Lead < 0 || g.Lead > 1 || len(g.Table) > 1 || len(g.Hands[0]) > handOf ||
		len(g.Hands[1]) > handOf || g.Winner < -1 || g.Winner > 1 || g.Game < 0 || g.Game > 3 ||
		g.LastW < -1 || g.LastW > 1 || (len(g.LastT) != 0 && len(g.LastT) != 2) ||
		len(g.Why) > cards.MaxText || len(g.Last[0]) > cards.MaxText || len(g.Last[1]) > cards.MaxText ||
		!utf8.ValidString(g.Why+g.Last[0]+g.Last[1])
	for s := range 2 {
		bad = bad || g.Points[s] < 0 || g.Points[s] > 300 || g.Waiting[s] < 0 || g.Waiting[s] > 300 ||
			g.Tricks[s] < 0 || g.Tricks[s] > 12
	}
	if !g.TrumpUp && len(g.Stock) > 0 && g.Closed < 0 {
		bad = true // the trump card is the last to go
	}
	if len(g.LastT) == 2 && (!g.LastT[0].Valid() || !g.LastT[1].Valid()) {
		bad = true
	}
	if bad || !g.Over && (g.Winner >= 0 || len(g.Hands[g.Turn]) == 0) {
		return nil, kit.Errorf("bad save")
	}
	g.rnd = cards.Reseed()
	return g, nil
}

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

// value of a card in points; it also orders the ranks: nine, jack, queen, king, ten, ace.
func value(c cards.Card) int {
	switch c.Rank() {
	case cards.Ace:
		return 11
	case 10:
		return 10
	case cards.King:
		return 4
	case cards.Queen:
		return 3
	case cards.Jack:
		return 2
	}
	return 0
}

// strict: the stock is closed or drawn out; the follower must follow, head, or trump.
func (g *state) strict() bool { return g.Closed >= 0 || (len(g.Stock) == 0 && !g.TrumpUp) }

// beats tells whether b, played on the led card a, wins the trick.
func (g *state) beats(a, b cards.Card) bool {
	if a.Suit() == b.Suit() {
		return value(b) > value(a)
	}
	return b.Suit() == g.Trump
}

// legal lists the cards seat may play now.
func (g *state) legal(seat int) []cards.Card {
	hand := g.Hands[seat]
	if len(g.Table) == 0 || !g.strict() {
		return append([]cards.Card{}, hand...)
	}
	led := g.Table[0]
	var follow, head, trumps []cards.Card
	for _, c := range hand {
		switch {
		case c.Suit() == led.Suit():
			follow = append(follow, c)
			if value(c) > value(led) {
				head = append(head, c)
			}
		case c.Suit() == g.Trump:
			trumps = append(trumps, c)
		}
	}
	switch {
	case len(head) > 0:
		return head
	case len(follow) > 0:
		return follow
	case len(trumps) > 0:
		return trumps
	}
	return append([]cards.Card{}, hand...)
}

// marriage tells whether c, led now by seat, may open a marriage: a king or queen with its partner in hand.
func (g *state) marriage(seat int, c cards.Card) bool {
	if len(g.Table) != 0 || (c.Rank() != cards.King && c.Rank() != cards.Queen) {
		return false
	}
	partner := cards.Of(cards.King+cards.Queen-c.Rank(), c.Suit())
	return cards.Has(g.Hands[seat], c) && cards.Has(g.Hands[seat], partner)
}

func (g *state) marriageWorth(suit int) int {
	if suit == g.Trump {
		return 40
	}
	return 20
}

// nine is the trump nine, which may take the turned trump card.
func (g *state) nine() cards.Card { return cards.Of(9, g.Trump) }

func (g *state) canExchange(seat int) bool {
	return g.Turn == seat && len(g.Table) == 0 && g.TrumpUp && g.Closed < 0 && len(g.Stock) >= 2 &&
		g.Tricks[seat] > 0 && cards.Has(g.Hands[seat], g.nine())
}

func (g *state) canClose(seat int) bool {
	return g.Turn == seat && len(g.Table) == 0 && g.TrumpUp && g.Closed < 0 && len(g.Stock) >= 2
}

type action struct {
	Play     *cards.Card `json:"play"`
	Marry    bool        `json:"marry"` // with a king or queen led: show the marriage
	Exchange bool        `json:"exchange"`
	Close    bool        `json:"close"`
	Again    bool        `json:"again"`
}

func (g *state) Act(raw json.RawMessage) error { return g.ActFor(0, raw) }

func (g *state) ActFor(seat int, raw json.RawMessage) error {
	if err := g.Seat(seat); err != nil {
		return err
	}
	var a action
	if err := kit.Decode(raw, &a); err != nil {
		return kit.Errorf("unknown action")
	}
	if !cards.One(a.Play != nil, a.Exchange, a.Close, a.Again) || (a.Marry && a.Play == nil) {
		return kit.Errorf("unknown action")
	}
	return g.do(seat, a)
}

func (g *state) do(seat int, a action) error {
	if a.Again {
		if !g.Over {
			return kit.Errorf("the deal is not over")
		}
		if g.WantAgain(seat) {
			if g.Wins[0] >= goal || g.Wins[1] >= goal {
				g.Wins = [2]int{} // a new match
			}
			g.deal(1 - g.Dealer)
		}
		return nil
	}
	if g.Over {
		return kit.Errorf("the deal is over")
	}
	if g.Turn != seat {
		return kit.Errorf("wait for your turn")
	}
	if g.Moves >= maxMove {
		return kit.Errorf("this deal is too long")
	}
	switch {
	case a.Exchange:
		if !g.canExchange(seat) {
			return kit.Errorf("you can not take the trump card now")
		}
		nine := g.nine()
		cards.Remove(&g.Hands[seat], nine)
		g.Hands[seat] = append(g.Hands[seat], g.TrumpC)
		g.TrumpC = nine
		g.Last[seat] = "took the trump card for the nine of trumps"
	case a.Close:
		if !g.canClose(seat) {
			return kit.Errorf("you can not close the stock now")
		}
		g.Closed, g.TrumpUp = seat, false
		g.Last[seat] = "closed the stock"
	default:
		if err := g.play(seat, *a.Play, a.Marry); err != nil {
			return err
		}
	}
	g.Moves++
	return nil
}

func (g *state) play(seat int, c cards.Card, marry bool) error {
	if !cards.Has(g.Hands[seat], c) {
		return kit.Errorf("that card is not in your hand")
	}
	if !cards.Has(g.legal(seat), c) {
		led := g.Table[0]
		if cards.CountSuit(g.Hands[seat], led.Suit()) > 0 {
			return kit.Errorf("follow %s, and beat the card if you can", cards.SuitName(led.Suit()))
		}
		return kit.Errorf("you have no %s: play a trump", cards.SuitName(led.Suit()))
	}
	if marry && !g.marriage(seat, c) {
		return kit.Errorf("a marriage needs the king and queen of one suit, shown when you lead")
	}
	cards.Remove(&g.Hands[seat], c)
	if len(g.Table) == 0 { // a lead
		g.Table = []cards.Card{c}
		g.Lead, g.Turn = seat, 1-seat
		g.Last[seat] = "led the " + cards.Name(c)
		if marry {
			pts := g.marriageWorth(c.Suit())
			g.Last[seat] += " and showed the marriage in " + cards.SuitName(c.Suit()) + " (" + strconv.Itoa(pts) + ")"
			if g.Tricks[seat] > 0 {
				g.Points[seat] += pts
				if g.Points[seat] >= target {
					g.end(seat, "reached 66 with the marriage")
				}
			} else {
				g.Waiting[seat] += pts
			}
		}
		return nil
	}
	led := g.Table[0]
	win := g.Lead
	if g.beats(led, c) {
		win = seat
	}
	g.Last[seat] = "played the " + cards.Name(c)
	g.Table = []cards.Card{}
	g.LastT, g.LastW = []cards.Card{led, c}, win
	g.Taken[win] = append(g.Taken[win], led, c)
	g.Points[win] += value(led) + value(c) + g.Waiting[win]
	g.Waiting[win] = 0
	g.Tricks[win]++
	if g.Points[win] >= target {
		g.end(win, "reached 66")
		return nil
	}
	// Both draw, the winner first; the trump card goes last.
	if g.Closed < 0 {
		for _, s := range []int{win, 1 - win} {
			switch {
			case len(g.Stock) > 0:
				g.Hands[s] = append(g.Hands[s], cards.Draw(&g.Stock, 1)...)
			case g.TrumpUp:
				g.Hands[s] = append(g.Hands[s], g.TrumpC)
				g.TrumpUp = false
			}
		}
	}
	if len(g.Hands[0]) == 0 && len(g.Hands[1]) == 0 {
		switch {
		case g.Closed >= 0:
			g.end(1-g.Closed, "the stock was closed, and the closer did not reach 66")
		default:
			g.Points[win] += lastBon
			g.end(win, "won the last trick")
		}
		return nil
	}
	g.Lead, g.Turn = win, win
	return nil
}

// end closes the deal with a winner and scores game points.
func (g *state) end(win int, why string) {
	lose := 1 - win
	pts := 1
	switch {
	case g.Closed == lose && g.Points[win] < target:
		pts = 2 // the closer failed
	case g.Tricks[lose] == 0:
		pts = 3
	case g.Points[lose] < 33:
		pts = 2
	}
	g.Over, g.Winner, g.Game, g.Why = true, win, pts, why
	g.Wins[win] = min(g.Wins[win]+pts, cards.MaxWins)
}

// Think: the tablet's move, in a game against the tablet.
func (g *state) Think() func(ctx context.Context) func() {
	if g.Mode != cards.Tablet || g.Over || g.Turn != 1 {
		return nil
	}
	a := g.choose(1, g.Level)
	return cards.TabletMove(&g.Match, func() { g.do(1, a) })
}

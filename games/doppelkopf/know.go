package doppelkopf

import "gamespaper/kit/cards"

// Who belongs to which party, as far as a place may know it. The public facts: a solo, a wedding's holder and
// its clarifying trick, poverty's two players, an announcement (it names the party), a queen of clubs played,
// a trump lead not followed by a player who played no queen of clubs (it holds none). From these: two players
// known as Re make the other two Kontra; three known as Kontra make the fourth Re; a player who played both
// queens of clubs plays alone. A place adds its own party from its own hand, and when it holds one queen of
// clubs it knows that Re has two players. Nothing hidden goes in: not the other hands, not a silent wedding.

const unknown = -1

// known: each place's party, 0 Re, 1 Kontra, -1 unknown, as place viewer knows it (-1: the table).
func (g *state) known(viewer int) [places]int {
	k := [places]int{unknown, unknown, unknown, unknown}
	all := func() {
		for p := range places {
			k[p] = g.party(p)
		}
	}
	switch g.Type {
	case "":
		return k
	case typeSolo:
		all()
		return k
	case typePoverty:
		if g.Taker >= 0 {
			all()
		} else {
			k[g.Poor] = 0
		}
		return k
	case typeWedding:
		if g.Clar > 0 {
			all()
		} else {
			k[g.Holder] = 0
		}
		return k
	}
	// The normal game (or, unknown to the others, the silent wedding).
	var queens [places]int
	var void [places]bool
	look := func(lead int, cs []cards.Card) {
		for j, c := range cs {
			p := (lead + j) % places
			if c == queenClubs {
				queens[p]++
			}
			if j > 0 && isTrump(g.Kind, cs[0]) && !isTrump(g.Kind, c) {
				void[p] = true
			}
		}
	}
	for _, t := range g.Tricks {
		look(t.Lead, t.Cards)
	}
	look(g.Leader, g.Trick)
	two := false // Re is known to have two players
	for p := range places {
		switch {
		case queens[p] == copies:
			for q := range places {
				k[q] = 1
			}
			k[p] = 0
			return k
		case queens[p] > 0:
			k[p] = 0
		case g.Says[p] > 0:
			k[p] = g.party(p)
		case void[p]:
			k[p] = 1
		}
	}
	if viewer >= 0 {
		switch g.clubQueens(viewer) {
		case copies:
			for q := range places {
				k[q] = 1
			}
			k[viewer] = 0
			return k
		case 1:
			k[viewer], two = 0, true
		default:
			k[viewer] = 1
		}
	}
	for {
		re, ko := 0, 0
		for p := range places {
			switch k[p] {
			case 0:
				re++
			case 1:
				ko++
			}
		}
		set := func(x int) {
			for p := range places {
				if k[p] == unknown {
					k[p] = x
				}
			}
		}
		switch {
		case re+ko == places:
			return k
		case re >= 2:
			set(1)
		case ko == 3:
			set(0)
		case two && re == 1 && ko == 2:
			set(0)
		default:
			return k
		}
	}
}

// know: all a place may know when the tablet plays it: its own hand and what the table saw.
type know struct {
	me       int
	set      settings
	step     string
	hand     []cards.Card
	dealer   int
	res      [places]int
	ask      string // the question to me in the naming step
	canPass  bool
	typ      string
	kind     string
	solo     int
	holder   int
	clar     int
	poor     int
	taker    int
	party    [places]int
	two      bool // Re has two players (known to me)
	ann      [2]int
	late     [2]bool
	says     [places]int
	tricks   []trick
	trick    []cards.Card
	leader   int
	sizes    [places]int
	fixed    [places][]cards.Card // cards I know to be in another hand
	noTrump  [places]bool         // a hand I know holds no trump beyond its fixed cards
	gave     []cards.Card         // poverty: the cards I laid down
	duty     bool                 // my compulsory solo is still to play
	canWed   bool
	canPoor  bool
	sayLevel int // the next announcement I may make now, 0 none
	sayLate  bool
}

// knowFor builds place p's knowledge. It reads p's hand and the open table only.
func (g *state) knowFor(p int) know {
	k := know{me: p, set: g.Set, step: g.Step, hand: append([]cards.Card{}, g.Hands[p]...), dealer: g.Dealer,
		res: g.Res, typ: g.Type, kind: g.Kind, solo: g.Solo, holder: g.Holder, clar: g.Clar, poor: g.Poor,
		taker: g.Taker, ann: g.Ann, late: g.Late, says: g.Says, leader: g.Leader,
		tricks: append([]trick{}, g.Tricks...), trick: append([]cards.Card{}, g.Trick...),
		duty: g.Set.Duty && !g.Done[p]}
	k.party = g.known(p)
	k.two = g.Type == typeNormal && g.clubQueens(p) == 1 || g.Type == typeWedding && g.Clar > 0 && g.Partner >= 0 ||
		g.Type == typePoverty && g.Taker >= 0
	for q := range places {
		k.sizes[q] = len(g.Hands[q])
	}
	if g.Step == stepName && g.turn() == p {
		k.ask, k.canPass = g.Qs[g.Asked].Ask, g.canPass()
		k.canWed, k.canPoor = g.canWed(p), g.canPoor(p)
	}
	if g.Step == stepHealth && g.turn() == p {
		k.canWed, k.canPoor = g.canWed(p), g.canPoor(p)
	}
	if g.Type == typeWedding && g.Holder != p {
		k.fixed[g.Holder] = unplayed(g, g.Holder, []cards.Card{queenClubs, queenClubs})
	}
	if g.Type == typePoverty && g.Taker >= 0 && g.Step == stepPlay {
		switch p {
		case g.Taker:
			k.fixed[g.Poor] = unplayed(g, g.Poor, g.Back)
			k.noTrump[g.Poor] = true
		case g.Poor:
			k.fixed[g.Taker] = unplayed(g, g.Taker, minus(g.Gave, g.Back))
		}
	}
	if p == g.Poor {
		k.gave = append([]cards.Card{}, g.Gave...)
	}
	if g.Step == stepPlay {
		for j := 1; j <= 5; j++ { // the next level I may say now
			if late, err := g.sayCheck(p, j); err == nil {
				k.sayLevel, k.sayLate = j, late
				break
			}
		}
	}
	return k
}

// minus: the cards of a without one copy for each card of b.
func minus(a, b []cards.Card) []cards.Card {
	out := append([]cards.Card{}, a...)
	for _, c := range b {
		cards.Remove(&out, c)
	}
	return out
}

// unplayed: of the cards cs known to have gone to place q, those q still holds for sure: each card less the
// copies q has played since.
func unplayed(g *state, q int, cs []cards.Card) []cards.Card {
	played := []cards.Card{}
	for _, t := range g.Tricks {
		played = append(played, t.Cards[(q-t.Lead+places)%places])
	}
	if j := (q - g.Leader + places) % places; j < len(g.Trick) {
		played = append(played, g.Trick[j])
	}
	return minus(cs, played)
}

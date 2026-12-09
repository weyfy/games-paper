package canasta

// know: what the tablet's seat may know at its turn. Its own hand; both sides' melds and red threes; the
// pile's top, its size and whether it is frozen; the sizes of the stock and of the other hand; the scores.
// Pile holds the cards in the pile: each was seen face up when it was laid (or turned up at the start), so a
// player may remember them. Only the highest level reads it (decide drops it below); no level reads the
// other hand or the stock, which no one has seen.
type know struct {
	Step      string `json:"step"`
	S         spot   `json:"s"`
	Theirs    []meld `json:"theirs"`
	TheirHand int    `json:"theirHand"`
	TheirNeed int    `json:"theirNeed"`
	Stock     int    `json:"stock"`
	Red       [2]int `json:"red"`
	Pile      []card `json:"pile"`
	Score     [2]int `json:"score"` // mine, theirs, before this hand
	Goal      int    `json:"goal"`
	Down      bool   `json:"down"` // my side had melded when this turn began
	MustTake  bool   `json:"mustTake"`
}

// knowFor: what seat p may know now. It copies, so the tablet can try plays on it.
func (g *state) knowFor(p int) know {
	o := 1 - p
	s := g.spot(p)
	s.Hand = append([]card{}, s.Hand...)
	s.Melds = copyMelds(s.Melds)
	sc := g.score()
	return know{Step: g.Step, S: s, Theirs: copyMelds(g.Melds[o]), TheirHand: len(g.Hands[o]), TheirNeed: need(sc[o]),
		Stock: len(g.Stock), Red: [2]int{len(g.Red[p]), len(g.Red[o])}, Pile: append([]card{}, g.Pile...),
		Score: [2]int{sc[p], sc[o]}, Goal: g.Goal, Down: g.Down[p], MustTake: g.Step == stepDraw && g.mustTake(p)}
}

// theirDown: the other side has melded.
func (k *know) theirDown() bool { return len(k.Theirs) > 0 }

// counts: the hand's cards by kind.
func (k *know) counts() [kJoker + 1]int {
	var n [kJoker + 1]int
	for _, c := range k.S.Hand {
		n[c.kind()]++
	}
	return n
}

// seen: the cards of kind k the seat has seen and knows are out of play for the other side: in its hand, on
// both tables, and (at the highest level) in the pile.
func (k *know) seen(kind int) int {
	n := countKind(k.S.Hand, kind) + countKind(meldCards(k.S.Melds), kind) + countKind(meldCards(k.Theirs), kind)
	return n + countKind(k.Pile, kind)
}

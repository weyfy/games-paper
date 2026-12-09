package mystery

// The nineteen cards. A card is its number 0..18; the kinds lie in a row: who, then where, then in what.
const (
	nWho   = 5
	nWhere = 6
	nWhat  = 8
	nCards = nWho + nWhere + nWhat
	kinds  = 3
)

// firsts: the first card of each kind; the last entry closes the row.
var firsts = [kinds + 1]int{0, nWho, nWho + nWhere, nCards}

var names = [nCards]string{
	"Cook", "Mate", "Stoker", "Deckhand", "Radio operator",
	"Bridge", "Galley", "Engine room", "Cargo hold", "Cabin", "Lifeboat",
	"Kettle", "Bucket", "Boot", "Barrel", "Life ring", "Toolbox", "Net", "Sack",
}

// kindNames: the three kinds as the page says them.
var kindNames = [kinds]string{"who", "where", "in what"}

func kindOf(c int) int {
	switch {
	case c < firsts[1]:
		return 0
	case c < firsts[2]:
		return 1
	}
	return 2
}

func validCard(c int) bool { return c >= 0 && c < nCards }

// triples: the number of possible answers, one card of each kind.
const triples = nWho * nWhere * nWhat

// tripleIndex numbers an answer 0..239; tripleOf turns it back.
func tripleIndex(t [3]int) int {
	return (t[0]*nWhere+(t[1]-firsts[1]))*nWhat + (t[2] - firsts[2])
}

func tripleOf(i int) [3]int {
	return [3]int{i / (nWhere * nWhat), firsts[1] + (i/nWhat)%nWhere, firsts[2] + i%nWhat}
}

// handSize: the cards each seat holds; open: the cards that lie open for all. 16 cards are dealt.
func handSize(places int) int { return (nCards - kinds) / places }

func openCount(places int) int { return nCards - kinds - places*handSize(places) }

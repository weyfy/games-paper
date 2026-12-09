package delta

import _ "embed"

// Rules is the text of rules.md, for the room's browser page.
//
//go:embed rules.md
var Rules string

// Numbers is the rule table: every number of the game, in one place. The table test (rules_test.go) reads it,
// and the balance tests tuned it with games of the tablet seat against itself.
type Numbers struct {
	Rows      []int // tiles in each row, from the river mouth up the river
	OpenRows  int   // rows face up at the start; the rows above lie face down
	Rounds    int   // seasons of a whole game (three years)
	Short     int   // seasons of the short game (two years)
	Every     int   // a flood comes in every fourth season: winter
	FloodSize int   // tiles the water covers at a flood
	Warn      int   // seasons before a flood that its mark shows

	StartGoods   [4]int // goods of each player at the start: reed, clay, fish, salt
	StartShells  int
	SecondShells int // more shells for the seat that does not start the first round
	Help         int // shells for the player behind on points at the start of each season from the second

	HutCost   [4]int
	HallCost  [4]int
	BoatCost  [4]int
	FeastCost [4]int

	HutPoints   int
	HallPoints  int // a hall in place of its hut, so a hall adds HallPoints-HutPoints
	FeastPoints int
	ShellPoint  int // shells for one point at the end

	HutPay   int // goods a hut takes in a season its tile pays
	HallPay  int
	BoatFish int // fish each boat beside covered water takes in every season
	FindPay  int // goods of its kind for the boat that opens a face-down tile

	MaxHuts   int // huts and halls of one player
	MaxBoats  int
	MaxFeasts int // feasts in one turn

	PriceMin   int
	PriceMax   int
	PriceStart int
	Spread     int // a good costs its price plus this; a sale pays its price
	Steps      int // market steps (a sale or a buy) in one turn

	Offers   int // offers one player may make in one turn
	OfferMax int // goods on one side of an offer

	OpenOrders int // guild orders that lie open
}

// R is the rule table as built.
var R = Numbers{
	Rows: []int{8, 7, 6, 3}, OpenRows: 2, Rounds: 12, Short: 8, Every: 4, FloodSize: 3, Warn: 1,
	StartGoods: [4]int{1, 1, 1, 1}, StartShells: 3, SecondShells: 3, Help: 3,
	HutCost: [4]int{1, 1, 1, 0}, HallCost: [4]int{0, 2, 0, 2}, BoatCost: [4]int{2, 0, 0, 0}, FeastCost: [4]int{1, 1, 1, 1},
	HutPoints: 1, HallPoints: 2, FeastPoints: 2, ShellPoint: 5,
	HutPay: 2, HallPay: 3, BoatFish: 1, FindPay: 1,
	MaxHuts: 9, MaxBoats: 6, MaxFeasts: 1,
	PriceMin: 1, PriceMax: 5, PriceStart: 2, Spread: 2, Steps: 3,
	Offers: 2, OfferMax: 4,
	OpenOrders: 3,
}

// order is a guild order: the goods it asks for and its points.
type order struct {
	Name   string
	Need   [4]int
	Points int
}

// orders is the stack of guild orders, before the shuffle. Each name is the guild's own; each name is unique.
var orders = []order{
	{"Net menders", [4]int{1, 0, 2, 0}, 2},
	{"Brick kiln", [4]int{1, 2, 0, 0}, 2},
	{"Salt pans", [4]int{0, 0, 1, 2}, 2},
	{"Basket weavers", [4]int{2, 1, 0, 0}, 2},
	{"Smoke shed", [4]int{0, 0, 2, 1}, 2},
	{"Pot makers", [4]int{0, 2, 0, 1}, 2},
	{"Boat yard", [4]int{2, 1, 1, 0}, 3},
	{"Fish stalls", [4]int{0, 1, 2, 1}, 3},
	{"River wall", [4]int{1, 2, 0, 1}, 3},
	{"Pickle cellar", [4]int{1, 0, 1, 2}, 3},
	{"Roof menders", [4]int{3, 1, 0, 0}, 3},
	{"River fair", [4]int{1, 1, 1, 1}, 3},
	{"Beacon tower", [4]int{1, 2, 0, 2}, 4},
	{"Long hall", [4]int{2, 2, 1, 0}, 4},
	{"Salt road", [4]int{0, 0, 2, 3}, 4},
	{"Spring market", [4]int{1, 1, 2, 1}, 4},
}

// Goods and seasons, in the order of every [4]int.
var (
	goodNames   = [4]string{"reed", "clay", "fish", "salt"}
	seasonNames = [4]string{"spring", "summer", "autumn", "winter"}
)

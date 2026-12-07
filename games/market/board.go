package market

// The harbour: 28 places on a round ring. The numbers here are the balance the simulation test chose
// (balance_test.go); docs/market.md explains the rules.

// Places is the number of places on the ring; Goods the number of trade goods (sets of three quays).
const (
	Places = 28
	Goods  = 6
	Steps  = 3 // stall, warehouse, trading house
)

// Kinds of place.
const (
	office = "office" // the harbour office: the start; landing there pays the pilot fee
	quay   = "quay"   // a quay of one trade good
	light  = "light"  // a lighthouse
	pier   = "pier"   // a ferry pier: the ferry takes you to the other pier
	sea    = "sea"    // open water: the next sea event
)

// Money.
const (
	startCoins = 1000
	laterBonus = 20 // each later seat starts with this much more than the seat before: moving first is worth it
	seasonPay  = 150
	pilotFee   = 50
	bidSteps   = 3 // +10, +50, +100
	maxCoins   = 1_000_000
	roundsPer  = 4   // rounds in one season
	longCap    = 60  // the long game ends after this many seasons at most
	lightRent1 = 30  // rent of a lighthouse when the owner holds one
	lightRent2 = 80  // rent of a lighthouse when the owner holds both
	lightPrice = 160 // price of a lighthouse
)

// Bids raise the high bid by one of these.
var bidStep = [bidSteps]int{10, 50, 100}

// Seasons of each game length; long is 0 (until one seat is left, at most longCap).
var lengths = map[string]int{"short": 6, "normal": 12, "long": 0}

// A trade good: its name, the price of each of its quays, the build price per quay and step, and the rent
// of one quay: alone, then with stall, warehouse and trading house. A whole set without buildings pays twice
// the alone rent.
type good struct {
	Name  string
	Price int
	Build int
	Rent  [Steps + 1]int
}

var goods = [Goods]good{
	{"Fish", 60, 40, [4]int{4, 30, 90, 220}},
	{"Salt", 80, 50, [4]int{6, 40, 120, 280}},
	{"Wool", 100, 60, [4]int{8, 50, 150, 350}},
	{"Timber", 130, 80, [4]int{10, 65, 190, 440}},
	{"Wine", 160, 100, [4]int{13, 80, 230, 520}},
	{"Spice", 200, 120, [4]int{16, 100, 290, 640}},
}

// The ring. Good is -1 for a place that is not a quay.
type place struct {
	Kind string
	Good int
	Name string
}

var ring = [Places]place{
	{office, -1, "Harbour office"},
	{quay, 0, "Fish quay 1"},
	{quay, 0, "Fish quay 2"},
	{sea, -1, "Open water"},
	{quay, 0, "Fish quay 3"},
	{quay, 1, "Salt quay 1"},
	{quay, 1, "Salt quay 2"},
	{pier, -1, "West pier"},
	{quay, 1, "Salt quay 3"},
	{sea, -1, "Open water"},
	{quay, 2, "Wool quay 1"},
	{quay, 2, "Wool quay 2"},
	{light, -1, "North light"},
	{quay, 2, "Wool quay 3"},
	{quay, 3, "Timber quay 1"},
	{quay, 3, "Timber quay 2"},
	{sea, -1, "Open water"},
	{quay, 3, "Timber quay 3"},
	{quay, 4, "Wine quay 1"},
	{quay, 4, "Wine quay 2"},
	{light, -1, "South light"},
	{pier, -1, "East pier"},
	{quay, 4, "Wine quay 3"},
	{sea, -1, "Open water"},
	{quay, 5, "Spice quay 1"},
	{quay, 5, "Spice quay 2"},
	{quay, 5, "Spice quay 3"},
	{sea, -1, "Open water"},
}

// The two piers and the two lights.
var (
	piers  = [2]int{7, 21}
	lights = [2]int{12, 20}
)

// setOf[g] lists the three quays of good g.
var setOf [Goods][3]int

func init() {
	n := [Goods]int{}
	for i, p := range ring {
		if p.Kind == quay {
			setOf[p.Good][n[p.Good]] = i
			n[p.Good]++
		}
	}
}

// forSale tells whether a place can be owned.
func forSale(i int) bool { return ring[i].Kind == quay || ring[i].Kind == light }

// price is what a plot costs.
func price(i int) int {
	if ring[i].Kind == light {
		return lightPrice
	}
	if ring[i].Kind == quay {
		return goods[ring[i].Good].Price
	}
	return 0
}

// loanOf is what a loan on a plot pays; repayOf what it takes to pay it back (a tenth more, rounded up).
func loanOf(i int) int  { return price(i) / 2 }
func repayOf(i int) int { return (loanOf(i)*11 + 9) / 10 }

// The sea deck: what each event does. Texts are short and our own. A positive amount is paid to the seat
// that drew it.
type event struct {
	Name string
	Text string
	Do   string // what kind of effect, see (g *state).event
	N    int
}

var events = []event{
	{"Good catch", "The nets are full. Collect 60.", "coins", 60},
	{"Storm in the night", "Repair the roofs: pay 15 for each building step you own.", "perStep", -15},
	{"Harbour festival", "Every other seat pays you 20.", "fromEach", 20},
	{"Customs check", "Pay a tenth of your coins.", "tenth", 0},
	{"Fair wind", "Sail on three places.", "move", 3},
	{"Head wind", "Drift back two places.", "move", -2},
	{"Herring shoal", "Every fish quay pays its owner 20.", "good", 0},
	{"Salt pans dry well", "Every salt quay pays its owner 20.", "good", 1},
	{"Shearing time", "Every wool quay pays its owner 20.", "good", 2},
	{"Timber raft", "Every timber quay pays its owner 20.", "good", 3},
	{"Grape harvest", "Every wine quay pays its owner 20.", "good", 4},
	{"Spice ship docks", "Every spice quay pays its owner 20.", "good", 5},
	{"Fog bank", "Nothing moves today.", "none", 0},
	{"Lost net", "Pay 30 for a new net.", "coins", -30},
	{"Rescue at sea", "The harbour thanks you. Collect 50.", "coins", 50},
	{"Hired pilots", "Pay each other seat 10.", "fromEach", -10},
	{"Spring tide", "Sail on to the next ferry pier and cross.", "pier", 0},
	{"Keeper's call", "Sail on to the next lighthouse.", "light", 0},
	{"Ice in the harbour", "Pay 10 for each plot you own.", "perPlot", -10},
	{"Merchant's bonus", "Collect 25 for each whole set you own.", "perSet", 25},
	{"Old debt paid", "A captain pays an old debt. Collect 40.", "coins", 40},
	{"Salvage", "You find cargo from a wreck. Collect 30.", "coins", 30},
	{"Gale warning", "Sail back to the harbour office.", "office", 0},
	{"Market day", "Every seat in play collects 25.", "all", 25},
	{"Leaky roof", "Pay 25 for each warehouse or trading house step.", "perBig", -25},
	{"Quay tax", "Pay one twentieth of the price of your plots.", "quayTax", 0},
	{"Calm sea", "A quiet day on the water. Collect 10.", "coins", 10},
	{"Night watch", "The seat with the most coins pays you 20.", "richest", 20},
}

// Season names, from the first season on.
var seasonNames = [4]string{"spring", "summer", "autumn", "winter"}

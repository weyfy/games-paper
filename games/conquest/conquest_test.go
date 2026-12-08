package conquest

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"gamespaper/kit"
	"gamespaper/kit/table"
)

func idx(t *testing.T, name string) int {
	t.Helper()
	for i, r := range Regions {
		if r.Name == name {
			return i
		}
	}
	t.Fatalf("no region %s", name)
	return -1
}

func mustNew(t *testing.T, o any) *state {
	t.Helper()
	raw, _ := json.Marshal(o)
	g, err := newGame(raw, kit.Rand(3, 4))
	if err != nil {
		t.Fatalf("new game %s: %v", raw, err)
	}
	return g.(*state)
}

// position: n people at one tablet; seat 0 holds the isle Fern (4 armies each) and the last region of each other
// isle, seat 2 Reed, seat 3 Flint, seat 1 the rest (1 army each). Round 3, seat 0 in its attack phase.
func position(t *testing.T, n int, dice string) *state {
	t.Helper()
	g := mustNew(t, options{Mode: modeHere, Players: table.Defaults(n), Dice: dice, Length: "normal"})
	for i := range N {
		g.Owner[i], g.Armies[i] = 1, 1
	}
	for _, is := range Isles {
		g.Owner[is.Regions[len(is.Regions)-1]] = 0
	}
	for s, k := range map[int]int{0: 0, 2: 4, 3: 5} {
		if s >= n {
			continue
		}
		for _, r := range Isles[k].Regions {
			g.Owner[r], g.Armies[r] = s, 4
		}
	}
	g.Round = 3
	g.beginTurn(0)
	g.Phase, g.Left = phAttack, 0
	return g
}

func act(t *testing.T, g *state, a string) {
	t.Helper()
	if err := g.Act(json.RawMessage(a)); err != nil {
		t.Fatalf("%s: %v", a, err)
	}
	if err := CheckView(mustJSON(g.View())); err != nil {
		t.Fatalf("after %s: the view fails its check: %v", a, err)
	}
}

func mustJSON(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func TestNewGame(t *testing.T) {
	g := mustNew(t, map[string]any{})
	if g.Mode != modeHere || g.Dice != table.DiceReal || g.Length != "normal" || len(g.Ps) != 2 || !g.Ps[1].Tablet ||
		g.Ps[1].Level != 2 || g.Phase != phPlace || g.Turn != 0 || g.Round != 1 {
		t.Fatalf("defaults: %+v", g)
	}
	if g.Left != g.Gain[0] || g.Gain[3] != 0 {
		t.Errorf("seat 0 gets %v, %d to place; the first seat has no first-round armies", g.Gain, g.Left)
	}
	if l := mustNew(t, map[string]any{"mode": "linked"}); len(l.Ps) != 2 || l.Ps[0].Tablet || l.Ps[1].Tablet || l.Seats() != 2 {
		t.Errorf("linked default: %+v", l.Ps)
	}
	for n := 2; n <= 4; n++ {
		g := mustNew(t, options{Mode: modeHere, Players: table.Defaults(n), Dice: "tablet", Length: "short"})
		held := make([]int, n)
		for i := range N {
			held[g.Owner[i]]++
			if g.Armies[i] != startArmies {
				t.Fatalf("region %d starts with %d armies", i, g.Armies[i])
			}
		}
		for s := 1; s < n; s++ {
			if held[s] < held[s-1] || held[s]-held[0] > 1 {
				t.Errorf("%d seats: the deal %v is not even, with the odd regions to later seats", n, held)
			}
		}
	}
	tablet := table.Player{Side: "far", Colour: 1, Tablet: true, Level: 1}
	person := table.Player{Side: "far", Colour: 1}
	for name, o := range map[string]any{
		"one player":      map[string]any{"players": table.Defaults(1)},
		"five players":    map[string]any{"players": append(table.Defaults(4), table.Player{Side: "near", Colour: 5})},
		"bad length":      map[string]any{"length": "long"},
		"bad dice":        map[string]any{"dice": "loaded"},
		"bad mode":        map[string]any{"mode": "room"},
		"unknown field":   map[string]any{"cheat": true},
		"level 4":         map[string]any{"players": []table.Player{{Side: "near"}, {Side: "far", Colour: 1, Tablet: true, Level: 4}}},
		"same colour":     map[string]any{"players": []table.Player{{Side: "near"}, {Side: "far"}}},
		"linked tablet":   map[string]any{"mode": "linked", "players": []table.Player{{Side: "near"}, tablet}},
		"linked 3 people": map[string]any{"mode": "linked", "players": []table.Player{{Side: "near"}, person, {Side: "left", Colour: 2}}},
	} {
		raw, _ := json.Marshal(o)
		if _, err := newGame(raw, kit.Rand(1, 1)); err == nil {
			t.Errorf("%s: a new game with %s", name, raw)
		}
	}
	if _, err := newGame(json.RawMessage(`{"mode":"linked","players":[{"side":"near","colour":0},{"side":"far","colour":1},{"side":"left","colour":2,"tablet":true,"level":3}]}`), kit.Rand(1, 1)); err != nil {
		t.Errorf("linked with a tablet seat: %v", err)
	}
}

// New armies: by regions, the harbours of whole isles, the rally, and the first round.
func TestIncome(t *testing.T) {
	g := position(t, 2, "real")
	// Seat 0: 12 regions (6), Fern whole, 22-12=10 behind: rally 3.
	if got := g.income(0); got[0] != 6 || got[1] != Isles[0].Harbours || got[2] != 3 || got[3] != 0 {
		t.Errorf("seat 0 gets %v; want 6, %d, 3, 0", got, Isles[0].Harbours)
	}
	// Seat 1: 22 regions (11), no whole isle, no rally.
	if got := g.income(1); got[0] != 11 || got[1] != 0 || got[2] != 0 || got[3] != 0 {
		t.Errorf("seat 1 gets %v; want 11, 0, 0, 0", got)
	}
	// The rally is at most 4; at least 3 armies come for the regions.
	for _, r := range Isles[0].Regions[1:] {
		g.Owner[r] = 1
	}
	for _, is := range Isles[1:] {
		g.Owner[is.Regions[len(is.Regions)-1]] = 1
	}
	if got := g.income(0); got[0] != 3 || got[2] != maxRally {
		t.Errorf("seat 0 with 1 region gets %v; want 3 and a rally of %d", got, maxRally)
	}
	g.Round = 1
	if got := g.income(1); got[3] != 3 {
		t.Errorf("seat 1 in the first round gets %d more; want 3", got[3])
	}
	g4 := position(t, 4, "real")
	g4.Round = 1
	if got := g4.income(3); got[3] != 9 {
		t.Errorf("seat 3 in the first round gets %d more; want 9", got[3])
	}
}

// A whole turn of people with real dice: place, a battle with typed throws, one move, the next seat.
func TestTurn(t *testing.T) {
	g := position(t, 2, "real")
	g.beginTurn(0)
	oak, brook, cliff, heath := idx(t, "Oak"), idx(t, "Brook"), idx(t, "Cliff"), idx(t, "Heath")
	left := g.Left
	act(t, g, `{"place":{"at":`+itoa(cliff)+`,"n":1}}`)
	if g.Armies[cliff] != 5 || g.Left != left-1 || g.Phase != phPlace || g.Placed[cliff] != 1 {
		t.Fatalf("after placing 1: %d armies, %d left, %s", g.Armies[cliff], g.Left, g.Phase)
	}
	act(t, g, `{"place":{"at":`+itoa(cliff)+`,"n":`+itoa(left-1)+`}}`)
	if g.Phase != phAttack || g.Armies[cliff] != 4+left {
		t.Fatalf("after placing all: %s, %d armies", g.Phase, g.Armies[cliff])
	}
	// Heath holds 1 army: 3 dice against 1 die. The attacker types 1,2,3 (one hit): the region falls.
	act(t, g, `{"attack":{"from":`+itoa(cliff)+`,"to":`+itoa(heath)+`,"dice":3}}`)
	if g.Fight == nil || g.Fight.D != 1 || g.due() != 0 {
		t.Fatalf("the battle waits for the attack throw: %+v", g.Fight)
	}
	act(t, g, `{"throw":[1,2,4]}`)
	if g.due() != 1 {
		t.Fatalf("the battle waits for the defence throw of seat 1, not %d", g.due())
	}
	act(t, g, `{"throw":[6]}`)
	if g.Owner[heath] != 0 || g.Armies[heath] != 3 || g.Armies[cliff] != 4+left-3 || !g.Last.Taken || g.Last.AttLoss != 0 {
		t.Fatalf("Heath: owner %d, %d armies; Cliff %d; last %+v", g.Owner[heath], g.Armies[heath], g.Armies[cliff], g.Last)
	}
	if !strings.Contains(g.Log[len(g.Log)-1], "took Heath") {
		t.Errorf("log: %q", g.Log[len(g.Log)-1])
	}
	// The one move, along own land, ends the turn.
	act(t, g, `{"move":{"from":`+itoa(oak)+`,"to":`+itoa(brook)+`,"n":3}}`)
	if g.Armies[oak] != 1 || g.Armies[brook] != 7 || g.Turn != 1 || g.Phase != phPlace || g.Round != 3 {
		t.Fatalf("after the move: Oak %d, Brook %d, turn %d, %s, round %d", g.Armies[oak], g.Armies[brook], g.Turn, g.Phase, g.Round)
	}
	// Seat 1 places on Shaw, attacks Elm over the sea lane with real dice and does not take it, then ends: round
	// 4 begins with seat 0.
	shaw, elm := idx(t, "Shaw"), idx(t, "Elm")
	act(t, g, `{"place":{"at":`+itoa(shaw)+`,"n":`+itoa(g.Left)+`}}`)
	sa := g.Armies[shaw]
	act(t, g, `{"attack":{"from":`+itoa(shaw)+`,"to":`+itoa(elm)+`,"dice":2}}`)
	act(t, g, `{"throw":[4,1]}`)
	act(t, g, `{"throw":[5,6]}`)
	if g.Armies[elm] != 3 || g.Armies[shaw] != sa-2 || g.Owner[elm] != 0 || g.Last.Taken {
		t.Fatalf("one hit against two: Elm %d, Shaw %d (was %d)", g.Armies[elm], g.Armies[shaw], sa)
	}
	act(t, g, `{"end":true}`)
	if g.Turn != 0 || g.Round != 4 || g.Phase != phPlace {
		t.Fatalf("after seat 1 ends: turn %d, round %d", g.Turn, g.Round)
	}
}

func itoa(n int) string { return strings.TrimSpace(string(mustJSON(n))) }

// Steps the rules refuse change nothing.
func TestIllegalSteps(t *testing.T) {
	cliff, heath, oak, brook, ford := "", "", "", "", ""
	g := position(t, 2, "real")
	cliff, heath, oak, brook, ford = itoa(idx(t, "Cliff")), itoa(idx(t, "Heath")), itoa(idx(t, "Oak")), itoa(idx(t, "Brook")), itoa(idx(t, "Ford"))
	pike := itoa(idx(t, "Pike"))
	ness := itoa(idx(t, "Ness"))
	inAttack := []string{
		`{"place":{"at":` + cliff + `,"n":1}}`,                          // placing is over
		`{"attack":{"from":` + ford + `,"to":` + cliff + `,"dice":1}}`,  // from another player's region
		`{"attack":{"from":` + oak + `,"to":` + heath + `,"dice":1}}`,   // not a neighbour
		`{"attack":{"from":` + oak + `,"to":` + brook + `,"dice":1}}`,   // own region
		`{"attack":{"from":` + cliff + `,"to":` + heath + `,"dice":4}}`, // more dice than 3
		`{"attack":{"from":` + cliff + `,"to":` + heath + `,"dice":0}}`,
		`{"attack":{"from":99,"to":` + heath + `,"dice":1}}`, // a region that does not exist
		`{"attack":{"from":` + cliff + `,"to":-1,"dice":1}}`,
		`{"throw":[3]}`, // no battle
		`{"move":{"from":` + oak + `,"to":` + brook + `,"n":4}}`, // all armies
		`{"move":{"from":` + oak + `,"to":` + brook + `,"n":0}}`,
		`{"move":{"from":` + oak + `,"to":` + pike + `,"n":1}}`, // not own
		`{"move":{"from":` + pike + `,"to":` + ness + `,"n":1}}`,
		`{"move":{"from":` + oak + `,"to":` + oak + `,"n":1}}`,
		`{"move":{"from":-5,"to":` + oak + `,"n":1}}`,
		`{}`, `{"end":false}`, `{"end":true,"place":{"at":0,"n":1}}`, `{"fly":true}`, `[]`, `"end"`, `{"end":true}{"end":true}`,
		`{"end":"` + strings.Repeat("x", kit.MaxSave+10) + `"}`, // huge text
	}
	refused(t, g, inAttack)
	g.Armies[idx(t, "Oak")] = 1
	refused(t, g, []string{`{"attack":{"from":` + oak + `,"to":` + itoa(idx(t, "Ford")) + `,"dice":1}}`}) // Oak keeps one army: no dice free
	// Moves need a chain of own regions: give seat 0 Pike alone, far from Fern.
	g.Owner[idx(t, "Pike")], g.Armies[idx(t, "Pike")] = 0, 3
	refused(t, g, []string{`{"move":{"from":` + pike + `,"to":` + cliff + `,"n":1}}`})

	g = position(t, 2, "real")
	g.beginTurn(0)
	refused(t, g, []string{
		`{"place":{"at":` + ford + `,"n":1}}`,                       // another player's region
		`{"place":{"at":` + cliff + `,"n":` + itoa(g.Left+1) + `}}`, // more than left
		`{"place":{"at":` + cliff + `,"n":0}}`, `{"place":{"at":` + cliff + `,"n":-2}}`,
		`{"place":{"at":40,"n":1}}`,
		`{"attack":{"from":` + cliff + `,"to":` + heath + `,"dice":1}}`, // place first
		`{"move":{"from":` + oak + `,"to":` + brook + `,"n":1}}`,
		`{"end":true}`,
	})

	// A battle that waits for real dice takes nothing but its throw, and only throws of 1 to 6.
	g = position(t, 2, "real")
	act(t, g, `{"attack":{"from":`+cliff+`,"to":`+heath+`,"dice":2}}`)
	refused(t, g, []string{`{"throw":[1]}`, `{"throw":[1,2,3]}`, `{"throw":[0,3]}`, `{"throw":[3,7]}`, `{"throw":[]}`, `{"throw":null}`,
		`{"throw":["6","6"]}`, `{"end":true}`, `{"move":{"from":` + oak + `,"to":` + brook + `,"n":1}}`,
		`{"attack":{"from":` + cliff + `,"to":` + heath + `,"dice":1}}`})
	act(t, g, `{"throw":[1,1]}`)
	refused(t, g, []string{`{"throw":[1,1]}`, `{"throw":[9]}`, `{"throw":[1,1,1]}`})
	act(t, g, `{"throw":[2]}`)

	// A tablet seat's turn takes no step of a person.
	g = position(t, 2, "real")
	g.Ps[1].Tablet, g.Ps[1].Level = true, 1
	act(t, g, `{"end":true}`)
	refused(t, g, []string{`{"end":true}`, `{"place":{"at":` + ford + `,"n":1}}`})

	// Over: nothing more.
	g = position(t, 2, "real")
	g.finish("tide")
	refused(t, g, []string{`{"end":true}`})
}

func refused(t *testing.T, g *state, acts []string) {
	t.Helper()
	for _, a := range acts {
		before, _ := g.Save()
		if err := g.Act(json.RawMessage(a)); err == nil {
			t.Errorf("%.80s: taken", a)
			continue
		}
		if after, _ := g.Save(); !bytes.Equal(before, after) {
			t.Errorf("%.80s: refused, but the game changed", a)
		}
	}
}

// Two tablets: each device acts only for its own seat, when the game waits for it.
func TestHostileSeats(t *testing.T) {
	g := mustNew(t, map[string]any{"mode": "linked", "dice": "real"})
	cliff, heath := idx(t, "Cliff"), idx(t, "Heath")
	for i := range N {
		g.Owner[i], g.Armies[i] = 1, 1
	}
	for _, r := range Isles[0].Regions {
		g.Owner[r], g.Armies[r] = 0, 4
	}
	g.Round = 2
	g.beginTurn(0)
	try := func(dev int, a string, ok bool) {
		t.Helper()
		before, _ := g.Save()
		err := g.ActFor(dev, json.RawMessage(a))
		if ok && err != nil {
			t.Fatalf("seat %d %s: %v", dev, a, err)
		}
		if !ok {
			after, _ := g.Save()
			if err == nil || !bytes.Equal(before, after) {
				t.Errorf("seat %d %.60s: taken or changed the game", dev, a)
			}
		}
		if dev < 0 || dev > 1 {
			return
		}
		if err := CheckView(mustJSON(g.ViewFor(dev))); err != nil {
			t.Fatalf("view of seat %d: %v", dev, err)
		}
	}
	try(1, `{"place":{"at":`+itoa(idx(t, "Ford"))+`,"n":1}}`, false) // out of turn
	try(2, `{"end":true}`, false)                                    // no such device seat
	try(-1, `{"end":true}`, false)
	try(0, `{"place":{"at":`+itoa(idx(t, "Ford"))+`,"n":1}}`, false) // the other player's region
	try(0, `{"place":{"at":`+itoa(cliff)+`,"n":`+itoa(g.Left)+`}}`, true)
	try(0, `{"attack":{"from":`+itoa(idx(t, "Ford"))+`,"to":`+itoa(cliff)+`,"dice":1}}`, false)
	try(0, `{"attack":{"from":`+itoa(cliff)+`,"to":`+itoa(heath)+`,"dice":3}}`, true)
	if v := g.ViewFor(1).(view); v.Can.Seat != -1 || v.You != 1 {
		t.Errorf("seat 1 may act while seat 0 throws: %+v", v.Can)
	}
	try(1, `{"throw":[6]}`, false) // the defence throws after the attack
	try(0, `{"throw":[1,2,9]}`, false)
	try(0, `{"throw":[1,2,3]}`, true)
	try(0, `{"throw":[6]}`, false) // the defence throw is seat 1's
	if v := g.ViewFor(1).(view); v.Can.Seat != 1 || v.Can.Throw != 1 || v.Can.Side != "defence" {
		t.Errorf("seat 1 is asked for its throw: %+v", v.Can)
	}
	try(1, `{"throw":[1]}`, true)
	try(1, `{"end":true}`, false)
	try(0, `{"end":true}`, true)
	try(0, `{"end":true}`, false)
	try(1, `{"throw":[`+strings.Repeat("1,", 50000)+`1]}`, false) // huge text
}

// The end of a game: the last player, whole isles at the start of a turn, and the last tide.
func TestEnd(t *testing.T) {
	// The last region of seat 1 falls: seat 0 wins.
	g := position(t, 2, "tablet")
	for i := range N {
		g.Owner[i], g.Armies[i] = 0, 2
	}
	heath, cliff := idx(t, "Heath"), idx(t, "Cliff")
	g.Owner[heath], g.Armies[heath], g.Armies[cliff] = 1, 1, 40
	for g.Phase != phOver {
		act(t, g, `{"attack":{"from":`+itoa(cliff)+`,"to":`+itoa(heath)+`,"dice":3}}`)
	}
	if over, won := g.Outcome(); !over || won != 0 || g.Why != "last" || !g.Ps[1].Out {
		t.Errorf("last: over %v, won %d, why %s", over, won, g.Why)
	}

	// Whole isles count when a turn starts: seat 0 ends with 5, seat 1 plays, then seat 0 wins.
	g = position(t, 2, "real")
	for k := 0; k < 5; k++ {
		for _, r := range Isles[k].Regions {
			g.Owner[r], g.Armies[r] = 0, 3
		}
	}
	act(t, g, `{"end":true}`)
	if g.Phase == phOver || g.Turn != 1 {
		t.Fatalf("seat 0 won at the end of its own turn")
	}
	act(t, g, `{"place":{"at":`+itoa(Isles[6].Regions[0])+`,"n":`+itoa(g.Left)+`}}`)
	act(t, g, `{"end":true}`)
	if over, won := g.Outcome(); !over || won != 0 || g.Why != "isles" || g.rank()[0] != 0 {
		t.Errorf("isles: over %v, won %d, why %s", over, won, g.Why)
	}

	// The last tide: after the last seat of the last round, the most regions win.
	g = position(t, 3, "real")
	g.Round = lengths["normal"].Rounds
	act(t, g, `{"end":true}`)
	act(t, g, `{"place":{"at":`+itoa(idx(t, "Ford"))+`,"n":`+itoa(g.Left)+`}}`)
	act(t, g, `{"end":true}`)
	if g.Phase == phOver {
		t.Fatal("the tide came before the last seat played")
	}
	act(t, g, `{"place":{"at":`+itoa(Isles[4].Regions[0])+`,"n":`+itoa(g.Left)+`}}`)
	act(t, g, `{"end":true}`)
	if over, won := g.Outcome(); !over || won != 1 || g.Why != "tide" || g.Tie {
		t.Errorf("tide: over %v, won %d, why %s", over, won, g.Why)
	}

	// A tie: as many regions and armies.
	g = position(t, 2, "real")
	for i := range N {
		g.Owner[i], g.Armies[i] = i%2, 3
	}
	g.finish("tide")
	if over, won := g.Outcome(); !over || won != -1 || !g.Tie {
		t.Errorf("tie: over %v, won %d", over, won)
	}

	// A seat that is out is passed over.
	g = position(t, 3, "real")
	for _, r := range Isles[4].Regions {
		g.Owner[r] = 1
	}
	g.Ps[2].Out = true
	act(t, g, `{"end":true}`)
	act(t, g, `{"place":{"at":`+itoa(idx(t, "Ford"))+`,"n":`+itoa(g.Left)+`}}`)
	act(t, g, `{"end":true}`)
	if g.Turn != 0 || g.Round != 4 {
		t.Errorf("after seat 1: turn %d, round %d; seat 2 is out", g.Turn, g.Round)
	}
}

// A save opens where it stopped.
func TestSaveLoad(t *testing.T) {
	g := position(t, 3, "real")
	act(t, g, `{"attack":{"from":`+itoa(idx(t, "Cliff"))+`,"to":`+itoa(idx(t, "Heath"))+`,"dice":2}}`)
	act(t, g, `{"throw":[4,4]}`)
	data, _ := g.Save()
	h, err := load(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := h.Save()
	if !bytes.Equal(data, again) || !bytes.Equal(mustJSON(g.View()), mustJSON(h.View())) {
		t.Fatal("a loaded game differs from the saved one")
	}
	if err := h.Act(json.RawMessage(`{"throw":[1]}`)); err != nil {
		t.Errorf("the loaded game does not go on: %v", err)
	}
}

// A save file is hostile: every broken number or length is refused, and nothing panics.
func TestHostileSave(t *testing.T) {
	g := position(t, 3, "real")
	act(t, g, `{"attack":{"from":`+itoa(idx(t, "Cliff"))+`,"to":`+itoa(idx(t, "Heath"))+`,"dice":2}}`)
	data, _ := g.Save()
	if _, err := load(data); err != nil {
		t.Fatal(err)
	}
	long := make([]any, 7)
	for i := range long {
		long[i] = "x"
	}
	for name, change := range map[string]func(m map[string]any){
		"no seats": func(m map[string]any) { m["seats"] = []any{} },
		"five seats": func(m map[string]any) {
			m["seats"] = append(m["seats"].([]any), m["seats"].([]any)[0], m["seats"].([]any)[0])
		},
		"level 9":         func(m map[string]any) { seatOf(m, 1)["tablet"], seatOf(m, 1)["level"] = true, 9 },
		"owner short":     func(m map[string]any) { m["owner"] = m["owner"].([]any)[1:] },
		"owner 7":         func(m map[string]any) { m["owner"].([]any)[3] = 7 },
		"owner -1":        func(m map[string]any) { m["owner"].([]any)[3] = -1 },
		"armies 0":        func(m map[string]any) { m["armies"].([]any)[5] = 0 },
		"armies huge":     func(m map[string]any) { m["armies"].([]any)[5] = 1e12 },
		"armies text":     func(m map[string]any) { m["armies"].([]any)[5] = "many" },
		"placed -1":       func(m map[string]any) { m["placed"].([]any)[0] = -1 },
		"placed other":    func(m map[string]any) { m["placed"].([]any)[idxOf("Ford")] = 2 },
		"turn 5":          func(m map[string]any) { m["turn"] = 5 },
		"turn -1":         func(m map[string]any) { m["turn"] = -1 },
		"phase":           func(m map[string]any) { m["phase"] = "war" },
		"left -1":         func(m map[string]any) { m["left"] = -1 },
		"left in attack":  func(m map[string]any) { m["left"] = 3 },
		"place no left":   func(m map[string]any) { m["phase"], m["fight"] = "place", nil },
		"round 0":         func(m map[string]any) { m["round"] = 0 },
		"round 99":        func(m map[string]any) { m["round"] = 99 },
		"log 7":           func(m map[string]any) { m["log"] = long },
		"log line":        func(m map[string]any) { m["log"] = []any{strings.Repeat("x", 300)} },
		"moves -1":        func(m map[string]any) { m["moves"] = -1 },
		"won 3":           func(m map[string]any) { m["won"] = 3 },
		"won in play":     func(m map[string]any) { m["won"] = 0 },
		"tie in play":     func(m map[string]any) { m["tie"] = true },
		"over no why":     func(m map[string]any) { m["phase"], m["won"], m["fight"] = "over", 0, nil },
		"fight from":      func(m map[string]any) { fightOf(m)["from"] = 99 },
		"fight to":        func(m map[string]any) { fightOf(m)["to"] = idxOf("Oak") },
		"fight far":       func(m map[string]any) { fightOf(m)["to"] = idxOf("Bay") },
		"fight 4 dice":    func(m map[string]any) { fightOf(m)["a"] = 4 },
		"fight d":         func(m map[string]any) { fightOf(m)["d"] = 2 },
		"fight att 7":     func(m map[string]any) { fightOf(m)["att"] = []any{7, 1} },
		"fight att count": func(m map[string]any) { fightOf(m)["att"] = []any{1} },
		"fight def":       func(m map[string]any) { fightOf(m)["def"] = []any{1} },
		"fight in place":  func(m map[string]any) { m["phase"], m["left"] = "place", 2 },
		"gain short":      func(m map[string]any) { m["gain"] = []any{1, 2} },
		"gain -1":         func(m map[string]any) { m["gain"] = []any{-1, 0, 0, 0} },
		"moved two":       func(m map[string]any) { m["moved"] = []any{1, 2} },
		"moved far":       func(m map[string]any) { m["moved"] = []any{1, 99, 2} },
		"out with land":   func(m map[string]any) { seatOf(m, 0)["out"] = true },
		"in without land": func(m map[string]any) { m["owner"] = filled(N, 0) },
		"last dice": func(m map[string]any) {
			m["last"] = map[string]any{"from": 0, "to": 1, "att": []any{0}, "def": []any{1}}
		},
		"last far": func(m map[string]any) {
			m["last"] = map[string]any{"from": 0, "to": 33, "att": []any{1}, "def": []any{1}}
		},
		"mode":     func(m map[string]any) { m["mode"] = "room" },
		"length":   func(m map[string]any) { m["length"] = "endless" },
		"unknown":  func(m map[string]any) { m["cheat"] = 1 },
		"no owner": func(m map[string]any) { delete(m, "owner") },
	} {
		var m map[string]any
		_ = json.Unmarshal(data, &m)
		change(m)
		raw, _ := json.Marshal(m)
		if _, err := load(raw); err == nil {
			t.Errorf("%s: a broken save loads", name)
		}
	}
	for name, raw := range map[string]string{"empty": ``, "null": `null`, "list": `[]`, "trailing": string(data) + `{}`,
		"huge": `{"log":["` + strings.Repeat("x", kit.MaxSave) + `"]}`} {
		if _, err := load([]byte(raw)); err == nil {
			t.Errorf("%s: a broken save loads", name)
		}
	}
	// Each cut and each changed byte of a save loads with an error, or gives a game whose view passes its check
	// and that plays on.
	rnd := kit.Rand(9, 9)
	for i := range 3000 {
		b := bytes.Clone(data)
		if i%3 == 0 {
			b = b[:rnd.IntN(len(b))]
		} else {
			b[rnd.IntN(len(b))] = "0123456789-[]{}\",:etnf"[rnd.IntN(22)]
		}
		h, err := load(b)
		if err != nil {
			continue
		}
		if err := CheckView(mustJSON(h.(*state).View())); err != nil {
			t.Fatalf("a changed save loads, but its view fails: %v\n%s", err, b)
		}
		h.(*state).play()
		_ = h.Act(json.RawMessage(`{"end":true}`))
	}
}

func seatOf(m map[string]any, s int) map[string]any { return m["seats"].([]any)[s].(map[string]any) }
func fightOf(m map[string]any) map[string]any       { return m["fight"].(map[string]any) }

func idxOf(name string) int {
	for i, r := range Regions {
		if r.Name == name {
			return i
		}
	}
	return -1
}

func filled(n, v int) []any {
	out := make([]any, n)
	for i := range out {
		out[i] = v
	}
	return out
}

// The view refuses numbers out of range (a broken message from the other device).
func TestCheckView(t *testing.T) {
	g := position(t, 2, "real")
	good := mustJSON(g.ViewFor(-1))
	if err := CheckView(good); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(m map[string]any){
		"regions": func(m map[string]any) { m["regions"] = []any{} },
		"owner":   func(m map[string]any) { m["regions"].([]any)[0].(map[string]any)["owner"] = 5 },
		"armies":  func(m map[string]any) { m["regions"].([]any)[0].(map[string]any)["armies"] = 0 },
		"nb":      func(m map[string]any) { m["regions"].([]any)[0].(map[string]any)["nb"] = []any{40} },
		"turn":    func(m map[string]any) { m["turn"] = 3 },
		"you":     func(m map[string]any) { m["you"] = 0 },
		"phase":   func(m map[string]any) { m["phase"] = "x" },
		"over":    func(m map[string]any) { m["over"] = true },
		"colour":  func(m map[string]any) { m["players"].([]any)[0].(map[string]any)["colour"] = 9 },
		"throw":   func(m map[string]any) { m["can"].(map[string]any)["throw"] = 4 },
		"fight": func(m map[string]any) {
			m["fight"] = map[string]any{"from": 0, "to": 1, "a": 1, "d": 1, "att": []any{8}, "def": []any{}}
		},
		"log":     func(m map[string]any) { m["log"] = []any{strings.Repeat("y", 300)} },
		"lanes":   func(m map[string]any) { m["lanes"] = []any{} },
		"unknown": func(m map[string]any) { m["secret"] = 1 },
		"isle":    func(m map[string]any) { m["isles"].([]any)[0].(map[string]any)["owner"] = 7 },
		"rank":    func(m map[string]any) { m["rank"] = []any{0} },
		"gain":    func(m map[string]any) { m["gain"] = []any{} },
		"length":  func(m map[string]any) { m["length"] = "x" },
		"round":   func(m map[string]any) { m["round"] = 15 },
		"level":   func(m map[string]any) { m["players"].([]any)[1].(map[string]any)["level"] = 4 },
	} {
		var m map[string]any
		_ = json.Unmarshal(good, &m)
		change(m)
		if err := CheckView(mustJSON(m)); err == nil {
			t.Errorf("%s: a broken view passes", name)
		}
	}
}

// Package deephalls is Deep halls: a turn-based walk down eight levels of a dungeon, for one player.
//
// Each level is one screen of 18 by 20 tiles, made from the dungeon number and the depth. The hero walks by
// tile; every step is a turn, and after it every awake foe steps or strikes. A strike rolls one die: a 1
// misses, a 6 hits hard, else the die plus the striker's might must beat the target's guard. The hero takes the
// stairs down on each depth and wins by picking up the heart stone on depth 8. The rules, the foes and their
// names are this app's own.
package deephalls

import (
	"encoding/json"
	"math/rand/v2"
	"strconv"
	"strings"

	"gamespaper/kit"
)

// Def lists the game.
func Def() kit.Def {
	return kit.Def{ID: "deephalls", Title: "Deep halls",
		Blurb: "Eight levels down a dungeon. Three heroes, three levels of danger.",
		New:   newGame, Load: load}
}

const (
	Depths    = 8    // the levels; the heart stone lies on the last
	maxTurns  = 6000 // a run that lasts longer ends: the light is gone
	maxSeed   = 999999
	maxHall   = 10
	packMax   = 8
	maxFoes   = 12
	maxItems  = 40
	maxLog    = 6
	spawnEach = 80 // turns between two wandering foes on a level
	wanderMax = 4  // no wandering foe comes while this many foes are on the level
	downHP    = 2  // each way down adds this much to the hero's most health, and heals in full
	notice    = 5  // a sleeping foe wakes when the hero sees it this close
	potionHP  = 8
	sparkHarm = 6
)

// Difficulty: 0 easy, 1 normal, 2 hard.
var diffNames = []string{"easy", "normal", "hard"}

var potionsPer = [3]int{2, 2, 1}

func foesPer(depth, diff int) int { return 2 + depth/2 + diff }

// ---- Heroes ----

type heroKind struct {
	ID, Name                      string
	HP, Might, Guard, Harm, Sight int
	Mend                          int // turns per health point won back while no foe is in sight
	PotionBonus                   int
	SeesTraps                     bool
	Pack                          []string
	About                         string
}

var heroes = []heroKind{
	{ID: "soldier", Name: "Soldier", HP: 22, Might: 2, Guard: 3, Harm: 3, Sight: 4, Mend: 6, Pack: []string{"potion"},
		About: "Most health and the hardest blow."},
	{ID: "scout", Name: "Scout", HP: 16, Might: 2, Guard: 4, Harm: 2, Sight: 6, Mend: 6, SeesTraps: true,
		Pack: []string{"potion", "light"}, About: "Sees farther, spots traps, dodges more."},
	{ID: "healer", Name: "Healer", HP: 14, Might: 2, Guard: 3, Harm: 2, Sight: 4, Mend: 3, PotionBonus: 4,
		Pack: []string{"potion", "potion"}, About: "Heals fast; potions heal more."},
}

func heroOf(id string) (heroKind, bool) {
	for _, h := range heroes {
		if h.ID == id {
			return h, true
		}
	}
	return heroKind{}, false
}

// ---- Foes ----

type foeKind struct {
	ID, Name               string
	HP, Might, Guard, Harm int
	From, To               int // the depths it lives on
	Erratic, Slow          bool
	Attack                 string
}

const keeper = 7

var foeKinds = []foeKind{
	{ID: "mite", Name: "cellar mite", HP: 3, Might: 0, Guard: 2, Harm: 1, From: 1, To: 3, Attack: "nips"},
	{ID: "moth", Name: "ash moth", HP: 4, Might: 1, Guard: 4, Harm: 1, From: 1, To: 4, Erratic: true, Attack: "beats its wings at"},
	{ID: "lump", Name: "mud lump", HP: 9, Might: 1, Guard: 1, Harm: 2, From: 2, To: 5, Slow: true, Attack: "smothers"},
	{ID: "hound", Name: "rib hound", HP: 7, Might: 2, Guard: 3, Harm: 2, From: 3, To: 6, Attack: "bites"},
	{ID: "beetle", Name: "slate beetle", HP: 12, Might: 2, Guard: 5, Harm: 3, From: 4, To: 8, Attack: "pinches"},
	{ID: "eel", Name: "pit eel", HP: 10, Might: 3, Guard: 4, Harm: 3, From: 5, To: 8, Attack: "lashes"},
	{ID: "owl", Name: "gloom owl", HP: 12, Might: 4, Guard: 4, Harm: 4, From: 6, To: 8, Attack: "claws"},
	{ID: "keeper", Name: "deep keeper", HP: 24, Might: 3, Guard: 5, Harm: 4, From: 8, To: 8, Attack: "crushes"},
}

// foeMax is a foe's full health at a difficulty: three quarters on easy, five quarters on hard.
func foeMax(kind, diff int) int { return max(1, (foeKinds[kind].HP*(3+diff)+3)/4) }

// foeHarm is a foe's blow: one less on easy, one more on hard.
func foeHarm(kind, diff int) int { return max(1, foeKinds[kind].Harm+diff-1) }

func pickFoe(rnd *rand.Rand, depth int) int {
	var can []int
	for k, f := range foeKinds {
		if k != keeper && f.From <= depth && depth <= f.To {
			can = append(can, k)
		}
	}
	return can[rnd.IntN(len(can))]
}

func newFoe(kind int, p pos, diff int, awake bool) Foe {
	return Foe{Kind: kind, X: p.X, Y: p.Y, HP: foeMax(kind, diff), Awake: awake, FX: -1, FY: -1}
}

// ---- Things ----

var itemNames = map[string]string{
	"potion": "healing draught", "spark": "spark scroll", "light": "light scroll",
	"blade": "sharper blade", "shield": "shield", "gold": "gold", "stone": "heart stone",
}

func packKind(k string) bool { return k == "potion" || k == "spark" || k == "light" }

// ---- State ----

type Foe struct {
	Kind  int  `json:"kind"`
	X     int  `json:"x"`
	Y     int  `json:"y"`
	HP    int  `json:"hp"`
	Awake bool `json:"awake"`
	FX    int  `json:"fx"` // where it stood before the player's last action; -1 for none
	FY    int  `json:"fy"`
}

type Item struct {
	Kind string `json:"kind"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
}

// Run is one line of the hall.
type Run struct {
	Seed  int    `json:"seed"`
	Won   bool   `json:"won"`
	Hero  string `json:"hero"`
	Diff  int    `json:"diff"`
	Depth int    `json:"depth"`
	Turns int    `json:"turns"`
	Gold  int    `json:"gold"`
	Cause string `json:"cause"`
}

type state struct {
	Seed      int      `json:"seed"`
	Diff      int      `json:"diff"`
	Hero      string   `json:"hero"`
	Depth     int      `json:"depth"`
	Turn      int      `json:"turn"`
	LevelTurn int      `json:"levelTurn"`
	Rolls     int      `json:"rolls"` // dice rolled so far on this level: the next roll is fixed by the save
	HP        int      `json:"hp"`
	MaxHP     int      `json:"maxHp"`
	Might     int      `json:"might"`
	Guard     int      `json:"guard"`
	Harm      int      `json:"harm"`
	Mend      int      `json:"mend"`
	X         int      `json:"x"`
	Y         int      `json:"y"`
	Map       string   `json:"map"`  // W*H tiles, row by row
	Seen      string   `json:"seen"` // W*H of 0 or 1: the remembered map
	Items     []Item   `json:"items"`
	Foes      []Foe    `json:"foes"`
	Pack      []string `json:"pack"`
	Gold      int      `json:"gold"`
	Kills     int      `json:"kills"`
	Over      string   `json:"over"` // "", "win" or "loss"
	Cause     string   `json:"cause"`
	Log       []string `json:"log"`
	Fresh     int      `json:"fresh"` // the log lines the last action added
	Hall      []Run    `json:"hall"`
}

type options struct {
	Hero string `json:"hero"`
	Diff *int   `json:"diff"`
	Seed *int   `json:"seed"`
}

type choice struct {
	Hero       string
	Diff, Seed int
}

// readOptions reads the hero, the difficulty and the dungeon number; each may be left out.
func readOptions(raw json.RawMessage, rnd *rand.Rand) (choice, error) {
	var o options
	c := choice{Hero: "soldier"}
	if err := kit.Decode(raw, &o); err != nil {
		return c, kit.Errorf("bad options: %v", err)
	}
	if o.Hero != "" {
		c.Hero = o.Hero
	}
	if _, ok := heroOf(c.Hero); !ok {
		return c, kit.Errorf("no such hero")
	}
	if o.Diff != nil {
		c.Diff = *o.Diff
	}
	if c.Diff < 0 || c.Diff > 2 {
		return c, kit.Errorf("the difficulty is 0, 1 or 2")
	}
	if o.Seed == nil {
		c.Seed = 1 + rnd.IntN(maxSeed)
	} else if c.Seed = *o.Seed; c.Seed < 1 || c.Seed > maxSeed {
		return c, kit.Errorf("a dungeon number is 1 to %d", maxSeed)
	}
	return c, nil
}

func newGame(raw json.RawMessage, rnd *rand.Rand) (kit.Game, error) {
	o, err := readOptions(raw, rnd)
	if err != nil {
		return nil, err
	}
	return fresh(o.Seed, o.Diff, o.Hero, []Run{}), nil
}

func fresh(seed, diff int, hero string, hall []Run) *state {
	h, _ := heroOf(hero)
	g := &state{Seed: seed, Diff: diff, Hero: hero, HP: h.HP, MaxHP: h.HP, Might: h.Might, Guard: h.Guard,
		Harm: h.Harm, Pack: append([]string{}, h.Pack...), Hall: hall}
	g.enter(1)
	g.say("You enter the deep halls as a " + strings.ToLower(h.Name) + ". Find the stairs down.")
	return g
}

// enter makes the level of a depth and puts the hero at its start.
func (g *state) enter(depth int) {
	lv := makeLevel(g.Seed, depth, g.Diff)
	g.Depth, g.LevelTurn, g.Rolls = depth, 0, 0
	g.Map = string(lv.tiles)
	g.Seen = strings.Repeat("0", W*H)
	g.Items = append([]Item{}, lv.items...)
	g.Foes = append([]Foe{}, lv.foes...)
	g.X, g.Y = lv.start.X, lv.start.Y
	g.look()
}

func (g *state) hero() heroKind { h, _ := heroOf(g.Hero); return h }
func (g *state) me() pos        { return pos{g.X, g.Y} }
func (g *state) sight() int     { return g.hero().Sight }

// aName puts "a" or "an" before a name: "an ash moth".
func aName(n string) string {
	if n != "" && strings.ContainsRune("aeiou", rune(n[0])) {
		return "an " + n
	}
	return "a " + n
}

// upper starts a sentence with a capital letter.
func upper(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func (g *state) say(s string) {
	g.Log = append(g.Log, s)
	if g.Fresh < maxLog {
		g.Fresh++
	}
	if len(g.Log) > maxLog {
		g.Log = g.Log[len(g.Log)-maxLog:]
	}
}

// roll is one die of n sides. Each roll comes from the dungeon number, the depth and the count of rolls, so a
// save and a load roll the same dice.
func (g *state) roll(n int) int {
	r := kit.Rand(uint64(g.Seed)<<4|uint64(g.Depth), uint64(g.Rolls)+1)
	g.Rolls++
	return 1 + r.IntN(n)
}

// ---- Sight ----

// visible marks the tiles the hero sees now: within the sight, along a straight line that no wall or closed
// door breaks.
func (g *state) visible() []bool {
	v := make([]bool, W*H)
	me, r := g.me(), g.sight()
	for y := max(0, me.Y-r); y <= min(H-1, me.Y+r); y++ {
		for x := max(0, me.X-r); x <= min(W-1, me.X+r); x++ {
			dx, dy := x-me.X, y-me.Y
			if dx*dx+dy*dy > r*r+r {
				continue
			}
			if g.line(me, pos{x, y}) || g.line(pos{x, y}, me) {
				v[pos{x, y}.i()] = true
			}
		}
	}
	return v
}

// line: the tiles between a and b (not the ends) let the sight through.
func (g *state) line(a, b pos) bool {
	dx, dy := abs(b.X-a.X), -abs(b.Y-a.Y)
	sx, sy := sign(b.X-a.X), sign(b.Y-a.Y)
	e := dx + dy
	p := a
	for p != b {
		if p != a && !clear(g.Map[p.i()]) {
			return false
		}
		e2 := 2 * e
		if e2 >= dy {
			e += dy
			p.X += sx
		}
		if e2 <= dx {
			e += dx
			p.Y += sy
		}
	}
	return true
}

// look adds what the hero sees to the remembered map; a scout also spots traps near by.
func (g *state) look() []bool {
	v := g.visible()
	seen, m := []byte(g.Seen), []byte(g.Map)
	for i, ok := range v {
		if !ok {
			continue
		}
		seen[i] = '1'
		if m[i] == tTrap && g.hero().SeesTraps && dist(at(i), g.me()) <= 3 {
			m[i] = tFoundTrap
			g.say("You spot a trap.")
		}
	}
	g.Seen, g.Map = string(seen), string(m)
	return v
}

func (g *state) foeAt(p pos) int {
	for k, f := range g.Foes {
		if f.X == p.X && f.Y == p.Y {
			return k
		}
	}
	return -1
}

func (g *state) itemAt(p pos) int {
	for k, it := range g.Items {
		if it.X == p.X && it.Y == p.Y {
			return k
		}
	}
	return -1
}

func (g *state) foesInSight(v []bool) bool {
	for _, f := range g.Foes {
		if v[pos{f.X, f.Y}.i()] {
			return true
		}
	}
	return false
}

func (g *state) setTile(p pos, t byte) {
	m := []byte(g.Map)
	m[p.i()] = t
	g.Map = string(m)
}

// ---- Actions ----

type action struct {
	Go    []int           `json:"go"`
	Down  bool            `json:"down"`
	Rest  bool            `json:"rest"`
	Use   string          `json:"use"`
	Again json.RawMessage `json:"again"`
}

func (g *state) Act(raw json.RawMessage) error {
	var a action
	if err := kit.Decode(raw, &a); err != nil {
		return kit.Errorf("bad action: %v", err)
	}
	n := 0
	for _, set := range []bool{a.Go != nil, a.Down, a.Rest, a.Use != "", len(a.Again) > 0} {
		if set {
			n++
		}
	}
	if n != 1 {
		return kit.Errorf("one action at a time")
	}
	if len(a.Again) > 0 {
		o, err := readOptions(a.Again, kit.Rand(uint64(g.Seed), uint64(g.Turn)+uint64(len(g.Hall))*7919))
		if err != nil {
			return err
		}
		*g = *fresh(o.Seed, o.Diff, o.Hero, append([]Run{}, g.Hall...))
		return nil
	}
	if g.Over != "" {
		return kit.Errorf("this run is over: start a new one")
	}
	c := g.clone()
	c.Fresh = 0
	for k := range c.Foes {
		c.Foes[k].FX, c.Foes[k].FY = c.Foes[k].X, c.Foes[k].Y
	}
	var err error
	switch {
	case a.Go != nil:
		if len(a.Go) != 2 {
			return kit.Errorf("a tile is two numbers")
		}
		err = c.goTo(pos{a.Go[0], a.Go[1]})
	case a.Down:
		err = c.down()
	case a.Rest:
		err = c.rest()
	default:
		err = c.use(a.Use)
	}
	if err != nil {
		return err
	}
	*g = *c
	return nil
}

func (g *state) clone() *state {
	c := *g
	c.Items = append([]Item{}, g.Items...)
	c.Foes = append([]Foe{}, g.Foes...)
	c.Pack = append([]string{}, g.Pack...)
	c.Log = append([]string{}, g.Log...)
	c.Hall = append([]Run{}, g.Hall...)
	return &c
}

// goTo is a tap on a tile: a step, a strike, a door, a wait, or a walk to a far tile.
func (g *state) goTo(p pos) error {
	if !p.in() {
		return kit.Errorf("that is off the map")
	}
	me := g.me()
	if p == me {
		if g.Map[me.i()] == tStairs {
			return g.down()
		}
		g.search()
		g.turn()
		return nil
	}
	v := g.visible()
	if near(me, p) {
		if k := g.foeAt(p); k >= 0 {
			if !canStep(g.mapBytes(), me, p) {
				return kit.Errorf("you can not reach it round the corner")
			}
			g.strike(k)
			g.turn()
			return nil
		}
		switch t := g.Map[p.i()]; {
		case t == tWater:
			return kit.Errorf("the water is too deep")
		case t == tWall:
			return kit.Errorf("a wall")
		}
		if canStep(g.mapBytes(), me, p) {
			g.step(p)
			return nil
		}
		// A diagonal across a corner: walk round it, as to a far tile.
	}
	if g.Seen[p.i()] != '1' {
		return kit.Errorf("you have not seen that place yet")
	}
	if !walkable(g.Map[p.i()]) {
		return kit.Errorf("there is no way to stand there")
	}
	path := g.path(p, v)
	if path == nil {
		return kit.Errorf("you know no way there")
	}
	g.walk(path, g.foesInSight(v))
	return nil
}

func (g *state) mapBytes() []byte { return []byte(g.Map) }

// path is the shortest known way to p over remembered tiles, round known traps and seen foes if it can.
func (g *state) path(p pos, v []bool) []pos {
	for _, careful := range []bool{true, false} {
		t := []byte(g.Map)
		for i := range t {
			if g.Seen[i] != '1' || careful && t[i] == tFoundTrap && at(i) != p {
				t[i] = tWall
			}
		}
		for _, f := range g.Foes {
			if q := (pos{f.X, f.Y}); v[q.i()] && q != p {
				t[q.i()] = tWall
			}
		}
		prev := make([]int, W*H)
		for i := range prev {
			prev[i] = -1
		}
		start := g.me()
		prev[start.i()] = start.i()
		q := []pos{start}
		for len(q) > 0 && prev[p.i()] < 0 {
			c := q[0]
			q = q[1:]
			for _, n := range around(c) {
				if n.in() && prev[n.i()] < 0 && canStep(t, c, n) {
					prev[n.i()] = c.i()
					q = append(q, n)
				}
			}
		}
		if prev[p.i()] < 0 {
			continue
		}
		var way []pos
		for c := p; c != start; c = at(prev[c.i()]) {
			way = append([]pos{c}, way...)
		}
		return way
	}
	return nil
}

// walk follows a path step by step. It stops when a foe is in sight, something new comes into view, the hero
// is hurt, or a thing is picked up. With a foe in sight at the start it takes one step only.
func (g *state) walk(way []pos, foeInSight bool) {
	for k := 0; k < len(way) && g.Over == ""; {
		hp, items, seenBefore := g.HP, len(g.Pack)+g.Gold, g.Seen
		next := way[k]
		if f := g.foeAt(next); f >= 0 {
			g.strike(f) // something unseen stood in the way
			g.turn()
			return
		}
		if g.Map[next.i()] == tDoor {
			g.step(next) // opens it; the next round steps through
		} else {
			g.step(next)
			k++
		}
		if foeInSight || g.HP < hp || len(g.Pack)+g.Gold != items || g.newThing(seenBefore) {
			return
		}
		if g.foesInSight(g.visible()) {
			return
		}
	}
}

// newThing: a thing or the stairs came into view since seen.
func (g *state) newThing(seen string) bool {
	for i := range g.Seen {
		if g.Seen[i] == '1' && seen[i] != '1' && (g.Map[i] == tStairs || g.itemAt(at(i)) >= 0) {
			return true
		}
	}
	return false
}

// step moves the hero to a neighbour, or opens the closed door there; then the turn passes.
func (g *state) step(p pos) {
	if g.Map[p.i()] == tDoor {
		g.setTile(p, tOpen)
		g.say("You open the door.")
		g.turn()
		return
	}
	g.X, g.Y = p.X, p.Y
	switch g.Map[p.i()] {
	case tTrap, tFoundTrap:
		g.setTile(p, tFoundTrap)
		harm := 1 + (g.Depth+1)/2
		g.HP -= harm
		g.say("Spikes spring from the floor: −" + strconv.Itoa(harm) + ".")
		if g.HP <= 0 {
			g.end("loss", "a spike trap")
			return
		}
	}
	if k := g.itemAt(p); k >= 0 {
		g.pickUp(k)
		if g.Over != "" {
			return
		}
	}
	g.turn()
}

func (g *state) pickUp(k int) {
	it := g.Items[k]
	switch it.Kind {
	case "gold":
		n := 5 * g.Depth
		g.Gold += n
		g.say("You find " + strconv.Itoa(n) + " gold.")
	case "blade":
		g.Harm = min(g.Harm+1, 9)
		g.say("A sharper blade: your blow now deals " + strconv.Itoa(g.Harm) + ".")
	case "shield":
		g.Guard = min(g.Guard+1, 12)
		g.say("A shield: your guard is now " + strconv.Itoa(g.Guard) + ".")
	case "stone":
		g.Items = append(g.Items[:k], g.Items[k+1:]...)
		g.say("You lift the heart stone. The halls fall silent.")
		g.end("win", "")
		return
	default:
		if len(g.Pack) >= packMax {
			g.say("Your pack is full: the " + itemNames[it.Kind] + " stays here.")
			return
		}
		g.Pack = append(g.Pack, it.Kind)
		g.say("You put a " + itemNames[it.Kind] + " in your pack.")
	}
	g.Items = append(g.Items[:k], g.Items[k+1:]...)
}

// hits rolls one die for a strike: 1 misses, 6 hits hard, else the die and the might must beat the guard.
func (g *state) hits(might, guard int) (hit, hard bool) {
	d := g.roll(6)
	switch d {
	case 1:
		return false, false
	case 6:
		return true, true
	}
	return d+might > guard, false
}

func (g *state) strike(k int) {
	f := &g.Foes[k]
	fk := foeKinds[f.Kind]
	f.Awake = true
	hit, hard := g.hits(g.Might, fk.Guard)
	if !hit {
		g.say("You miss the " + fk.Name + ".")
		return
	}
	harm := g.Harm
	if hard {
		harm++
	}
	g.hurt(k, harm, "You strike the "+fk.Name)
}

// hurt takes health from foe k and says so; a foe at zero is slain.
func (g *state) hurt(k, harm int, what string) {
	f := &g.Foes[k]
	fk := foeKinds[f.Kind]
	f.HP -= harm
	if f.HP <= 0 {
		g.Kills++
		g.say(what + ": −" + strconv.Itoa(harm) + ". The " + fk.Name + " falls.")
		g.Foes = append(g.Foes[:k], g.Foes[k+1:]...)
		return
	}
	g.say(what + ": −" + strconv.Itoa(harm) + ".")
}

func (g *state) search() {
	found := false
	for _, q := range around(g.me()) {
		if q.in() && g.Map[q.i()] == tTrap {
			g.setTile(q, tFoundTrap)
			found = true
		}
	}
	if found {
		g.say("You search and find a trap.")
	} else {
		g.say("You wait and search. Nothing.")
	}
}

func (g *state) down() error {
	if g.Map[g.me().i()] != tStairs {
		return kit.Errorf("there are no stairs here")
	}
	g.enter(g.Depth + 1)
	g.MaxHP = min(99, g.MaxHP+downHP)
	g.HP, g.Mend = g.MaxHP, 0
	g.say("You go down to depth " + strconv.Itoa(g.Depth) + " of " + strconv.Itoa(Depths) + ". You feel rested and tougher.")
	if g.Depth == Depths {
		g.say("The heart stone lies somewhere on this depth.")
	}
	return nil
}

func (g *state) rest() error {
	if g.foesInSight(g.visible()) {
		return kit.Errorf("not with a foe in sight")
	}
	if g.HP >= g.MaxHP {
		return kit.Errorf("you are rested already")
	}
	start := g.Turn
	for g.Over == "" && g.HP < g.MaxHP && g.Turn-start < 100 {
		hp := g.HP
		g.turn()
		if g.HP < hp || g.foesInSight(g.visible()) {
			g.say("Something stirs. You stop resting.")
			return nil
		}
	}
	g.say("You rest for " + strconv.Itoa(g.Turn-start) + " turns.")
	return nil
}

func (g *state) use(kind string) error {
	idx := -1
	for k, p := range g.Pack {
		if p == kind {
			idx = k
			break
		}
	}
	if idx < 0 {
		return kit.Errorf("you carry no such thing")
	}
	switch kind {
	case "potion":
		if g.HP >= g.MaxHP {
			return kit.Errorf("your health is full")
		}
		heal := potionHP + g.hero().PotionBonus
		g.HP = min(g.MaxHP, g.HP+heal)
		g.say("You drink a healing draught. Health " + strconv.Itoa(g.HP) + " of " + strconv.Itoa(g.MaxHP) + ".")
	case "spark":
		v := g.visible()
		best := -1
		for k, f := range g.Foes {
			if v[pos{f.X, f.Y}.i()] && (best < 0 || dist(g.me(), pos{f.X, f.Y}) < dist(g.me(), pos{g.Foes[best].X, g.Foes[best].Y})) {
				best = k
			}
		}
		if best < 0 {
			return kit.Errorf("no foe in sight for the spark")
		}
		g.Foes[best].Awake = true
		g.hurt(best, sparkHarm, "A spark strikes the "+foeKinds[g.Foes[best].Kind].Name)
	case "light":
		m := []byte(g.Map)
		for i := range m {
			if m[i] == tTrap {
				m[i] = tFoundTrap
			}
		}
		g.Map = string(m)
		g.Seen = strings.Repeat("1", W*H)
		g.say("The light scroll shows you the whole level and its traps.")
	default:
		return kit.Errorf("you carry no such thing")
	}
	g.Pack = append(g.Pack[:idx], g.Pack[idx+1:]...)
	g.turn()
	return nil
}

// turn ends the hero's turn: the foes act, the hero mends, a wandering foe may come, the view updates.
func (g *state) turn() {
	if g.Over != "" {
		return
	}
	g.Turn++
	g.LevelTurn++
	g.foesAct()
	if g.Over != "" {
		return
	}
	v := g.look()
	if !g.foesInSight(v) && g.HP < g.MaxHP {
		g.Mend++
		if g.Mend >= g.hero().Mend {
			g.HP++
			g.Mend = 0
		}
	} else {
		g.Mend = 0
	}
	if g.LevelTurn%spawnEach == 0 && len(g.Foes) < wanderMax {
		g.wander(v)
	}
	if g.Turn >= maxTurns {
		g.end("loss", "the long dark")
	}
}

// wander brings one awake foe onto a tile out of sight, far from the hero.
func (g *state) wander(v []bool) {
	var free []pos
	for i := range g.Map {
		p := at(i)
		if g.Map[i] == tFloor && !v[i] && dist(p, g.me()) >= 6 && g.foeAt(p) < 0 && g.itemAt(p) < 0 {
			free = append(free, p)
		}
	}
	if len(free) == 0 {
		return
	}
	p := free[g.roll(len(free))-1]
	g.Foes = append(g.Foes, newFoe(pickFoe(kit.Rand(uint64(g.Seed), uint64(g.Turn)), g.Depth), p, g.Diff, true))
}

func (g *state) foesAct() {
	t := []byte(g.Map)
	var d []int // the steps to the hero, made when an awake foe first needs them
	v := g.visible()
	me := g.me()
	for k := 0; k < len(g.Foes) && g.Over == ""; k++ {
		f := &g.Foes[k]
		fk := foeKinds[f.Kind]
		p := pos{f.X, f.Y}
		if !f.Awake {
			if v[p.i()] && dist(p, me) <= notice {
				f.Awake = true
				g.say(upper(aName(fk.Name)) + " wakes.")
			}
			continue
		}
		if fk.Slow && g.Turn%2 == 1 {
			continue
		}
		if near(p, me) && canStep(t, p, me) && (!fk.Erratic || g.roll(3) > 1) {
			g.foeStrikes(k)
			continue
		}
		free := func(n pos) bool {
			return n.in() && canStep(t, p, n) && n != me && g.foeAt(n) < 0 && t[n.i()] != tWater
		}
		var to pos
		moved := false
		if fk.Erratic && g.roll(2) == 1 {
			ns := around(p)
			n := ns[g.roll(8)-1]
			if free(n) && t[n.i()] != tDoor {
				to, moved = n, true
			}
		} else {
			if d == nil {
				d = steps(t, me, true)
			}
			if d[p.i()] > 0 {
				for _, n := range around(p) {
					if free(n) && d[n.i()] >= 0 && d[n.i()] < d[p.i()] && (!moved || d[n.i()] < d[to.i()]) {
						to, moved = n, true
					}
				}
			}
		}
		if !moved {
			continue
		}
		if t[to.i()] == tDoor {
			t[to.i()] = tOpen
			g.Map = string(t)
			continue
		}
		f.X, f.Y = to.X, to.Y
	}
}

func (g *state) foeStrikes(k int) {
	f := g.Foes[k]
	fk := foeKinds[f.Kind]
	hit, hard := g.hits(fk.Might, g.Guard)
	if !hit {
		g.say("The " + fk.Name + " misses you.")
		return
	}
	harm := foeHarm(f.Kind, g.Diff)
	if hard {
		harm++
	}
	g.HP -= harm
	g.say("The " + fk.Name + " " + fk.Attack + " you: −" + strconv.Itoa(harm) + ".")
	if g.HP <= 0 {
		g.HP = 0
		g.end("loss", aName(fk.Name))
	}
}

func (g *state) end(over, cause string) {
	g.Over, g.Cause = over, cause
	if g.HP < 0 {
		g.HP = 0
	}
	g.Hall = append([]Run{{Seed: g.Seed, Won: over == "win", Hero: g.Hero, Diff: g.Diff, Depth: g.Depth,
		Turns: g.Turn, Gold: g.Gold, Cause: cause}}, g.Hall...)
	if len(g.Hall) > maxHall {
		g.Hall = g.Hall[:maxHall]
	}
}

// ---- Save and load ----

func (g *state) Save() ([]byte, error) { return json.Marshal(g) }

func load(data []byte) (kit.Game, error) {
	var g state
	if err := kit.Decode(data, &g); err != nil {
		return nil, err
	}
	if err := g.check(); err != nil {
		return nil, err
	}
	return &g, nil
}

func (g *state) check() error {
	bad := func(what string) error { return kit.Errorf("bad save: %s", what) }
	if g.Seed < 1 || g.Seed > maxSeed || g.Diff < 0 || g.Diff > 2 || g.Depth < 1 || g.Depth > Depths {
		return bad("dungeon")
	}
	h, ok := heroOf(g.Hero)
	if !ok {
		return bad("hero")
	}
	if g.Turn < 0 || g.Turn > maxTurns || g.LevelTurn < 0 || g.LevelTurn > g.Turn || g.Rolls < 0 || g.Rolls > 1<<30 {
		return bad("turns")
	}
	if g.MaxHP < 1 || g.MaxHP > 99 || g.HP < 0 || g.HP > g.MaxHP || g.Might < 0 || g.Might > 9 ||
		g.Guard < 0 || g.Guard > 12 || g.Harm < 1 || g.Harm > 9 || g.Mend < 0 || g.Mend >= max(h.Mend, 1) ||
		g.Gold < 0 || g.Gold > 1000000 || g.Kills < 0 || g.Kills > 100000 {
		return bad("hero numbers")
	}
	if g.Over != "" && g.Over != "win" && g.Over != "loss" || g.Over == "" && (g.HP == 0 || g.Cause != "") || len(g.Cause) > 60 {
		return bad("end")
	}
	if len(g.Map) != W*H || len(g.Seen) != W*H {
		return bad("map size")
	}
	for i := 0; i < W*H; i++ {
		c := g.Map[i]
		if !strings.ContainsRune("#.+'>~T^", rune(c)) {
			return bad("tile")
		}
		p := at(i)
		if (p.X == 0 || p.Y == 0 || p.X == W-1 || p.Y == H-1) && c != tWall {
			return bad("edge")
		}
		if g.Seen[i] != '0' && g.Seen[i] != '1' {
			return bad("seen")
		}
	}
	me := g.me()
	if !me.in() || !walkable(g.Map[me.i()]) || g.Map[me.i()] == tDoor {
		return bad("hero place")
	}
	if len(g.Items) > maxItems || len(g.Foes) > maxFoes+4 || len(g.Pack) > packMax || len(g.Log) > maxLog || len(g.Hall) > maxHall {
		return bad("lists")
	}
	stand := func(p pos) bool { return p.in() && walkable(g.Map[p.i()]) && g.Map[p.i()] != tDoor }
	for k, it := range g.Items {
		if _, ok := itemNames[it.Kind]; !ok || !stand(pos{it.X, it.Y}) || g.itemAt(pos{it.X, it.Y}) != k {
			return bad("thing")
		}
	}
	for k, f := range g.Foes {
		p := pos{f.X, f.Y}
		if f.Kind < 0 || f.Kind >= len(foeKinds) || !stand(p) || p == me || g.foeAt(p) != k ||
			f.HP < 1 || f.HP > foeMax(f.Kind, g.Diff) || !(f.FX == -1 && f.FY == -1 || (pos{f.FX, f.FY}).in()) {
			return bad("foe")
		}
	}
	for _, p := range g.Pack {
		if !packKind(p) {
			return bad("pack")
		}
	}
	if g.Fresh < 0 || g.Fresh > len(g.Log) {
		return bad("log")
	}
	for _, l := range g.Log {
		if len(l) > 200 {
			return bad("log")
		}
	}
	for _, r := range g.Hall {
		if r.Seed < 1 || r.Seed > maxSeed || r.Diff < 0 || r.Diff > 2 || r.Depth < 1 || r.Depth > Depths ||
			r.Turns < 0 || r.Turns > maxTurns || r.Gold < 0 || r.Gold > 1000000 || len(r.Cause) > 60 {
			return bad("hall")
		}
		if _, ok := heroOf(r.Hero); !ok {
			return bad("hall")
		}
	}
	if g.Items == nil || g.Foes == nil || g.Pack == nil || g.Hall == nil {
		return bad("missing list")
	}
	return nil
}

// ---- View ----

// Cell codes: four letters per tile.
//
//	0 ground: ' ' unknown, '#' wall, '.' floor, '+' closed door, '\'' open door, '>' stairs, '~' water, '^' trap
//	1 light:  'v' seen now, 'r' remembered, ' ' unknown
//	2 thing:  ' ' none, '@' the hero, 'a'.. a sleeping foe by kind, 'A'.. an awake one (seen now only), or a thing: '!' draught,
//	          '?' spark scroll, '=' light scroll, '/' blade, ']' shield, '$' gold, '*' heart stone
//	3 mark:   'x' a foe in sight stood here before the last action, else ' '
var itemCode = map[string]byte{"potion": '!', "spark": '?', "light": '=', "blade": '/', "shield": ']', "gold": '$', "stone": '*'}

type foeView struct {
	Kind  string `json:"kind"`
	Name  string `json:"name"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
	HP    int    `json:"hp"`
	Max   int    `json:"max"`
	Harm  int    `json:"harm"`
	Might int    `json:"might"`
	Guard int    `json:"guard"`
	Awake bool   `json:"awake"`
	FromX int    `json:"fromX"`
	FromY int    `json:"fromY"`
}

type packView struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
	N    int    `json:"n"`
}

type view struct {
	Seed     int        `json:"seed"`
	Diff     int        `json:"diff"`
	DiffName string     `json:"diffName"`
	Hero     string     `json:"hero"`
	HeroName string     `json:"heroName"`
	Depth    int        `json:"depth"`
	Depths   int        `json:"depths"`
	Turn     int        `json:"turn"`
	HP       int        `json:"hp"`
	MaxHP    int        `json:"maxHp"`
	Might    int        `json:"might"`
	Guard    int        `json:"guard"`
	Harm     int        `json:"harm"`
	Gold     int        `json:"gold"`
	Kills    int        `json:"kills"`
	W        int        `json:"w"`
	H        int        `json:"h"`
	X        int        `json:"x"`
	Y        int        `json:"y"`
	Cells    []string   `json:"cells"`
	Foes     []foeView  `json:"foes"`
	Pack     []packView `json:"pack"`
	PackN    int        `json:"packN"`
	OnStairs bool       `json:"onStairs"`
	CanRest  bool       `json:"canRest"`
	Log      []string   `json:"log"`
	Status   string     `json:"status"`
	Over     string     `json:"over"`
	Story    string     `json:"story"`
	Hall     []Run      `json:"hall"`
	Heroes   []heroView `json:"heroes"`
}

type heroView struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	About string `json:"about"`
}

func (g *state) View() any {
	v := g.visible()
	h := g.hero()
	out := view{Seed: g.Seed, Diff: g.Diff, DiffName: diffNames[g.Diff], Hero: g.Hero, HeroName: h.Name,
		Depth: g.Depth, Depths: Depths, Turn: g.Turn, HP: g.HP, MaxHP: g.MaxHP, Might: g.Might, Guard: g.Guard,
		Harm: g.Harm, Gold: g.Gold, Kills: g.Kills, W: W, H: H, X: g.X, Y: g.Y, Foes: []foeView{},
		Pack: []packView{}, PackN: len(g.Pack), OnStairs: g.Map[g.me().i()] == tStairs, Log: append([]string{}, g.Log...),
		Over: g.Over, Hall: g.Hall}
	cells := make([][]byte, W*H)
	for i := range cells {
		c := []byte("    ")
		if g.Seen[i] == '1' {
			c[0] = g.Map[i]
			if c[0] == tTrap {
				c[0] = tFloor
			}
			c[1] = 'r'
			if v[i] {
				c[1] = 'v'
			}
		}
		cells[i] = c
	}
	for _, it := range g.Items {
		if i := (pos{it.X, it.Y}).i(); g.Seen[i] == '1' {
			cells[i][2] = itemCode[it.Kind]
		}
	}
	for _, f := range g.Foes {
		p := pos{f.X, f.Y}
		if !v[p.i()] {
			continue
		}
		fk := foeKinds[f.Kind]
		cells[p.i()][2] = byte('a' + f.Kind)
		if f.Awake {
			cells[p.i()][2] = byte('A' + f.Kind)
		}
		fv := foeView{Kind: fk.ID, Name: fk.Name, X: f.X, Y: f.Y, HP: f.HP, Max: foeMax(f.Kind, g.Diff),
			Harm: foeHarm(f.Kind, g.Diff), Might: fk.Might, Guard: fk.Guard, Awake: f.Awake, FromX: -1, FromY: -1}
		if from := (pos{f.FX, f.FY}); from.in() && from != p {
			cells[from.i()][3] = 'x'
			fv.FromX, fv.FromY = from.X, from.Y
		}
		out.Foes = append(out.Foes, fv)
	}
	cells[g.me().i()][2] = '@'
	out.Cells = make([]string, W*H)
	for i, c := range cells {
		out.Cells[i] = string(c)
	}
	count := map[string]int{}
	for _, p := range g.Pack {
		count[p]++
	}
	for _, k := range []string{"potion", "spark", "light"} {
		if count[k] > 0 {
			out.Pack = append(out.Pack, packView{Kind: k, Name: itemNames[k], N: count[k]})
		}
	}
	out.CanRest = g.Over == "" && !g.foesInSight(v) && g.HP < g.MaxHP
	// The status: what the last action brought, at most its last two lines (the bar holds two).
	if n := min(max(g.Fresh, 1), 2, len(g.Log)); n > 0 {
		out.Status = strings.Join(g.Log[len(g.Log)-n:], " ")
	}
	for _, hk := range heroes {
		out.Heroes = append(out.Heroes, heroView{ID: hk.ID, Name: hk.Name, About: hk.About})
	}
	tail := " Dungeon " + strconv.Itoa(g.Seed) + ", " + diffNames[g.Diff] + "."
	switch g.Over {
	case "win":
		out.Story = "You lifted the heart stone on depth " + strconv.Itoa(Depths) + " after " + strconv.Itoa(g.Turn) +
			" turns. You slew " + strconv.Itoa(g.Kills) + " foes and found " + strconv.Itoa(g.Gold) + " gold." + tail
		out.Status = "You won." + tail
	case "loss":
		out.Story = "Your " + strings.ToLower(h.Name) + " fell on depth " + strconv.Itoa(g.Depth) + " of " + strconv.Itoa(Depths) +
			" after " + strconv.Itoa(g.Turn) + " turns. Cause: " + g.Cause + ". You slew " + strconv.Itoa(g.Kills) +
			" foes and found " + strconv.Itoa(g.Gold) + " gold." + tail
		out.Status = "The run is over." + tail
	}
	return out
}

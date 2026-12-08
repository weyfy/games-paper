package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"gamespaper/games/conquest"
	"gamespaper/kit/table"
)

// Isles (pack G5) between two tablet helpers and a real room over loopback, with a third seat the room plays.

type ilView struct {
	You     int `json:"you"`
	Turn    int `json:"turn"`
	Round   int `json:"round"`
	Phase   string
	Left    int `json:"left"`
	Players []struct {
		Tablet bool `json:"tablet"`
	} `json:"players"`
	Regions []struct {
		Owner  int   `json:"owner"`
		Armies int   `json:"armies"`
		Nb     []int `json:"nb"`
	} `json:"regions"`
	Can struct {
		Seat   int  `json:"seat"`
		Place  bool `json:"place"`
		Attack bool `json:"attack"`
		Throw  int  `json:"throw"`
	} `json:"can"`
	Log  []string `json:"log"`
	Over bool     `json:"over"`
	Won  int      `json:"won"`
	Link penLink
}

func (v ilView) idle() bool { return !v.Can.Place && !v.Can.Attack && v.Can.Throw == 0 }

// Two helpers play a whole short game of Isles with a tablet seat of level 2. Both screens show the whole map
// and the same armies; each screen holds only its own choices; the room refuses a step of the other device, a
// placing on a region of another seat and more armies than are left.
func TestTwoHelpersIsles(t *testing.T) {
	old := table.Pause
	table.Pause = 0
	defer func() { table.Pause = old }()
	a, b := pairPen(t, conquest.Def(), `{"mode":"linked","dice":"tablet","length":"short","players":[`+
		`{"side":"near","colour":0},{"side":"far","colour":1},{"side":"left","colour":2,"tablet":true,"level":2}]}`)
	tbs := []*penTablet{a, b}
	steps, refusedOther, refusedHostile, sameMap := 0, 0, 0, 0
	turns, lastKey := 0, ""
	attacksThisTurn := 0
	var vs [2]ilView
	deadline := time.Now().Add(120 * time.Second)
	for time.Now().Before(deadline) {
		for i, tb := range tbs {
			vs[i] = ilView{}
			json.Unmarshal([]byte(tb.raw()), &vs[i])
			if vs[i].You != i {
				t.Fatalf("device %d: the view says you=%d", i, vs[i].You)
			}
			// The whole map: every region with its owner and armies, on both screens.
			if len(vs[i].Regions) != conquest.N || len(vs[i].Players) != 3 {
				t.Fatalf("device %d sees %d regions and %d seats", i, len(vs[i].Regions), len(vs[i].Players))
			}
			for r, x := range vs[i].Regions {
				if x.Owner < 0 || x.Owner > 2 || x.Armies < 1 {
					t.Fatalf("device %d: region %d shows owner %d with %d armies", i, r, x.Owner, x.Armies)
				}
			}
			// Each screen holds only its own choices.
			if vs[i].Can.Seat != i && !vs[i].idle() {
				t.Fatalf("device %d's screen holds the choices of seat %d: %+v", i, vs[i].Can.Seat, vs[i].Can)
			}
		}
		// When both screens show the same moment, they show the same map.
		if reflect.DeepEqual(vs[0].Log, vs[1].Log) {
			if !reflect.DeepEqual(vs[0].Regions, vs[1].Regions) {
				t.Fatalf("the two screens show two maps at the same moment")
			}
			sameMap++
		}
		if key := fmt.Sprint(vs[0].Round, "/", vs[0].Turn); key != lastKey {
			turns, lastKey, attacksThisTurn = turns+1, key, 0
		}
		if vs[0].Over && vs[1].Over {
			break
		}
		d := -1
		for i := range tbs {
			if vs[i].Can.Seat == i && !vs[i].idle() {
				d = i
			}
		}
		if d < 0 { // the room's tablet seat thinks, or a view is on its way
			time.Sleep(5 * time.Millisecond)
			continue
		}
		me, other, v := tbs[d], tbs[1-d], vs[d]
		if refusedOther < 3 {
			if note := other.refused(`{"end":true}`); !strings.Contains(note, "wait") {
				t.Fatalf("device %d ended the turn of device %d: note %q", 1-d, d, note)
			}
			refusedOther++
		}
		own := -1 // the own region with the most armies next to another seat
		for r, x := range v.Regions {
			if x.Owner != d {
				continue
			}
			for _, n := range x.Nb {
				if v.Regions[n].Owner != d && (own < 0 || x.Armies > v.Regions[own].Armies) {
					own = r
				}
			}
		}
		switch {
		case v.Can.Place:
			if refusedHostile < 4 {
				foe := -1
				for r, x := range v.Regions {
					if x.Owner != d {
						foe = r
					}
				}
				if note := me.refused(fmt.Sprintf(`{"place":{"at":%d,"n":1}}`, foe)); note == "" {
					t.Fatalf("device %d placed an army on region %d of seat %d", d, foe, v.Regions[foe].Owner)
				}
				if note := me.refused(fmt.Sprintf(`{"place":{"at":%d,"n":%d}}`, own, v.Left+1)); note == "" {
					t.Fatalf("device %d placed %d armies with %d left", d, v.Left+1, v.Left)
				}
				refusedHostile += 2
			}
			me.act(fmt.Sprintf(`{"place":{"at":%d,"n":%d}}`, own, v.Left))
		case v.Can.Attack && own >= 0 && v.Regions[own].Armies >= 3 && attacksThisTurn < 12:
			to := -1
			for _, n := range v.Regions[own].Nb {
				if v.Regions[n].Owner != d && (to < 0 || v.Regions[n].Armies < v.Regions[to].Armies) {
					to = n
				}
			}
			me.act(fmt.Sprintf(`{"attack":{"from":%d,"to":%d,"dice":%d}}`, own, to, min(3, v.Regions[own].Armies-1)))
			attacksThisTurn++
		default:
			me.act(`{"end":true}`)
		}
		steps++
	}
	if !vs[0].Over || !vs[1].Over {
		t.Fatalf("no end after %d steps and %d turns", steps, turns)
	}
	if vs[0].Won != vs[1].Won || !reflect.DeepEqual(vs[0].Regions, vs[1].Regions) {
		t.Fatalf("the two screens show two ends: won %d and %d", vs[0].Won, vs[1].Won)
	}
	if refusedOther < 3 || refusedHostile < 4 || sameMap < 10 {
		t.Fatalf("too little checked: %d steps of the other device, %d hostile steps, %d same moments",
			refusedOther, refusedHostile, sameMap)
	}
	t.Logf("a linked short game: %d device steps, %d turns, round %d, won by seat %d; %d same moments",
		steps, turns, vs[0].Round, vs[0].Won, sameMap)
}

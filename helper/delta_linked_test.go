package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"gamespaper/games/delta"
	"gamespaper/kit/cards"
)

// River delta (pack G8) between two tablet helpers and a real room over loopback.

type dlView struct {
	You    int  `json:"you"`
	Round  int  `json:"round"`
	Turn   int  `json:"turn"`
	MyTurn bool `json:"myTurn"`
	Tiles  []struct {
		Good  int    `json:"good"`
		Open  bool   `json:"open"`
		Wet   bool   `json:"wet"`
		Owner int    `json:"owner"`
		Hall  bool   `json:"hall"`
		Hut   string `json:"hut"`
	} `json:"tiles"`
	Boats   []int    `json:"boats"`
	BoatWhy []string `json:"boatWhy"`
	Players []struct {
		Goods  *[4]int `json:"goods"`
		Count  int     `json:"count"`
		Shells int     `json:"shells"`
	} `json:"players"`
	Orders []struct {
		ID  int    `json:"id"`
		Why string `json:"why"`
	} `json:"orders"`
	Offers int `json:"offers"`
	Offer  *struct {
		From int    `json:"from"`
		Why  string `json:"why"`
	} `json:"offer"`
	Events []json.RawMessage `json:"events"`
	Over   bool              `json:"over"`
	Won    int               `json:"won"`
	Link   penLink
}

// Two helpers play a whole short game of River delta. Each screen shows the whole delta, its own goods in full
// and the other's only as a count; the room refuses a step of the device not on turn and a hut where none may
// stand; an offer from one device is answered on the other.
func TestTwoHelpersDelta(t *testing.T) {
	old := cards.Pause
	cards.Pause = 0
	defer func() { cards.Pause = old }()
	a, b := pairPen(t, delta.Def(), `{"mode":"linked","level":1,"short":true}`)
	tbs := []*penTablet{a, b}
	steps, refusedOther, refusedHostile, sameBoard, offers, answers := 0, 0, 0, 0, 0, 0
	lastKey, offeredAt := "", ""
	var vs [2]dlView
	deadline := time.Now().Add(120 * time.Second)
	for time.Now().Before(deadline) {
		for i, tb := range tbs {
			vs[i] = dlView{}
			json.Unmarshal([]byte(tb.raw()), &vs[i])
			v := vs[i]
			if v.You != i {
				t.Fatalf("device %d: the view says you=%d", i, v.You)
			}
			if len(v.Tiles) != 24 || len(v.Players) != 2 {
				t.Fatalf("device %d sees %d tiles and %d players", i, len(v.Tiles), len(v.Players))
			}
			// The own goods in full; the other's only as a count, until the end.
			own, other := v.Players[i], v.Players[1-i]
			if own.Goods == nil || !v.Over && other.Goods != nil {
				t.Fatalf("device %d: own goods %v, the other's %v", i, own.Goods, other.Goods)
			}
			for t2, x := range v.Tiles {
				if !x.Open && x.Good != -1 {
					t.Fatalf("device %d: face-down tile %d shows good %d", i, t2, x.Good)
				}
			}
		}
		// The same moment on both screens shows the same delta.
		if reflect.DeepEqual(vs[0].Events, vs[1].Events) && vs[0].Round == vs[1].Round && vs[0].Turn == vs[1].Turn {
			for t2 := range vs[0].Tiles {
				x, y := vs[0].Tiles[t2], vs[1].Tiles[t2]
				if x.Good != y.Good || x.Open != y.Open || x.Wet != y.Wet || x.Owner != y.Owner || x.Hall != y.Hall {
					t.Fatalf("the two screens show tile %d in two ways: %+v and %+v", t2, x, y)
				}
			}
			if !reflect.DeepEqual(vs[0].Boats, vs[1].Boats) {
				t.Fatalf("the two screens show two sets of boats")
			}
			if vs[0].Players[1].Count != vs[1].Players[1].Count || vs[0].Players[0].Count != vs[1].Players[0].Count {
				t.Fatalf("the two screens count the goods in two ways")
			}
			sameBoard++
		}
		if vs[0].Over && vs[1].Over {
			break
		}
		d := -1
		for i := range tbs {
			v := vs[i]
			if v.Offer != nil && v.Offer.From != i || v.Offer == nil && v.MyTurn {
				d = i
			}
		}
		if d < 0 { // a view is on its way
			time.Sleep(5 * time.Millisecond)
			continue
		}
		me, v := tbs[d], vs[d]
		if refusedOther < 3 && v.Offer == nil {
			if note := tbs[1-d].refused(`{"end":true}`); !strings.Contains(strings.ToLower(note), "wait") {
				t.Fatalf("device %d ended the turn of device %d: note %q", 1-d, d, note)
			}
			refusedOther++
		}
		key := fmt.Sprint(v.Round, "/", v.Turn)
		if key != lastKey {
			lastKey = key
			if refusedHostile < 4 {
				for t2, x := range v.Tiles {
					if x.Hut != "" {
						if note := me.refused(fmt.Sprintf(`{"hut":%d}`, t2)); note == "" {
							t.Fatalf("device %d built a hut on tile %d: %q", d, t2, x.Hut)
						}
						refusedHostile++
						break
					}
				}
			}
		}
		own := v.Players[d].Goods
		hut, boat, order := -1, -1, -1
		for t2, x := range v.Tiles {
			if x.Hut == "" {
				hut = t2
			}
		}
		for e, w := range v.BoatWhy {
			if w == "" {
				boat = e
			}
		}
		for _, o := range v.Orders {
			if o.Why == "" {
				order = o.ID
			}
		}
		switch {
		case v.Offer != nil && v.Offer.From != d:
			if v.Offer.Why == "" {
				me.act(`{"accept":true}`)
			} else {
				me.act(`{"refuse":true}`)
			}
			answers++
		case order >= 0:
			me.act(fmt.Sprintf(`{"deliver":%d}`, order))
		case hut >= 0:
			me.act(fmt.Sprintf(`{"hut":%d}`, hut))
		case boat >= 0:
			me.act(fmt.Sprintf(`{"boat":%d}`, boat))
		case v.Offers > 0 && offeredAt != key && own != nil && *own != [4]int{}:
			// Reed or fish for clay. A deal whose start tiles pay only clay and salt leaves a seat without
			// reed and fish for the whole game: it then offers what it has for reed.
			give, want := `[1,0,0,0]`, `[0,1,0,0]`
			switch {
			case own[0] > 0:
			case own[2] > 0:
				give = `[0,0,1,0]`
			case own[1] > 0:
				give, want = `[0,1,0,0]`, `[1,0,0,0]`
			default:
				give, want = `[0,0,0,1]`, `[1,0,0,0]`
			}
			me.act(`{"give":` + give + `,"want":` + want + `}`)
			offeredAt = key
			offers++
		default:
			me.act(`{"end":true}`)
		}
		steps++
	}
	if !vs[0].Over || !vs[1].Over {
		t.Fatalf("no end after %d steps", steps)
	}
	if vs[0].Won != vs[1].Won {
		t.Fatalf("the two screens show two ends: won %d and %d", vs[0].Won, vs[1].Won)
	}
	if refusedOther < 3 || refusedHostile < 2 || sameBoard < 10 || offers < 2 || answers < 2 {
		t.Fatalf("too little checked: %d steps of the other device, %d hostile steps, %d same moments, %d offers, %d answers",
			refusedOther, refusedHostile, sameBoard, offers, answers)
	}
	t.Logf("a linked short game: %d device steps, %d offers answered on the other tablet, won by seat %d; %d same moments",
		steps, answers, vs[0].Won, sameBoard)
}

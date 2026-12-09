package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"gamespaper/games/market"
	"gamespaper/kit/table"
)

// Harbour market between two tablet helpers and a real room over loopback, with a third seat the room plays.

type mkCan struct {
	Roll     bool  `json:"roll"`
	Buy      bool  `json:"buy"`
	Pass     bool  `json:"pass"`
	Bid      []int `json:"bid"`
	Build    []int `json:"build"`
	Sell     []int `json:"sell"`
	Loan     []int `json:"loan"`
	Repay    []int `json:"repay"`
	Offer    bool  `json:"offer"`
	Answer   bool  `json:"answer"`
	Counter  bool  `json:"counter"`
	Withdraw bool  `json:"withdraw"`
	End      bool  `json:"end"`
	Seat     int   `json:"seat"`
}

type mkView struct {
	You     int    `json:"you"`
	Due     int    `json:"due"`
	Phase   string `json:"phase"`
	RoundIn int    `json:"roundIn"`
	Season  int    `json:"season"`
	Places  []struct {
		Owner int `json:"owner"`
	} `json:"places"`
	Offer *struct {
		From int `json:"from"`
		To   int `json:"to"`
	} `json:"offer"`
	Auction *struct {
		Place int `json:"place"`
	} `json:"auction"`
	Can  mkCan `json:"can"`
	Over bool  `json:"over"`
	Log  []string
	Link penLink
}

// idle is true when a view offers no choice at all.
func (c mkCan) idle() bool {
	return !c.Roll && !c.Buy && !c.Pass && len(c.Bid) == 0 && len(c.Build) == 0 && len(c.Sell) == 0 &&
		len(c.Loan) == 0 && len(c.Repay) == 0 && !c.Offer && !c.Answer && !c.Counter && !c.Withdraw && !c.End
}

// step names the moment a view shows: the phase, who is due, the round and season, and the log.
func (v mkView) step() string {
	return fmt.Sprintf("%s due %d round %d season %d log %q", v.Phase, v.Due, v.RoundIn, v.Season, v.Log)
}

// refused sends an action and waits for the room's answer; it returns the note (empty: taken).
func (tb *penTablet) refused(a string) string {
	tb.t.Helper()
	tb.s.handle(inAct, `{"game":"`+tb.game+`","act":`+a+`}`)
	var v struct {
		Link penLink `json:"link"`
	}
	tb.wait("the answer", &v, func() bool { return !v.Link.Pending })
	return v.Link.Note
}

// Two helpers play the first rounds of a linked Harbour market with a tablet seat. Each screen holds only its
// own choices; the other device's actions are refused; a trade between the devices goes through the room.
func TestTwoHelpersMarket(t *testing.T) {
	old := table.Pause
	table.Pause = 0
	defer func() { table.Pause = old }()
	a, b := pairPen(t, market.Def(),
		`{"mode":"linked","length":"short","players":[{"colour":0},{"colour":1},{"colour":2,"tablet":true,"level":1}]}`)
	tbs := []*penTablet{a, b}
	steps, refusedOther, traded := 0, 0, false
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		var vs [2]mkView
		for i, tb := range tbs {
			json.Unmarshal([]byte(tb.raw()), &vs[i])
			if vs[i].You != i {
				t.Fatalf("device %d: the view says you=%d", i, vs[i].You)
			}
		}
		// Two seasons at least; on until the first trade (the dice may give device 0 no plot before), but not past
		// the short game's end.
		if vs[0].Over || vs[0].Season >= 2 && traded && steps >= 20 {
			break
		}
		// Each screen holds only its own choices.
		for i := range tbs {
			c := vs[i].Can
			if c.Seat != i && !c.idle() {
				t.Fatalf("device %d's screen holds choices of seat %d: %+v", i, c.Seat, c)
			}
			if c.Seat != i && c.Seat != -1 {
				t.Fatalf("device %d's screen names seat %d as its own", i, c.Seat)
			}
		}
		d := -1
		for i := range tbs {
			if vs[i].Can.Seat == i && !vs[i].Can.idle() {
				d = i
			}
		}
		if d < 0 { // the room's tablet seat thinks, or a view is on its way
			time.Sleep(5 * time.Millisecond)
			continue
		}
		me, other, c := tbs[d], tbs[1-d], vs[d].Can
		if refusedOther < 3 && c.Roll {
			if note := other.refused(`{"roll":[]}`); note == "" || !strings.Contains(note, "wait") {
				t.Fatalf("device %d rolled for device %d: note %q", 1-d, d, note)
			}
			refusedOther++
		}
		var act string
		switch {
		case c.Answer:
			act = `{"answer":"yes"}`
		case len(c.Bid) > 0:
			act = `{"bid":0}`
		case c.Roll:
			act = `{"roll":[]}`
		case c.Buy:
			act = `{"buy":true}`
		case c.Pass:
			act = `{"buy":false}`
		case c.Offer && !traded && d == 0 && hasPlot(vs[0], 0):
			p := firstPlot(vs[0], 0)
			act = `{"offer":{"to":1,"give":[` + itoa(p) + `],"get":[],"coins":-10}}`
			me.act(act)
			var vb mkView
			b.wait("the offer", &vb, func() bool { return vb.Offer != nil && vb.Can.Answer && vb.Can.Seat == 1 })
			if note := a.refused(`{"answer":"yes"}`); note == "" {
				t.Fatal("the offering device answered its own offer")
			}
			b.act(`{"answer":"yes"}`)
			a.wait("the trade", &vs[0], func() bool { return vs[0].Places[p].Owner == 1 })
			traded = true
			steps++
			continue
		case c.End:
			act = `{"end":true}`
		default:
			t.Fatalf("device %d has choices but none the test knows: %+v", d, c)
		}
		me.act(act)
		steps++
	}
	if steps < 20 || refusedOther < 3 || !traded {
		t.Fatalf("too little play: %d steps, %d refused, traded %v", steps, refusedOther, traded)
	}
	// Both screens agree on the board, once both show the same step: the room's tablet seat may still be playing,
	// and a view may still be on its way to one screen.
	var va, vb mkView
	sameStep := time.Now().Add(10 * time.Second)
	for {
		va, vb = mkView{}, mkView{}
		json.Unmarshal([]byte(a.raw()), &va)
		json.Unmarshal([]byte(b.raw()), &vb)
		if !va.Link.Pending && !vb.Link.Pending && va.step() == vb.step() {
			break
		}
		if time.Now().After(sameStep) {
			t.Fatalf("after 10 s the two screens still show different steps:\n%s\n%s", va.step(), vb.step())
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !reflect.DeepEqual(va.Places, vb.Places) {
		t.Fatalf("at the same step the two screens show different owners (%s)", va.step())
	}
	t.Logf("%d steps, %d actions of the wrong device refused, one trade between the devices", steps, refusedOther)
}

func hasPlot(v mkView, s int) bool { return firstPlot(v, s) >= 0 }

func firstPlot(v mkView, s int) int {
	for i, p := range v.Places {
		if p.Owner == s {
			return i
		}
	}
	return -1
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

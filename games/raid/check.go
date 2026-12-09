package raid

import (
	"encoding/json"
	"errors"

	"gamespaper/kit"
)

// CheckView checks a view that came over the network (a game room) before the screen gets it: the right
// fields, 64 cells per board with known codes, at most 16 boats a side, at most 60 moves to offer, short
// texts. A room that sends anything else is broken or not a game room; the page must never loop over its
// numbers.
func CheckView(raw json.RawMessage) error {
	var v view
	if err := kit.Decode(raw, &v); err != nil {
		return errors.New("not a Night raid view")
	}
	bad := errors.New("a Night raid view out of range")
	cell := func(n int) bool { return n >= 0 && n < Cells }
	switch {
	case v.Phase != "place" && v.Phase != "wait" && v.Phase != "play" && v.Phase != "over",
		v.Mode != "tablet" && v.Mode != "linked",
		v.Level < 1 || v.Level > levels, v.Seat < 0 || v.Seat > 1,
		v.Result != "" && v.Result != "win" && v.Result != "loss" && v.Result != "draw",
		len(v.Mine) != Cells, len(v.Known) != Cells, len(v.Theirs) != Cells,
		v.Fog == nil || len(v.Fog) > Cells, v.Targets == nil || len(v.Targets) > 4*Boats,
		v.Last == nil || (len(v.Last) != 0 && len(v.Last) != 2),
		v.Lines == nil || len(v.Lines) > 2, v.Lost == nil || len(v.Lost) > Boats,
		v.TheirLost == nil || len(v.TheirLost) > Boats,
		v.Left < 0 || v.Left > Boats, v.TheirLeft < 0 || v.TheirLeft > Boats,
		v.Moves < 0 || v.Moves > table.Cap, v.Cap != table.Cap,
		v.End == nil || len(v.End) > 5, v.Start == nil || (len(v.Start) != 0 && len(v.Start) != Cells),
		len(v.Status) > 200:
		return bad
	}
	mine, theirs := 0, 0
	for n := range Cells {
		if v.Mine[n] < -1 || v.Mine[n] > topRank || v.Theirs[n] < -1 || v.Theirs[n] > back {
			return bad
		}
		if v.Mine[n] >= 0 {
			mine++
		}
		if v.Theirs[n] >= 0 {
			theirs++
		}
		if v.Mine[n] >= 0 && v.Theirs[n] >= 0 {
			return bad
		}
	}
	if mine > Boats || theirs > Boats {
		return bad
	}
	for _, n := range append(append([]int{}, v.Fog...), v.Last...) {
		if !cell(n) {
			return bad
		}
	}
	for _, t := range v.Targets {
		if !cell(t.F) || !cell(t.T) || t.K < 0 || t.K > 2 {
			return bad
		}
	}
	for _, r := range v.Lost {
		if r < 0 || r > topRank {
			return bad
		}
	}
	for _, r := range v.TheirLost {
		if r < 0 || r > back {
			return bad
		}
	}
	for _, r := range v.Start {
		if r < -1 || (r > topRank && r < 10) || r > 10+topRank {
			return bad
		}
	}
	for _, l := range append(append([]string{}, v.Lines...), v.End...) {
		if len(l) > 300 {
			return bad
		}
	}
	for _, w := range v.Score {
		if w < 0 || w > 1_000_000 {
			return bad
		}
	}
	return nil
}

package seabattle

import (
	"encoding/json"
	"errors"

	"gamespaper/kit"
)

// CheckView checks a view that came over the network (a game room) before the screen gets it: the right
// fields, 100 cells per grid with known codes, at most 10 ships of length 1 to 5 on the grid, short texts.
// A room that sends anything else is broken or not a game room; the page must never loop over its numbers.
func CheckView(raw json.RawMessage) error {
	var v view
	if err := kit.Decode(raw, &v); err != nil {
		return errors.New("not a Sea battle view")
	}
	bad := errors.New("a Sea battle view out of range")
	switch {
	case v.Phase != "place" && v.Phase != "wait" && v.Phase != "play" && v.Phase != "over",
		v.Mode != "tablet" && v.Mode != "linked",
		v.Level < 1 || v.Level > levels, v.Seat < 0 || v.Seat > 1,
		v.Result != "" && v.Result != "win" && v.Result != "loss",
		len(v.Mine) != Cells, len(v.Theirs) != Cells,
		v.Ships == nil || len(v.Ships) > len(fleet),
		v.Left == nil || len(v.Left) > len(fleet), v.MyLeft == nil || len(v.MyLeft) > len(fleet),
		v.LastIn == nil || len(v.LastIn) > Cells, v.LastOut < -1 || v.LastOut >= Cells,
		v.Shots < 0 || v.Shots > Cells, len(v.Status) > 200:
		return bad
	}
	for n := range Cells {
		if v.Mine[n] < ownWater || v.Mine[n] > ownSunk || v.Theirs[n] < unknown || v.Theirs[n] > revealed {
			return bad
		}
	}
	for _, s := range v.Ships {
		if s.Len < 1 || s.Len > 5 || s.At < -1 || s.At >= Cells || s.Dir < 0 || s.Dir > 1 {
			return bad
		}
	}
	for _, l := range append(append([]int{}, v.Left...), v.MyLeft...) {
		if l < 1 || l > 5 {
			return bad
		}
	}
	for _, c := range v.LastIn {
		if c < 0 || c >= Cells {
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

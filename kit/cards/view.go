package cards

import (
	"errors"
	"unicode/utf8"

	"gamespaper/kit"
)

// Common is the part of a seat's view that every card game shares. Embed it in the game's view.
// It holds the own hand and only counts of hidden cards: never a face of the other hand or of the stock.
type Common struct {
	Phase      string `json:"phase"` // "play" or "over"
	Mode       string `json:"mode"`
	Level      int    `json:"level"`
	Seat       int    `json:"seat"`
	MyTurn     bool   `json:"myTurn"`
	Hand       []Card `json:"hand"`       // my hand, in screen order
	TheirCount int    `json:"theirCount"` // cards in the other hand
	StockCount int    `json:"stockCount"`
	Shown      []Card `json:"shown"` // the other hand, only once the deal is over and the game shows hands
	Status     string `json:"status"`
	Result     string `json:"result"` // "", "win", "loss" or "draw"
	Again      bool   `json:"again"`
	TheyAgain  bool   `json:"theyAgain"`
	Score      [2]int `json:"score"` // mine, theirs
}

// Limits of a view, for CheckView.
const (
	MaxText = 300 // a status or line of text, in bytes
)

// CheckCommon tests the shared part of a view that came from a game room.
func (c *Common) CheckCommon(levels int) error { return c.checkCommon(levels, 1) }

func (c *Common) checkCommon(levels, copies int) error {
	ok := (c.Phase == "play" || c.Phase == "over") &&
		(c.Mode == Tablet || c.Mode == Linked || c.Mode == Same) &&
		c.Level >= 0 && c.Level <= levels && c.Seat >= 0 && c.Seat <= 1 &&
		c.TheirCount >= 0 && c.TheirCount <= Size && c.StockCount >= 0 && c.StockCount <= Size &&
		(c.Result == "" || c.Result == "win" || c.Result == "loss" || c.Result == "draw") &&
		c.Score[0] >= 0 && c.Score[1] >= 0 && c.Score[0] <= MaxWins && c.Score[1] <= MaxWins
	if !ok {
		return errors.New("bad view")
	}
	if err := CheckListCopies(c.Hand, Size, copies); err != nil {
		return err
	}
	if err := CheckListCopies(c.Shown, Size, copies); err != nil {
		return err
	}
	return CheckText(c.Status)
}

// CheckText tests one line of text of a view.
func CheckText(s string) error {
	if len(s) > MaxText || !utf8.ValidString(s) {
		return errors.New("bad text")
	}
	return nil
}

// CheckIndexes tests a list of places in a list of n.
func CheckIndexes(xs []int, n int) error {
	if len(xs) > Size {
		return errors.New("too many places")
	}
	for _, x := range xs {
		if x < 0 || x >= n {
			return errors.New("bad place")
		}
	}
	return nil
}

// DecodeView reads a view from a room strictly: unknown fields and trailing data are errors.
func DecodeView(b []byte, v any) error {
	if len(b) > 64<<10 {
		return errors.New("view too large")
	}
	return kit.Decode(b, v)
}

// Common fills the shared part of a seat's view from the match and the deal.
func (m *Match) Common(seat int, over bool, winner int, myTurn bool, hand []Card, theirs int, stock int) Common {
	c := Common{Phase: "play", Mode: m.Mode, Level: m.Level, Seat: seat, MyTurn: myTurn && !over,
		Hand: hand, TheirCount: theirs, StockCount: stock, Shown: []Card{},
		Again: m.Again[seat], TheyAgain: m.Again[1-seat], Score: [2]int{m.Wins[seat], m.Wins[1-seat]}}
	if c.Hand == nil {
		c.Hand = []Card{}
	}
	if over {
		c.Phase = "over"
		switch {
		case winner < 0:
			c.Result = "draw"
		case winner == seat:
			c.Result = "win"
		default:
			c.Result = "loss"
		}
	}
	return c
}

// WantAgain notes that seat asks for the next deal; true when the deal should start now (both asked in a
// linked game, at once otherwise).
func (m *Match) WantAgain(seat int) bool {
	m.Again[seat] = true
	if m.Mode != Linked || m.Again[1-seat] {
		m.Again = [2]bool{}
		return true
	}
	return false
}

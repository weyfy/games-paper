package link_test

import (
	"context"
	"testing"
	"time"

	"gamespaper/link"
)

// stopAskThenLook: Ben asks Anna, the ask is stopped on its way (the tablet woke), Ben takes it back, and his look
// at the lobby reaches the room before the stopped ask does. Then the room opens the stopped question.
func stopAskThenLook(t *testing.T) (g *gatedRoom, anna, ben *link.Hall, annaID int) {
	t.Helper()
	g = startGated(t)
	anna, ben, annaID = annaAndBen(t, g)
	askAnna(t, ben, annaID)
	gt := g.holdBefore(t, "/api/lobby/ask")
	ctx, cancel := context.WithCancel(context.Background())
	got := sendHeld(t, ben, gt, ctx)
	cancel()
	if apply := <-got; apply != nil {
		t.Fatal("a stopped step gave its answer")
	}
	ben.Wake()
	ben.TakeBack()
	safeStep(t, ben) // the look: no question in the room yet
	if v := ben.View(); ben.Pending() || v.Asked != nil {
		t.Fatalf("after the look: pending %v, asked %+v", ben.Pending(), v.Asked)
	}
	gt.open()
	select {
	case <-gt.done:
	case <-time.After(5 * time.Second):
		t.Fatal("the room never did the stopped ask")
	}
	return g, anna, ben, annaID
}

// The question the room opened late is taken back without a tap: both screens clear.
func TestHallStoppedAskOpenedAfterTheLookIsTakenBack(t *testing.T) {
	_, anna, ben, _ := stopAskThenLook(t)
	for range 3 {
		safeStep(t, ben)
		if v := ben.View(); v.Asked != nil || ben.Asking("seabattle") {
			t.Fatalf("Ben's screen shows the question he took back: %+v", v.Asked)
		}
	}
	noQuestion(t, anna, ben)
}

// A new question to the same person for the same game is wanted: it stays open.
func TestHallAskAgainAfterAStoppedAskIsNotTakenBack(t *testing.T) {
	g, anna, ben, annaID := stopAskThenLook(t)
	noQuestion(t, anna, ben)
	g.skip(time.Minute) // the room takes one question a minute from a tablet
	askAnna(t, ben, annaID)
	hallUntil(t, ben, "Ben's ask sent", func(link.HallView) bool { return !ben.Pending() })
	hallUntil(t, anna, "Anna sees the new question", func(v link.HallView) bool { return len(v.Asks) == 1 })
	for range 3 {
		safeStep(t, ben)
		safeStep(t, anna)
	}
	if v := ben.View(); v.Asked == nil || v.Asked.State != link.AskOpen || len(anna.View().Asks) != 1 {
		t.Fatalf("the new question was taken back: Ben %+v, Anna %+v", v.Asked, anna.View().Asks)
	}
}

// L4: Ben's open question, then Ben taps take back. Until the room has the take back, his screen no longer shows
// the question; once it has, Anna's screen is clear too.
func TestHallViewHidesAQuestionBeingTakenBack(t *testing.T) {
	g := startGated(t)
	anna, ben, annaID := annaAndBen(t, g)
	askAnna(t, ben, annaID)
	hallUntil(t, ben, "Ben's question open", func(v link.HallView) bool { return v.Asked != nil && !ben.Pending() })
	ben.TakeBack()
	if !ben.Pending() {
		t.Fatal("no take back queued")
	}
	if v := ben.View(); v.Asked != nil {
		t.Fatalf("the question shows while its take back waits: %+v", v.Asked)
	}
	noQuestion(t, anna, ben)
}

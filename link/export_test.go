package link

import (
	"context"
	"sync"
	"testing"
	"time"
)

// FastRetries makes the back-off and the wait after a switch short for one test.
func FastRetries(t *testing.T) {
	ob, ow := backoff, startWait
	backoff = []time.Duration{0, time.Millisecond, time.Millisecond, time.Millisecond, time.Millisecond, time.Millisecond}
	startWait = time.Millisecond
	t.Cleanup(func() { backoff, startWait = ob, ow })
}

// NoPacing is for tests whose room holds a view only briefly: no view request waits for a token.
func NoPacing(t *testing.T) {
	old := viewRefill
	viewRefill = 0
	t.Cleanup(func() { viewRefill = old })
}

// SetPacing sets the token bucket's numbers for one test.
func SetPacing(t *testing.T, burst int, refill time.Duration) {
	ob, or := viewBurst, viewRefill
	viewBurst, viewRefill = burst, refill
	t.Cleanup(func() { viewBurst, viewRefill = ob, or })
}

// VClock is a virtual clock: the link's sleeps pass at once and move it on.
type VClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *VClock) Now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.t }

// Advance moves the clock on by d; Set moves it to t, if t is later.
func (c *VClock) Advance(d time.Duration) { c.mu.Lock(); c.t = c.t.Add(d); c.mu.Unlock() }
func (c *VClock) Set(t time.Time) {
	c.mu.Lock()
	if t.After(c.t) {
		c.t = t
	}
	c.mu.Unlock()
}

// FakeClock puts the link on a virtual clock for one test: no test waits for real.
func FakeClock(t *testing.T) *VClock {
	c := &VClock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	oc, os := clock, sleep
	clock = c.Now
	sleep = func(ctx context.Context, d time.Duration) bool {
		if d > 0 {
			c.Advance(d)
		}
		return ctx.Err() == nil
	}
	t.Cleanup(func() { clock, sleep = oc, os })
	return c
}

// Fails is the count of failed requests in a row.
func Fails(r *Remote) int { return r.fail }

// Burst and Refill are the pacing's numbers.
func Burst() int            { return viewBurst }
func Refill() time.Duration { return viewRefill }

// PaceWait is how long the next view request would wait for a token now.
func PaceWait(r *Remote) time.Duration { return r.pace.wait(clock()) }

// BackLife is backLife for the tests outside the package.
const BackLife = backLife

// ShiftClock moves the link's clock on by d for the rest of one test.
func ShiftClock(t *testing.T, d time.Duration) {
	old := clock
	clock = func() time.Time { return old().Add(d) }
	t.Cleanup(func() { clock = old })
}

// BackedCount is the count of questions the hall remembers as taken back while their send was stopped.
func (h *Hall) BackedCount() int { return len(h.backed) }

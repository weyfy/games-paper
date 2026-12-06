package blunder

import (
	"testing"
	"time"
)

// The tables are filled once per app start; the report scales this time to the tablet.
func TestInitTime(t *testing.T) {
	start := time.Now()
	Init()
	t.Logf("Init: %v", time.Since(start))
}

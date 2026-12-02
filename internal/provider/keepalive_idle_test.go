package provider

import (
	"testing"
	"time"
)

// a sign-in nothing waits on is tried again, but far less often than one a
// caller is waiting for: #1885 counted eight tries in thirty-six minutes.
func TestKeepAliveIdleBackoffWaitsLonger(t *testing.T) {
	for n := 1; n <= 10; n++ {
		busy, idle := keepAliveBackoff(n), keepAliveIdleBackoff(n)
		if idle < busy {
			t.Fatalf("try %d: idle %v is sooner than busy %v", n, idle, busy)
		}
	}
	if got := keepAliveIdleBackoff(1); got != time.Minute {
		t.Fatalf("first try %v, want a minute", got)
	}
	if got := keepAliveIdleBackoff(100); got != 24*time.Hour {
		t.Fatalf("capped at %v, want a day", got)
	}
	// eight tries: the busy one is still within the half hour it was
	if got := keepAliveBackoff(8); got != 30*time.Minute {
		t.Fatalf("busy cap %v, want thirty minutes", got)
	}
	if got := keepAliveIdleBackoff(8); got != 128*time.Minute {
		t.Fatalf("idle after eight tries %v, want 128 minutes", got)
	}
}

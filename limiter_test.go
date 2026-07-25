package main

import (
	"testing"
	"time"
)

func TestAllowConsumesBurst(t *testing.T) {
	limiter, err := NewLimiter(1, 2)
	if err != nil {
		t.Fatalf("new limiter: %v", err)
	}
	now := time.Unix(1700000000, 0)
	limiter.now = func() time.Time { return now }

	first := limiter.Allow("alpha")
	second := limiter.Allow("alpha")
	third := limiter.Allow("alpha")
	if !first.Allowed || !second.Allowed {
		t.Fatalf("first two requests should pass: %+v %+v", first, second)
	}
	if third.Allowed {
		t.Fatalf("third request should be rejected: %+v", third)
	}
	if third.Rejected != 1 {
		t.Fatalf("rejected count = %d, want 1", third.Rejected)
	}
}

func TestRefillAfterElapsedTime(t *testing.T) {
	limiter, err := NewLimiter(2, 1)
	if err != nil {
		t.Fatalf("new limiter: %v", err)
	}
	now := time.Unix(1700000000, 0)
	limiter.now = func() time.Time { return now }

	if !limiter.Allow("alpha").Allowed {
		t.Fatal("initial request should pass")
	}
	if limiter.Allow("alpha").Allowed {
		t.Fatal("empty bucket should reject")
	}
	now = now.Add(500 * time.Millisecond)
	if !limiter.Allow("alpha").Allowed {
		t.Fatal("refilled bucket should allow")
	}
	if limiter.Allow("alpha").Allowed {
		t.Fatal("bucket should be empty again")
	}
}

func TestKeysAreIsolated(t *testing.T) {
	limiter, err := NewLimiter(1, 1)
	if err != nil {
		t.Fatalf("new limiter: %v", err)
	}
	now := time.Unix(1700000000, 0)
	limiter.now = func() time.Time { return now }

	if !limiter.Allow("alpha").Allowed {
		t.Fatal("alpha should start with a token")
	}
	if limiter.Allow("alpha").Allowed {
		t.Fatal("alpha should be empty")
	}
	if !limiter.Allow("beta").Allowed {
		t.Fatal("beta should have its own token")
	}
}

func TestSnapshotSortsKeysAndTotals(t *testing.T) {
	limiter, err := NewLimiter(1, 2)
	if err != nil {
		t.Fatalf("new limiter: %v", err)
	}
	now := time.Unix(1700000000, 0)
	limiter.now = func() time.Time { return now }

	limiter.Allow("beta")
	limiter.Allow("alpha")
	limiter.Allow("alpha")
	limiter.Allow("alpha")

	snap := limiter.Snapshot()
	if snap.Allowed != 3 || snap.Rejected != 1 {
		t.Fatalf("totals = %d/%d, want 3/1", snap.Allowed, snap.Rejected)
	}
	if len(snap.Keys) != 2 {
		t.Fatalf("keys = %d, want 2", len(snap.Keys))
	}
	if snap.Keys[0].Key != "alpha" || snap.Keys[1].Key != "beta" {
		t.Fatalf("keys are not sorted: %+v", snap.Keys)
	}
}

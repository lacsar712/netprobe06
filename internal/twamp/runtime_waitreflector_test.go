package twamp

import (
	"context"
	"testing"
	"time"
)

// TestWaitReflectorZeroDurationReturnsEarly guards the d<=0 fast path: it must
// not block for the wait window and should surface the current ctx error.
func TestWaitReflectorZeroDurationReturnsEarly(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	start := time.Now()
	err := WaitReflector(ctx, 0)
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected ctx error for zero duration")
	}
	if elapsed > 50*time.Millisecond {
		t.Fatalf("zero duration should not wait, elapsed=%s", elapsed)
	}
}

// TestWaitReflectorCompletesWithoutCancel confirms the normal completion path:
// when ctx is never cancelled, WaitReflector blocks roughly for d and returns
// nil (ctx.Err() of an uncancelled context).
func TestWaitReflectorCompletesWithoutCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	start := time.Now()
	err := WaitReflector(ctx, 80*time.Millisecond)
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("expected nil error on normal completion, got %v", err)
	}
	if elapsed < 60*time.Millisecond {
		t.Fatalf("normal completion should wait for the window, elapsed=%s", elapsed)
	}
}

// TestWaitReflectorPreCancelledReturnsEarly ensures an already-cancelled ctx
// returns promptly instead of sleeping the full window.
func TestWaitReflectorPreCancelledReturnsEarly(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	start := time.Now()
	err := WaitReflector(ctx, 600*time.Millisecond)
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected ctx error when pre-cancelled")
	}
	if elapsed > 50*time.Millisecond {
		t.Fatalf("pre-cancelled should return promptly, elapsed=%s", elapsed)
	}
}

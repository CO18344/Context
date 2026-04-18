package main

import (
	"context"
	"fmt"
	"time"
)

// The context package carries deadlines, cancellation signals, and
// request-scoped values across function calls and goroutines.
func main() {
	// Background() is the empty root context — the starting point.
	ctx := context.Background()

	setUser(ctx, "satviksingh")
	cancelOrder(ctx)
	setAutomaticCancelAfter(ctx, 2*time.Second)
}

// WithValue attaches a key/value pair to a context.
// Contexts are immutable — it returns a NEW context wrapping the parent.
func setUser(ctx context.Context, username string) {
	ctxWithUser := context.WithValue(ctx, "username", username)
	fmt.Println(ctxWithUser.Value("username"))
}

// WithCancel lets you manually signal "stop" — e.g. user clicks Stop.
func cancelOrder(ctx context.Context) {
	ctxWithCancel, cancel := context.WithCancel(ctx)

	// Trigger cancellation.
	cancel()

	// After cancel, Err() returns context.Canceled.
	fmt.Println(ctxWithCancel.Err())
}

// WithTimeout cancels the context automatically after the given duration.
func setAutomaticCancelAfter(ctx context.Context, timeout time.Duration) {
	ctxWithTimeOut, cancel := context.WithTimeout(ctx, timeout)
	// Always defer cancel() to release resources early.
	defer cancel()

	// Sleep longer than the timeout so the deadline fires first.
	time.Sleep(3 * time.Second)

	// Err() will be context.DeadlineExceeded.
	fmt.Println(ctxWithTimeOut.Err())
}

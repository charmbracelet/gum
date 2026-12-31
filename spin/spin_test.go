package spin

import (
	"context"
	"testing"
	"time"
)

func TestCommandStartRespectsContextCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	msg := commandStart([]string{"sleep", "30"}, ctx)()
	elapsed := time.Since(start)

	finish, ok := msg.(finishCommandMsg)
	if !ok {
		t.Fatalf("expected finishCommandMsg, got %T", msg)
	}
	if finish.status == 0 {
		t.Fatalf("expected non-zero status for a command killed by context, got %d", finish.status)
	}
	if elapsed > 10*time.Second {
		t.Fatalf("command was not terminated promptly after context cancellation (took %s)", elapsed)
	}
}

//go:build darwin || linux

package native

import (
	"context"
	"io"
	"testing"
)

func TestTimeoutSignal(t *testing.T) {
	r, w := io.Pipe()
	ctx := controlContext(r)
	go func() { _, _ = w.Write([]byte{1}); _ = w.Close() }()
	<-ctx.Done()
	if context.Cause(ctx) != context.DeadlineExceeded {
		t.Fatal(context.Cause(ctx))
	}
}

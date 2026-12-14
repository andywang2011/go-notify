package accept

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"

	"github.com/andywang2011/go-notify"
)

func TestRejected(t *testing.T) {
	base := errors.New("boom")
	got := Rejected(base)
	if !errors.Is(got, notify.ErrNotAccepted) || !errors.Is(got, base) {
		t.Fatalf("Rejected = %v", got)
	}
	if Rejected(nil) != nil {
		t.Fatal("nil must stay nil")
	}
	if again := Rejected(got); again != got {
		t.Fatal("already rejected errors must not be wrapped twice")
	}
}

func TestTransport(t *testing.T) {
	dial := &net.OpError{Op: "dial", Err: errors.New("refused")}
	if !errors.Is(Transport(dial), notify.ErrNotAccepted) {
		t.Fatal("a failed dial proves nothing was sent")
	}
	for _, err := range []error{io.ErrUnexpectedEOF, &net.OpError{Op: "read", Err: errors.New("reset")}, context.DeadlineExceeded, context.Canceled} {
		if errors.Is(Transport(err), notify.ErrNotAccepted) {
			t.Fatalf("%v may already have been accepted", err)
		}
	}
}

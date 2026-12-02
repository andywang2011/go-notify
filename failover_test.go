package notify_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/andywang2011/go-notify"
)

type stubChannel struct {
	err error
	n   *int
}

func (s stubChannel) Send(context.Context, notify.Message) error {
	if s.n != nil {
		*s.n++
	}
	return s.err
}

func TestFailoverSuccessOnSecond(t *testing.T) {
	var n int
	ch := notify.NewFailover(
		stubChannel{err: fmt.Errorf("down: %w", notify.ErrNotAccepted), n: &n},
		stubChannel{err: nil, n: &n},
	)
	if err := ch.Send(context.Background(), notify.Message{To: "+15551234567", Body: "hi"}); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("calls=%d want 2", n)
	}
}

func TestFailoverAllFail(t *testing.T) {
	ch := notify.NewFailover(
		stubChannel{err: errors.New("a")},
		stubChannel{err: errors.New("b")},
	)
	err := ch.Send(context.Background(), notify.Message{To: "x", Body: "y"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestFailoverDoesNotContinueUnlessNotAccepted(t *testing.T) {
	var second int
	ch := notify.NewFailover(
		stubChannel{err: errors.New("provider accepted then timed out")},
		stubChannel{n: &second},
	)
	err := ch.Send(context.Background(), notify.Message{To: "+1", Body: "otp", IdempotencyKey: "idem-1"})
	if err == nil {
		t.Fatal("ambiguous error must be returned to the caller")
	}
	if second != 0 {
		t.Fatalf("second channel was used (%d)", second)
	}
	if !strings.Contains(err.Error(), "provider accepted then timed out") {
		t.Fatalf("err = %v", err)
	}
}

func TestFailoverContinuesWhenNotAccepted(t *testing.T) {
	var gotKey string
	var n int
	ch := notify.NewFailover(
		stubChannel{err: fmt.Errorf("down: %w", notify.ErrNotAccepted), n: &n},
		keyChannel{n: &n, key: &gotKey},
	)
	err := ch.Send(context.Background(), notify.Message{To: "+1", Body: "otp", IdempotencyKey: "idem-1"})
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("calls=%d want 2", n)
	}
	if gotKey != "idem-1" {
		t.Fatalf("idempotency key = %q", gotKey)
	}
}

type keyChannel struct {
	n   *int
	key *string
}

func (k keyChannel) Send(_ context.Context, msg notify.Message) error {
	if k.n != nil {
		*k.n++
	}
	if k.key != nil {
		*k.key = msg.IdempotencyKey
	}
	return nil
}

func TestFailoverEmpty(t *testing.T) {
	ch := notify.NewFailover()
	if err := ch.Send(context.Background(), notify.Message{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestFailoverRespectsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ch := notify.NewFailover(stubChannel{})
	if err := ch.Send(ctx, notify.Message{To: "x"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
}

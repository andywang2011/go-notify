package notify_test

import (
	"context"
	"errors"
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
		stubChannel{err: errors.New("down"), n: &n},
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

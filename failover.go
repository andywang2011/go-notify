package notify

import (
	"context"
	"errors"
	"fmt"
)

// ErrNotAccepted means the channel did not accept the message.
// Failover tries the next channel only when errors.Is(err, ErrNotAccepted).
// Any other error is returned to the caller, including a send that already reached a provider.
var ErrNotAccepted = errors.New("notify: message was not accepted")

// Failover tries each Channel in order until one succeeds.
type Failover struct {
	channels []Channel
}

// NewFailover returns a Channel that attempts channels sequentially.
// Empty or all-nil channel lists return an error on Send.
func NewFailover(channels ...Channel) Channel {
	out := make([]Channel, 0, len(channels))
	for _, ch := range channels {
		if ch != nil {
			out = append(out, ch)
		}
	}
	return &Failover{channels: out}
}

// Send delivers msg via the first successful channel.
func (f *Failover) Send(ctx context.Context, msg Message) error {
	if f == nil || len(f.channels) == 0 {
		return errors.New("notify: failover has no channels")
	}
	var errs []error
	for i, ch := range f.channels {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := ch.Send(ctx, msg); err != nil {
			wrapped := fmt.Errorf("channel[%d]: %w", i, err)
			if errors.Is(err, ErrNotAccepted) {
				errs = append(errs, wrapped)
				continue
			}
			return wrapped
		}
		return nil
	}
	return errors.Join(errs...)
}

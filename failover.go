package notify

import (
	"context"
	"errors"
	"fmt"
)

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
			errs = append(errs, fmt.Errorf("channel[%d]: %w", i, err))
			continue
		}
		return nil
	}
	return errors.Join(errs...)
}

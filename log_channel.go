package notify

import (
	"context"
	"fmt"
	"io"

	"github.com/andywang2011/go-notify/internal/redact"
)

// LogChannel writes redacted JSON lines for local development.
type LogChannel struct {
	w io.Writer
}

// NewLogChannel returns a Channel that logs each Message to w with PII redacted.
// It is for local development: do not attach w to stdout or a log collector.
// Whether a log sink may run in a given deployment is the caller's decision.
func NewLogChannel(w io.Writer) Channel {
	if w == nil {
		w = io.Discard
	}
	return &LogChannel{w: w}
}

// Send writes a redacted copy of msg as one JSON object per line.
func (c *LogChannel) Send(ctx context.Context, msg Message) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	b, err := redact.Marshal(msg)
	if err != nil {
		return fmt.Errorf("notify: log encode: %w", err)
	}
	_, err = fmt.Fprintf(c.w, "%s\n", b)
	return err
}

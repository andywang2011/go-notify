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
// It does not know the deployment environment. Production and staging callers
// must use NewLogChannelForEnv, which refuses those environments unless
// allowInProduction is set. Do not attach the writer to stdout or a log collector.
func NewLogChannel(w io.Writer) Channel {
	if w == nil {
		w = io.Discard
	}
	return &LogChannel{w: w}
}

// NewLogChannelForEnv is the constructor for a named deployment.
// env "production" and "staging" return ErrLogSinkDisabled unless allowInProduction is true.
func NewLogChannelForEnv(w io.Writer, env string, allowInProduction bool) (Channel, error) {
	if err := AllowLogSink(env, allowInProduction); err != nil {
		return nil, err
	}
	return NewLogChannel(w), nil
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

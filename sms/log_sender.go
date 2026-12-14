package sms

import (
	"context"
	"fmt"
	"io"

	"github.com/andywang2011/go-notify/internal/redact"
)

type logSender struct {
	w io.Writer
}

// NewLogSender returns a Sender that writes redacted JSON lines to w.
// It is for local development: do not attach w to stdout or a log collector.
// Whether a log sink may run in a given deployment is the caller's decision.
func NewLogSender(w io.Writer) Sender {
	if w == nil {
		w = io.Discard
	}
	return &logSender{w: w}
}

// Send writes the message as one JSON object per line.
func (s *logSender) Send(_ context.Context, msg Message) error {
	if err := validateRecipient(msg.To); err != nil {
		return err
	}
	b, err := redact.Marshal(msg)
	if err != nil {
		return fmt.Errorf("log sender encode: %w", err)
	}
	_, err = fmt.Fprintf(s.w, "%s\n", b)
	return err
}

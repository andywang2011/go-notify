package sms

import (
	"context"
	"fmt"
	"io"

	"github.com/andywang2011/go-notify"
	"github.com/andywang2011/go-notify/internal/redact"
)

type logSender struct {
	w io.Writer
}

// NewLogSender returns a Sender that writes redacted JSON lines to w.
// It does not know the deployment environment. Production and staging callers
// must use NewLogSenderForEnv. Do not attach w to stdout or a log collector.
func NewLogSender(w io.Writer) Sender {
	if w == nil {
		w = io.Discard
	}
	return &logSender{w: w}
}

// NewLogSenderForEnv is the constructor for a named deployment.
// env "production" and "staging" return notify.ErrLogSinkDisabled unless allowInProduction is true.
func NewLogSenderForEnv(w io.Writer, env string, allowInProduction bool) (Sender, error) {
	if err := notify.AllowLogSink(env, allowInProduction); err != nil {
		return nil, err
	}
	return NewLogSender(w), nil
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

package notify

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode"
)

// LogChannel writes redacted JSON lines for local development.
type LogChannel struct {
	w io.Writer
}

// NewLogChannel returns a Channel that logs each Message to w with PII redacted.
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
	safe := Message{
		To:       redactRecipient(msg.To),
		Subject:  msg.Subject,
		Body:     redactBody(msg.Body),
		HTMLBody: redactBody(msg.HTMLBody),
		Locale:   msg.Locale,
		Meta:     redactMeta(msg.Meta),
		Headers:  msg.Headers,
	}
	b, err := json.Marshal(safe)
	if err != nil {
		return fmt.Errorf("notify: log encode: %w", err)
	}
	_, err = fmt.Fprintf(c.w, "%s\n", b)
	return err
}

func redactRecipient(to string) string {
	to = strings.TrimSpace(to)
	if to == "" {
		return ""
	}
	if strings.Contains(to, "@") {
		parts := strings.SplitN(to, "@", 2)
		local := parts[0]
		if len(local) <= 1 {
			return "*@" + parts[1]
		}
		return string(local[0]) + "***@" + parts[1]
	}
	digits := make([]rune, 0, len(to))
	for _, r := range to {
		if unicode.IsDigit(r) {
			digits = append(digits, r)
		}
	}
	if len(digits) >= 4 {
		return "***" + string(digits[len(digits)-4:])
	}
	return "***"
}

func redactBody(s string) string {
	if s == "" {
		return ""
	}
	if len(s) <= 8 {
		return "***"
	}
	return s[:4] + "***"
}

func redactMeta(meta map[string]string) map[string]string {
	if len(meta) == 0 {
		return nil
	}
	out := make(map[string]string, len(meta))
	for k, v := range meta {
		lk := strings.ToLower(k)
		if strings.Contains(lk, "token") || strings.Contains(lk, "secret") || strings.Contains(lk, "password") {
			out[k] = "***"
			continue
		}
		out[k] = v
	}
	return out
}

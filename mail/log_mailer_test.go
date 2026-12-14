package mail

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
)

func TestNewLogMailerNilWriter(t *testing.T) {
	m := NewLogMailer(nil)
	if err := m.Send(context.Background(), Message{
		From:     "dev@localhost",
		To:       []string{"a@b.c"},
		Subject:  "x",
		TextBody: "y",
	}); err != nil {
		t.Fatal(err)
	}
}

func TestLogMailerValidation(t *testing.T) {
	m := NewLogMailer(io.Discard)
	if err := m.Send(context.Background(), Message{}); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestLogMailerRedactsSecrets(t *testing.T) {
	var buf bytes.Buffer
	m := NewLogMailer(&buf)
	err := m.Send(context.Background(), Message{
		From:     "a@b.c",
		To:       []string{"ada@example.com"},
		Subject:  "code 654321",
		TextBody: "code 654321",
		HTMLBody: "<b>654321</b>",
		Headers:  map[string]string{"Authorization": "Bearer supersecret"},
	})
	if err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, leak := range []string{"654321", "supersecret", "code 654321"} {
		if strings.Contains(out, leak) {
			t.Fatalf("mail log leaked %q in %s", leak, out)
		}
	}
}

func TestLogMailerContextDone(t *testing.T) {
	var buf bytes.Buffer
	m := NewLogMailer(&buf)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := m.Send(ctx, Message{
		To:       []string{"a@b.c"},
		Subject:  "x",
		TextBody: "y",
	}); err == nil {
		t.Fatal("expected context error")
	}
}

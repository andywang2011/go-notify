package push

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/andywang2011/go-notify"
)

func TestLogSenderSuccess(t *testing.T) {
	var buf bytes.Buffer
	s := NewLogSender(&buf)
	err := s.Send(context.Background(), Message{
		Tokens: []string{"tok1"},
		Title:  "Hi",
		Body:   "There",
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "tok1") {
		t.Fatalf("token leaked: %s", buf.String())
	}
	if !strings.Contains(buf.String(), "***") {
		t.Fatalf("output = %q", buf.String())
	}
}

func TestLogSenderRedactsTokenAndBody(t *testing.T) {
	var buf bytes.Buffer
	s := NewLogSender(&buf)
	tok := "device-token-abcdefghijklmnopqrst"
	err := s.Send(context.Background(), Message{
		Tokens: []string{tok},
		Title:  "t",
		Body:   "code 654321",
	})
	if err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if strings.Contains(out, tok) || strings.Contains(out, "654321") {
		t.Fatalf("push log leaked: %s", out)
	}
}

func TestNewLogSenderForEnvRefusesProductionAndStaging(t *testing.T) {
	for _, env := range []string{"production", "staging"} {
		s, err := NewLogSenderForEnv(&bytes.Buffer{}, env, false)
		if s != nil || !errors.Is(err, notify.ErrLogSinkDisabled) {
			t.Fatalf("env %s: sender=%v err=%v", env, s, err)
		}
	}
	if _, err := NewLogSenderForEnv(&bytes.Buffer{}, "production", true); err != nil {
		t.Fatal(err)
	}
}

func TestLogSenderValidation(t *testing.T) {
	s := NewLogSender(nil)
	if err := s.Send(context.Background(), Message{}); err == nil {
		t.Fatal("expected validation error")
	}
}

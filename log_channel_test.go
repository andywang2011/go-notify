package notify

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestNewLogChannelForEnvRefusesProductionAndStaging(t *testing.T) {
	for _, env := range []string{"production", "staging"} {
		ch, err := NewLogChannelForEnv(&strings.Builder{}, env, false)
		if ch != nil || !errors.Is(err, ErrLogSinkDisabled) {
			t.Fatalf("env %s: channel=%v err=%v", env, ch, err)
		}
	}
	if _, err := NewLogChannelForEnv(&strings.Builder{}, "development", false); err != nil {
		t.Fatal(err)
	}
}

func TestLogChannelRedactsSubjectMetaAndHeaders(t *testing.T) {
	var buf strings.Builder
	ch := newLogChannel(&buf)
	err := ch.Send(context.Background(), Message{
		To:       "ada@example.com",
		Subject:  "code 654321",
		Body:     "Your verification code is 654321",
		HTMLBody: "<b>654321</b>",
		Headers:  map[string]string{"Authorization": "Bearer supersecret"},
		Meta:     map[string]string{"code": "654321", "phone": "+15551234567"},
	})
	if err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, leak := range []string{"654321", "supersecret", "15551234567", "code 654321"} {
		if strings.Contains(out, leak) {
			t.Fatalf("log channel leaked %q in %s", leak, out)
		}
	}
}

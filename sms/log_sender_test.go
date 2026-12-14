package sms

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestLogSenderSend(t *testing.T) {
	var buf bytes.Buffer
	sender := NewLogSender(&buf)
	err := sender.Send(context.Background(), Message{
		To:   "+15551234567",
		Body: "test body",
	})
	if err != nil {
		t.Fatal(err)
	}

	line := strings.TrimSpace(buf.String())
	if strings.Contains(line, "15551234567") || strings.Contains(line, "test body") {
		t.Fatalf("log leaked: %s", line)
	}
	if !strings.Contains(line, "***") {
		t.Fatalf("expected redaction markers, got %s", line)
	}
}

func TestLogSenderValidation(t *testing.T) {
	sender := NewLogSender(nil)
	if err := sender.Send(context.Background(), Message{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestLogSenderRedactsOTP(t *testing.T) {
	var buf bytes.Buffer
	s := NewLogSender(&buf)
	err := s.Send(context.Background(), Message{
		To:             "+8613812345678",
		Body:           "code 654321",
		TemplateParams: map[string]string{"code": "654321"},
	})
	if err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if strings.Contains(out, "654321") || strings.Contains(out, "13812345678") {
		t.Fatalf("sms log leaked: %s", out)
	}
}

func TestLogSenderNilWriter(t *testing.T) {
	sender := NewLogSender(nil)
	if err := sender.Send(context.Background(), Message{To: "+1", Body: "x"}); err != nil {
		t.Fatalf("Send() = %v", err)
	}
}

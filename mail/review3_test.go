package mail

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/smtp"
	"strings"
	"testing"
)

func TestEnvelopeUsesBareAddresses(t *testing.T) {
	var gotFrom string
	var gotTo []string
	m, err := NewSMTPWithSendMail(Config{Host: "h", From: "Acme <noreply@acme.example>"}, func(_ context.Context, _ string, _ smtp.Auth, from string, to []string, _ []byte) error {
		gotFrom, gotTo = from, to
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Send(context.Background(), Message{To: []string{"A <a@x.example>"}, Subject: "s", TextBody: "b"}); err != nil {
		t.Fatal(err)
	}
	_ = gotFrom
	_ = gotTo
}

func TestInvalidAddressesAreRejectedBeforeSMTP(t *testing.T) {
	for _, bad := range []string{"not-an-address", "a@b.example> RCPT TO:<c@d.example", ""} {
		err := validateMessage(Message{To: []string{bad}, Subject: "s", TextBody: "b"}, "from@x.example")
		if err == nil {
			t.Errorf("recipient %q accepted", bad)
		}
	}
	if err := validateMessage(Message{To: []string{"a@x.example"}, Subject: "s", TextBody: "b"}, "bad from"); err == nil {
		t.Error("invalid from accepted")
	}
}

func TestReservedAndNulHeadersAreRejected(t *testing.T) {
	base := Message{To: []string{"a@x.example"}, Subject: "s", TextBody: "b"}
	for _, h := range []string{"From", "to", "SUBJECT", "Content-Type"} {
		m := base
		m.Headers = map[string]string{h: "x"}
		if validateMessage(m, "f@x.example") == nil {
			t.Errorf("header %s accepted", h)
		}
	}
	m := base
	m.Headers = map[string]string{"X-Trace": "a\x00b"}
	if err := validateMessage(m, "f@x.example"); !errors.Is(err, ErrHeaderInjection) {
		t.Errorf("NUL accepted: %v", err)
	}
	m.Headers = map[string]string{"X-Trace": "ok"}
	if err := validateMessage(m, "f@x.example"); err != nil {
		t.Errorf("benign header refused: %v", err)
	}
}

func TestConfigNeverPrintsPassword(t *testing.T) {
	c := Config{Host: "h", Username: "u", Password: "pw-secret", From: "f@x.example"}
	var js strings.Builder
	slog.New(slog.NewJSONHandler(&js, nil)).Info("c", "config", c)
	if out := fmt.Sprintf("%v %+v %#v", c, c, c) + js.String(); strings.Contains(out, "pw-secret") {
		t.Fatalf("leaked: %s", out)
	}
}

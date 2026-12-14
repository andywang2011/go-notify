package sms

import (
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestTwilioBaseURLMustBeHTTPS(t *testing.T) {
	for base, ok := range map[string]bool{"": true, "https://api.twilio.com": true, "http://127.0.0.1:1": true, "http://api.twilio.com": false, "api.twilio.com": false} {
		c := TwilioConfig{AccountSID: "AC1", AuthToken: "t", From: "+15550001111", BaseURL: base}
		if err := c.Validate(); (err == nil) != ok {
			t.Errorf("%q: %v", base, err)
		}
	}
}

func TestConfigsNeverPrintSecrets(t *testing.T) {
	var js strings.Builder
	l := slog.New(slog.NewJSONHandler(&js, nil))
	tc := TwilioConfig{AccountSID: "AC1", AuthToken: "tw-secret", From: "+1"}
	ac := AliyunConfig{AccessKeyID: "id", AccessKeySecret: "ak-secret", SignName: "s"}
	l.Info("t", "c", tc)
	l.Info("a", "c", ac)
	if out := fmt.Sprintf("%v %+v %#v %v %#v", tc, tc, tc, ac, ac) + js.String(); strings.Contains(out, "tw-secret") || strings.Contains(out, "ak-secret") {
		t.Fatalf("leaked: %s", out)
	}
}

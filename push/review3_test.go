package push

import (
	"context"
	"testing"
)

func TestBaseURLMustBeHTTPS(t *testing.T) {
	for base, ok := range map[string]bool{"": true, "https://fcm.googleapis.com": true, "http://localhost:1": true, "http://fcm.googleapis.com": false} {
		if err := (FCMConfig{ProjectID: "p", TokenProvider: stubProvider{}, BaseURL: base}).Validate(); (err == nil) != ok {
			t.Errorf("fcm %q: %v", base, err)
		}
		if err := (APNsConfig{BundleID: "b", TokenProvider: stubProvider{}, BaseURL: base}).Validate(); (err == nil) != ok {
			t.Errorf("apns %q: %v", base, err)
		}
	}
}

func TestCustomDataCannotReplaceAps(t *testing.T) {
	p := buildAPNsPayload(Message{Title: "t", Body: "b", Data: map[string]string{"aps": "evil", "k": "v"}})
	if _, ok := p["aps"].(map[string]interface{}); !ok {
		t.Fatalf("aps replaced: %#v", p["aps"])
	}
	if p["k"] != "v" {
		t.Fatalf("custom key lost: %#v", p)
	}
}

func TestValidateMessageDoesNotRewriteCallerTokens(t *testing.T) {
	toks := []string{"  abc  "}
	if err := validateMessage(Message{Tokens: toks, Title: "t"}); err != nil {
		t.Fatal(err)
	}
	if toks[0] != "  abc  " {
		t.Fatalf("caller slice modified: %q", toks[0])
	}
}

type stubProvider struct{}

func (stubProvider) AccessToken(_ context.Context) (string, error) { return "tok", nil }

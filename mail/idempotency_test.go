package mail

import (
	"net/mail"
	"strings"
	"testing"
)

func messageID(t *testing.T, msg Message) string {
	t.Helper()
	raw, err := buildRawMessage("noreply@example.com", msg)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := mail.ReadMessage(strings.NewReader(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	return parsed.Header.Get("Message-Id")
}

// S-113: the same key gives the same Message-ID, so a retry can be recognised.
func TestS113_MessageIDFollowsIdempotencyKey(t *testing.T) {
	base := Message{To: []string{"a@example.com"}, Subject: "s", TextBody: "b"}
	withKey := base
	withKey.IdempotencyKey = "order-7"
	if got := messageID(t, withKey); got != "<order-7@example.com>" {
		t.Fatalf("Message-ID = %q", got)
	}
	withKey.IdempotencyKey = "\u8ba2\u5355 7 <x>\r\n" // non-ASCII input (Chinese for "order")
	got := messageID(t, withKey)
	if got != messageID(t, withKey) || !strings.HasSuffix(got, "@example.com>") || strings.ContainsAny(got[1:len(got)-1], "<> \r\n") {
		t.Fatalf("unsafe key must be hashed into a stable id, got %q", got)
	}
	withKey.Headers = map[string]string{"Message-ID": "<own@example.com>"}
	if got := messageID(t, withKey); got != "<own@example.com>" {
		t.Fatalf("an explicit header wins, got %q", got)
	}
	if got := messageID(t, base); got != "" {
		t.Fatalf("no key, no Message-ID: %q", got)
	}
}

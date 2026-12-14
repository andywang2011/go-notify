package push

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/andywang2011/go-notify"
)

func TestNewAPNsInvalidConfig(t *testing.T) {
	_, err := NewAPNs(APNsConfig{})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestAPNsSendSuccess(t *testing.T) {
	var topic, auth string
	var payload map[string]interface{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		topic = r.Header.Get("apns-topic")
		if !strings.HasPrefix(r.URL.Path, "/3/device/") {
			t.Errorf("path = %q", r.URL.Path)
		}
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &payload)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	sender, err := NewAPNs(APNsConfig{
		BundleID:      "com.example.app",
		TokenProvider: staticToken("signed-jwt"),
		BaseURL:       srv.URL,
		HTTPClient:    srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}

	err = sender.Send(context.Background(), Message{
		Tokens: []string{"abc123"},
		Title:  "Alert",
		Body:   "Message",
		Data:   map[string]string{"deeplink": "/home"},
	})
	if err != nil {
		t.Fatalf("Send() = %v", err)
	}
	if auth != "bearer signed-jwt" {
		t.Errorf("Authorization = %q", auth)
	}
	if topic != "com.example.app" {
		t.Errorf("apns-topic = %q", topic)
	}
	aps, _ := payload["aps"].(map[string]interface{})
	if aps == nil {
		t.Fatalf("payload = %v", payload)
	}
}

func TestAPNsErrorOmitsDeviceTokenAndBody(t *testing.T) {
	const tok = "abcdef0123456789abcdef0123456789"
	doer := apnsDoer(func(r *http.Request) (*http.Response, error) {
		return nil, &url.Error{Op: r.Method, URL: r.URL.String(), Err: context.DeadlineExceeded}
	})
	sender, err := NewAPNs(APNsConfig{
		BundleID:      "app.demo",
		TokenProvider: staticToken("jwt"),
		BaseURL:       "https://api.push.apple.com",
		HTTPClient:    doer,
	})
	if err != nil {
		t.Fatal(err)
	}
	err = sender.Send(context.Background(), Message{Tokens: []string{tok}, Title: "t", Body: "b"})
	if err == nil {
		t.Fatal("expected error")
	}
	if strings.Contains(err.Error(), tok) {
		t.Fatalf("apns error leaked device token: %v", err)
	}
	if !strings.Contains(err.Error(), "api.push.apple.com") {
		t.Fatalf("error should keep host, got %v", err)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
}

func TestAPNsAPIErrorKeepsReasonNotBody(t *testing.T) {
	const tok = "abcdef0123456789abcdef0123456789"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"reason":"BadDeviceToken","detail":"token `+tok+` code 654321"}`)
	}))
	t.Cleanup(srv.Close)
	sender, err := NewAPNs(APNsConfig{
		BundleID:      "app.demo",
		TokenProvider: staticToken("jwt"),
		BaseURL:       srv.URL,
		HTTPClient:    srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	err = sender.Send(context.Background(), Message{Tokens: []string{tok}, Title: "t", Body: "b"})
	if err == nil {
		t.Fatal("expected error")
	}
	msg := err.Error()
	if strings.Contains(msg, tok) || strings.Contains(msg, "654321") {
		t.Fatalf("apns error echoed body: %v", err)
	}
	if !strings.Contains(msg, "400") || !strings.Contains(msg, "BadDeviceToken") {
		t.Fatalf("error should keep status and reason, got %v", err)
	}
}

type apnsDoer func(*http.Request) (*http.Response, error)

func (f apnsDoer) Do(r *http.Request) (*http.Response, error) { return f(r) }

func TestAPNsWritesIdempotencyKey(t *testing.T) {
	var collapse string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		collapse = r.Header.Get("apns-collapse-id")
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	sender, err := NewAPNs(APNsConfig{
		BundleID:      "app.demo",
		TokenProvider: staticToken("jwt"),
		BaseURL:       srv.URL,
		HTTPClient:    srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	err = sender.Send(context.Background(), Message{
		Tokens: []string{"abc"}, Title: "t", Body: "b", IdempotencyKey: "idem-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if collapse != "idem-1" {
		t.Fatalf("apns-collapse-id = %q", collapse)
	}
}

func TestAPNsPartialFailureReportsAcceptedTokens(t *testing.T) {
	var n int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n++
		if n == 1 {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusGone)
		_, _ = io.WriteString(w, `{"reason":"Unregistered","detail":"secret-body-text"}`)
	}))
	t.Cleanup(srv.Close)
	sender, err := NewAPNs(APNsConfig{
		BundleID:      "app.demo",
		TokenProvider: staticToken("jwt"),
		BaseURL:       srv.URL,
		HTTPClient:    srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	err = sender.Send(context.Background(), Message{Tokens: []string{"tok-a", "tok-b"}, Title: "t", Body: "b"})
	var partial *PartialError
	if !errors.As(err, &partial) {
		t.Fatalf("got %v", err)
	}
	if len(partial.Accepted) != 1 || partial.Accepted[0] != "tok-a" {
		t.Fatalf("accepted = %#v", partial.Accepted)
	}
	if strings.Contains(err.Error(), "secret-body-text") || strings.Contains(err.Error(), "tok-a") {
		t.Fatalf("error leaked: %v", err)
	}
}

func TestAPNsSendHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusGone)
		_, _ = io.WriteString(w, `{"reason":"Unregistered"}`)
	}))
	t.Cleanup(srv.Close)

	sender, err := NewAPNs(APNsConfig{
		BundleID:      "com.app",
		TokenProvider: staticToken("jwt"),
		BaseURL:       srv.URL,
		HTTPClient:    srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}

	err = sender.Send(context.Background(), Message{Tokens: []string{"dead"}, Body: "x"})
	if err == nil || !strings.Contains(err.Error(), "410") {
		t.Fatalf("Send() = %v", err)
	}
}

// apnsByToken answers 200 or the given APNs reason depending on the device token in the path.
func apnsByToken(t *testing.T, reasons map[string]string) (Sender, *[]string) {
	t.Helper()
	var seen []string
	doer := apnsDoer(func(r *http.Request) (*http.Response, error) {
		tok := strings.TrimPrefix(r.URL.Path, "/3/device/")
		seen = append(seen, tok)
		if reason, bad := reasons[tok]; bad {
			status := 400
			if reason == "Unregistered" {
				status = 410
			} else if reason == "InternalServerError" {
				status = 500
			}
			return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(`{"reason":"` + reason + `"}`))}, nil
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(""))}, nil
	})
	s, err := NewAPNs(APNsConfig{BundleID: "app.demo", TokenProvider: staticToken("jwt"), HTTPClient: doer})
	if err != nil {
		t.Fatal(err)
	}
	return s, &seen
}

func TestAPNsDeadTokenDoesNotBlockTheBatch(t *testing.T) {
	s, seen := apnsByToken(t, map[string]string{"dead": "Unregistered"})
	err := s.Send(context.Background(), Message{Tokens: []string{"dead", "ok-1", "ok-2"}, Title: "t"})
	var partial *PartialError
	if !errors.As(err, &partial) {
		t.Fatalf("got %v", err)
	}
	if len(*seen) != 3 || len(partial.Accepted) != 2 || len(partial.Invalid) != 1 || partial.Invalid[0] != "dead" {
		t.Fatalf("seen=%v partial=%+v", *seen, partial)
	}
	if !errors.Is(err, ErrInvalidToken) || errors.Is(err, notify.ErrNotAccepted) {
		t.Fatalf("a partial send reports the dead token but is never retryable: %v", err)
	}
	if strings.Contains(err.Error(), "dead") {
		t.Fatalf("error leaked a token: %v", err)
	}
}

func TestAPNsAllTokensDeadIsInvalidTokenAndNotAccepted(t *testing.T) {
	s, _ := apnsByToken(t, map[string]string{"a": "BadDeviceToken", "b": "DeviceTokenNotForTopic"})
	err := s.Send(context.Background(), Message{Tokens: []string{"a", "b"}, Title: "t"})
	var inv *InvalidTokenError
	if !errors.As(err, &inv) || len(inv.Tokens) != 2 {
		t.Fatalf("got %v", err)
	}
	if !errors.Is(err, ErrInvalidToken) || !errors.Is(err, notify.ErrNotAccepted) {
		t.Fatalf("nothing was delivered, so failover may try again: %v", err)
	}
	if !strings.Contains(err.Error(), "BadDeviceToken") {
		t.Fatalf("provider reason is kept: %v", err)
	}
}

func TestAPNsFailureAfterAcceptHidesNotAccepted(t *testing.T) {
	s, _ := apnsByToken(t, map[string]string{"b": "InternalServerError"})
	err := s.Send(context.Background(), Message{Tokens: []string{"a", "b"}, Title: "t"})
	var partial *PartialError
	if !errors.As(err, &partial) || errors.Is(err, notify.ErrNotAccepted) {
		t.Fatalf("a refusal after an accept must not look retryable: %v", err)
	}
	if !strings.Contains(err.Error(), "InternalServerError") {
		t.Fatalf("provider reason is kept: %v", err)
	}
}

func TestAccessTokenFailureIsNotAccepted(t *testing.T) {
	s, _ := NewAPNs(APNsConfig{BundleID: "app.demo", TokenProvider: failingToken{}, HTTPClient: apnsDoer(func(*http.Request) (*http.Response, error) {
		t.Fatal("nothing may be sent without a token")
		return nil, nil
	})})
	if err := s.Send(context.Background(), Message{Tokens: []string{"a"}, Title: "t"}); !errors.Is(err, notify.ErrNotAccepted) {
		t.Fatalf("got %v", err)
	}
}

type failingToken struct{}

func (failingToken) AccessToken(context.Context) (string, error) { return "", errors.New("no token") }

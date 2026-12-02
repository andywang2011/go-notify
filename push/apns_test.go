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
		KeyID:         "KEY",
		TeamID:        "TEAM",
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
		KeyID: "K", TeamID: "T", BundleID: "app.demo",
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
		KeyID: "K", TeamID: "T", BundleID: "app.demo",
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
		KeyID: "K", TeamID: "T", BundleID: "app.demo",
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
		KeyID: "K", TeamID: "T", BundleID: "app.demo",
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
		KeyID: "K", TeamID: "T", BundleID: "com.app",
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

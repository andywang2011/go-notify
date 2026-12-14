package push

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/andywang2011/go-notify"
)

type staticToken string

func (s staticToken) AccessToken(context.Context) (string, error) {
	return string(s), nil
}

func TestNewFCMInvalidConfig(t *testing.T) {
	_, err := NewFCM(FCMConfig{})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestFCMSendSuccess(t *testing.T) {
	var gotAuth string
	var gotBody map[string]interface{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		if !strings.HasSuffix(r.URL.Path, "/messages:send") {
			t.Errorf("path = %q", r.URL.Path)
		}
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &gotBody)
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"name":"projects/p/messages/0"}`)
	}))
	t.Cleanup(srv.Close)

	sender, err := NewFCM(FCMConfig{
		ProjectID:     "my-project",
		TokenProvider: staticToken("oauth-token"),
		BaseURL:       srv.URL,
		HTTPClient:    srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}

	err = sender.Send(context.Background(), Message{
		Tokens:   []string{"device-a", "device-b"},
		Title:    "Hello",
		Body:     "World",
		Data:     map[string]string{"k": "v"},
		Platform: PlatformAndroid,
	})
	if err != nil {
		t.Fatalf("Send() = %v", err)
	}
	if gotAuth != "Bearer oauth-token" {
		t.Errorf("Authorization = %q", gotAuth)
	}
	msg, _ := gotBody["message"].(map[string]interface{})
	if msg == nil || msg["token"] != "device-b" {
		t.Errorf("last message token = %v", msg)
	}
}

func TestFCMSendHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"error":"bad token"}`)
	}))
	t.Cleanup(srv.Close)

	sender, err := NewFCM(FCMConfig{
		ProjectID:     "p",
		TokenProvider: staticToken("t"),
		BaseURL:       srv.URL,
		HTTPClient:    srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}

	err = sender.Send(context.Background(), Message{Tokens: []string{"x"}, Title: "t"})
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Fatalf("Send() = %v", err)
	}
}

func TestFCMPartialFailureReportsAcceptedTokens(t *testing.T) {
	var n int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n++
		if n == 1 {
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, `{}`)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, `{"error":{"status":"INTERNAL","message":"secret-body-text"}}`)
	}))
	t.Cleanup(srv.Close)
	sender, err := NewFCM(FCMConfig{
		ProjectID: "proj", TokenProvider: staticToken("ya29"), BaseURL: srv.URL, HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	err = sender.Send(context.Background(), Message{
		Tokens: []string{"tok-a", "tok-b"}, Title: "t", Body: "b",
	})
	var partial *PartialError
	if !errors.As(err, &partial) {
		t.Fatalf("got %v", err)
	}
	if len(partial.Accepted) != 1 || partial.Accepted[0] != "tok-a" {
		t.Fatalf("accepted = %#v", partial.Accepted)
	}
	if errors.Is(err, notify.ErrNotAccepted) {
		t.Fatal("partial accept must not be treated as not accepted")
	}
	if strings.Contains(err.Error(), "secret-body-text") || strings.Contains(err.Error(), "tok-a") {
		t.Fatalf("error leaked: %v", err)
	}
	if !strings.Contains(err.Error(), "500") || !strings.Contains(err.Error(), "INTERNAL") {
		t.Fatalf("error should keep status and vendor code, got %v", err)
	}
}

func TestFCMFirstFailureIsNotAccepted(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, `{"error":{"status":"INTERNAL","message":"secret-body-text"}}`)
	}))
	t.Cleanup(srv.Close)
	sender, err := NewFCM(FCMConfig{
		ProjectID: "proj", TokenProvider: staticToken("ya29"), BaseURL: srv.URL, HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	err = sender.Send(context.Background(), Message{Tokens: []string{"tok-a"}, Title: "t", Body: "b"})
	if !errors.Is(err, notify.ErrNotAccepted) {
		t.Fatalf("got %v", err)
	}
	if strings.Contains(err.Error(), "secret-body-text") {
		t.Fatalf("error leaked body: %v", err)
	}
}

func TestFCMWritesIdempotencyKey(t *testing.T) {
	var got map[string]interface{}
	var n int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &got)
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{}`)
	}))
	t.Cleanup(srv.Close)
	sender, err := NewFCM(FCMConfig{
		ProjectID: "proj", TokenProvider: staticToken("ya29"), BaseURL: srv.URL, HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	err = sender.Send(context.Background(), Message{
		Tokens: []string{"tok-a"}, Title: "t", Body: "b", IdempotencyKey: "idem-1", Platform: PlatformAndroid,
	})
	if err != nil {
		t.Fatal(err)
	}
	msg, _ := got["message"].(map[string]interface{})
	android, _ := msg["android"].(map[string]interface{})
	if android["collapse_key"] != "idem-1" || android["priority"] != "HIGH" {
		t.Fatalf("android = %#v", android)
	}
	apns, _ := msg["apns"].(map[string]interface{})
	headers, _ := apns["headers"].(map[string]interface{})
	if headers["apns-collapse-id"] != "idem-1" {
		t.Fatalf("apns = %#v", apns)
	}
	if n != 1 {
		t.Fatalf("requests = %d", n)
	}
}

func TestFCMRejectsLongIdempotencyKey(t *testing.T) {
	var n int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n++
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	sender, err := NewFCM(FCMConfig{
		ProjectID: "proj", TokenProvider: staticToken("ya29"), BaseURL: srv.URL, HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	key := strings.Repeat("k", 65)
	err = sender.Send(context.Background(), Message{Tokens: []string{"tok-a"}, Title: "t", IdempotencyKey: key})
	if err == nil || n != 0 {
		t.Fatalf("err=%v requests=%d", err, n)
	}
}

func TestFCMEmptyAccessToken(t *testing.T) {
	sender, err := NewFCM(FCMConfig{
		ProjectID:     "p",
		TokenProvider: staticToken("  "),
	})
	if err != nil {
		t.Fatal(err)
	}
	err = sender.Send(context.Background(), Message{Tokens: []string{"x"}, Body: "b"})
	if err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("Send() = %v", err)
	}
}

func TestFCMUnregisteredIsInvalidToken(t *testing.T) {
	doer := apnsDoer(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 404, Body: io.NopCloser(strings.NewReader(`{"error":{"status":"UNREGISTERED"}}`))}, nil
	})
	s, err := NewFCM(FCMConfig{ProjectID: "p", TokenProvider: staticToken("ya29"), HTTPClient: doer})
	if err != nil {
		t.Fatal(err)
	}
	err = s.Send(context.Background(), Message{Tokens: []string{"gone"}, Title: "t"})
	var inv *InvalidTokenError
	if !errors.As(err, &inv) || inv.Tokens[0] != "gone" || !errors.Is(err, notify.ErrNotAccepted) {
		t.Fatalf("got %v", err)
	}
}

func TestFCMOtherRefusalIsNotInvalidToken(t *testing.T) {
	doer := apnsDoer(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 503, Body: io.NopCloser(strings.NewReader(`{"error":{"status":"UNAVAILABLE"}}`))}, nil
	})
	s, _ := NewFCM(FCMConfig{ProjectID: "p", TokenProvider: staticToken("ya29"), HTTPClient: doer})
	err := s.Send(context.Background(), Message{Tokens: []string{"t1"}, Title: "t"})
	if errors.Is(err, ErrInvalidToken) || !errors.Is(err, notify.ErrNotAccepted) {
		t.Fatalf("got %v", err)
	}
}

package push

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/andywang2011/go-notify/internal/accept"
)

type apnsSender struct {
	bundleID      string
	baseURL       string
	tokenProvider AccessTokenProvider
	client        HTTPDoer
}

// NewAPNs creates an Apple Push Notification service sender from cfg.
func NewAPNs(cfg APNsConfig) (Sender, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	client := cfg.HTTPClient
	if client == nil {
		client = defaultHTTPClient()
	}
	return &apnsSender{
		bundleID:      cfg.BundleID,
		baseURL:       cfg.resolvedBaseURL(),
		tokenProvider: cfg.TokenProvider,
		client:        client,
	}, nil
}

// Send posts one notification request per device token.
func (s *apnsSender) Send(ctx context.Context, msg Message) error {
	if err := validateMessage(msg); err != nil {
		return err
	}

	jwt, err := s.tokenProvider.AccessToken(ctx)
	if err != nil {
		return accept.Rejected(fmt.Errorf("apns access token: %w", err))
	}
	if strings.TrimSpace(jwt) == "" {
		return accept.Rejected(errors.New("apns jwt is empty"))
	}
	if err := checkIdempotencyKey(msg.IdempotencyKey); err != nil {
		return err
	}

	return sendEach(msg.Tokens, func(deviceToken string) error {
		return s.sendOne(ctx, jwt, deviceToken, msg)
	})
}

func (s *apnsSender) sendOne(ctx context.Context, jwt, deviceToken string, msg Message) error {
	body, err := json.Marshal(buildAPNsPayload(msg))
	if err != nil {
		return fmt.Errorf("apns encode request: %w", err)
	}

	path := fmt.Sprintf(apnsDevicePathPattern, url.PathEscape(deviceToken))
	reqURL := s.baseURL + path
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("apns create request: %w", err)
	}
	req.Header.Set("Authorization", "bearer "+jwt)
	req.Header.Set("apns-topic", s.bundleID)
	req.Header.Set("apns-push-type", "alert")
	req.Header.Set("Content-Type", "application/json")
	if msg.IdempotencyKey != "" {
		req.Header.Set("apns-collapse-id", msg.IdempotencyKey)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return accept.Transport(apnsTransportError(endpointHost(s.baseURL), err))
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		reason := apnsReason(respBody)
		return refused(apnsDeadToken(reason), fmt.Errorf("apns api error: host %s: status %d: reason %s", endpointHost(s.baseURL), resp.StatusCode, reason))
	}
	return nil
}

var apnsReasonPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]{0,63}$`)

// apnsTransportError drops url.Error.URL. The path contains the device token.
func apnsTransportError(host string, err error) error {
	var ue *url.Error
	if errors.As(err, &ue) && ue.Err != nil {
		err = ue.Err
	}
	return fmt.Errorf("apns request: host %s: %w", host, err)
}

func endpointHost(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "unknown"
	}
	return u.Host
}

func apnsReason(body []byte) string {
	var parsed struct {
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "unknown"
	}
	if !apnsReasonPattern.MatchString(parsed.Reason) {
		return "unknown"
	}
	return parsed.Reason
}

// apnsDeadToken reports whether reason means the device token will never work
// for this app, so the caller should stop using it.
func apnsDeadToken(reason string) bool {
	switch reason {
	case "Unregistered", "BadDeviceToken", "DeviceTokenNotForTopic":
		return true
	}
	return false
}

func buildAPNsPayload(msg Message) map[string]interface{} {
	aps := map[string]interface{}{}
	if msg.Title != "" || msg.Body != "" {
		aps["alert"] = map[string]string{
			"title": msg.Title,
			"body":  msg.Body,
		}
	}
	aps["sound"] = "default"

	out := map[string]interface{}{
		"aps": aps,
	}
	for k, v := range msg.Data {
		if k == "aps" {
			continue // custom data must not replace the alert payload
		}
		out[k] = v
	}
	return out
}

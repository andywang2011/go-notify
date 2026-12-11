package push

import (
	"errors"
	"fmt"
	"strings"
)

const (
	// PlatformAndroid is the Android / FCM platform identifier.
	PlatformAndroid = "android"
	// PlatformIOS is the Apple / APNs platform identifier.
	PlatformIOS = "ios"
)

// Message is the outbound push payload shared by all providers.
type Message struct {
	// Tokens are device registration tokens (FCM) or APNs device tokens.
	Tokens []string
	// Title is the notification title shown to the user.
	Title string
	// Body is the notification body text.
	Body string
	// Data is custom key-value payload delivered to the app.
	Data map[string]string
	// Platform hints the target stack: "android", "ios", or empty for provider default.
	Platform string
	// IdempotencyKey is a caller-supplied key. When set, FCM copies it to
	// android.collapse_key and apns.headers.apns-collapse-id, and APNs copies it
	// to the apns-collapse-id header. Longer than 64 bytes is rejected.
	IdempotencyKey string
}

// PartialError is returned when at least one device token was accepted and a later token failed.
// Accepted lists those tokens. The error does not wrap notify.ErrNotAccepted, so a failover
// channel must not send the notification again. Error text does not include the token values.
type PartialError struct {
	Accepted []string
	Err      error
}

func (e *PartialError) Error() string {
	if e == nil {
		return "push: partial send"
	}
	return fmt.Sprintf("push: accepted %d token(s) before failure: %v", len(e.Accepted), e.Err)
}

func (e *PartialError) Unwrap() error { return e.Err }

func validateMessage(msg Message) error {
	if len(msg.Tokens) == 0 {
		return errors.New("push tokens are not set")
	}
	for i, tok := range msg.Tokens {
		if strings.TrimSpace(tok) == "" {
			return errors.New("push token is empty")
		}
		msg.Tokens[i] = strings.TrimSpace(tok)
	}
	if strings.TrimSpace(msg.Title) == "" && strings.TrimSpace(msg.Body) == "" && len(msg.Data) == 0 {
		return errors.New("push message must have title, body, or data")
	}
	return nil
}

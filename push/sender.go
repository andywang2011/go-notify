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

// ErrInvalidToken means the provider reported a device token as dead (FCM
// UNREGISTERED, APNs Unregistered / BadDeviceToken / DeviceTokenNotForTopic).
// Callers should stop using that token; InvalidTokenError and PartialError list them.
var ErrInvalidToken = errors.New("push: invalid device token")

// InvalidTokenError lists device tokens the provider reported as dead. It matches
// ErrInvalidToken. Error text does not include the token values.
type InvalidTokenError struct {
	Tokens []string
	// Err is the provider answer for the first dead token (status and reason).
	Err error
}

// Error reports how many device tokens the provider rejected, never the token
// values themselves.
func (e *InvalidTokenError) Error() string {
	if e == nil {
		return ErrInvalidToken.Error()
	}
	if e.Err != nil {
		return fmt.Sprintf("%s (%d token(s)): %v", ErrInvalidToken.Error(), len(e.Tokens), e.Err)
	}
	return fmt.Sprintf("%s (%d token(s))", ErrInvalidToken.Error(), len(e.Tokens))
}

// Unwrap returns the provider answer.
func (e *InvalidTokenError) Unwrap() error { return e.Err }

// Is reports whether target is ErrInvalidToken.
func (e *InvalidTokenError) Is(target error) bool { return target == ErrInvalidToken }

// PartialError is returned when at least one device token was accepted and the
// send did not fully succeed. Accepted lists the tokens that were accepted and
// Invalid those the provider reported as dead. Err is the failure that stopped
// the batch, or an *InvalidTokenError when only dead tokens remained. The error
// does not wrap notify.ErrNotAccepted, so a failover channel must not send the
// notification again. Error text does not include the token values.
type PartialError struct {
	Accepted []string
	Invalid  []string
	Err      error
}

// Error reports how many device tokens were accepted before the failure, never
// the token values themselves.
func (e *PartialError) Error() string {
	if e == nil {
		return "push: partial send"
	}
	return fmt.Sprintf("push: accepted %d token(s) before failure: %v", len(e.Accepted), e.Err)
}

// Unwrap returns Err, the failure that stopped the batch.
func (e *PartialError) Unwrap() error { return e.Err }

func validateMessage(msg Message) error {
	if len(msg.Tokens) == 0 {
		return errors.New("push tokens are not set")
	}
	for _, tok := range msg.Tokens {
		if strings.TrimSpace(tok) == "" {
			return errors.New("push token is empty")
		}
	}
	if strings.TrimSpace(msg.Title) == "" && strings.TrimSpace(msg.Body) == "" && len(msg.Data) == 0 {
		return errors.New("push message must have title, body, or data")
	}
	return nil
}

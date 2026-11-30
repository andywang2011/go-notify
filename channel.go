package notify

import "context"

// Channel delivers a notification through one transport.
type Channel interface {
	// Send delivers msg. It returns an error when validation or transport fails.
	Send(ctx context.Context, msg Message) error
}

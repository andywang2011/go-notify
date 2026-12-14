// Package accept classifies delivery errors for notify.Failover: it marks the
// failures that prove the provider did not take the message.
package accept

import (
	"context"
	"errors"
	"fmt"
	"net"

	"github.com/andywang2011/go-notify"
)

// Rejected marks err as a definite "not accepted": the provider answered with a
// refusal, or the request never reached it. Failover may then try the next channel.
func Rejected(err error) error {
	if err == nil || errors.Is(err, notify.ErrNotAccepted) {
		return err
	}
	return fmt.Errorf("%w: %w", notify.ErrNotAccepted, err)
}

// Transport classifies a transport error. Only a failed dial proves nothing was
// sent; a timeout or a reset after the request was written may still have been
// accepted, so those errors are returned unchanged.
func Transport(err error) error {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	var op *net.OpError
	if errors.As(err, &op) && op.Op == "dial" {
		return Rejected(err)
	}
	return err
}

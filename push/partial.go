package push

import (
	"errors"
	"fmt"
	"strings"

	"github.com/andywang2011/go-notify"
)

const maxIdempotencyKeyBytes = 64

func checkIdempotencyKey(key string) error {
	if len(key) > maxIdempotencyKeyBytes {
		return errors.New("push: idempotency key longer than 64 bytes")
	}
	return nil
}

// sendEach posts one token at a time. A failure before any accept is
// ErrNotAccepted. A failure after an accept is *PartialError and is not ErrNotAccepted.
func sendEach(tokens []string, sendOne func(token string) error) error {
	var accepted []string
	for _, tok := range tokens {
		tok = strings.TrimSpace(tok) // validateMessage no longer rewrites the caller's slice
		if err := sendOne(tok); err != nil {
			if len(accepted) == 0 {
				if errors.Is(err, notify.ErrNotAccepted) {
					return err
				}
				return fmt.Errorf("%w: %w", notify.ErrNotAccepted, err)
			}
			return &PartialError{Accepted: append([]string{}, accepted...), Err: err}
		}
		accepted = append(accepted, tok)
	}
	return nil
}

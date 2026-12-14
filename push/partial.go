package push

import (
	"errors"
	"fmt"
	"strings"

	"github.com/andywang2011/go-notify"
	"github.com/andywang2011/go-notify/internal/accept"
)

const maxIdempotencyKeyBytes = 64

func checkIdempotencyKey(key string) error {
	if len(key) > maxIdempotencyKeyBytes {
		return errors.New("push: idempotency key longer than 64 bytes")
	}
	return nil
}

// sendEach posts one token at a time.
//
// A token the provider reports as dead (ErrInvalidToken) is recorded and
// skipped, so one stale token cannot block the rest of the batch. Any other
// failure stops the loop. The result is:
//   - nil when every token was accepted;
//   - the failure itself when nothing was accepted (ErrNotAccepted only if it is
//     a definite refusal, see the senders);
//   - *InvalidTokenError (also ErrNotAccepted) when every token was dead;
//   - *PartialError when some token was accepted and another failed or was dead.
func sendEach(tokens []string, sendOne func(token string) error) error {
	var accepted, invalid []string
	var firstInvalid error
	for _, tok := range tokens {
		tok = strings.TrimSpace(tok) // validateMessage no longer rewrites the caller's slice
		err := sendOne(tok)
		if err == nil {
			accepted = append(accepted, tok)
			continue
		}
		if errors.Is(err, ErrInvalidToken) {
			invalid = append(invalid, tok)
			if firstInvalid == nil {
				firstInvalid = err
			}
			continue
		}
		if len(accepted) == 0 && len(invalid) == 0 {
			return err
		}
		return &PartialError{Accepted: accepted, Invalid: invalid, Err: hideNotAccepted(err)}
	}
	switch {
	case len(invalid) == 0:
		return nil
	case len(accepted) == 0:
		return fmt.Errorf("%w: %w", notify.ErrNotAccepted, &InvalidTokenError{Tokens: invalid, Err: firstInvalid})
	default:
		return &PartialError{Accepted: accepted, Invalid: invalid, Err: hideNotAccepted(&InvalidTokenError{Tokens: invalid, Err: firstInvalid})}
	}
}

// hiddenNotAccepted keeps err's text and chain but makes errors.Is(.., ErrNotAccepted)
// false, so a partial send is never retried on another channel.
type hiddenNotAccepted struct{ err error }

func (h hiddenNotAccepted) Error() string { return h.err.Error() }

func (h hiddenNotAccepted) Is(target error) bool {
	return target != notify.ErrNotAccepted && errors.Is(h.err, target)
}

func hideNotAccepted(err error) error {
	if errors.Is(err, notify.ErrNotAccepted) {
		return hiddenNotAccepted{err: err}
	}
	return err
}

// refused builds the error for a non-2xx provider answer. The provider said no,
// so it is a definite ErrNotAccepted; dead marks a token the caller should drop.
func refused(dead bool, err error) error {
	if dead {
		err = fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}
	return accept.Rejected(err)
}

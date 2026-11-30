package notify

import (
	"errors"
	"strings"
	"unicode"
)

// ErrInvalidE164 is returned when a phone number is not basic E.164.
var ErrInvalidE164 = errors.New("notify: invalid E.164 phone number")

// ValidateE164 checks a basic E.164 phone number: optional leading '+', then
// 1–15 digits with the first digit in 1–9. It does not call a carrier API.
func ValidateE164(phone string) error {
	s := strings.TrimSpace(phone)
	if s == "" {
		return ErrInvalidE164
	}
	if s[0] == '+' {
		s = s[1:]
	}
	if len(s) < 1 || len(s) > 15 {
		return ErrInvalidE164
	}
	for i, r := range s {
		if !unicode.IsDigit(r) {
			return ErrInvalidE164
		}
		if i == 0 && r == '0' {
			return ErrInvalidE164
		}
	}
	return nil
}

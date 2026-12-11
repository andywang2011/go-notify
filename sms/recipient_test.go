package sms

import "testing"

// SEC-007: recipients are checked before anything is sent to a provider.
func TestValidateRecipient(t *testing.T) {
	for _, ok := range []string{"+15551234567", "13800138000", "13800138000,13900139000"} {
		if err := validateRecipient(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "not-a-phone", "+0123", "13800138000,x", "+１５５５", "1234567890123456"} {
		if err := validateRecipient(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

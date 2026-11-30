package notify_test

import (
	"errors"
	"testing"

	"github.com/andywang2011/go-notify"
)

func TestValidateE164(t *testing.T) {
	cases := []struct {
		in      string
		wantErr bool
	}{
		{"+15551234567", false},
		{"15551234567", false},
		{"+8613800138000", false},
		{"", true},
		{"+", true},
		{"+0123", true},
		{"+1abc", true},
		{"+" + "1234567890123456", true}, // 16 digits
		{"  +15551234567  ", false},
	}
	for _, tc := range cases {
		err := notify.ValidateE164(tc.in)
		if tc.wantErr && err == nil {
			t.Fatalf("%q: expected error", tc.in)
		}
		if !tc.wantErr && err != nil {
			t.Fatalf("%q: unexpected %v", tc.in, err)
		}
		if tc.wantErr && err != nil && !errors.Is(err, notify.ErrInvalidE164) {
			t.Fatalf("%q: got %v, want ErrInvalidE164", tc.in, err)
		}
	}
}

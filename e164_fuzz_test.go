package notify

import (
	"strings"
	"testing"
)

func FuzzValidateE164(f *testing.F) {
	for _, s := range []string{"+8613800138000", "13800138000", "", "+", "+0123", " +1 ", "+1234567890123456", "+１２３"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, in string) {
		if ValidateE164(in) != nil {
			return
		}
		s := strings.TrimPrefix(strings.TrimSpace(in), "+")
		if len(s) < 1 || len(s) > 15 || s[0] == '0' {
			t.Fatalf("accepted %q", in)
		}
		for i := 0; i < len(s); i++ {
			if s[i] < '0' || s[i] > '9' {
				t.Fatalf("accepted non-digit in %q", in)
			}
		}
	})
}

// Package redact masks notification fields before they are written to a log.
package redact

import (
	"encoding/json"
	"strings"
	"unicode"
)

// Marshal JSON-encodes v with subject, body, html, meta, headers, tokens,
// and template parameters replaced. Phone numbers and email addresses on
// to/from keep only a short hint.
func Marshal(v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var decoded any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return nil, err
	}
	return json.Marshal(walk(decoded, ""))
}

func walk(v any, key string) any {
	if key != "" && sensitive(key) {
		return "***"
	}
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, val := range x {
			if recipientKey(k) {
				out[k] = maskRecipientValue(val)
				continue
			}
			out[k] = walk(val, k)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			out[i] = walk(item, "")
		}
		return out
	default:
		return v
	}
}

func sensitive(key string) bool {
	lk := strings.ToLower(key)
	switch lk {
	case "subject", "body", "html", "htmlbody", "textbody", "meta", "headers",
		"token", "tokens", "templateparams", "templateparam", "password", "secret",
		"authorization", "otp", "code":
		return true
	}
	return strings.Contains(lk, "token") || strings.Contains(lk, "secret") ||
		strings.Contains(lk, "password") || strings.Contains(lk, "otp")
}

func recipientKey(key string) bool {
	switch strings.ToLower(key) {
	case "to", "from":
		return true
	default:
		return false
	}
}

func maskRecipientValue(v any) any {
	switch x := v.(type) {
	case string:
		return maskRecipient(x)
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			s, ok := item.(string)
			if !ok {
				out[i] = "***"
				continue
			}
			out[i] = maskRecipient(s)
		}
		return out
	default:
		return "***"
	}
}

func maskRecipient(to string) string {
	to = strings.TrimSpace(to)
	if to == "" {
		return ""
	}
	if strings.Contains(to, "@") {
		parts := strings.SplitN(to, "@", 2)
		local := parts[0]
		if len(local) <= 1 {
			return "*@" + parts[1]
		}
		return string(local[0]) + "***@" + parts[1]
	}
	digits := make([]rune, 0, len(to))
	for _, r := range to {
		if unicode.IsDigit(r) {
			digits = append(digits, r)
		}
	}
	if len(digits) >= 4 {
		return "***" + string(digits[len(digits)-4:])
	}
	return "***"
}

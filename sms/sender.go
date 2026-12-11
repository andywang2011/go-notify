package sms

import (
	"errors"
	"fmt"
	"strings"

	"github.com/andywang2011/go-notify"
)

// Message is the outbound SMS payload shared by all providers.
type Message struct {
	// To is the destination phone number in E.164 or provider-specific format.
	To string
	// Body is plain text content (used by Twilio and LogSender).
	Body string
	// TemplateCode is the provider template identifier (required for Aliyun).
	TemplateCode string
	// TemplateParams are template variable substitutions (Aliyun TemplateParam JSON).
	TemplateParams map[string]string
	// IdempotencyKey is the caller's id for this message; Aliyun receives it as OutId.
	IdempotencyKey string
}

// validateRecipient requires E.164 digits (the leading "+" is optional, as
// Aliyun takes bare domestic numbers). Aliyun also takes a comma-separated list.
func validateRecipient(to string) error {
	if strings.TrimSpace(to) == "" {
		return errors.New("sms recipient (to) is not set")
	}
	for _, one := range strings.Split(to, ",") {
		if err := notify.ValidateE164(one); err != nil {
			return fmt.Errorf("sms recipient: %w", err)
		}
	}
	return nil
}

package notify

// Message is a channel-agnostic notification envelope.
//
// Channel-specific fields (template codes, device tokens, MIME headers) belong
// in Meta or in the sms / mail / push subpackage Message types.
type Message struct {
	// To is the primary recipient (E.164 phone, email address, or device token).
	To string
	// Subject is used by mail-oriented channels.
	Subject string
	// Body is plain-text content.
	Body string
	// HTMLBody is optional HTML content for mail channels.
	HTMLBody string
	// Locale is a BCP 47 language tag reserved for future template selection.
	Locale string
	// Meta holds channel-specific extras (for example template_code, tokens).
	Meta map[string]string
	// Headers are optional transport or MIME headers.
	Headers map[string]string
	// IdempotencyKey is supplied by the caller. Failover forwards the same message,
	// so every channel sees the same key. Provider ports copy it into the field
	// that provider uses to coalesce or deduplicate a notification.
	IdempotencyKey string
}

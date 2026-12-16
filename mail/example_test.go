package mail_test

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/andywang2011/go-notify/mail"
)

// An address, subject or header that carries a CR or LF can append arbitrary
// SMTP headers — a Bcc to the attacker, a forged Reply-To. Any value that
// reaches an email must therefore be rejected, not sanitised, and this library
// does that for you whenever the data came from a user.
func ExampleMailer_Send_headerInjection() {
	// NewLogMailer takes no Config, so Message.From must be set here. A
	// real one built with NewSMTP falls back to Config.From.
	m := mail.NewLogMailer(io.Discard)
	ctx := context.Background()

	// A legitimate message goes out, with the recipient and body redacted in
	// the log.
	err := m.Send(ctx, mail.Message{
		From:     "no-reply@example.com",
		To:       []string{"user@example.com"},
		Subject:  "Welcome",
		TextBody: "Thanks for signing up.",
	})
	fmt.Println("accepted:", err == nil)

	// A subject built from user input that smuggles a header is refused.
	err = m.Send(ctx, mail.Message{
		From:     "no-reply@example.com",
		To:       []string{"user@example.com"},
		Subject:  "Welcome\r\nBcc: attacker@evil.example",
		TextBody: "Thanks for signing up.",
	})
	fmt.Println("injected subject refused:", errors.Is(err, mail.ErrHeaderInjection))

	// So is a recipient address carrying one.
	err = m.Send(ctx, mail.Message{
		From:     "no-reply@example.com",
		To:       []string{"user@example.com\nBcc: attacker@evil.example"},
		Subject:  "Welcome",
		TextBody: "Thanks for signing up.",
	})
	fmt.Println("injected address refused:", errors.Is(err, mail.ErrHeaderInjection))

	// Output:
	// accepted: true
	// injected subject refused: true
	// injected address refused: true
}

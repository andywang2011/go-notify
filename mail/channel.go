package mail

import (
	"context"

	"github.com/andywang2011/go-notify"
)

type channel struct{ s Mailer }

// AsChannel adapts s to notify.Channel so it can take part in notify.Failover.
// To, Subject, Body, HTMLBody and IdempotencyKey are carried; From stays the
// mailer default.
func AsChannel(s Mailer) notify.Channel { return channel{s: s} }

func (c channel) Send(ctx context.Context, msg notify.Message) error {
	var to []string
	if msg.To != "" {
		to = []string{msg.To}
	}
	return c.s.Send(ctx, Message{To: to, Subject: msg.Subject, TextBody: msg.Body, HTMLBody: msg.HTMLBody, IdempotencyKey: msg.IdempotencyKey})
}

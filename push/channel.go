package push

import (
	"context"

	"github.com/andywang2011/go-notify"
)

type channel struct{ s Sender }

// AsChannel adapts s to notify.Channel so it can take part in notify.Failover.
// To is one device token, Subject the title and Meta the data payload.
func AsChannel(s Sender) notify.Channel { return channel{s: s} }

func (c channel) Send(ctx context.Context, msg notify.Message) error {
	var tokens []string
	if msg.To != "" {
		tokens = []string{msg.To}
	}
	return c.s.Send(ctx, Message{Tokens: tokens, Title: msg.Subject, Body: msg.Body, Data: msg.Meta, IdempotencyKey: msg.IdempotencyKey})
}

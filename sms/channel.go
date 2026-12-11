package sms

import (
	"context"

	"github.com/andywang2011/go-notify"
)

// metaTemplateCode is the notify.Message.Meta key naming the template.
const metaTemplateCode = "template_code"

type channel struct{ s Sender }

// AsChannel adapts s to notify.Channel so it can take part in notify.Failover.
// Meta["template_code"] selects the provider template and the other Meta entries
// become its parameters.
func AsChannel(s Sender) notify.Channel { return channel{s: s} }

func (c channel) Send(ctx context.Context, msg notify.Message) error {
	var params map[string]string
	for k, v := range msg.Meta {
		if k == metaTemplateCode {
			continue
		}
		if params == nil {
			params = map[string]string{}
		}
		params[k] = v
	}
	return c.s.Send(ctx, Message{To: msg.To, Body: msg.Body, TemplateCode: msg.Meta[metaTemplateCode], TemplateParams: params, IdempotencyKey: msg.IdempotencyKey})
}

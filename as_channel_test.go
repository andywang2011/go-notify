package notify_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/andywang2011/go-notify"
	"github.com/andywang2011/go-notify/mail"
	"github.com/andywang2011/go-notify/push"
	"github.com/andywang2011/go-notify/sms"
)

type mailSpy struct{ got mail.Message }

func (s *mailSpy) Send(_ context.Context, m mail.Message) error { s.got = m; return nil }

type smsSpy struct{ got sms.Message }

func (s *smsSpy) Send(_ context.Context, m sms.Message) error { s.got = m; return nil }

type pushSpy struct{ got push.Message }

func (s *pushSpy) Send(_ context.Context, m push.Message) error { s.got = m; return nil }

// C16: every sender can be used as a Channel, so Failover can span providers.
func TestAsChannel(t *testing.T) {
	in := notify.Message{To: "who", Subject: "s", Body: "b", HTMLBody: "<b>", IdempotencyKey: "k",
		Meta: map[string]string{"template_code": "T1", "code": "42"}}
	ctx := context.Background()

	m, s, p := &mailSpy{}, &smsSpy{}, &pushSpy{}
	for _, ch := range []notify.Channel{mail.AsChannel(m), sms.AsChannel(s), push.AsChannel(p)} {
		if err := ch.Send(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	wantMail := mail.Message{To: []string{"who"}, Subject: "s", TextBody: "b", HTMLBody: "<b>", IdempotencyKey: "k"}
	if !reflect.DeepEqual(m.got, wantMail) {
		t.Errorf("mail: %+v", m.got)
	}
	wantSMS := sms.Message{To: "who", Body: "b", TemplateCode: "T1", TemplateParams: map[string]string{"code": "42"}, IdempotencyKey: "k"}
	if !reflect.DeepEqual(s.got, wantSMS) {
		t.Errorf("sms: %+v", s.got)
	}
	wantPush := push.Message{Tokens: []string{"who"}, Title: "s", Body: "b", Data: map[string]string{"template_code": "T1", "code": "42"}, IdempotencyKey: "k"}
	if !reflect.DeepEqual(p.got, wantPush) {
		t.Errorf("push: %+v", p.got)
	}
}

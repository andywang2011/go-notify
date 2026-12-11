package sms

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// S-113: the caller's key reaches Aliyun as OutId.
func TestS113_AliyunSendsOutID(t *testing.T) {
	var got string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		got = r.PostForm.Get("OutId")
		_, _ = io.WriteString(w, `{"Code":"OK"}`)
	}))
	t.Cleanup(srv.Close)
	sender, err := NewAliyun(AliyunConfig{AccessKeyID: "k", AccessKeySecret: "s", SignName: "n", Endpoint: srv.URL, HTTPClient: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	if err := sender.Send(context.Background(), Message{To: "13800138000", TemplateCode: "SMS_1", IdempotencyKey: "order-7"}); err != nil {
		t.Fatal(err)
	}
	if got != "order-7" {
		t.Fatalf("OutId = %q", got)
	}
}

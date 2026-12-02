package sms

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestNewAliyunInvalidConfig(t *testing.T) {
	_, err := NewAliyun(AliyunConfig{})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestAliyunSendSuccess(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		if r.URL.RawQuery != "" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.PostForm.Get("Action") != "SendSms" {
			t.Errorf("Action = %q", r.PostForm.Get("Action"))
		}
		if r.PostForm.Get("PhoneNumbers") != "13800138000" {
			t.Errorf("PhoneNumbers = %q", r.PostForm.Get("PhoneNumbers"))
		}
		if r.PostForm.Get("TemplateCode") != "SMS_123" {
			t.Errorf("TemplateCode = %q", r.PostForm.Get("TemplateCode"))
		}
		if r.PostForm.Get("Signature") == "" {
			t.Error("missing Signature")
		}
		var params map[string]string
		if err := json.Unmarshal([]byte(r.PostForm.Get("TemplateParam")), &params); err != nil {
			t.Fatalf("TemplateParam: %v", err)
		}
		if params["code"] != "42" {
			t.Errorf("params = %v", params)
		}
		_, _ = io.WriteString(w, `{"Code":"OK","Message":"OK"}`)
	}))
	t.Cleanup(srv.Close)

	sender, err := NewAliyun(AliyunConfig{
		AccessKeyID:     "key-id",
		AccessKeySecret: "key-secret",
		SignName:        "MySign",
		Endpoint:        srv.URL,
		HTTPClient:      srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}

	err = sender.Send(context.Background(), Message{
		To:             "13800138000",
		TemplateCode:   "SMS_123",
		TemplateParams: map[string]string{"code": "42"},
	})
	if err != nil {
		t.Fatalf("Send() = %v", err)
	}
}

func TestAliyunSendBusinessError(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"Code":"isv.BUSINESS_LIMIT_CONTROL","Message":"phone 13800138000 rate limit"}`)
	}))
	t.Cleanup(srv.Close)

	sender, err := NewAliyun(AliyunConfig{
		AccessKeyID:     "id",
		AccessKeySecret: "secret",
		SignName:        "sign",
		Endpoint:        srv.URL,
		HTTPClient:      srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}

	err = sender.Send(context.Background(), Message{To: "1", TemplateCode: "T"})
	if err == nil || !strings.Contains(err.Error(), "isv.BUSINESS_LIMIT_CONTROL") {
		t.Fatalf("Send() = %v", err)
	}
	if strings.Contains(err.Error(), "13800138000") || strings.Contains(err.Error(), "rate limit") {
		t.Fatalf("business error echoed response text: %v", err)
	}
}

func TestAliyunSendValidation(t *testing.T) {
	sender, err := NewAliyun(AliyunConfig{AccessKeyID: "a", AccessKeySecret: "b", SignName: "c"})
	if err != nil {
		t.Fatal(err)
	}
	if err := sender.Send(context.Background(), Message{}); err == nil {
		t.Fatal("expected recipient error")
	}
	if err := sender.Send(context.Background(), Message{To: "1"}); err == nil {
		t.Fatal("expected template error")
	}
}

func TestAliyunRejectsInsecureEndpoint(t *testing.T) {
	_, err := NewAliyun(AliyunConfig{
		AccessKeyID:     "id",
		AccessKeySecret: "secret",
		SignName:        "sign",
		Endpoint:        "http://dysmsapi.aliyuncs.com",
	})
	if err == nil {
		t.Fatal("expected https requirement to reject http endpoint")
	}
}

func TestAliyunSendPostsParametersInBody(t *testing.T) {
	const phone = "+8613812345678"
	const otp = "654321"
	var method, rawQuery, body string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		rawQuery = r.URL.RawQuery
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		_, _ = io.WriteString(w, `{"Code":"OK","Message":"OK"}`)
	}))
	t.Cleanup(srv.Close)

	sender, err := NewAliyun(AliyunConfig{
		AccessKeyID:     "LTAI_TEST",
		AccessKeySecret: "secret",
		SignName:        "Demo",
		Endpoint:        srv.URL,
		HTTPClient:      srv.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	err = sender.Send(context.Background(), Message{
		To:             phone,
		TemplateCode:   "SMS_1",
		TemplateParams: map[string]string{"code": otp},
	})
	if err != nil {
		t.Fatal(err)
	}
	if method != http.MethodPost {
		t.Fatalf("method = %s, want POST", method)
	}
	if strings.Contains(rawQuery, "PhoneNumbers") || strings.Contains(rawQuery, phone) || strings.Contains(rawQuery, otp) || strings.Contains(rawQuery, "AccessKeyId") || strings.Contains(rawQuery, "Signature") {
		t.Fatalf("query leaked parameters: %s", rawQuery)
	}
	values, err := url.ParseQuery(body)
	if err != nil {
		t.Fatal(err)
	}
	if values.Get("PhoneNumbers") != phone || !strings.Contains(values.Get("TemplateParam"), otp) || values.Get("AccessKeyId") == "" || values.Get("Signature") == "" {
		t.Fatalf("body = %s", body)
	}
}

func TestAliyunTransportErrorOmitsPhoneAndOTP(t *testing.T) {
	const phone = "+8613812345678"
	const otp = "654321"
	doer := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return nil, &url.Error{Op: r.Method, URL: r.URL.String(), Err: context.DeadlineExceeded}
	})
	sender, err := NewAliyun(AliyunConfig{
		AccessKeyID:     "LTAI_TEST",
		AccessKeySecret: "secret",
		SignName:        "Demo",
		Endpoint:        "https://sms.example.com",
		HTTPClient:      doer,
	})
	if err != nil {
		t.Fatal(err)
	}
	err = sender.Send(context.Background(), Message{
		To:             phone,
		TemplateCode:   "SMS_1",
		TemplateParams: map[string]string{"code": otp},
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if strings.Contains(err.Error(), otp) || strings.Contains(err.Error(), "13812345678") || strings.Contains(err.Error(), "PhoneNumbers") || strings.Contains(err.Error(), "LTAI_TEST") || strings.Contains(err.Error(), "Signature=") {
		t.Fatalf("aliyun error leaked request: %v", err)
	}
	if !strings.Contains(err.Error(), "sms.example.com") {
		t.Fatalf("error should keep host, got %v", err)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) Do(r *http.Request) (*http.Response, error) { return f(r) }

func TestSignAliyunParams(t *testing.T) {
	sig, err := signAliyunParams(http.MethodPost, map[string]string{
		"AccessKeyId": "testid",
		"Action":      "SendSms",
		"Format":      "JSON",
	}, "secret")
	if err != nil || sig == "" {
		t.Fatalf("signAliyunParams() = %q, %v", sig, err)
	}
}

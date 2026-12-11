package sms

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

type aliyunSender struct {
	accessKeyID     string
	accessKeySecret string
	signName        string
	regionID        string
	endpoint        string
	client          HTTPDoer
}

// NewAliyun creates an Alibaba Cloud SMS sender from cfg.
func NewAliyun(cfg AliyunConfig) (Sender, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	client := cfg.HTTPClient
	if client == nil {
		client = defaultHTTPClient()
	}
	return &aliyunSender{
		accessKeyID:     cfg.AccessKeyID,
		accessKeySecret: cfg.AccessKeySecret,
		signName:        cfg.SignName,
		regionID:        cfg.resolvedRegionID(),
		endpoint:        cfg.resolvedEndpoint(),
		client:          client,
	}, nil
}

// Send calls the SendSms OpenAPI action.
func (s *aliyunSender) Send(ctx context.Context, msg Message) error {
	if err := validateRecipient(msg.To); err != nil {
		return err
	}
	if strings.TrimSpace(msg.TemplateCode) == "" {
		return errors.New("aliyun template code is not set")
	}

	params := map[string]string{
		"AccessKeyId":      s.accessKeyID,
		"Action":           "SendSms",
		"Format":           "JSON",
		"PhoneNumbers":     msg.To,
		"RegionId":         s.regionID,
		"SignName":         s.signName,
		"SignatureMethod":  "HMAC-SHA1",
		"SignatureNonce":   fmt.Sprintf("%d", time.Now().UnixNano()),
		"SignatureVersion": "1.0",
		"TemplateCode":     msg.TemplateCode,
		"Timestamp":        time.Now().UTC().Format("2006-01-02T15:04:05Z"),
		"Version":          aliyunSMSAPIVersion,
	}
	if msg.IdempotencyKey != "" {
		params["OutId"] = msg.IdempotencyKey
	}
	if len(msg.TemplateParams) > 0 {
		b, err := json.Marshal(msg.TemplateParams)
		if err != nil {
			return fmt.Errorf("aliyun template params: %w", err)
		}
		params["TemplateParam"] = string(b)
	}

	signature, err := signAliyunParams(http.MethodPost, params, s.accessKeySecret)
	if err != nil {
		return err
	}
	params["Signature"] = signature

	values := url.Values{}
	for k, v := range params {
		values.Set(k, v)
	}

	host := endpointHost(s.endpoint)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint+"/", strings.NewReader(values.Encode()))
	if err != nil {
		return fmt.Errorf("aliyun create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.client.Do(req)
	if err != nil {
		return aliyunTransportError(host, err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("aliyun api error: host %s: status %d", host, resp.StatusCode)
	}

	var parsed struct {
		Code string `json:"Code"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return fmt.Errorf("aliyun decode response: host %s: status %d: %w", host, resp.StatusCode, err)
	}
	if parsed.Code != "OK" {
		code := parsed.Code
		if code == "" {
			code = "unknown"
		}
		return fmt.Errorf("aliyun send failed: host %s: status %d: code %s", host, resp.StatusCode, code)
	}
	return nil
}

// aliyunTransportError drops url.Error.URL so a canceled request cannot leak
// the phone number, template parameters, access key id, or signature.
func aliyunTransportError(host string, err error) error {
	var ue *url.Error
	if errors.As(err, &ue) && ue.Err != nil {
		err = ue.Err
	}
	return fmt.Errorf("aliyun request: host %s: %w", host, err)
}

func endpointHost(endpoint string) string {
	u, err := url.Parse(endpoint)
	if err != nil || u.Host == "" {
		return "unknown"
	}
	return u.Host
}

func signAliyunParams(method string, params map[string]string, secret string) (string, error) {
	keys := make([]string, 0, len(params))
	for k := range params {
		if k == "Signature" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var canonical strings.Builder
	for i, k := range keys {
		if i > 0 {
			canonical.WriteByte('&')
		}
		canonical.WriteString(percentEncode(k))
		canonical.WriteByte('=')
		canonical.WriteString(percentEncode(params[k]))
	}

	stringToSign := method + "&" + percentEncode("/") + "&" + percentEncode(canonical.String())
	mac := hmac.New(sha1.New, []byte(secret+"&"))
	if _, err := mac.Write([]byte(stringToSign)); err != nil {
		return "", fmt.Errorf("aliyun sign: %w", err)
	}
	return base64.StdEncoding.EncodeToString(mac.Sum(nil)), nil
}

func percentEncode(s string) string {
	encoded := url.QueryEscape(s)
	encoded = strings.ReplaceAll(encoded, "+", "%20")
	encoded = strings.ReplaceAll(encoded, "*", "%2A")
	encoded = strings.ReplaceAll(encoded, "%7E", "~")
	return encoded
}

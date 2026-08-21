package webhook

import (
	"bytes"
	"encoding/base64"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	log "github.com/gophish/gophish/logger"
)

const (

	// DefaultTimeoutSeconds is the number of seconds before a timeout occurs
	// when sending a webhook
	DefaultTimeoutSeconds = 10

	// MinHTTPStatusErrorCode is the lower bound of HTTP status codes which
	// indicate an error occurred
	MinHTTPStatusErrorCode = 400

	// SignatureHeader is the name of the HTTP header which contains the
	// webhook signature
	SignatureHeader = "X-Gophish-Signature"

	// Sha256Prefix is the prefix that specifies the hashing algorithm used
	// for the signature
	Sha256Prefix = "sha256"
)

// Sender represents a type which can send webhooks to an EndPoint
type Sender interface {
	Send(endPoint EndPoint, data interface{}) error
}

type defaultSender struct {
	client *http.Client
}

// DeliveryResult contains the HTTP and parsed business-level outcome for a
// webhook request.
type DeliveryResult struct {
	StatusCode      int    `json:"status_code"`
	Status          string `json:"status"`
	ResponseBody    string `json:"response_body"`
	BusinessSuccess bool   `json:"business_success"`
	BusinessMessage string `json:"business_message,omitempty"`
}

var senderInstance = &defaultSender{
	client: &http.Client{
		Timeout: time.Second * DefaultTimeoutSeconds,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	},
}

// SetTransport sets the underlying transport for the default webhook client.
func SetTransport(tr *http.Transport) {
	senderInstance.client.Transport = tr
}

// EndPoint represents a URL to send the webhook to, as well as a secret used
// to sign the event
type EndPoint struct {
	URL    string
	Secret string
}

// Send sends data to a single EndPoint
func Send(endPoint EndPoint, data interface{}) error {
	_, err := senderInstance.SendWithResult(endPoint, data)
	return err
}

// SendWithResult sends data to a single EndPoint and returns the HTTP response
// details so callers can inspect business-level responses from chat platforms.
func SendWithResult(endPoint EndPoint, data interface{}) (DeliveryResult, error) {
	return senderInstance.SendWithResult(endPoint, data)
}

// SendAll sends data to multiple EndPoints
func SendAll(endPoints []EndPoint, data interface{}) {
	for _, e := range endPoints {
		go func(e EndPoint) {
			senderInstance.Send(e, data)
		}(e)
	}
}

// Send contains the implementation of sending webhook to an EndPoint
func (ds defaultSender) Send(endPoint EndPoint, data interface{}) error {
	_, err := ds.SendWithResult(endPoint, data)
	return err
}

// SendWithResult contains the implementation of sending webhook to an EndPoint
// while returning response details to the caller.
func (ds defaultSender) SendWithResult(endPoint EndPoint, data interface{}) (DeliveryResult, error) {
	jsonData, err := formatPayload(endPoint, data)
	if err != nil {
		log.Error(err)
		return DeliveryResult{}, err
	}

	req, err := http.NewRequest("POST", endPoint.URL, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Error(err)
		return DeliveryResult{}, err
	}
	signat, err := sign(endPoint.Secret, jsonData)
	if err != nil {
		log.Error(err)
		return DeliveryResult{}, err
	}
	req.Header.Set(SignatureHeader, fmt.Sprintf("%s=%s", Sha256Prefix, signat))
	req.Header.Set("Content-Type", "application/json")
	resp, err := ds.client.Do(req)
	if err != nil {
		log.Error(err)
		return DeliveryResult{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error(err)
		return DeliveryResult{}, err
	}

	result := DeliveryResult{
		StatusCode:   resp.StatusCode,
		Status:       resp.Status,
		ResponseBody: strings.TrimSpace(string(body)),
	}
	result.BusinessSuccess, result.BusinessMessage = detectBusinessResult(result.ResponseBody)

	if resp.StatusCode >= MinHTTPStatusErrorCode {
		errMsg := fmt.Sprintf("http status of response: %s", resp.Status)
		log.Error(errMsg)
		return result, errors.New(errMsg)
	}
	if !result.BusinessSuccess {
		errMsg := "webhook endpoint returned a business error"
		if result.BusinessMessage != "" {
			errMsg = fmt.Sprintf("%s: %s", errMsg, result.BusinessMessage)
		}
		log.Error(errMsg)
		return result, errors.New(errMsg)
	}
	return result, nil
}

func sign(secret string, data []byte) (string, error) {
	hash1 := hmac.New(sha256.New, []byte(secret))
	_, err := hash1.Write(data)
	if err != nil {
		return "", err
	}
	hexStr := hex.EncodeToString(hash1.Sum(nil))
	return hexStr, nil
}

func formatPayload(endPoint EndPoint, data interface{}) ([]byte, error) {
	if isFeishuBotURL(endPoint.URL) {
		return formatFeishuPayload(endPoint, data)
	}
	return json.Marshal(data)
}

func isFeishuBotURL(rawURL string) bool {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	host := strings.ToLower(parsed.Host)
	path := strings.ToLower(parsed.Path)
	return strings.Contains(path, "/open-apis/bot/") && (host == "" || strings.Contains(host, "feishu.cn") || strings.Contains(host, "localhost") || strings.Contains(host, "127.0.0.1"))
}

func formatFeishuPayload(endPoint EndPoint, data interface{}) ([]byte, error) {
	prettyBody, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return nil, err
	}
	payload := map[string]interface{}{
		"msg_type": "text",
		"content": map[string]string{
			"text": "Gophish Webhook 测试/事件通知\n" + string(prettyBody),
		},
	}
	if strings.TrimSpace(endPoint.Secret) != "" {
		timestamp := strconv.FormatInt(time.Now().Unix(), 10)
		signature, err := signFeishu(timestamp, endPoint.Secret)
		if err != nil {
			return nil, err
		}
		payload["timestamp"] = timestamp
		payload["sign"] = signature
	}
	return json.Marshal(payload)
}

func signFeishu(timestamp, secret string) (string, error) {
	stringToSign := timestamp + "\n" + secret
	mac := hmac.New(sha256.New, []byte(stringToSign))
	sum := mac.Sum(nil)
	return base64.StdEncoding.EncodeToString(sum), nil
}

func detectBusinessResult(body string) (bool, string) {
	trimmed := strings.TrimSpace(body)
	if trimmed == "" {
		return true, ""
	}
	lowered := strings.ToLower(trimmed)
	if lowered == "ok" || lowered == "\"ok\"" {
		return true, ""
	}

	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(trimmed), &payload); err != nil {
		return true, ""
	}

	if v, ok := payload["success"].(bool); ok && !v {
		return false, firstMessage(payload, "message", "msg", "error", "errmsg", "StatusMessage")
	}
	if v, ok := payload["ok"].(bool); ok && !v {
		return false, firstMessage(payload, "message", "msg", "error", "errmsg", "StatusMessage")
	}

	for _, key := range []string{"errcode", "code", "StatusCode", "status_code"} {
		if n, ok := numericValue(payload[key]); ok && n != 0 {
			msg := firstMessage(payload, "errmsg", "message", "msg", "error", "StatusMessage")
			if msg == "" {
				msg = fmt.Sprintf("%s=%d", key, n)
			}
			return false, msg
		}
	}
	return true, ""
}

func firstMessage(payload map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		if msg, ok := payload[key].(string); ok && strings.TrimSpace(msg) != "" {
			return msg
		}
	}
	return ""
}

func numericValue(v interface{}) (int64, bool) {
	switch n := v.(type) {
	case float64:
		return int64(n), true
	case float32:
		return int64(n), true
	case int:
		return int64(n), true
	case int8:
		return int64(n), true
	case int16:
		return int64(n), true
	case int32:
		return int64(n), true
	case int64:
		return n, true
	case json.Number:
		parsed, err := n.Int64()
		return parsed, err == nil
	case string:
		parsed, err := strconv.ParseInt(strings.TrimSpace(n), 10, 64)
		return parsed, err == nil
	default:
		return 0, false
	}
}

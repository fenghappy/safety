package webhook

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

type mockSender struct {
	client *http.Client
}

func newMockSender() *mockSender {
	ms := &mockSender{
		client: &http.Client{},
	}
	return ms
}

func (ms mockSender) Send(endPoint EndPoint, data interface{}) error {
	log.Println("[test] mocked 'Send' function")
	return nil
}

func TestSendMocked(t *testing.T) {
	ms := newMockSender()
	endpoint := EndPoint{URL: "http://example.com/a1", Secret: "s1"}
	data := map[string]string{
		"a1": "a11",
		"a2": "a22",
		"a3": "a33",
	}
	err := ms.Send(endpoint, data)
	if err != nil {
		t.Fatalf("error sending data to webhook endpoint: %v", err)
	}
}

func TestSendReal(t *testing.T) {
	expectedSig := "004b36ca3fcbc01a08b17bf5d4a7e1aa0b10e14f55f3f8bd9acac0c7e8d2635d"
	secret := "secret456"
	data := map[string]interface{}{
		"key1": "val1",
		"key2": "val2",
		"key3": "val3",
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("[test] running the server...")

		signStartIdx := len(Sha256Prefix) + 1
		sigHeader := r.Header.Get(SignatureHeader)
		gotSig := sigHeader[signStartIdx:]
		if expectedSig != gotSig {
			t.Fatalf("invalid signature received. expected %s got %s", expectedSig, gotSig)
		}

		ct := r.Header.Get("Content-Type")
		expectedCT := "application/json"
		if ct != expectedCT {
			t.Fatalf("invalid content type. expected %s got %s", ct, expectedCT)
		}

		body, err := ioutil.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("error reading JSON body from webhook request: %v", err)
		}

		var payload map[string]interface{}
		err = json.Unmarshal(body, &payload)
		if err != nil {
			t.Fatalf("error unmarshaling webhook payload: %v", err)
		}
		if !reflect.DeepEqual(data, payload) {
			t.Fatalf("invalid payload received. expected %#v got %#v", data, payload)
		}
	}))

	defer ts.Close()
	endp1 := EndPoint{URL: ts.URL, Secret: secret}
	err := Send(endp1, data)
	if err != nil {
		t.Fatalf("error sending data to webhook endpoint: %v", err)
	}
}

func TestSendWithResultBusinessError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"errcode":40035,"errmsg":"invalid webhook"}`)
	}))
	defer ts.Close()

	result, err := SendWithResult(EndPoint{URL: ts.URL, Secret: "secret456"}, map[string]string{"ok": "ok"})
	if err == nil {
		t.Fatal("expected business error but got nil")
	}
	if result.BusinessSuccess {
		t.Fatal("expected business_success=false")
	}
	if result.BusinessMessage != "invalid webhook" {
		t.Fatalf("unexpected business message: %s", result.BusinessMessage)
	}
}

func TestDetectBusinessResult(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		success bool
		message string
	}{
		{name: "empty body", body: "", success: true},
		{name: "plain ok", body: "ok", success: true},
		{name: "success false", body: `{"success":false,"message":"denied"}`, success: false, message: "denied"},
		{name: "errcode zero", body: `{"errcode":0,"errmsg":"ok"}`, success: true},
		{name: "errcode nonzero", body: `{"errcode":93000,"errmsg":"bad signature"}`, success: false, message: "bad signature"},
		{name: "status code nonzero", body: `{"StatusCode":19024,"StatusMessage":"invalid param"}`, success: false, message: "invalid param"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			success, message := detectBusinessResult(tt.body)
			if success != tt.success {
				t.Fatalf("unexpected success value. expected %v got %v", tt.success, success)
			}
			if message != tt.message {
				t.Fatalf("unexpected message. expected %q got %q", tt.message, message)
			}
		})
	}
}

func TestFormatFeishuPayload(t *testing.T) {
	payload, err := formatPayload(EndPoint{
		URL:    "https://open.feishu.cn/open-apis/bot/v2/hook/abc123",
		Secret: "feishu-secret",
	}, map[string]interface{}{
		"success": true,
		"message": "test",
	})
	if err != nil {
		t.Fatalf("unexpected error formatting feishu payload: %v", err)
	}

	var body map[string]interface{}
	if err := json.Unmarshal(payload, &body); err != nil {
		t.Fatalf("unexpected error decoding formatted payload: %v", err)
	}
	if body["msg_type"] != "text" {
		t.Fatalf("expected msg_type=text got %#v", body["msg_type"])
	}
	content, ok := body["content"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected content object got %#v", body["content"])
	}
	text, ok := content["text"].(string)
	if !ok || text == "" {
		t.Fatalf("expected non-empty feishu text payload got %#v", content["text"])
	}
	if _, ok := body["timestamp"].(string); !ok {
		t.Fatalf("expected timestamp string got %#v", body["timestamp"])
	}
	if _, ok := body["sign"].(string); !ok {
		t.Fatalf("expected sign string got %#v", body["sign"])
	}
}

func TestSendWithResultFeishuPayload(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("unexpected error decoding request body: %v", err)
		}
		if body["msg_type"] != "text" {
			t.Fatalf("expected msg_type=text got %#v", body["msg_type"])
		}
		content, ok := body["content"].(map[string]interface{})
		if !ok {
			t.Fatalf("expected content object got %#v", body["content"])
		}
		text, _ := content["text"].(string)
		if text == "" {
			t.Fatal("expected text message for feishu webhook")
		}
		fmt.Fprint(w, `{"StatusCode":0,"StatusMessage":"success"}`)
	}))
	defer ts.Close()

	result, err := SendWithResult(EndPoint{
		URL:    ts.URL + "/open-apis/bot/v2/hook/abc123",
		Secret: "feishu-secret",
	}, map[string]string{"event": "Email Opened"})
	if err != nil {
		t.Fatalf("unexpected error sending feishu payload: %v", err)
	}
	if !result.BusinessSuccess {
		t.Fatalf("expected business success got %#v", result)
	}
}

func TestSignature(t *testing.T) {
	secret := "secret123"
	payload := []byte("some payload456")
	expected := "ab7844c1e9149f8dc976c4188a72163c005930f3c2266a163ffe434230bdf761"
	got, err := sign(secret, payload)
	if err != nil {
		t.Fatalf("error signing payload: %v", err)
	}
	if expected != got {
		t.Fatalf("invalid signature received. expected %s got %s", expected, got)
	}
}

package push

import (
	"context"
	"encoding/json"
	"testing"
)

// fakeSender records the tokens it was asked to deliver to.
type fakeSender struct {
	enabled bool
	got     []Token
}

func (f *fakeSender) Enabled() bool { return f.enabled }
func (f *fakeSender) Send(_ context.Context, tokens []Token, _ Message) []Result {
	f.got = append(f.got, tokens...)
	out := make([]Result, len(tokens))
	for i, t := range tokens {
		out[i] = Result{Token: t.Token, OK: true}
	}
	return out
}

func TestDispatcherDisabledWhenNoSenders(t *testing.T) {
	d := NewDispatcher(disabled{}, disabled{}, nil)
	if d.Enabled() {
		t.Fatal("dispatcher should be disabled when both senders are disabled")
	}
	if got := d.Send(context.Background(), []Token{{Platform: PlatformIOS, Token: "x"}}, Message{}); got != nil {
		t.Fatalf("disabled dispatcher should send nothing, got %v", got)
	}
}

func TestDispatcherRoutesByPlatform(t *testing.T) {
	apns := &fakeSender{enabled: true}
	fcm := &fakeSender{enabled: true}
	web := &fakeSender{enabled: true}
	d := NewDispatcher(apns, fcm, web)
	if !d.Enabled() {
		t.Fatal("dispatcher should be enabled when a sender is enabled")
	}
	tokens := []Token{
		{Platform: PlatformIOS, Token: "ios-1"},
		{Platform: PlatformAndroid, Token: "and-1"},
		{Platform: PlatformIOS, Token: "ios-2"},
		{Platform: PlatformWeb, Token: "web-1"},
	}
	results := d.Send(context.Background(), tokens, Message{Title: "t", Body: "b"})
	if len(apns.got) != 2 || apns.got[0].Token != "ios-1" || apns.got[1].Token != "ios-2" {
		t.Fatalf("apns should get the two ios tokens in order, got %v", apns.got)
	}
	if len(fcm.got) != 1 || fcm.got[0].Token != "and-1" {
		t.Fatalf("fcm should get the android token, got %v", fcm.got)
	}
	if len(web.got) != 1 || web.got[0].Token != "web-1" {
		t.Fatalf("web push should get the browser, got %v", web.got)
	}
	if len(results) != 4 {
		t.Fatalf("want 4 results, got %d", len(results))
	}
}

func TestDispatcherSkipsDisabledTransport(t *testing.T) {
	apns := &fakeSender{enabled: false} // configured-but-disabled
	fcm := &fakeSender{enabled: true}
	web := &fakeSender{enabled: true}
	d := NewDispatcher(apns, fcm, web)
	d.Send(context.Background(), []Token{{Platform: PlatformIOS, Token: "ios-1"}}, Message{})
	if len(apns.got) != 0 {
		t.Fatalf("disabled apns must not be called, got %v", apns.got)
	}
}

func TestNewAPNsDisabledWhenUnconfigured(t *testing.T) {
	s, err := NewAPNs(APNsConfig{})
	if err != nil {
		t.Fatalf("unconfigured APNs should not error, got %v", err)
	}
	if s.Enabled() {
		t.Fatal("unconfigured APNs should be disabled")
	}
}

func TestNewAPNsErrorsOnBadKey(t *testing.T) {
	s, err := NewAPNs(APNsConfig{KeyP8: "not-a-pem", KeyID: "K", TeamID: "T", Topic: "in.nammatn.app"})
	if err == nil {
		t.Fatal("a malformed .p8 key should error")
	}
	if s.Enabled() {
		t.Fatal("a failed APNs build should yield a disabled sender")
	}
}

func TestNewFCMDisabledWhenUnconfigured(t *testing.T) {
	s, err := NewFCM(FCMConfig{})
	if err != nil {
		t.Fatalf("unconfigured FCM should not error, got %v", err)
	}
	if s.Enabled() {
		t.Fatal("unconfigured FCM should be disabled")
	}
}

func TestNewFCMErrorsOnBadJSON(t *testing.T) {
	if _, err := NewFCM(FCMConfig{ServiceAccountJSON: "{not json"}); err == nil {
		t.Fatal("malformed service-account JSON should error")
	}
}

func TestBuildAPNsPayload(t *testing.T) {
	payload := buildAPNsPayload(Message{
		Title: "Report verified",
		Body:  "3 people confirmed your report",
		Data:  map[string]string{"issueId": "42", "type": "report_verified"},
	})
	var got map[string]any
	if err := json.Unmarshal(payload, &got); err != nil {
		t.Fatalf("payload is not valid json: %v", err)
	}
	aps, ok := got["aps"].(map[string]any)
	if !ok {
		t.Fatal("payload missing aps dictionary")
	}
	alert, ok := aps["alert"].(map[string]any)
	if !ok || alert["title"] != "Report verified" || alert["body"] != "3 people confirmed your report" {
		t.Fatalf("aps.alert wrong: %v", aps["alert"])
	}
	if got["issueId"] != "42" || got["type"] != "report_verified" {
		t.Fatalf("custom data keys not flattened into payload: %v", got)
	}
}

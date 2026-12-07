package main

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// fakeTransport answers the monitored target (or fails when down) and
// records the text of every Telegram sendMessage call.
type fakeTransport struct {
	down     bool
	messages []string
}

func (f *fakeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Host == "api.telegram.org" {
		body, _ := io.ReadAll(req.Body)
		form, _ := url.ParseQuery(string(body))
		f.messages = append(f.messages, form.Get("text"))
	} else if f.down {
		return nil, errors.New("connection refused")
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("{}")), Request: req}, nil
}

func TestCheckReportsDowntime(t *testing.T) {
	ft := &fakeTransport{}
	orig := http.DefaultTransport
	http.DefaultTransport = ft
	defer func() { http.DefaultTransport = orig }()

	m := &Monitor{config: Config{Target: "http://target.test/", BotToken: "token", ChatID: "1"}}

	m.check() // first check: UP
	ft.down = true
	m.check() // UP -> DOWN

	// Pretend the target went down 90 seconds ago.
	m.lastChange = time.Now().Add(-90 * time.Second)

	ft.down = false
	m.check() // DOWN -> UP

	if len(ft.messages) != 3 {
		t.Fatalf("expected 3 Telegram messages, got %d: %q", len(ft.messages), ft.messages)
	}
	if got := ft.messages[2]; !strings.Contains(got, "was down for 1m30s") {
		t.Errorf("recovery message = %q, want it to report 1m30s of downtime", got)
	}
}

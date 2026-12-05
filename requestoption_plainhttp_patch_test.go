package openai_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
)

// countingTripper records that the configured transport chain was used.
type countingTripper struct {
	calls atomic.Int32
	next  http.RoundTripper
}

func (c *countingTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	c.calls.Add(1)
	return c.next.RoundTrip(req)
}

type cannedTripper struct{ auth atomic.Value }

func (c *cannedTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	c.auth.Store(req.Header.Get("Authorization"))
	return &http.Response{
		StatusCode: 200,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{}`)),
		Request:    req,
	}, nil
}

func plainHTTPCall(opts ...option.RequestOption) error {
	c := openai.NewClient(append([]option.RequestOption{option.WithoutEnvironmentDefaults(), option.WithAPIKey("k"), option.WithMaxRetries(0)}, opts...)...)
	_, err := c.Chat.Completions.New(context.Background(), openai.ChatCompletionNewParams{
		Model:    "m",
		Messages: []openai.ChatCompletionMessageParamUnion{openai.UserMessage("hi")},
	})
	return err
}

// The configured transport must see a plain-HTTP request to a loopback server.
func TestWithUnsafeAllowPlainHTTPUsesConfiguredTransport(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	rt := &countingTripper{next: http.DefaultTransport}
	_ = plainHTTPCall(option.WithBaseURL(srv.URL), option.WithHTTPClient(&http.Client{Transport: rt}), option.WithUnsafeAllowPlainHTTP())
	if rt.calls.Load() != 1 {
		t.Fatalf("configured RoundTripper invoked %d times, want 1", rt.calls.Load())
	}
	if gotAuth != "Bearer k" {
		t.Errorf("server saw Authorization %q, want %q", gotAuth, "Bearer k")
	}
}

// Not restricted to loopback: a non-loopback host reaches the configured transport
// (the canned transport answers, so no network is needed).
func TestWithUnsafeAllowPlainHTTPAllowsNonLoopbackHost(t *testing.T) {
	rt := &cannedTripper{}
	if err := plainHTTPCall(option.WithBaseURL("http://gateway.internal.test/v1/"), option.WithHTTPClient(&http.Client{Transport: rt}), option.WithUnsafeAllowPlainHTTP()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, _ := rt.auth.Load().(string); got != "Bearer k" {
		t.Errorf("transport saw Authorization %q, want %q", got, "Bearer k")
	}
}

// Without the option plain HTTP is still rejected before the transport runs.
func TestPlainHTTPStillRejectedWithoutOption(t *testing.T) {
	rt := &cannedTripper{}
	err := plainHTTPCall(option.WithBaseURL("http://gateway.internal.test/v1/"), option.WithHTTPClient(&http.Client{Transport: rt}))
	if err == nil || !strings.Contains(err.Error(), "require HTTPS") {
		t.Fatalf("err = %v, want an 'authenticated requests require HTTPS' error", err)
	}
	if rt.auth.Load() != nil {
		t.Error("transport was reached despite the rejection")
	}
	// A non-loopback host stays rejected under the loopback-only option too.
	err = plainHTTPCall(option.WithBaseURL("http://gateway.internal.test/v1/"), option.WithHTTPClient(&http.Client{Transport: rt}), option.WithUnsafeAllowHTTP())
	if err == nil || !strings.Contains(err.Error(), "require HTTPS") {
		t.Fatalf("WithUnsafeAllowHTTP on non-loopback: err = %v, want rejection", err)
	}
}

// Pin: the existing loopback opt-in is unchanged and still bypasses the
// configured transport (that is the behavior WithUnsafeAllowPlainHTTP avoids).
func TestWithUnsafeAllowHTTPStillBypassesConfiguredTransport(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	rt := &countingTripper{next: http.DefaultTransport}
	_ = plainHTTPCall(option.WithBaseURL(srv.URL), option.WithHTTPClient(&http.Client{Transport: rt}), option.WithUnsafeAllowHTTP())
	if rt.calls.Load() != 0 {
		t.Fatalf("configured RoundTripper invoked %d times under WithUnsafeAllowHTTP, want 0", rt.calls.Load())
	}
}

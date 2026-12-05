package option

import (
	"github.com/openai/openai-go/v4/internal/requestconfig"
)

// Tingly extension: lives in a sidecar file so the generated requestoption.go
// stays byte-identical to upstream.

// WithoutEnvironmentDefaults returns a RequestOption that, when passed to
// openai.NewClient, skips every ambient OPENAI_* default (OPENAI_API_KEY,
// OPENAI_ORG_ID, OPENAI_PROJECT_ID, OPENAI_BASE_URL, OPENAI_CUSTOM_HEADERS, ...).
// The regular transport defaults and the production base URL still apply.
//
// Use it for clients that talk to a provider other than the one the process
// environment is configured for, so environment credentials and headers are
// never sent to it.
//
// It exposes the internal marker the azure and bedrock clients already use.
func WithoutEnvironmentDefaults() RequestOption {
	return requestconfig.WithEnvironmentDefaultsDisabled()
}

// WithUnsafeAllowPlainHTTP returns a RequestOption that lets credentials go
// over plaintext HTTP to the configured base URL, for any host, while still
// using the configured http.Client / transport chain (proxy, custom
// RoundTripper, user agent, logging, ...).
//
// Compare WithUnsafeAllowHTTP: that one only permits loopback and forces a
// dedicated direct connection that bypasses the configured transport. This
// one lifts only the scheme check; the same-origin and redirect guards still
// apply. The key travels unencrypted, so use it only for a base URL the
// operator configured explicitly (e.g. an internal gateway), never for one
// derived from untrusted input.
func WithUnsafeAllowPlainHTTP() RequestOption {
	return requestconfig.WithUnsafeAllowPlainHTTP()
}

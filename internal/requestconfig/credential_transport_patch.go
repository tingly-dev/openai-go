package requestconfig

import "net/url"

// Tingly extension: lives in a sidecar file so credential_transport.go stays
// as close to upstream as possible. The only edits there are the three
// validateCredentialURL call sites (now cfg.credentialURLError) and the
// plain-HTTP branch of credentialTransport.

// WithUnsafeAllowPlainHTTP permits credentials over plaintext HTTP to the
// configured base URL, whatever its host, and keeps the configured HTTP client
// and transport chain. Unlike WithUnsafeAllowHTTP it neither restricts the
// destination to loopback nor switches to the dedicated direct connection that
// bypasses proxies, custom transports and HTTP doers.
func WithUnsafeAllowPlainHTTP() RequestOption {
	return RequestOptionFunc(func(cfg *RequestConfig) error {
		cfg.allowPlainHTTP = true
		return nil
	})
}

func plainHTTPURL(u *url.URL) bool {
	return u != nil && u.Scheme == "http" && u.Hostname() != "" && u.Opaque == ""
}

// credentialURLError is validateCredentialURL with the plain-HTTP opt-in applied.
func (cfg *RequestConfig) credentialURLError(u *url.URL, allowLoopback bool) error {
	if cfg.allowPlainHTTP && plainHTTPURL(u) {
		return nil
	}
	return validateCredentialURL(u, allowLoopback)
}

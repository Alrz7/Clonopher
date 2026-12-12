package providers

import (
	"bytes"
	"clonopher/internal/loggy"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"syscall"
)

// postJSON sends body as JSON to the provider and returns the raw response body.
// Every failure comes back as a loggy.AppErr with a type a Retryer can match on.
func (p *Provider) postJSON(ctx context.Context, body any) ([]byte, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, loggy.New(loggy.ErrInvalidInput, err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.Url, bytes.NewReader(b))
	if err != nil {
		return nil, loggy.New(loggy.ErrInvalidInput, err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	if p.ApiKey != "" {
		httpReq.Header.Set("Authorization", p.ApiKey)
	}

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return nil, classifyTransport(err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, loggy.New(loggy.ErrNetworkConn, err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, classifyStatus(resp.StatusCode, raw)
	}

	return raw, nil
}

// retry runs f through the provider's retryer. The zero Retryer means a single attempt.
func (p *Provider) retry(ctx context.Context, f func(context.Context) ([]byte, error)) ([]byte, error) {
	return p.Retry.Do(ctx, f)
}

// classifyTransport maps a transport-level failure to a type a Retryer can match.
// Order matters: url.Error wraps net.OpError which wraps the syscall error,
// so errors.Is/errors.As must be checked from the most specific to the most generic.
func classifyTransport(err error) error {
	if errors.Is(err, context.Canceled) {
		return loggy.New(loggy.ErrCanceled, err)
	}

	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return loggy.New(loggy.ErrDNSResolution, err)
	}

	var certErr *tls.CertificateVerificationError
	var recErr tls.RecordHeaderError
	var unknownCA x509.UnknownAuthorityError
	var hostErr x509.HostnameError
	var invalidCert x509.CertificateInvalidError
	if errors.As(err, &certErr) || errors.As(err, &recErr) ||
		errors.As(err, &unknownCA) || errors.As(err, &hostErr) || errors.As(err, &invalidCert) {
		return loggy.New(loggy.ErrTLSShake, err)
	}

	switch {
	case errors.Is(err, syscall.ECONNREFUSED):
		return loggy.New(loggy.ErrConnRefused, err)
	case errors.Is(err, syscall.ECONNRESET):
		return loggy.New(loggy.ErrConnReset, err)
	}

	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, os.ErrDeadlineExceeded) {
		return loggy.New(loggy.ErrConnTimeout, err)
	}

	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return loggy.New(loggy.ErrConnTimeout, err)
	}

	// shortcut: Go has no typed "too many redirects" error, so it lands in httpDoError.
	// Upgrade to ErrRedirectError if net/http ever exposes one.
	return loggy.New(loggy.ErrHttpDoError, err)
}

// classifyStatus maps an HTTP status to the same error types the retryer config uses,
// so 4xx stay permanent and 429/5xx become retryable.
func classifyStatus(code int, body []byte) error {
	snippet := strings.TrimSpace(string(body))
	if len(snippet) > 300 {
		snippet = snippet[:300] + "..."
	}

	var tp loggy.ErTp
	switch {
	case code == http.StatusRequestTimeout, code == http.StatusGatewayTimeout:
		tp = loggy.ErrTimeout
	case code == http.StatusTooManyRequests:
		tp = loggy.ErrRateLimited
	case code == http.StatusBadGateway, code == http.StatusServiceUnavailable:
		tp = loggy.ErrUnavailable
	case code == http.StatusUnauthorized:
		tp = loggy.ErrUnauthorized
	case code == http.StatusForbidden:
		tp = loggy.ErrForbidden
	case code == http.StatusNotFound:
		tp = loggy.ErrNotFound
	case code == http.StatusRequestEntityTooLarge:
		tp = loggy.ErrPayloadTooLarge
	case code >= 500:
		tp = loggy.ErrInternalServer
	case code >= 400:
		tp = loggy.ErrBadRequest
	default:
		tp = loggy.ErrExternalApi
	}

	return loggy.AppErr{
		Type:    tp,
		Message: "HTTP " + http.StatusText(code) + ": " + snippet,
	}
}

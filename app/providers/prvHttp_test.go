package providers

import (
	"clonopher/internal/loggy"
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"syscall"
	"testing"
)

func errType(t *testing.T, err error) loggy.ErTp {
	t.Helper()
	rec, ok := errors.AsType[loggy.AppErr](err)
	if !ok {
		t.Fatalf("error is not AppErr: %v", err)
	}
	return rec.Type
}

func TestClassifyTransport(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want loggy.ErTp
	}{
		{"canceled", context.Canceled, loggy.ErrCanceled},
		{"deadline", context.DeadlineExceeded, loggy.ErrConnTimeout},
		{"dns", &net.DNSError{IsNotFound: true}, loggy.ErrDNSResolution},
		{"refused", &net.OpError{Err: syscall.ECONNREFUSED}, loggy.ErrConnRefused},
		{"reset", &net.OpError{Err: syscall.ECONNRESET}, loggy.ErrConnReset},
		{"timeout", fmt.Errorf("dial: %w", &net.OpError{Err: syscall.ETIMEDOUT}), loggy.ErrConnTimeout},
		{"other", errors.New("boom"), loggy.ErrHttpDoError},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := errType(t, classifyTransport(c.err)); got != c.want {
				t.Fatalf("got %v want %v", got, c.want)
			}
		})
	}
}

func TestClassifyStatus(t *testing.T) {
	cases := []struct {
		code int
		want loggy.ErTp
	}{
		{http.StatusTooManyRequests, loggy.ErrRateLimited},
		{http.StatusRequestTimeout, loggy.ErrTimeout},
		{http.StatusBadGateway, loggy.ErrUnavailable},
		{http.StatusServiceUnavailable, loggy.ErrUnavailable},
		{http.StatusInternalServerError, loggy.ErrInternalServer},
		{http.StatusUnauthorized, loggy.ErrUnauthorized},
		{http.StatusForbidden, loggy.ErrForbidden},
		{http.StatusNotFound, loggy.ErrNotFound},
		{http.StatusBadRequest, loggy.ErrBadRequest},
	}

	for _, c := range cases {
		t.Run(http.StatusText(c.code), func(t *testing.T) {
			err := classifyStatus(c.code, []byte(`{"error":"x"}`))
			if got := errType(t, err); got != c.want {
				t.Fatalf("status %d: got %v want %v", c.code, got, c.want)
			}
		})
	}
}

// A zero Retryer must be a single attempt, not zero attempts.
func TestZeroRetryerSingleAttempt(t *testing.T) {
	var r loggy.Retryer
	calls := 0
	_, err := r.Do(context.Background(), func(context.Context) (int, error) {
		calls++
		return 0, loggy.New(loggy.ErrConnRefused, errors.New("refused"))
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if calls != 1 {
		t.Fatalf("got %d calls, want 1", calls)
	}
}

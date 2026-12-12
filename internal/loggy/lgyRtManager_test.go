package loggy

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetryerRetriesRetryable(t *testing.T) {
	r := Retryer{MaxAttempts: 3, Delay: time.Millisecond, Retryables: []ErTp{ErrConnReset}}
	calls := 0
	_, err := r.Do(context.Background(), func(context.Context) (int, error) {
		calls++
		return 0, New(ErrConnReset, errors.New("reset"))
	})
	if calls != 3 {
		t.Fatalf("got %d calls, want 3", calls)
	}
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRetryerStopsOnPermanent(t *testing.T) {
	r := Retryer{MaxAttempts: 3, Delay: time.Millisecond, Retryables: []ErTp{ErrConnReset}}
	calls := 0
	_, err := r.Do(context.Background(), func(context.Context) (int, error) {
		calls++
		return 0, New(ErrBadRequest, errors.New("bad request"))
	})
	if calls != 1 {
		t.Fatalf("got %d calls, want 1", calls)
	}
	rec, ok := errors.AsType[AppErr](err)
	if !ok || rec.Type != ErrBadRequest {
		t.Fatalf("type was lost: %v", err)
	}
}

func TestRetryerSucceedsAfterFailure(t *testing.T) {
	r := Retryer{MaxAttempts: 3, Delay: time.Millisecond, Retryables: []ErTp{ErrConnReset}}
	calls := 0
	res, err := r.Do(context.Background(), func(context.Context) (int, error) {
		calls++
		if calls < 2 {
			return 0, New(ErrConnReset, errors.New("reset"))
		}
		return 42, nil
	})
	if err != nil || res != 42 || calls != 2 {
		t.Fatalf("res=%d calls=%d err=%v", res, calls, err)
	}
}

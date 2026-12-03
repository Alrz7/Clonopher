package loggy

import (
	"context"
	"errors"
	"math/rand"
	"time"
)

type Retryer struct {
	MaxAttempts   int              `koanf:"max_atempt"`
	BaseDelay     time.Duration    `koanf:"base_delay"`
	MaxDelay      time.Duration    `koanf:"max_delay"`
	Retryables    []AppErr         `koanf:"retryable_errors"`
	RetryableFunc func(error) bool `koanf:"-"`
}

func (r Retryer) Do[resp any](ctx context.Context, f func(context.Context) (resp, error)) (resp, error) {
	var tmp resp
	if ctx == nil {
		return tmp, errors.New("nil context")
	}
	if f == nil {
		return tmp, errors.New("nil function")
	}

	attempts := r.MaxAttempts
	if attempts <= 0 {
		attempts = 1
	}

	base := r.BaseDelay
	if base <= 0 {
		base = 250 * time.Millisecond
	}

	max := r.MaxDelay
	if max <= 0 || max < base {
		max = 5 * time.Second
	}

	var lastErr error

	for attempt := 1; attempt <= attempts; attempt++ {
		res, err := f(ctx)
		if err == nil {
			return res, nil
		}

		lastErr = err

		if ctx.Err() != nil {
			return res, errors.Join(lastErr, ctx.Err())
		}

		if r.RetryableFunc == nil || !r.RetryableFunc(err) || attempt == attempts {
			if ok, _ := ErsContains(r.Retryables, err); !ok {
				return res, lastErr
			}
		}

		delay := base
		for i := 1; i < attempt && delay < max; i++ {
			if delay > max/2 {
				delay = max
			} else {
				delay *= 2
			}
		}

		if delay > max {
			delay = max
		}

		delay = time.Duration(rand.Int63n(int64(delay) + 1))

		timer := time.NewTimer(delay)

		select {
		case <-ctx.Done():
			timer.Stop()
			return res, errors.Join(lastErr, ctx.Err())
		case <-timer.C:
		}
	}

	return tmp, lastErr
}

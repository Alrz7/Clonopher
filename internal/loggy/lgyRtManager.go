package loggy

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type Retryer struct {
	MaxAttempts   int              `koanf:"max_atempt"`
	Delay         time.Duration    `koanf:"delay"`
	Retryables    []ErTp           `koanf:"retryables"`
	RetryableFunc func(error) bool `koanf:"-" yaml:"-"`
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

	if r.Delay <= 0 {
		r.Delay = 250 * time.Millisecond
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

		if r.RetryableFunc == nil {
			r.RetryableFunc = func(err error) bool {
				ok, _ := ErsContains(r.Retryables, err)
				return ok
			}
		}

		if !r.RetryableFunc(err) || attempt == attempts {
			aperr, ok := errors.AsType[AppErr](err)
			if !ok {
				aperr = AppErr{
					Message: fmt.Sprintf("- %v attempts failed", attempt),
					Origin:  err,
				}
			} else {
				aperr.Message += fmt.Sprintf("- %v attempts failed", attempt)
			}

			lastErr = aperr
			return res, lastErr
		}

		timer := time.NewTimer(r.Delay)

		if attempt >= 1 {
			AddNew(PdLWarn, lastErr.Error()+" [ "+fmt.Sprintf("attempt(%v/%v) retrying after %v second(s) ]", attempt, attempts, r.Delay.Seconds()))
		}

		select {
		case <-ctx.Done():
			timer.Stop()
			return res, errors.Join(lastErr, ctx.Err())
		case <-timer.C:
		}
	}

	return tmp, lastErr
}

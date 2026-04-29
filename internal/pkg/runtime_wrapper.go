package pkg

import (
	"context"
	"errors"
	"time"

	pricingdomain "dift_backend_go/pricing-service/internal/domain/pricing"
	gocircuit "github.com/driftappdev/libpackage/gocircuit"
	goretry "github.com/driftappdev/libpackage/goretry"
	gotimeout "github.com/driftappdev/libpackage/gotimeout"
)

// RuntimeWrapper wraps execution with timeout, retry and circuit breaker.
type RuntimeWrapper struct {
	breaker     *gocircuit.Breaker
	retryConfig goretry.Config
	callTimeout time.Duration
}

func NewRuntimeWrapper(callTimeout time.Duration) *RuntimeWrapper {
	retryCfg := goretry.DefaultConfig()
	retryCfg.MaxAttempts = 2
	retryCfg.InitialDelay = 40 * time.Millisecond
	retryCfg.MaxDelay = 150 * time.Millisecond
	retryCfg.PerAttemptTimeout = callTimeout
	retryCfg.RetryIf = func(err error) bool {
		return err != nil && !errors.Is(err, context.Canceled)
	}

	breaker := gocircuit.New(gocircuit.Config{
		Name:                 "pricing-runtime",
		FailureThreshold:     50,
		MinimumRequestVolume: 10,
		WindowSize:           10,
		WindowDuration:       10 * time.Second,
		OpenTimeout:          2 * time.Second,
		HalfOpenMaxCalls:     3,
	})

	return &RuntimeWrapper{breaker: breaker, retryConfig: retryCfg, callTimeout: callTimeout}
}

func (w *RuntimeWrapper) Execute(ctx context.Context, fn func(ctx context.Context) (pricingdomain.FareResult, error)) (pricingdomain.FareResult, error) {
	var out pricingdomain.FareResult

	err := goretry.DoSimple(ctx, w.retryConfig, func(retryCtx context.Context) error {
		if err := w.breaker.Allow(); err != nil {
			return err
		}

		v, err := gotimeout.DoT(retryCtx, w.callTimeout, fn)
		if err != nil {
			w.breaker.RecordFailure(err)
			return err
		}
		out = v
		w.breaker.RecordSuccess()
		return nil
	})

	if err != nil {
		return pricingdomain.FareResult{}, err
	}
	return out, nil
}



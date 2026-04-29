package pricing

import (
	"context"

	businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"
	pricingdomain "dift_backend_go/pricing-service/internal/domain/pricing"
)

// VehiclePolicyWrapper applies vehicle-specific pricing policy logic.
type VehiclePolicyWrapper interface {
	Apply(cfg businessconfig.FareConfig, req pricingdomain.QuoteRequest, result *pricingdomain.FareResult) error
}

// RuntimeWrapper executes pricing calculation with timeout/retry/circuit wrappers.
type RuntimeWrapper interface {
	Execute(ctx context.Context, fn func(ctx context.Context) (pricingdomain.FareResult, error)) (pricingdomain.FareResult, error)
}

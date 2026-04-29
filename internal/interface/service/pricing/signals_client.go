package pricing

import (
	"context"

	"dift_backend_go/pricing-service/internal/model"
)

// SignalsClient fetches dynamic pricing factors from pricing-signals-service.
type SignalsClient interface {
	GetFactorSnapshot(ctx context.Context, areaCode string) (model.PricingSignalFactors, error)
}

package pricing

import (
	"context"

	"dift_backend_go/pricing-service/internal/model"
)

// CalculationService defines application service contract for fare computation.
type CalculationService interface {
	CalculateFare(ctx context.Context, req model.PricingQuote) (model.PricingResult, error)
}

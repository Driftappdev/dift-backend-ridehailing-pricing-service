package vehicle

import (
	businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"
	pricingdomain "dift_backend_go/pricing-service/internal/domain/pricing"
)

// Calculator applies vehicle-specific pricing policies.
type Calculator interface {
	Type() pricingdomain.VehicleType
	Apply(cfg businessconfig.FareConfig, req pricingdomain.QuoteRequest, result *pricingdomain.FareResult)
}

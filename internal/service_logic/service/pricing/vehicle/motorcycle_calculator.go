package vehicle

import (
	businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"
	pricingdomain "dift_backend_go/pricing-service/internal/domain/pricing"
)

type MotorcycleCalculator struct{}

func (MotorcycleCalculator) Type() pricingdomain.VehicleType { return pricingdomain.VehicleMotorcycle }

func (MotorcycleCalculator) Apply(cfg businessconfig.FareConfig, _ pricingdomain.QuoteRequest, result *pricingdomain.FareResult) {
	factor := cfg.MotoServiceFeeFactor
	if factor <= 0 {
		factor = 0.6
	}
	result.ServiceFee *= factor
	result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "vehicle.motorcycle_lightweight")
}

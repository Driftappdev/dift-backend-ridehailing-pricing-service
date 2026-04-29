package vehicle

import (
	businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"
	pricingdomain "dift_backend_go/pricing-service/internal/domain/pricing"
)

type ElderlyCalculator struct{}

func (ElderlyCalculator) Type() pricingdomain.VehicleType { return pricingdomain.VehicleElderly }

func (ElderlyCalculator) Apply(cfg businessconfig.FareConfig, _ pricingdomain.QuoteRequest, result *pricingdomain.FareResult) {
	result.ServiceFee += cfg.SeniorCareFee
	result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "vehicle.elderly_care")
}

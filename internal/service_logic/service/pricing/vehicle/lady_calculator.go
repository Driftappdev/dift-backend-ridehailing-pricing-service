package vehicle

import (
	businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"
	pricingdomain "dift_backend_go/pricing-service/internal/domain/pricing"
)

type LadyCalculator struct{}

func (LadyCalculator) Type() pricingdomain.VehicleType { return pricingdomain.VehicleLady }

func (LadyCalculator) Apply(cfg businessconfig.FareConfig, _ pricingdomain.QuoteRequest, result *pricingdomain.FareResult) {
	result.ServiceFee += cfg.LadyServiceFee
	result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "vehicle.lady_safety_assurance")
}

package vehicle

import (
	businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"
	pricingdomain "dift_backend_go/pricing-service/internal/domain/pricing"
)

type SUVRelaxCalculator struct{}

func (SUVRelaxCalculator) Type() pricingdomain.VehicleType { return pricingdomain.VehicleSUVRelax }

func (SUVRelaxCalculator) Apply(cfg businessconfig.FareConfig, _ pricingdomain.QuoteRequest, result *pricingdomain.FareResult) {
	result.ServiceFee += cfg.ComfortMultiplier * 8
	result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "vehicle.suv_relax_comfort")
}

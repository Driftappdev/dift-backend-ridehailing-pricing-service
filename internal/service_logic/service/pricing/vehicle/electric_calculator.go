package vehicle

import (
	businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"
	pricingdomain "dift_backend_go/pricing-service/internal/domain/pricing"
)

type ElectricCalculator struct{}

func (ElectricCalculator) Type() pricingdomain.VehicleType { return pricingdomain.VehicleElectric }

func (ElectricCalculator) Apply(cfg businessconfig.FareConfig, _ pricingdomain.QuoteRequest, result *pricingdomain.FareResult) {
	result.Discount += (result.Distance + result.Time) * (cfg.EmissionDiscountPercent / 100)
	result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "vehicle.electric_emission_discount")
}

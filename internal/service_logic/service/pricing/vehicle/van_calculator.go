package vehicle

import (
	businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"
	pricingdomain "dift_backend_go/pricing-service/internal/domain/pricing"
)

type VanCalculator struct{}

func (VanCalculator) Type() pricingdomain.VehicleType { return pricingdomain.VehicleVan }

func (VanCalculator) Apply(cfg businessconfig.FareConfig, _ pricingdomain.QuoteRequest, result *pricingdomain.FareResult) {
	result.ServiceFee += cfg.VanExtraServiceFee + (cfg.VanWeightSurchargePerKg * cfg.TempVanLoadKg)
	result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "vehicle.van_capacity")
}

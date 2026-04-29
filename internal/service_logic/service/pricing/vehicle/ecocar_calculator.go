package vehicle

import (
	businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"
	pricingdomain "dift_backend_go/pricing-service/internal/domain/pricing"
)

type EcoCarCalculator struct{}

func (EcoCarCalculator) Type() pricingdomain.VehicleType { return pricingdomain.VehicleEcoCar }

func (EcoCarCalculator) Apply(cfg businessconfig.FareConfig, _ pricingdomain.QuoteRequest, result *pricingdomain.FareResult) {
	factor := cfg.EcoServiceFeeFactor
	if factor <= 0 {
		factor = 0.85
	}
	result.ServiceFee *= factor
	if cfg.EcoPromoExtraDiscount > 0 {
		result.Discount += (result.Distance + result.Time) * (cfg.EcoPromoExtraDiscount / 100)
	}
	result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "vehicle.ecocar_eco_discount")
}

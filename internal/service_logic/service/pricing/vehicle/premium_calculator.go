package vehicle

import (
	"math"

	businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"
	pricingdomain "dift_backend_go/pricing-service/internal/domain/pricing"
)

type PremiumCalculator struct{}

func (PremiumCalculator) Type() pricingdomain.VehicleType { return pricingdomain.VehiclePremium }

func (PremiumCalculator) Apply(cfg businessconfig.FareConfig, _ pricingdomain.QuoteRequest, result *pricingdomain.FareResult) {
	luxuryFee := (result.Distance + result.Time) * math.Max(cfg.LuxuryMultiplier-1, 0)
	result.ServiceFee += luxuryFee
	result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "vehicle.premium_luxury")
}

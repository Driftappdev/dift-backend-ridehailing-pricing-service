package pricing

import (
	"math"

	businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"
)

func applyPremiumAdjustment(result *FareResult, cfg businessconfig.FareConfig) {
	luxuryFee := (result.Distance + result.Time) * math.Max(cfg.LuxuryMultiplier-1, 0)
	result.ServiceFee += luxuryFee
	result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "vehicle.premium_luxury")
}

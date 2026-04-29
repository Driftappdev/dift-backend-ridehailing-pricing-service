package pricing

import (
	"math"

	businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"
)

func applyFamilyPlusAdjustment(result *FareResult, cfg businessconfig.FareConfig, req QuoteRequest) {
	result.ServiceFee += cfg.ComfortMultiplier*5 + math.Max(0, float64(req.PassengerCount-2))*cfg.PassengerSurchargePerHead
	result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "vehicle.family_plus_support")
}

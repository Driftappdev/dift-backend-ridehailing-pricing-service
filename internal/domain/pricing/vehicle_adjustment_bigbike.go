package pricing

import businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"

func applyBigBikeAdjustment(result *FareResult, cfg businessconfig.FareConfig) {
	result.ServiceFee += cfg.BigBikeSafetyFee
	result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "vehicle.bigbike_safety")
}

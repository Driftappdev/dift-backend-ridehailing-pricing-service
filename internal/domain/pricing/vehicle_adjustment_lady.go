package pricing

import businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"

func applyLadyAdjustment(result *FareResult, cfg businessconfig.FareConfig) {
	result.ServiceFee += cfg.LadyServiceFee
	result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "vehicle.lady_safety_assurance")
}

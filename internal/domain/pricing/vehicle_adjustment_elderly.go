package pricing

import businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"

func applyElderlyAdjustment(result *FareResult, cfg businessconfig.FareConfig) {
	result.ServiceFee += cfg.SeniorCareFee
	result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "vehicle.elderly_care")
}

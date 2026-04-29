package pricing

import businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"

func applySUVRelaxAdjustment(result *FareResult, cfg businessconfig.FareConfig) {
	result.ServiceFee += cfg.ComfortMultiplier * 8
	result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "vehicle.suv_relax_comfort")
}

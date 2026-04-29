package pricing

import businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"

func applyElectricAdjustment(result *FareResult, cfg businessconfig.FareConfig) {
	ecoDiscount := (result.Distance + result.Time) * (cfg.EmissionDiscountPercent / 100)
	result.Discount += ecoDiscount
	result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "vehicle.electric_emission_discount")
}

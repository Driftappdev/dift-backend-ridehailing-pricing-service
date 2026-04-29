package pricing

import businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"

func applyVehicleSpecificAdjustments(result *FareResult, cfg businessconfig.FareConfig, req QuoteRequest) {
	switch req.VehicleType {
	case VehicleBigBike:
		applyBigBikeAdjustment(result, cfg)
	case VehicleSUVRelax:
		applySUVRelaxAdjustment(result, cfg)
	case VehiclePremium:
		applyPremiumAdjustment(result, cfg)
	case VehicleLady:
		applyLadyAdjustment(result, cfg)
	case VehicleElectric:
		applyElectricAdjustment(result, cfg)
	case VehicleElderly:
		applyElderlyAdjustment(result, cfg)
	case VehicleFamilyPlus:
		applyFamilyPlusAdjustment(result, cfg, req)
	}
}

package vehicle

import (
	"math"

	businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"
	pricingdomain "dift_backend_go/pricing-service/internal/domain/pricing"
)

type FamilyPlusCalculator struct{}

func (FamilyPlusCalculator) Type() pricingdomain.VehicleType { return pricingdomain.VehicleFamilyPlus }

func (FamilyPlusCalculator) Apply(cfg businessconfig.FareConfig, req pricingdomain.QuoteRequest, result *pricingdomain.FareResult) {
	result.ServiceFee += cfg.ComfortMultiplier*5 + math.Max(0, float64(req.PassengerCount-2))*cfg.PassengerSurchargePerHead
	result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "vehicle.family_plus_support")
}

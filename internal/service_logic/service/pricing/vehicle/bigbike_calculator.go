package vehicle

import (
	businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"
	pricingdomain "dift_backend_go/pricing-service/internal/domain/pricing"
)

type BigBikeCalculator struct{}

func (BigBikeCalculator) Type() pricingdomain.VehicleType { return pricingdomain.VehicleBigBike }

func (BigBikeCalculator) Apply(cfg businessconfig.FareConfig, _ pricingdomain.QuoteRequest, result *pricingdomain.FareResult) {
	result.ServiceFee += cfg.BigBikeSafetyFee
	result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "vehicle.bigbike_safety")
}

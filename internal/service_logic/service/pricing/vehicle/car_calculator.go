package vehicle

import (
	businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"
	pricingdomain "dift_backend_go/pricing-service/internal/domain/pricing"
)

type CarCalculator struct{}

func (CarCalculator) Type() pricingdomain.VehicleType { return pricingdomain.VehicleCar }

func (CarCalculator) Apply(cfg businessconfig.FareConfig, _ pricingdomain.QuoteRequest, result *pricingdomain.FareResult) {
	result.ServiceFee += cfg.CarExtraServiceFee
	result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "vehicle.car_standard")
}

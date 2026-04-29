package vehicle

import (
	"testing"

	businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"
	pricingdomain "dift_backend_go/pricing-service/internal/domain/pricing"
)

func TestRegistryCoversAllSupportedVehicleTypes(t *testing.T) {
	registry := DefaultRegistry()
	for _, vehicleType := range pricingdomain.SupportedVehicleTypes() {
		if _, ok := registry[vehicleType]; !ok {
			t.Fatalf("calculator missing for vehicle type: %s", vehicleType)
		}
	}
}

func TestApplyPerVehicle(t *testing.T) {
	registry := DefaultRegistry()
	cfg := businessconfig.FareConfig{ServiceFee: 10, ComfortMultiplier: 1.2, LuxuryMultiplier: 1.3, BigBikeSafetyFee: 7, LadyServiceFee: 5, EmissionDiscountPercent: 4, SeniorCareFee: 6, PassengerSurchargePerHead: 3}

	for _, vehicleType := range pricingdomain.SupportedVehicleTypes() {
		calc := registry[vehicleType]
		result := &pricingdomain.FareResult{Distance: 100, Time: 20, ServiceFee: 10}
		req := pricingdomain.QuoteRequest{VehicleType: vehicleType, PassengerCount: 3}
		calc.Apply(cfg, req, result)
	}
}

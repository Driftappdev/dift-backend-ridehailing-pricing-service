package vehicle

import pricingdomain "dift_backend_go/pricing-service/internal/domain/pricing"

func DefaultRegistry() map[pricingdomain.VehicleType]Calculator {
	calculators := []Calculator{
		CarCalculator{},
		EcoCarCalculator{},
		MotorcycleCalculator{},
		VanCalculator{},
		BigBikeCalculator{},
		SUVRelaxCalculator{},
		PremiumCalculator{},
		LadyCalculator{},
		ElectricCalculator{},
		ElderlyCalculator{},
		FamilyPlusCalculator{},
	}

	registry := make(map[pricingdomain.VehicleType]Calculator, len(calculators))
	for _, c := range calculators {
		registry[c.Type()] = c
	}
	return registry
}

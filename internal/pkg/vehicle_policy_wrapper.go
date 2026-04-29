package pkg

import (
	"fmt"
	"strings"

	businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"
	pricingdomain "dift_backend_go/pricing-service/internal/domain/pricing"
	vehiclepricing "dift_backend_go/pricing-service/internal/service_logic/service/pricing/vehicle"
	govalidate "github.com/driftappdev/libpackage/resilience/validate"
)

// VehiclePolicyWrapper dispatches per-vehicle calculator implementations.
type VehiclePolicyWrapper struct {
	registry map[pricingdomain.VehicleType]vehiclepricing.Calculator
}

func NewVehiclePolicyWrapper() *VehiclePolicyWrapper {
	return &VehiclePolicyWrapper{registry: vehiclepricing.DefaultRegistry()}
}

func (w *VehiclePolicyWrapper) Apply(cfg businessconfig.FareConfig, req pricingdomain.QuoteRequest, result *pricingdomain.FareResult) error {
	vehicleType := strings.ToLower(string(req.VehicleType))
	if err := govalidate.OneOf("vehicle_type", vehicleType,
		"car", "ecocar", "motorcycle", "van",
		"bigbike", "suv_relax", "premium", "lady", "electric", "elderly", "family_plus",
	); err != nil {
		return err
	}

	calculator, ok := w.registry[req.VehicleType]
	if !ok {
		return fmt.Errorf("no calculator registered for vehicle type: %s", req.VehicleType)
	}

	calculator.Apply(cfg, req, result)
	return nil
}



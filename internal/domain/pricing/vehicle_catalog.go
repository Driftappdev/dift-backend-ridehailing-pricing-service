package pricing

var BaseVehicleTypes = []VehicleType{
	VehicleCar,
	VehicleEcoCar,
	VehicleMotorcycle,
	VehicleVan,
}

var ExtendedVehicleTypes = []VehicleType{
	VehicleBigBike,
	VehicleSUVRelax,
	VehiclePremium,
	VehicleLady,
	VehicleElectric,
	VehicleElderly,
	VehicleFamilyPlus,
}

func SupportedVehicleTypes() []VehicleType {
	out := make([]VehicleType, 0, len(BaseVehicleTypes)+len(ExtendedVehicleTypes))
	out = append(out, BaseVehicleTypes...)
	out = append(out, ExtendedVehicleTypes...)
	return out
}

func IsSupportedVehicleType(v VehicleType) bool {
	for _, item := range SupportedVehicleTypes() {
		if item == v {
			return true
		}
	}
	return false
}

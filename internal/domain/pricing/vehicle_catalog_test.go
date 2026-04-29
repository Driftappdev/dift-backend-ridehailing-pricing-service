package pricing

import "testing"

func TestExtendedVehicleTypesCount(t *testing.T) {
	if got := len(ExtendedVehicleTypes); got != 7 {
		t.Fatalf("expected 7 extended vehicle types, got %d", got)
	}
}

func TestAllExtendedVehicleTypesSupported(t *testing.T) {
	for _, v := range ExtendedVehicleTypes {
		if !IsSupportedVehicleType(v) {
			t.Fatalf("vehicle type %s should be supported", v)
		}
	}
}

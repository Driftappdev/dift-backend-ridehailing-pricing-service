package pricing

import (
	"math"
	"strings"
	"time"
)

type VehicleType string

const (
	VehicleCar        VehicleType = "car"
	VehicleEcoCar     VehicleType = "ecocar"
	VehicleMotorcycle VehicleType = "motorcycle"
	VehicleVan        VehicleType = "van"
	VehicleBigBike    VehicleType = "bigbike"
	VehicleSUVRelax   VehicleType = "suv_relax"
	VehiclePremium    VehicleType = "premium"
	VehicleLady       VehicleType = "lady"
	VehicleElectric   VehicleType = "electric"
	VehicleElderly    VehicleType = "elderly"
	VehicleFamilyPlus VehicleType = "family_plus"
)

type QuoteRequest struct {
	VehicleType      VehicleType
	DistanceKm       float64
	DurationMin      float64
	WaitingMin       float64
	Timestamp        time.Time
	AreaCode         string
	DemandIndex      float64
	SupplyIndex      float64
	TrafficIndex     float64
	RainIntensity    float64
	WeatherCondition string
	SpecialEvent     bool
	AirportPickup    bool
	PriorityBooking  bool
	RoundTrip        bool
	PassengerCount   int
	LuggageKg        float64
	RiderRating      float64
	LoyaltyTier      string
}

type FareResult struct {
	VehicleType      string             `json:"vehicle_type"`
	Currency         string             `json:"currency"`
	Base             float64            `json:"base"`
	Distance         float64            `json:"distance"`
	Time             float64            `json:"time"`
	Waiting          float64            `json:"waiting"`
	TrafficFee       float64            `json:"traffic_fee"`
	RushHourFee      float64            `json:"rush_hour_fee"`
	NightFee         float64            `json:"night_fee"`
	WeatherFee       float64            `json:"weather_fee"`
	SafetyFee        float64            `json:"safety_fee"`
	SurgeFee         float64            `json:"surge_fee"`
	ServiceFee       float64            `json:"service_fee"`
	AirportFee       float64            `json:"airport_fee"`
	PriorityFee      float64            `json:"priority_fee"`
	Discount         float64            `json:"discount"`
	DemandFactor     float64            `json:"demand_factor"`
	RiskScore        float64            `json:"risk_score"`
	EffectiveRate    float64            `json:"effective_rate"`
	Subtotal         float64            `json:"subtotal"`
	Total            float64            `json:"total"`
	AppliedPolicyIDs []string           `json:"applied_policy_ids"`
	Metadata         map[string]float64 `json:"metadata"`
}

func NormalizeVehicleType(v string) VehicleType {
	key := strings.ToLower(strings.TrimSpace(v))
	key = strings.ReplaceAll(key, "-", "_")
	key = strings.ReplaceAll(key, " ", "_")

	aliases := map[string]VehicleType{
		"eco":            VehicleEcoCar,
		"moto":           VehicleMotorcycle,
		"bike":           VehicleMotorcycle,
		"ev":             VehicleElectric,
		"suvrelax":       VehicleSUVRelax,
		"big_bike":       VehicleBigBike,
		"luxury":         VehiclePremium,
		"lady_service":   VehicleLady,
		"senior":         VehicleElderly,
		"elder":          VehicleElderly,
		"family":         VehicleFamilyPlus,
		"familyplus":     VehicleFamilyPlus,
		"suv":            VehicleSUVRelax,
		"premium_luxury": VehiclePremium,
	}
	if vType, ok := aliases[key]; ok {
		return vType
	}
	return VehicleType(key)
}

func IsRushHour(t time.Time) bool {
	h := t.Hour()
	return (h >= 7 && h < 10) || (h >= 16 && h < 20)
}

func IsNightHour(t time.Time) bool {
	h := t.Hour()
	return h >= 22 || h < 5
}

func Clamp(v, minV, maxV float64) float64 {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

func RoundCurrency(v float64) float64 {
	return math.Round(v*100) / 100
}

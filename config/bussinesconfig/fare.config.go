package bussinesconfig

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type RateTier struct {
	FromKm float64 `yaml:"from_km"  json:"from_km"`
	ToKm   float64 `yaml:"to_km"  json:"to_km"`
	Rate   float64 `yaml:"rate"  json:"rate"`
}

type FareConfig struct {
	BaseFare                  float64    `yaml:"base_fare"  json:"base_fare"`
	PerKmRates                []RateTier `yaml:"per_km_rates"  json:"per_km_rates"`
	PerMinRate                float64    `yaml:"per_min_rate"  json:"per_min_rate"`
	WaitingPerMinRate         float64    `yaml:"waiting_per_min_rate"  json:"waiting_per_min_rate"`
	RushHourMult              float64    `yaml:"rush_hour_multiplier"  json:"rush_hour_multiplier"`
	NightHourMult             float64    `yaml:"night_hour_multiplier"  json:"night_hour_multiplier"`
	WeekendMultiplier         float64    `yaml:"weekend_multiplier"  json:"weekend_multiplier"`
	TrafficFeeRate            float64    `yaml:"traffic_fee_rate"  json:"traffic_fee_rate"`
	ServiceFee                float64    `yaml:"service_fee"  json:"service_fee"`
	DiscountPercent           float64    `yaml:"discount_percent"  json:"discount_percent"`
	SurgeMultiplier           float64    `yaml:"surge_multiplier"  json:"surge_multiplier"`
	MaxSurgeCap               float64    `yaml:"max_surge_cap"  json:"max_surge_cap"`
	MinFare                   float64    `yaml:"min_fare"  json:"min_fare"`
	IdleTrafficThresholdRatio float64    `yaml:"idle_traffic_threshold_ratio"  json:"idle_traffic_threshold_ratio"`

	WeatherImpactRate       float64 `yaml:"weather_impact_rate"  json:"weather_impact_rate"`
	SafetyBufferRate        float64 `yaml:"safety_buffer_rate"  json:"safety_buffer_rate"`
	EmissionDiscountPercent float64 `yaml:"emission_discount_percent"  json:"emission_discount_percent"`

	LuxuryMultiplier  float64 `yaml:"luxury_multiplier"  json:"luxury_multiplier"`
	ComfortMultiplier float64 `yaml:"comfort_multiplier"  json:"comfort_multiplier"`
	SeniorCareFee     float64 `yaml:"senior_care_fee"  json:"senior_care_fee"`
	LadyServiceFee    float64 `yaml:"lady_service_fee"  json:"lady_service_fee"`
	BigBikeSafetyFee  float64 `yaml:"bigbike_safety_fee"  json:"bigbike_safety_fee"`

	LuggageSurchargePerKg     float64 `yaml:"luggage_surcharge_per_kg"  json:"luggage_surcharge_per_kg"`
	PassengerSurchargePerHead float64 `yaml:"passenger_surcharge_per_head"  json:"passenger_surcharge_per_head"`
	PriorityBookingFee        float64 `yaml:"priority_booking_fee"  json:"priority_booking_fee"`
	AirportPickupFee          float64 `yaml:"airport_pickup_fee"  json:"airport_pickup_fee"`

	LongTripThresholdKm     float64 `yaml:"long_trip_threshold_km"  json:"long_trip_threshold_km"`
	LongTripDiscountPercent float64 `yaml:"long_trip_discount_percent"  json:"long_trip_discount_percent"`
	EventDemandBoost        float64 `yaml:"event_demand_boost"  json:"event_demand_boost"`

	// Backward-compatible fields for legacy calculator package.
	TrafficThresholdRatio   float64 `yaml:"traffic_threshold_ratio,omitempty"`
	CarExtraServiceFee      float64 `yaml:"car_extra_service_fee,omitempty"`
	EcoServiceFeeFactor     float64 `yaml:"eco_service_fee_factor,omitempty"`
	EcoPromoExtraDiscount   float64 `yaml:"eco_promo_extra_discount,omitempty"`
	MotoServiceFeeFactor    float64 `yaml:"moto_service_fee_factor,omitempty"`
	VanExtraServiceFee      float64 `yaml:"van_extra_service_fee,omitempty"`
	VanWeightSurchargePerKg float64 `yaml:"van_weight_surcharge_per_kg,omitempty"`
	DefaultVanWeightKg      float64 `yaml:"default_van_weight_kg,omitempty"`
	TempVanLoadKg           float64 `yaml:"temp_van_load_kg,omitempty"`
}

type AllFareConfigs struct {
	Car        FareConfig `yaml:"car"`
	Eco        FareConfig `yaml:"eco"`
	Moto       FareConfig `yaml:"moto"`
	Van        FareConfig `yaml:"van"`
	BigBike    FareConfig `yaml:"bigbike"`
	SUVRelax   FareConfig `yaml:"suv_relax"`
	Premium    FareConfig `yaml:"premium"`
	Lady       FareConfig `yaml:"lady"`
	Electric   FareConfig `yaml:"electric"`
	Elderly    FareConfig `yaml:"elderly"`
	FamilyPlus FareConfig `yaml:"family_plus"`
}

func LoadFareConfigFromFile(path string) (*AllFareConfigs, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read fare config file '%s': %w", path, err)
	}

	var cfg AllFareConfigs
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse fare config YAML: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid fare config: %w", err)
	}

	return &cfg, nil
}

func (a *AllFareConfigs) VehicleConfig(vehicleType string) (FareConfig, bool) {
	switch strings.ToLower(strings.TrimSpace(vehicleType)) {
	case "car":
		return a.Car, true
	case "ecocar":
		return a.Eco, true
	case "motorcycle":
		return a.Moto, true
	case "van":
		return a.Van, true
	case "bigbike":
		return a.BigBike, true
	case "suv_relax":
		return a.SUVRelax, true
	case "premium":
		return a.Premium, true
	case "lady":
		return a.Lady, true
	case "electric":
		return a.Electric, true
	case "elderly":
		return a.Elderly, true
	case "family_plus":
		return a.FamilyPlus, true
	default:
		return FareConfig{}, false
	}
}

func (a *AllFareConfigs) Validate() error {
	vehicles := map[string]FareConfig{
		"car":         a.Car,
		"eco":         a.Eco,
		"moto":        a.Moto,
		"van":         a.Van,
		"bigbike":     a.BigBike,
		"suv_relax":   a.SUVRelax,
		"premium":     a.Premium,
		"lady":        a.Lady,
		"electric":    a.Electric,
		"elderly":     a.Elderly,
		"family_plus": a.FamilyPlus,
	}
	for name, cfg := range vehicles {
		if err := validateVehicleConfig(name, cfg); err != nil {
			return err
		}
	}
	return nil
}

func validateVehicleConfig(name string, cfg FareConfig) error {
	if cfg.BaseFare <= 0 {
		return fmt.Errorf("%s: base_fare must be greater than zero", name)
	}
	if len(cfg.PerKmRates) == 0 {
		return fmt.Errorf("%s: per_km_rates must not be empty", name)
	}
	for i, tier := range cfg.PerKmRates {
		if tier.ToKm <= tier.FromKm {
			return fmt.Errorf("%s: per_km_rates[%d]: to_km must be > from_km", name, i)
		}
		if tier.Rate <= 0 {
			return fmt.Errorf("%s: per_km_rates[%d]: rate must be positive", name, i)
		}
	}
	if cfg.PerMinRate < 0 || cfg.WaitingPerMinRate < 0 {
		return fmt.Errorf("%s: minute rates must not be negative", name)
	}
	if cfg.SurgeMultiplier <= 0 || cfg.MaxSurgeCap <= 0 {
		return fmt.Errorf("%s: surge values must be positive", name)
	}
	if cfg.SurgeMultiplier > cfg.MaxSurgeCap {
		return fmt.Errorf("%s: max_surge_cap must >= surge_multiplier", name)
	}
	if cfg.DiscountPercent < 0 || cfg.DiscountPercent > 100 {
		return fmt.Errorf("%s: discount_percent must be 0..100", name)
	}
	if cfg.MinFare <= 0 {
		return fmt.Errorf("%s: min_fare must be positive", name)
	}
	if cfg.LongTripDiscountPercent < 0 || cfg.LongTripDiscountPercent > 100 {
		return fmt.Errorf("%s: long_trip_discount_percent must be 0..100", name)
	}
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("vehicle name cannot be empty")
	}
	return nil
}

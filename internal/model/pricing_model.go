package model

import "time"

type PricingQuote struct {
	VehicleType      string
	DistanceKm       float64
	DurationMin      float64
	AreaCode         string
	Timestamp        time.Time
	WaitingMin       float64
	DemandIndex      float64
	SupplyIndex      float64
	TrafficIndex     float64
	WeatherCondition string
	RainIntensity    float64
	SpecialEvent     bool
	AirportPickup    bool
	PriorityBooking  bool
	RoundTrip        bool
	PassengerCount   int
	LuggageKg        float64
	RiderRating      float64
	LoyaltyTier      string
}

type PricingResult struct {
	VehicleType  string
	TotalFare    float64
	BaseFare     float64
	DistanceFare float64
	TimeFare     float64
	RushHourFee  float64
	NightFee     float64
	TrafficFee   float64
	SurgeFee     float64
	ServiceFee   float64
	Discount     float64
}

type PricingSignalFactors struct {
	ZoneMultiplier         float64
	WeatherMultiplier      float64
	DemandSupplyMultiplier float64
	TrafficMultiplier      float64
	FuelMultiplier         float64
	CampaignMultiplier     float64
	ManualAdjustment       float64
	CompositeMultiplier    float64
	WeatherCondition       string
	ActiveCampaignCount    int
}

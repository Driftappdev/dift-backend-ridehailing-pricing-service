package pricing

import (
	"math"
	"strings"

	businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"
)

type VehicleAdjuster func(cfg businessconfig.FareConfig, req QuoteRequest, result *FareResult) error

func CalculateFare(cfg businessconfig.FareConfig, req QuoteRequest, resolvedDemandFactor float64) FareResult {
	return CalculateFareWithAdjuster(cfg, req, resolvedDemandFactor, nil)
}

func CalculateFareWithAdjuster(
	cfg businessconfig.FareConfig,
	req QuoteRequest,
	resolvedDemandFactor float64,
	adjuster VehicleAdjuster,
) FareResult {
	result := FareResult{
		VehicleType: string(req.VehicleType),
		Currency:    "THB",
		Metadata:    map[string]float64{},
	}

	distanceKm := math.Max(0, req.DistanceKm)
	durationMin := math.Max(0, req.DurationMin)
	waitingMin := math.Max(0, req.WaitingMin)

	result.Base = cfg.BaseFare
	result.Distance = tieredDistanceFare(cfg.PerKmRates, distanceKm)
	result.Time = durationMin * cfg.PerMinRate
	result.Waiting = waitingMin * cfg.WaitingPerMinRate

	activeSubtotal := result.Distance + result.Time + result.Waiting

	trafficIndex := deriveTrafficIndex(req, durationMin, distanceKm, cfg.IdleTrafficThresholdRatio)
	result.TrafficFee = activeSubtotal * cfg.TrafficFeeRate * trafficIndex
	result.Metadata["traffic_index"] = trafficIndex

	if IsRushHour(req.Timestamp) {
		result.RushHourFee = activeSubtotal * (cfg.RushHourMult - 1)
		result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "time.rush_hour")
	}
	if IsNightHour(req.Timestamp) {
		result.NightFee = activeSubtotal * (cfg.NightHourMult - 1)
		result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "time.night")
	}
	if req.Timestamp.Weekday() == 0 || req.Timestamp.Weekday() == 6 {
		weekendFee := activeSubtotal * (cfg.WeekendMultiplier - 1)
		if weekendFee > 0 {
			result.NightFee += weekendFee
			result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "time.weekend")
		}
	}

	weatherImpact := weatherMultiplier(req.WeatherCondition, req.RainIntensity)
	result.WeatherFee = activeSubtotal * cfg.WeatherImpactRate * (weatherImpact - 1)
	result.Metadata["weather_impact"] = weatherImpact

	safetyRisk := safetyRiskScore(req, trafficIndex, weatherImpact)
	result.RiskScore = safetyRisk
	result.SafetyFee = activeSubtotal * cfg.SafetyBufferRate * safetyRisk
	if result.SafetyFee > 0 {
		result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "risk.safety_buffer")
	}

	demandFactor := resolveDemandFactor(req, resolvedDemandFactor, trafficIndex, cfg)
	result.DemandFactor = demandFactor
	surgeBase := activeSubtotal + result.TrafficFee + result.RushHourFee + result.NightFee + result.WeatherFee
	if demandFactor > 1 {
		result.SurgeFee = surgeBase * (demandFactor - 1)
		result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "market.dynamic_surge")
	}

	result.ServiceFee = cfg.ServiceFee
	if req.PriorityBooking {
		result.PriorityFee = cfg.PriorityBookingFee
		result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "booking.priority")
	}
	if req.AirportPickup {
		result.AirportFee = cfg.AirportPickupFee
		result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "zone.airport")
	}

	result.ServiceFee += math.Max(0, float64(req.PassengerCount-1)) * cfg.PassengerSurchargePerHead
	result.ServiceFee += math.Max(0, req.LuggageKg) * cfg.LuggageSurchargePerKg

	if adjuster != nil {
		_ = adjuster(cfg, req, &result)
	} else {
		applyVehicleSpecificAdjustments(&result, cfg, req)
	}

	gross := result.Base + result.Distance + result.Time + result.Waiting + result.TrafficFee + result.RushHourFee + result.NightFee + result.WeatherFee + result.SafetyFee + result.SurgeFee + result.ServiceFee + result.PriorityFee + result.AirportFee
	result.Subtotal = gross

	discountRate := loyaltyDiscount(req.LoyaltyTier) + cfg.DiscountPercent/100
	if distanceKm >= cfg.LongTripThresholdKm {
		discountRate += cfg.LongTripDiscountPercent / 100
		result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "trip.long_trip_discount")
	}
	if req.RoundTrip {
		discountRate += 0.02
		result.AppliedPolicyIDs = append(result.AppliedPolicyIDs, "trip.round_trip")
	}
	discountRate = Clamp(discountRate, 0, 0.45)

	result.Discount = gross * discountRate
	total := gross - result.Discount
	if total < cfg.MinFare {
		total = cfg.MinFare
	}
	result.Total = RoundCurrency(total)
	if distanceKm > 0 {
		result.EffectiveRate = RoundCurrency(result.Total / distanceKm)
	}

	result.Base = RoundCurrency(result.Base)
	result.Distance = RoundCurrency(result.Distance)
	result.Time = RoundCurrency(result.Time)
	result.Waiting = RoundCurrency(result.Waiting)
	result.TrafficFee = RoundCurrency(result.TrafficFee)
	result.RushHourFee = RoundCurrency(result.RushHourFee)
	result.NightFee = RoundCurrency(result.NightFee)
	result.WeatherFee = RoundCurrency(result.WeatherFee)
	result.SafetyFee = RoundCurrency(result.SafetyFee)
	result.SurgeFee = RoundCurrency(result.SurgeFee)
	result.ServiceFee = RoundCurrency(result.ServiceFee)
	result.PriorityFee = RoundCurrency(result.PriorityFee)
	result.AirportFee = RoundCurrency(result.AirportFee)
	result.Discount = RoundCurrency(result.Discount)
	result.Subtotal = RoundCurrency(result.Subtotal)
	result.RiskScore = RoundCurrency(result.RiskScore)
	result.DemandFactor = RoundCurrency(result.DemandFactor)

	return result
}

func tieredDistanceFare(tiers []businessconfig.RateTier, distanceKm float64) float64 {
	fare := 0.0
	for _, tier := range tiers {
		if distanceKm <= tier.FromKm {
			continue
		}
		to := math.Min(distanceKm, tier.ToKm)
		fare += (to - tier.FromKm) * tier.Rate
	}
	return fare
}

func deriveTrafficIndex(req QuoteRequest, durationMin, distanceKm, threshold float64) float64 {
	if req.TrafficIndex > 0 {
		return Clamp(req.TrafficIndex, 0.7, 2.2)
	}
	if threshold <= 0 {
		threshold = 3.5
	}
	ratio := durationMin / math.Max(distanceKm, 1)
	congestion := ratio / threshold
	return Clamp(congestion, 0.7, 2.2)
}

func weatherMultiplier(condition string, rain float64) float64 {
	condition = strings.ToLower(strings.TrimSpace(condition))
	base := 1.0
	switch condition {
	case "rain", "storm", "thunderstorm":
		base = 1.10
	case "fog":
		base = 1.08
	case "heat", "hot":
		base = 1.03
	}
	rainBoost := Clamp(rain/100, 0, 0.15)
	return base + rainBoost
}

func resolveDemandFactor(req QuoteRequest, resolvedDemandFactor, trafficIndex float64, cfg businessconfig.FareConfig) float64 {
	demand := resolvedDemandFactor
	if req.DemandIndex > 0 && req.SupplyIndex > 0 {
		demand = req.DemandIndex / math.Max(req.SupplyIndex, 0.2)
	}
	demand = Clamp(demand, 0.8, cfg.MaxSurgeCap)
	demand = demand * cfg.SurgeMultiplier
	demand = demand + (trafficIndex-1)*0.15
	if req.SpecialEvent {
		demand += cfg.EventDemandBoost
	}
	return Clamp(demand, 0.8, cfg.MaxSurgeCap)
}

func safetyRiskScore(req QuoteRequest, trafficIndex, weatherImpact float64) float64 {
	risk := 0.15
	if IsNightHour(req.Timestamp) {
		risk += 0.15
	}
	if trafficIndex > 1 {
		risk += (trafficIndex - 1) * 0.20
	}
	if weatherImpact > 1 {
		risk += (weatherImpact - 1) * 0.35
	}
	if req.RiderRating > 0 && req.RiderRating < 4.0 {
		risk += 0.12
	}
	return Clamp(risk, 0.05, 1.0)
}

func loyaltyDiscount(tier string) float64 {
	switch strings.ToLower(strings.TrimSpace(tier)) {
	case "platinum":
		return 0.07
	case "gold":
		return 0.05
	case "silver":
		return 0.03
	default:
		return 0
	}
}

package service

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"
	pricingdomain "dift_backend_go/pricing-service/internal/domain/pricing"
	cacheport "dift_backend_go/pricing-service/internal/interface/cache"
	pricingport "dift_backend_go/pricing-service/internal/interface/service/pricing"
	"dift_backend_go/pricing-service/internal/model"
	pkg "dift_backend_go/pricing-service/internal/pkg"
)

var (
	ErrUnknownVehicle = errors.New("unknown vehicle type")
	ErrInvalidInput   = errors.New("invalid input")
)

type PricingService struct {
	fares          *businessconfig.AllFareConfigs
	fareCache      cacheport.FareCache
	signalsClient  pricingport.SignalsClient
	ttl            time.Duration
	vehicleWrapper pricingport.VehiclePolicyWrapper
	runtimeWrapper pricingport.RuntimeWrapper
}

var _ pricingport.CalculationService = (*PricingService)(nil)

func NewPricingService(
	fares *businessconfig.AllFareConfigs,
	fareCache cacheport.FareCache,
	signalsClient pricingport.SignalsClient,
	ttl time.Duration,
	responseTimeout time.Duration,
) *PricingService {
	return &PricingService{
		fares:          fares,
		fareCache:      fareCache,
		signalsClient:  signalsClient,
		ttl:            ttl,
		vehicleWrapper: pkg.NewVehiclePolicyWrapper(),
		runtimeWrapper: pkg.NewRuntimeWrapper(responseTimeout),
	}
}

func (s *PricingService) CalculateFare(ctx context.Context, quote model.PricingQuote) (model.PricingResult, error) {
	req := modelToDomainQuote(quote)
	req.VehicleType = pricingdomain.NormalizeVehicleType(string(req.VehicleType))
	if err := validateQuoteRequest(req); err != nil {
		return model.PricingResult{}, err
	}

	cfg, ok := s.fares.VehicleConfig(string(req.VehicleType))
	if !ok {
		return model.PricingResult{}, ErrUnknownVehicle
	}

	if req.Timestamp.IsZero() {
		req.Timestamp = time.Now()
	}
	if strings.TrimSpace(req.AreaCode) == "" {
		req.AreaCode = "default"
	}

	cacheKey := s.cacheKey(req)
	if s.fareCache != nil {
		if raw, err := s.fareCache.GetRaw(ctx, cacheKey); err == nil && raw != "" {
			var cached model.PricingResult
			if err := json.Unmarshal([]byte(raw), &cached); err == nil {
				return cached, nil
			}
		}
	}

	signalFactors := s.resolveSignalFactors(ctx, req.AreaCode)
	req = enrichQuoteWithSignalFactors(req, signalFactors)

	result, err := s.runtimeWrapper.Execute(ctx, func(_ context.Context) (pricingdomain.FareResult, error) {
		demandFactor := pricingdomain.Clamp(signalFactors.DemandSupplyMultiplier, 0.8, 3.5)
		res := pricingdomain.CalculateFareWithAdjuster(cfg, req, demandFactor, s.vehicleWrapper.Apply)
		return res, nil
	})
	if err != nil {
		return model.PricingResult{}, err
	}
	modelResult := domainToModelResult(result)

	if s.fareCache != nil {
		if bytes, err := json.Marshal(modelResult); err == nil {
			_ = s.fareCache.SetWithTTL(ctx, cacheKey, bytes, s.ttl)
		}
	}

	return modelResult, nil
}

func validateQuoteRequest(req pricingdomain.QuoteRequest) error {
	if !pricingdomain.IsSupportedVehicleType(req.VehicleType) {
		return fmt.Errorf("%w: %s", ErrUnknownVehicle, req.VehicleType)
	}
	if req.DistanceKm < 0 || req.DurationMin < 0 || req.WaitingMin < 0 {
		return fmt.Errorf("%w: distance/duration/waiting cannot be negative", ErrInvalidInput)
	}
	if req.DistanceKm == 0 && req.DurationMin == 0 {
		return fmt.Errorf("%w: distance and duration cannot both be zero", ErrInvalidInput)
	}
	if req.PassengerCount < 0 {
		return fmt.Errorf("%w: passenger_count cannot be negative", ErrInvalidInput)
	}
	if req.LuggageKg < 0 {
		return fmt.Errorf("%w: luggage_kg cannot be negative", ErrInvalidInput)
	}
	if req.RiderRating < 0 {
		return fmt.Errorf("%w: rider_rating cannot be negative", ErrInvalidInput)
	}
	return nil
}

func (s *PricingService) cacheKey(req pricingdomain.QuoteRequest) string {
	payload := map[string]any{
		"v":  req.VehicleType,
		"d":  math.Round(req.DistanceKm*100) / 100,
		"t":  math.Round(req.DurationMin*100) / 100,
		"w":  math.Round(req.WaitingMin*100) / 100,
		"a":  req.AreaCode,
		"h":  req.Timestamp.Unix() / 300,
		"p":  req.PassengerCount,
		"l":  math.Round(req.LuggageKg*10) / 10,
		"e":  req.SpecialEvent,
		"ap": req.AirportPickup,
		"pr": req.PriorityBooking,
	}
	bytes, _ := json.Marshal(payload)
	sum := sha1.Sum(bytes)
	return "fare:v2:" + hex.EncodeToString(sum[:])
}

func (s *PricingService) resolveSignalFactors(ctx context.Context, areaCode string) model.PricingSignalFactors {
	cacheKey := "signal:v1:" + strings.ToLower(strings.TrimSpace(areaCode))

	if s.signalsClient != nil {
		if snapshot, err := s.signalsClient.GetFactorSnapshot(ctx, areaCode); err == nil {
			normalized := normalizeSignalFactors(snapshot)
			if s.fareCache != nil {
				if b, mErr := json.Marshal(normalized); mErr == nil {
					_ = s.fareCache.SetWithTTL(ctx, cacheKey, b, s.ttl)
				}
			}
			return normalized
		}
	}

	if s.fareCache != nil {
		if raw, err := s.fareCache.GetRaw(ctx, cacheKey); err == nil && raw != "" {
			var snapshot model.PricingSignalFactors
			if uErr := json.Unmarshal([]byte(raw), &snapshot); uErr == nil {
				return normalizeSignalFactors(snapshot)
			}
		}
	}

	fallback := model.PricingSignalFactors{
		ZoneMultiplier:         1.0,
		WeatherMultiplier:      1.0,
		DemandSupplyMultiplier: 1.0,
		TrafficMultiplier:      1.0,
		FuelMultiplier:         1.0,
		CampaignMultiplier:     1.0,
		ManualAdjustment:       1.0,
		CompositeMultiplier:    1.0,
	}
	return fallback
}

func normalizeSignalFactors(v model.PricingSignalFactors) model.PricingSignalFactors {
	v.ZoneMultiplier = normalizeMultiplier(v.ZoneMultiplier)
	v.WeatherMultiplier = normalizeMultiplier(v.WeatherMultiplier)
	v.DemandSupplyMultiplier = pricingdomain.Clamp(normalizeMultiplier(v.DemandSupplyMultiplier), 0.8, 3.5)
	v.TrafficMultiplier = normalizeMultiplier(v.TrafficMultiplier)
	v.FuelMultiplier = normalizeMultiplier(v.FuelMultiplier)
	v.CampaignMultiplier = normalizeMultiplier(v.CampaignMultiplier)
	v.ManualAdjustment = normalizeMultiplier(v.ManualAdjustment)
	v.CompositeMultiplier = normalizeMultiplier(v.CompositeMultiplier)
	return v
}

func normalizeMultiplier(v float64) float64 {
	if v <= 0 {
		return 1.0
	}
	return v
}

func enrichQuoteWithSignalFactors(req pricingdomain.QuoteRequest, factors model.PricingSignalFactors) pricingdomain.QuoteRequest {
	req.DemandIndex = math.Max(req.DemandIndex, factors.DemandSupplyMultiplier)
	req.SupplyIndex = math.Max(req.SupplyIndex, 1.0)
	req.TrafficIndex = math.Max(req.TrafficIndex, factors.TrafficMultiplier)
	if req.WeatherCondition == "" {
		req.WeatherCondition = factors.WeatherCondition
	}
	if req.WeatherCondition != "" && req.RainIntensity <= 0 && factors.WeatherMultiplier > 1 {
		req.RainIntensity = (factors.WeatherMultiplier - 1.0) * 100
	}
	return req
}

func modelToDomainQuote(v model.PricingQuote) pricingdomain.QuoteRequest {
	return pricingdomain.QuoteRequest{
		VehicleType:      pricingdomain.NormalizeVehicleType(v.VehicleType),
		DistanceKm:       v.DistanceKm,
		DurationMin:      v.DurationMin,
		AreaCode:         v.AreaCode,
		Timestamp:        v.Timestamp,
		WaitingMin:       v.WaitingMin,
		DemandIndex:      v.DemandIndex,
		SupplyIndex:      v.SupplyIndex,
		TrafficIndex:     v.TrafficIndex,
		WeatherCondition: v.WeatherCondition,
		RainIntensity:    v.RainIntensity,
		SpecialEvent:     v.SpecialEvent,
		AirportPickup:    v.AirportPickup,
		PriorityBooking:  v.PriorityBooking,
		RoundTrip:        v.RoundTrip,
		PassengerCount:   v.PassengerCount,
		LuggageKg:        v.LuggageKg,
		RiderRating:      v.RiderRating,
		LoyaltyTier:      v.LoyaltyTier,
	}
}

func domainToModelResult(v pricingdomain.FareResult) model.PricingResult {
	return model.PricingResult{
		VehicleType:  v.VehicleType,
		TotalFare:    v.Total,
		BaseFare:     v.Base,
		DistanceFare: v.Distance,
		TimeFare:     v.Time + v.Waiting,
		RushHourFee:  v.RushHourFee,
		NightFee:     v.NightFee + v.WeatherFee,
		TrafficFee:   v.TrafficFee + v.SafetyFee,
		SurgeFee:     v.SurgeFee,
		ServiceFee:   v.ServiceFee + v.AirportFee + v.PriorityFee,
		Discount:     v.Discount,
	}
}

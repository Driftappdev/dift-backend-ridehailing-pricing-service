package signalsadapter

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	pricingport "dift_backend_go/pricing-service/internal/interface/service/pricing"
	"dift_backend_go/pricing-service/internal/model"
)

type SnapshotClient interface {
	GetRawBytes(ctx context.Context, key string) ([]byte, error)
}

type SignalsClientAdapter struct {
	client      SnapshotClient
	keyPrefix   string
	keyTemplate string
}

var _ pricingport.SignalsClient = (*SignalsClientAdapter)(nil)

func NewSignalsClientAdapter(client SnapshotClient, keyPrefix string) *SignalsClientAdapter {
	if strings.TrimSpace(keyPrefix) == "" {
		keyPrefix = "pricing:cache:"
	}
	return &SignalsClientAdapter{
		client:      client,
		keyPrefix:   keyPrefix,
		keyTemplate: "pf:%s",
	}
}

func (a *SignalsClientAdapter) GetFactorSnapshot(ctx context.Context, areaCode string) (model.PricingSignalFactors, error) {
	zone := strings.ToUpper(strings.TrimSpace(areaCode))
	if zone == "" {
		return model.PricingSignalFactors{}, fmt.Errorf("area code is required")
	}

	key := a.keyPrefix + fmt.Sprintf(a.keyTemplate, zone)
	payload, err := a.client.GetRawBytes(ctx, key)
	if err != nil {
		return model.PricingSignalFactors{}, err
	}

	var cached struct {
		ZoneMultiplier float64 `json:"zone_multiplier"`
		Weather        struct {
			Condition  string  `json:"condition"`
			Multiplier float64 `json:"multiplier"`
		} `json:"weather"`
		DemandSupply struct {
			NetMultiplier float64 `json:"net_multiplier"`
		} `json:"demand_supply"`
		Traffic struct {
			Multiplier float64 `json:"multiplier"`
		} `json:"traffic"`
		FuelCosts []struct {
			Multiplier float64 `json:"multiplier"`
		} `json:"fuel_costs"`
		ActiveCampaigns []struct {
			DiscountType  string  `json:"discount_type"`
			DiscountValue float64 `json:"discount_value"`
		} `json:"active_campaigns"`
		CompositeMultiplier float64 `json:"composite_multiplier"`
	}
	if err := json.Unmarshal(payload, &cached); err != nil {
		return model.PricingSignalFactors{}, err
	}

	fuelMultiplier := 1.0
	if len(cached.FuelCosts) > 0 {
		sum := 0.0
		cnt := 0
		for _, f := range cached.FuelCosts {
			if f.Multiplier > 0 {
				sum += f.Multiplier
				cnt++
			}
		}
		if cnt > 0 {
			fuelMultiplier = sum / float64(cnt)
		}
	}

	campaignMultiplier := 1.0
	for _, cp := range cached.ActiveCampaigns {
		if strings.EqualFold(strings.TrimSpace(cp.DiscountType), "PERCENT") && cp.DiscountValue > 0 {
			rate := cp.DiscountValue / 100.0
			if rate > 0.5 {
				rate = 0.5
			}
			campaignMultiplier *= (1 - rate)
		}
	}
	if campaignMultiplier < 0.6 {
		campaignMultiplier = 0.6
	}

	return model.PricingSignalFactors{
		ZoneMultiplier:         normalize(cached.ZoneMultiplier),
		WeatherMultiplier:      normalize(cached.Weather.Multiplier),
		DemandSupplyMultiplier: normalize(cached.DemandSupply.NetMultiplier),
		TrafficMultiplier:      normalize(cached.Traffic.Multiplier),
		FuelMultiplier:         normalize(fuelMultiplier),
		CampaignMultiplier:     normalize(campaignMultiplier),
		ManualAdjustment:       1.0,
		CompositeMultiplier:    normalize(cached.CompositeMultiplier),
		WeatherCondition:       strings.TrimSpace(cached.Weather.Condition),
		ActiveCampaignCount:    len(cached.ActiveCampaigns),
	}, nil
}

func normalize(v float64) float64 {
	if v <= 0 {
		return 1.0
	}
	return v
}

package config

import (
	"log"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Rate struct {
	FromKM int     `yaml:"from_km"`
	ToKM   int     `yaml:"to_km"`
	Rate   float64 `yaml:"rate"`
}

type ServerConfig struct {
	GrpcPort int    `yaml:"grpc_port"`
	LogLevel string `yaml:"log_level"`
}

type ServicesConfig struct {
	PricingSignalsCachePrefix string `yaml:"pricing_signals_cache_prefix"`
}

type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	DB       int    `yaml:"db"`
	CacheTTL int    `yaml:"cache_ttl_sec"`
}

type FareConfig struct {
	BaseFare              float64 `yaml:"base_fare"`
	PerKmRates            []Rate  `yaml:"per_km_rates"`
	PerMinRate            float64 `yaml:"per_min_rate"`
	RushHourMultiplier    float64 `yaml:"rush_hour_multiplier"`
	NightHourMultiplier   float64 `yaml:"night_hour_multiplier"`
	TrafficFeeRate        float64 `yaml:"traffic_fee_rate"`
	ServiceFee            float64 `yaml:"service_fee"`
	DiscountPercent       float64 `yaml:"discount_percent"`
	SurgeMultiplier       float64 `yaml:"surge_multiplier"`
	MaxSurgeCap           float64 `yaml:"max_surge_cap"`
	MinFare               float64 `yaml:"min_fare"`
	ExtraServiceFee       float64 `yaml:"extra_service_fee,omitempty"`
	TrafficThresholdRatio float64 `yaml:"traffic_threshold_ratio,omitempty"`
}

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Services ServicesConfig `yaml:"services"`
	Redis    RedisConfig    `yaml:"redis"`

	Car  FareConfig `yaml:"car"`
	Eco  FareConfig `yaml:"eco"`
	Moto FareConfig `yaml:"moto"`
	Van  FareConfig `yaml:"van"`
}

func LoadConfig(path string) *Config {
	file, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("Cannot read config file: %v", err)
	}

	cfg := &Config{}
	if err := yaml.Unmarshal(file, cfg); err != nil {
		log.Fatalf("Cannot parse config YAML: %v", err)
	}

	return cfg
}

func (r *RedisConfig) TTLDuration() time.Duration {
	return time.Duration(r.CacheTTL) * time.Second
}

package main

import (
	"fmt"
	"log"
	"time"

	config "dift_backend_go/pricing-service/config/appconfig"
	businessconfig "dift_backend_go/pricing-service/config/bussinesconfig"
	grpcadapter "dift_backend_go/pricing-service/internal/adapter/inbound/grpc"
	cacheadapter "dift_backend_go/pricing-service/internal/adapter/outbound/cache"
	signalsadapter "dift_backend_go/pricing-service/internal/adapter/outbound/signals"
	grpcintegration "dift_backend_go/pricing-service/internal/integration/grpc"
	redisintegration "dift_backend_go/pricing-service/internal/integration/redis"
	"dift_backend_go/pricing-service/internal/logger"
	pricingservice "dift_backend_go/pricing-service/internal/service"
	grpcflow "dift_backend_go/pricing-service/internal/service_logic/handler"
	"dift_backend_go/pricing-service/internal/servicecore"
	route "dift_backend_go/pricing-service/route"

	"go.uber.org/zap"
)

func main() {
	cfg := config.LoadConfig("config/appconfig/config.yaml")

	fareCfg, err := businessconfig.LoadFareConfigFromFile("config/bussinesconfig/fare_config.yaml")
	if err != nil {
		log.Fatalf("failed to load fare config: %v", err)
	}

	logr := logger.NewLogger(cfg.Server.LogLevel)
	defer func() { _ = logr.Sync() }()

	redisAddr := fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port)

	var fareCacheAdapter *cacheadapter.FareCacheAdapter
	var signalsClient *signalsadapter.SignalsClientAdapter
	if cfg.Redis.Host != "" {
		redisClient := redisintegration.NewClient(redisAddr, "", cfg.Redis.DB, time.Duration(cfg.Redis.CacheTTL)*time.Second)
		defer func() { _ = redisClient.Close() }()
		fareCacheAdapter = cacheadapter.NewFareCacheAdapter(redisClient)
		signalsClient = signalsadapter.NewSignalsClientAdapter(redisClient, cfg.Services.PricingSignalsCachePrefix)
	}

	ttl := time.Duration(cfg.Redis.CacheTTL) * time.Second
	timeout := 2 * time.Second
	svc := pricingservice.NewPricingService(fareCfg, fareCacheAdapter, signalsClient, ttl, timeout)
	pricingFlow := grpcflow.NewPricingHandler(svc)
	grpcHandler := grpcadapter.NewPricingGRPCHandler(pricingFlow)

	grpcAddr := fmt.Sprintf(":%d", cfg.Server.GrpcPort)
	lis, err := grpcintegration.NewTCPListener(grpcAddr)
	if err != nil {
		logr.Fatal("failed to listen", zap.Error(err))
	}

	grpcServer := grpcintegration.NewServer(servicecore.DefaultUnaryInterceptors(logr))
	route.RegisterRoutes(grpcServer, grpcHandler)

	logr.Info("pricing-service started (grpc-only)", zap.String("grpc_address", grpcAddr))
	if err := grpcServer.Serve(lis); err != nil {
		logr.Fatal("grpc server failed", zap.Error(err))
	}
}

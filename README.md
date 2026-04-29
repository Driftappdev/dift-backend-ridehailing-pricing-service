# Pricing Service (Enterprise gRPC)

Backend-only pricing microservice for ride-hailing.

## Service role
- Called by `travel-service` via gRPC (`Pricing.CalculateFare`).
- Reads dynamic factors from Redis cache written by `pricing-signals-service` (key pattern: `pricing:cache:pf:<ZONE_CODE>`).
- Stores latest internal fallback factors in local fare cache when needed.
- gRPC-only service (no public HTTP endpoint for frontend).

## Architecture
- `cmd/main.go`: bootstrap, dependency wiring, gRPC startup
- `internal/domain/pricing`: pure domain model + advanced pricing engine
- `internal/service`: application service (validation, cache, demand factor orchestration)
- `internal/adapter/inbound/grpc`: gRPC inbound transport adapter
- `internal/adapter/outbound/cache`: fare cache outbound adapter
- `internal/adapter/outbound/signals`: pricing-signals outbound adapter
- `internal/integration/redis`: shared Redis infrastructure client (reused by fare cache + signals adapter)
- `internal/integration/grpc`: gRPC inbound infrastructure bootstrap helpers
- `internal/route`: route registration for gRPC server
- `config/bussinesconfig`: pricing policy per vehicle

## Supported vehicle types
- `car`
- `ecocar`
- `motorcycle`
- `van`
- `bigbike`
- `suv_relax`
- `premium`
- `lady`
- `electric`
- `elderly`
- `family_plus`

## Pricing factors
- Tiered distance fare
- Time and waiting fare
- Rush hour, night, weekend multipliers
- Traffic congestion adjustment
- Demand/supply dynamic surge with event boost
- Weather and safety risk buffer
- Airport/priority fees
- Passenger and luggage surcharges
- Loyalty and long-trip discounts
- Vehicle-specific pricing policies

## Current transport contract
- Active contract: `proto/pricing.proto` + generated `proto/pb/*`
- Future richer contract draft: `proto/pricing_v2.proto`

## Notes for travel-service integration
- Send: `vehicle_type`, `distance_km`, `duration_min`, `timestamp`, `area_code`
- Receive: total fare and core pricing breakdown fields
- Currency is THB in current pricing policy

Summary data flow (pricing-service)

Read inputs:
- RedisCache => fare cache
- DemandRedisCache => demand factor for area code

Compute:
- PricingService executes pricing logic from service_logic calculators

Write output:
- Save fare result back to RedisCache

Transport:
- gRPC only (CalculateFare)
- No event publish/consume and no Redpanda flow
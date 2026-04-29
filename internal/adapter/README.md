# Adapter Guide (pricing-service)

- `adapter/inbound/grpc`: input adapter (receive request, map dto/pb, call handler port)
- `adapter/outbound/cache`: outbound fare-cache adapter that depends on cache ports
- `adapter/outbound/signals`: outbound adapter to pricing-signals client port

Rules:
- adapters must not import `internal/integration`.
- adapters receive dependencies via interface ports and are wired in `cmd/main.go`.

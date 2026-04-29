# DTO Guide (pricing-service)

- `dto/grpc/pricing_dto.go`
  - gRPC boundary DTO request/response
  - used between grpc adapter and handler

Rules:
- DTO should prefer primitive fields.
- DTO should not import model/service/handler/adapter/integration.
- PB mapping is handled in `internal/mapper/*`.

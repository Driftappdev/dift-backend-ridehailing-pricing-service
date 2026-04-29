# gRPC Inbound Integration

This package provides infrastructure bootstrap helpers for gRPC inbound server:
- TCP listener creation
- gRPC server creation with unary interceptors

Business logic and handlers stay in `internal/service` and `internal/adapter/inbound/grpc`.
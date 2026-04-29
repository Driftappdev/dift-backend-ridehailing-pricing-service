# Internal Architecture

Layer rules:
- adapter:
  - `inbound/*` for incoming traffic (gRPC server)
  - `outbound/*` for outgoing dependencies (cache, signals)
  - adapters implement related port interfaces.
- handler: orchestration only (`DTO + Mapper + ServicePort`). Avoid direct model import when possible. Do not define handler interfaces.
- service: business logic only (`Domain Model + ServicePort`). Do not import DTO/PB directly.
- domain model: keep clean and framework-agnostic.
- dto: boundary payload only (primitive types, validation, optional PB at gRPC boundary).
- mapper: conversion layer (`DTO <-> Domain`, optional `PB <-> DTO/Domain`).
- infra/integration: SDK clients only (Redis/DB/Kafka/gRPC). Wire all dependencies in `cmd/main.go`.
- infra/integration:
  - `internal/integration/redis` and `internal/integration/grpc` are pure infra clients/helpers.
  - `internal/integration/grpc` contains inbound gRPC bootstrap helper for listener/server wiring.

Port rules:
- every boundary (`redis` / `grpc` / `event` / `http`) must have explicit interface ports under `internal/interface/*`.
- adapter implements ports; service implements service ports.
- keep files separated clearly by responsibility (inbound/outbound/interface).

Composition:
- `main.go` wires: `integration -> adapter -> handler -> service`.

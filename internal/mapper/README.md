# Mapper Guide (pricing-service)

`internal/mapper/*` is the conversion layer:

- `mapper/grpc/*`: protobuf <-> grpc DTO and grpc DTO <-> model

Rules:
- Mapper may import DTO, model, and PB.
- Mapper does not contain business use-case logic.

# ===== Build stage =====
FROM golang:1.21-alpine AS builder

# Set workdir
WORKDIR /app

# Copy go.mod and go.sum
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build binary
RUN go build -o pricing-service ./cmd/main.go

# ===== Final stage =====
FROM alpine:3.18

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/pricing-service .

# Copy config files
COPY config/ ./config/

# Expose ports
EXPOSE 1003 5003

# Set environment variables (optional, can override in compose)
ENV LOG_LEVEL=info

# Run
CMD ["./pricing-service"]

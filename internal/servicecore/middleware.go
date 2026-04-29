package servicecore

import (
	coremid "dift_backend_go/pricing-service/internal/servicecore/middleware"

	"go.uber.org/zap"
	"google.golang.org/grpc"
)

func DefaultUnaryInterceptors(logger *zap.Logger) []grpc.UnaryServerInterceptor {
	return []grpc.UnaryServerInterceptor{
		coremid.Context(),
		coremid.Audit(logger),
		coremid.Permission(),
		coremid.Idempotency(),
		coremid.Validation(),
	}
}

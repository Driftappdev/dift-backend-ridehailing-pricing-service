package middleware

import (
	"context"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

func Audit(logger *zap.Logger) grpc.UnaryServerInterceptor {
	if logger == nil {
		logger = zap.NewNop()
	}
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()
		resp, err := handler(ctx, req)

		st := status.Convert(err)
		logger.Info("grpc_audit",
			zap.String("method", info.FullMethod),
			zap.String("code", st.Code().String()),
			zap.Int64("latency_ms", time.Since(start).Milliseconds()),
		)
		_ = req
		return resp, err
	}
}

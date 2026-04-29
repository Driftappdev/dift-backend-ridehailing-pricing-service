package route

import (
	grpcport "dift_backend_go/pricing-service/internal/interface/grpc"
	pb "dift_backend_go/pricing-service/proto/pb"

	"google.golang.org/grpc"
)

func RegisterRoutes(
	server *grpc.Server,
	handler grpcport.PricingPort,
) {
	pb.RegisterPricingServer(server, handler)
}

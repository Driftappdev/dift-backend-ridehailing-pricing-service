package grpc

import pb "dift_backend_go/pricing-service/proto/pb"

type PricingPort interface {
	pb.PricingServer
}

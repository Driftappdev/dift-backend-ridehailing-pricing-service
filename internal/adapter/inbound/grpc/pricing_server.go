package grpc

import (
	"context"

	grpcdto "dift_backend_go/pricing-service/internal/dto/grpc"
	grpcport "dift_backend_go/pricing-service/internal/interface/grpc"
	grpcmapper "dift_backend_go/pricing-service/internal/mapper/grpc"
	pricinghandler "dift_backend_go/pricing-service/internal/service_logic/handler"
	pb "dift_backend_go/pricing-service/proto/pb"
)

type PricingGRPCHandler struct {
	pb.UnimplementedPricingServer
	handler *pricinghandler.PricingHandler
}

var _ grpcport.PricingPort = (*PricingGRPCHandler)(nil)

func NewPricingGRPCHandler(handler *pricinghandler.PricingHandler) *PricingGRPCHandler {
	return &PricingGRPCHandler{handler: handler}
}

func (h *PricingGRPCHandler) CalculateFare(ctx context.Context, req *pb.CalculateFareRequest) (*pb.CalculateFareResponse, error) {
	dtoReq := grpcmapper.RequestDTOFromPB(req)
	var input grpcdto.CalculateFareRequest = dtoReq
	res, err := h.handler.CalculateFare(ctx, input)
	if err != nil {
		return nil, err
	}

	return grpcmapper.ResponsePBFromDTO(res), nil
}

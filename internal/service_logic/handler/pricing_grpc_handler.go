package handler

import (
	"context"

	grpcdto "dift_backend_go/pricing-service/internal/dto/grpc"
	pricingport "dift_backend_go/pricing-service/internal/interface/service/pricing"
	grpcmapper "dift_backend_go/pricing-service/internal/mapper/grpc"
)

type PricingHandler struct {
	svc pricingport.CalculationService
}

func NewPricingHandler(svc pricingport.CalculationService) *PricingHandler {
	return &PricingHandler{svc: svc}
}

func (h *PricingHandler) CalculateFare(ctx context.Context, req grpcdto.CalculateFareRequest) (grpcdto.CalculateFareResponse, error) {
	result, err := h.svc.CalculateFare(ctx, grpcmapper.RequestModelFromDTO(req))
	if err != nil {
		return grpcdto.CalculateFareResponse{}, err
	}
	return grpcmapper.ResponseDTOFromModel(result), nil
}

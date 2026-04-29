package grpcmapper

import (
	"time"

	grpcdto "dift_backend_go/pricing-service/internal/dto/grpc"
	"dift_backend_go/pricing-service/internal/model"
	pb "dift_backend_go/pricing-service/proto/pb"
)

func RequestDTOFromPB(req *pb.CalculateFareRequest) grpcdto.CalculateFareRequest {
	if req == nil {
		return grpcdto.CalculateFareRequest{}
	}
	return grpcdto.CalculateFareRequest{
		VehicleType: req.GetVehicleType(),
		DistanceKm:  req.GetDistanceKm(),
		DurationMin: req.GetDurationMin(),
		AreaCode:    req.GetAreaCode(),
		Timestamp:   req.GetTimestamp(),
	}
}

func RequestModelFromDTO(v grpcdto.CalculateFareRequest) model.PricingQuote {
	quote := model.PricingQuote{
		VehicleType: v.VehicleType,
		DistanceKm:  v.DistanceKm,
		DurationMin: v.DurationMin,
		AreaCode:    v.AreaCode,
		Timestamp:   time.Now(),
	}
	if v.Timestamp != 0 {
		quote.Timestamp = time.Unix(v.Timestamp, 0)
	}
	return normalizeQuote(quote)
}

func ResponseDTOFromModel(v model.PricingResult) grpcdto.CalculateFareResponse {
	return grpcdto.CalculateFareResponse{
		VehicleType:  v.VehicleType,
		TotalFare:    v.TotalFare,
		BaseFare:     v.BaseFare,
		DistanceFare: v.DistanceFare,
		TimeFare:     v.TimeFare,
		RushHourFee:  v.RushHourFee,
		NightFee:     v.NightFee,
		TrafficFee:   v.TrafficFee,
		SurgeFee:     v.SurgeFee,
		ServiceFee:   v.ServiceFee,
		Discount:     v.Discount,
	}
}

func ResponsePBFromDTO(v grpcdto.CalculateFareResponse) *pb.CalculateFareResponse {
	return &pb.CalculateFareResponse{
		VehicleType:  v.VehicleType,
		TotalFare:    v.TotalFare,
		BaseFare:     v.BaseFare,
		DistanceFare: v.DistanceFare,
		TimeFare:     v.TimeFare,
		RushHourFee:  v.RushHourFee,
		NightFee:     v.NightFee,
		TrafficFee:   v.TrafficFee,
		SurgeFee:     v.SurgeFee,
		ServiceFee:   v.ServiceFee,
		Discount:     v.Discount,
	}
}

func normalizeQuote(v model.PricingQuote) model.PricingQuote {
	if v.Timestamp.IsZero() {
		v.Timestamp = time.Now()
	}
	return v
}

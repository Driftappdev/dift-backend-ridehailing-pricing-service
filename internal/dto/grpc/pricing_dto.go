package grpcdto

type CalculateFareRequest struct {
	VehicleType string
	DistanceKm  float64
	DurationMin float64
	AreaCode    string
	Timestamp   int64
}

type CalculateFareResponse struct {
	VehicleType  string
	TotalFare    float64
	BaseFare     float64
	DistanceFare float64
	TimeFare     float64
	RushHourFee  float64
	NightFee     float64
	TrafficFee   float64
	SurgeFee     float64
	ServiceFee   float64
	Discount     float64
}

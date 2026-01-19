package flight

import (
	"context"

	"github.com/fajryhamzah/ota-sim/types"
)

type FlightServiceInterface interface {
	Search(context.Context, *types.FlightSearchRequest) (*types.FlightSearchResponse, error)
}

type FlightService struct {
}

type FlightSearchFetchResult struct {
	flights []*types.Flight
	err     error
}

func NewFlightService() FlightServiceInterface {
	return &FlightService{}
}

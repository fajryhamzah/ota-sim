package flight

import (
	"context"

	"github.com/fajryhamzah/ota-sim/types"
	"github.com/patrickmn/go-cache"
)

type FlightServiceInterface interface {
	Search(context.Context, *types.FlightSearchRequest) (*types.FlightSearchResponse, error)
}

type FlightService struct {
	cache *cache.Cache
}

type FlightSearchFetchResult struct {
	flights []*types.Flight
	err     error
}

type FlightSearchCacheResult struct {
	Flights  []*types.Flight
	Metadata *types.Metadata
}

func NewFlightService(c *cache.Cache) FlightServiceInterface {
	return &FlightService{
		cache: c,
	}
}

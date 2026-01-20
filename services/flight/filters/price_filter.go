package filters

import (
	"github.com/fajryhamzah/ota-sim/types"
)

func priceFilter(flight *types.Flight, req *types.FlightSearchRequest) bool {
	if req.PriceRange.Min > 0 && req.PriceRange.Max > 0 {
		return flight.Price >= req.PriceRange.Min && flight.Price <= req.PriceRange.Max
	}

	if req.PriceRange.Min > 0 {
		return flight.Price >= req.PriceRange.Min
	}

	if req.PriceRange.Max > 0 {
		return flight.Price <= req.PriceRange.Max
	}

	return true
}

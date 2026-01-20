package filters

import (
	"github.com/fajryhamzah/ota-sim/types"
)

func durationFilter(flight *types.Flight, req *types.FlightSearchRequest) bool {
	if req.Duration == nil {
		return true
	}

	return flight.DurationMin <= *req.Duration
}

package filters

import (
	"github.com/fajryhamzah/ota-sim/types"
)

func airlinesFilter(flight *types.Flight, req *types.FlightSearchRequest) bool {
	if len(req.Airlines) <= 0 {
		return true
	}

	_, isAirlineAllowed := req.AirlineMap[flight.AirlineInternalCode]

	return isAirlineAllowed
}

package filters

import (
	"github.com/fajryhamzah/ota-sim/types"
)

func numberOfStopsFilter(flight *types.Flight, req *types.FlightSearchRequest) bool {
	return flight.Stops <= req.MaxStop
}

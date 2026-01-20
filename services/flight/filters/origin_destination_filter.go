package filters

import (
	"github.com/fajryhamzah/ota-sim/types"
	"github.com/fajryhamzah/ota-sim/utils"
)

func originDestinationFilter(flight *types.Flight, req *types.FlightSearchRequest) bool {
	return utils.NormalizeText(flight.Origin) == req.Origin && utils.NormalizeText(flight.Destination) == req.Destination
}

package filters

import (
	"github.com/fajryhamzah/ota-sim/types"
	"github.com/fajryhamzah/ota-sim/utils"
)

var (
	FILTER_LIST = []func(flights *types.Flight, req *types.FlightSearchRequest) bool{
		// Search by origin, destination and date
		// normally, we should already passed it on to each airline API
		// but just to be sure, we can filter it again here
		originDestinationFilter,
		dateFilter,

		// Optional filter
		priceFilter,
		numberOfStopsFilter,
		airlinesFilter,
		durationFilter,
	}
)

func Filter(flights []*types.Flight, req *types.FlightSearchRequest) []*types.Flight {
	req.Destination = utils.NormalizeText(req.Destination)
	req.Origin = utils.NormalizeText(req.Origin)

	req.AirlineMap = make(map[string]bool)

	for _, airline := range req.Airlines {
		req.AirlineMap[airline] = true
	}

	filterred := make([]*types.Flight, 0)

	for _, flight := range flights {
		isValid := true
		for _, filter := range FILTER_LIST {
			if !filter(flight, req) {
				isValid = false
				break
			}
		}

		if isValid {
			filterred = append(filterred, flight)
		}
	}

	return filterred
}

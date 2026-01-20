package flight

import (
	"time"

	"github.com/fajryhamzah/ota-sim/types"
	"github.com/fajryhamzah/ota-sim/utils"
)

// Search by origin, destination and date
// normally, we should already passed it on to each airline API
// but just to be sure, we can filter it again here
func (f *FlightService) mainFilter(flights []*types.Flight, req *types.FlightSearchRequest) []*types.Flight {
	filterredFlight := make([]*types.Flight, 0)
	origin, destination := utils.NormalizeText(req.Origin), utils.NormalizeText(req.Destination)
	reqDateTime, err := utils.ParseToJakartaTime(req.Date.DepartureDate, "2006-01-02 15:04:05 -0700 MST")

	if err != nil {
		// for fallback
		reqDateTime = time.Now()
	}

	for _, flight := range flights {
		if utils.NormalizeText(flight.Origin) != origin ||
			utils.NormalizeText(flight.Destination) != destination ||
			!utils.IsSameDate(flight.Departure, reqDateTime) {
			continue
		}

		filterredFlight = append(filterredFlight, flight)
	}

	return filterredFlight
}

func (f *FlightService) filter(flights []*types.Flight, req *types.FlightSearchRequest) []*types.Flight {
	filterred := f.mainFilter(flights, req)

	return filterred
}

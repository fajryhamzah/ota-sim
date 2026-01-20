package filters

import (
	"time"

	"github.com/fajryhamzah/ota-sim/types"
	"github.com/fajryhamzah/ota-sim/utils"
)

func dateFilter(flight *types.Flight, req *types.FlightSearchRequest) bool {
	reqDateTime := dateParse(req.Date.DepartureDate)

	if req.Date.ArrivalDate == "" {
		return utils.IsSameDate(flight.Departure, reqDateTime)
	}

	reqDateTime = dateParse(req.Date.ArrivalDate)

	return utils.IsSameDate(flight.Arrival, reqDateTime)
}

func dateParse(date string) time.Time {
	reqDateTime, err := utils.ParseToJakartaTime(date, "2006-01-02 15:04:05 -0700 MST")

	if err != nil {
		// for fallback
		reqDateTime = time.Now()
	}

	return reqDateTime
}

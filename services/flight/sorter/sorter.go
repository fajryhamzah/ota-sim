package sorter

import (
	"sort"

	"github.com/fajryhamzah/ota-sim/constants"
	"github.com/fajryhamzah/ota-sim/types"
)

type Scorer func(f *types.Flight) float64

func PriceScore(f *types.Flight) float64 {
	return float64(f.Price)
}

func DurationScore(f *types.Flight) float64 {
	return float64(f.DurationMin)
}

func DepartureTimeScorer(f *types.Flight) float64 {
	return float64(f.Departure.Unix())
}

func ArrivalTimeScorer(f *types.Flight) float64 {
	return float64(f.Arrival.Unix())
}

func sortFlights(flights []*types.Flight, scorer Scorer, ascending bool) {
	sort.Slice(flights, func(i, j int) bool {
		scoreI := scorer(flights[i])
		scoreJ := scorer(flights[j])
		if ascending {
			return scoreI < scoreJ
		}
		return scoreI > scoreJ
	})
}

func Sort(req *types.FlightSearchRequest, flights []*types.Flight) {
	switch req.SortBy {
	case constants.SORT_LOWEST_PRICE:
		sortFlights(flights, PriceScore, true)
	case constants.SORT_HIGHEST_PRICE:
		sortFlights(flights, PriceScore, false)
	case constants.SORT_SHORTEST_DURATION:
		sortFlights(flights, DurationScore, true)
	case constants.SORT_LONGEST_DURATION:
		sortFlights(flights, DurationScore, false)
	case constants.SORT_QUICKEST_DEPARTURE:
		sortFlights(flights, DepartureTimeScorer, true)
	case constants.SORT_LATEST_DEPARTURE:
		sortFlights(flights, DepartureTimeScorer, false)
	case constants.SORT_QUICKEST_ARRIVAL:
		sortFlights(flights, ArrivalTimeScorer, true)
	case constants.SORT_LATEST_ARRIVAL:
		sortFlights(flights, ArrivalTimeScorer, false)
	}
}

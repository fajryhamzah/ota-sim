package sorter

import (
	"sort"
	"strings"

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

func BestValueScorer(f *types.Flight, maxPrice, maxDuration float64, maxStops int) float64 {
	const (
		priceWeight    = 0.5
		durationWeight = 0.3
		stopsWeight    = 0.2
	)

	priceScore := float64(f.Price) / maxPrice
	durationScore := float64(f.DurationMin) / maxDuration
	stopsScore := float64(f.Stops) / float64(maxStops)

	return priceWeight*priceScore + durationWeight*durationScore + stopsWeight*stopsScore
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
	switch strings.ToUpper(req.SortBy) {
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
	case constants.SORT_BEST_VALUE:
	default: // will act as BEST VALUE sort
		maxPrice := 0.0
		maxDuration := 0.0
		maxStops := 0
		for _, f := range flights {
			if float64(f.Price) > maxPrice {
				maxPrice = float64(f.Price)
			}
			if float64(f.DurationMin) > maxDuration {
				maxDuration = float64(f.DurationMin)
			}
			if f.Stops > maxStops {
				maxStops = f.Stops
			}
		}

		sort.Slice(flights, func(i, j int) bool {
			scoreI := BestValueScorer(flights[i], maxPrice, maxDuration, maxStops)
			scoreJ := BestValueScorer(flights[j], maxPrice, maxDuration, maxStops)
			return scoreI < scoreJ
		})
	}
}

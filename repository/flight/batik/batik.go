package batik

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/fajryhamzah/ota-sim/constants"
	"github.com/fajryhamzah/ota-sim/types"
	"github.com/fajryhamzah/ota-sim/utils"
)

type BatikRepo struct {
}

var (
	batikClient *BatikRepo
	batikOnce   sync.Once
)

func GetBatikRepo() types.FlightRepositoryInterface {
	batikOnce.Do(func() {
		batikClient = &BatikRepo{}
	})

	return batikClient
}

func (r *BatikRepo) FetchFlight(ctx context.Context, request types.FlightSearchRequest) ([]*types.Flight, error) {
	// Hit endpoint
	resp, err := utils.LoadJSONSampleResponse[types.BatikResponse](constants.BATIK_AIRLINE)

	if err != nil {
		return nil, fmt.Errorf("Failed to get response from Batik API: %w", err)
	}

	if resp.Code != 200 {
		return nil, fmt.Errorf("Failed to get response from Batik API: Invalid response code")
	}

	flights := make([]*types.Flight, 0)

	for _, batikFlight := range resp.Results {
		flight, err := r.mapResponseToFlight(batikFlight)

		if err != nil {
			return nil, fmt.Errorf("Failed to parse response from Batik API: %w", err)
		}

		flights = append(flights, flight)
	}

	return flights, nil
}

func (r *BatikRepo) mapResponseToFlight(b types.BatikFlight) (*types.Flight, error) {
	const batikTimeLayout = "2006-01-02T15:04:05-0700"

	dep, err := time.Parse(batikTimeLayout, b.DepartureDateTime)
	if err != nil {
		return nil, err
	}

	arr, err := time.Parse(batikTimeLayout, b.ArrivalDateTime)
	if err != nil {
		return nil, err
	}

	flight := &types.Flight{
		ID:          b.FlightNumber,
		AirlineCode: b.AirlineIATA,
		AirlineName: b.AirlineName,
		Origin:      b.Origin,
		Destination: b.Destination,

		Departure:   dep,
		Arrival:     arr,
		DurationMin: int(arr.Sub(dep).Minutes()),
		Stops:       b.NumberOfStops,

		Price:    b.Fare.TotalPrice,
		Currency: b.Fare.Currency,

		Metadata: map[string]any{
			"aircraft_model": b.AircraftModel,
			"baggage_info":   b.BaggageInfo,
			"services":       b.OnboardServices,
			"fare_class":     b.Fare.Class,
		},
	}

	// Segments
	if len(b.Connections) == 0 {
		flight.Segments = []types.Segment{
			{
				From:       b.Origin,
				To:         b.Destination,
				Departure:  dep,
				Arrival:    arr,
				FlightCode: b.FlightNumber,
			},
		}
	} else {
		prevFrom := b.Origin
		prevDep := dep

		for _, c := range b.Connections {
			flight.Segments = append(flight.Segments, types.Segment{
				From:       prevFrom,
				To:         c.StopAirport,
				Departure:  prevDep,
				Arrival:    prevDep,
				FlightCode: b.FlightNumber,
			})

			prevFrom = c.StopAirport
		}

		flight.Segments = append(flight.Segments, types.Segment{
			From:       prevFrom,
			To:         b.Destination,
			Departure:  prevDep,
			Arrival:    arr,
			FlightCode: b.FlightNumber,
		})
	}

	return flight, nil
}

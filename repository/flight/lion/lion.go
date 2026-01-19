package lion

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/fajryhamzah/ota-sim/constants"
	"github.com/fajryhamzah/ota-sim/types"
	"github.com/fajryhamzah/ota-sim/utils"
)

type LionRepo struct {
}

var (
	lionClient *LionRepo
	once       sync.Once
)

func GetLionRepo() types.FlightRepositoryInterface {
	once.Do(func() {
		lionClient = &LionRepo{}
	})

	return lionClient
}

func (r *LionRepo) FetchFlight(ctx context.Context, request types.FlightSearchRequest) ([]*types.Flight, error) {
	// Hit endpoint
	resp, err := utils.LoadJSONSampleResponse[types.LionResponse](constants.LION_AIRLINE)

	if err != nil {
		return nil, fmt.Errorf("Failed to get response from LionAir API: %w", err)
	}

	if !resp.Success {
		return nil, fmt.Errorf("Failed to get response from LionAir API: Invalid response status")
	}

	flights := make([]*types.Flight, 0)

	for _, LionFlight := range resp.Data.AvailableFlights {
		flight, err := r.mapResponseToFlight(LionFlight)

		if err != nil {
			return nil, fmt.Errorf("Failed to parse response from LionAir API: %w", err)
		}

		flights = append(flights, flight)
	}

	return flights, nil
}

func (r *LionRepo) mapResponseToFlight(l types.LionFlight) (*types.Flight, error) {
	const layout = "2006-01-02T15:04:05"

	dep, err := time.Parse(layout, l.Schedule.Departure)
	if err != nil {
		return nil, err
	}

	arr, err := time.Parse(layout, l.Schedule.Arrival)
	if err != nil {
		return nil, err
	}

	flight := &types.Flight{
		ID:          l.ID,
		AirlineCode: l.Carrier.IATA,
		AirlineName: l.Carrier.Name,
		Origin:      l.Route.From.Code,
		Destination: l.Route.To.Code,

		Departure:   dep,
		Arrival:     arr,
		DurationMin: l.FlightTime,
		Stops:       l.StopCount,

		Price:    l.Pricing.Total,
		Currency: l.Pricing.Currency,

		Metadata: map[string]any{
			"plane_type":   l.PlaneType,
			"fare_type":    l.Pricing.FareType,
			"wifi":         l.Services.WifiAvailable,
			"meals":        l.Services.MealsIncluded,
			"baggage":      l.Services.Baggage,
			"timezone_dep": l.Schedule.DepartureTimezone,
			"timezone_arr": l.Schedule.ArrivalTimezone,
		},
	}

	// Segments
	if l.IsDirect || len(l.Layovers) == 0 {
		flight.Segments = []types.Segment{
			{
				From:       l.Route.From.Code,
				To:         l.Route.To.Code,
				Departure:  dep,
				Arrival:    arr,
				FlightCode: l.ID,
			},
		}
		return flight, nil
	}

	// With layovers
	prevFrom := l.Route.From.Code
	prevDep := dep

	for _, layover := range l.Layovers {
		flight.Segments = append(flight.Segments, types.Segment{
			From:       prevFrom,
			To:         layover.Airport,
			Departure:  prevDep,
			Arrival:    prevDep,
			FlightCode: l.ID,
		})
		prevFrom = layover.Airport
	}

	flight.Segments = append(flight.Segments, types.Segment{
		From:       prevFrom,
		To:         l.Route.To.Code,
		Departure:  prevDep,
		Arrival:    arr,
		FlightCode: l.ID,
	})

	return flight, nil
}

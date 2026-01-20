package lion

import (
	"context"
	"fmt"
	"sync"

	"github.com/fajryhamzah/ota-sim/constants"
	"github.com/fajryhamzah/ota-sim/types"
	"github.com/fajryhamzah/ota-sim/utils"
	"golang.org/x/time/rate"
)

type LionRepo struct {
	limiter *rate.Limiter
}

var (
	lionClient *LionRepo
	once       sync.Once
)

func GetLionRepo() types.FlightRepositoryInterface {
	once.Do(func() {
		lionClient = &LionRepo{
			limiter: rate.NewLimiter(rate.Every(constants.DEFAULT_RPS), constants.DEFAULT_BURST),
		}
	})

	return lionClient
}

func (r *LionRepo) FetchFlight(ctx context.Context, request types.FlightSearchRequest) ([]*types.Flight, error) {
	if err := r.limiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("Rate limit exceed: %w", err)
	}
	// Hit endpoint
	resp, err := utils.LoadJSONSampleResponse[types.LionResponse](ctx, constants.LION_AIRLINE)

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

	dep, err := utils.ParseToJakartaTime(l.Schedule.Departure, layout)
	if err != nil {
		return nil, err
	}

	arr, err := utils.ParseToJakartaTime(l.Schedule.Arrival, layout)

	if err != nil {
		return nil, err
	}

	amenities := make([]string, 0)

	if l.Services.WifiAvailable {
		amenities = append(amenities, "Wi-Fi")
	}

	if l.Services.MealsIncluded {
		amenities = append(amenities, "Meals")
	}

	flight := &types.Flight{
		ID:                  l.ID,
		AirlineCode:         l.Carrier.IATA,
		AirlineName:         l.Carrier.Name,
		AirlineInternalCode: constants.LION_AIRLINE,
		Origin:              l.Route.From.Code,
		Destination:         l.Route.To.Code,

		Departure:   dep,
		Arrival:     arr,
		DurationMin: l.FlightTime,
		Stops:       l.StopCount,

		Price:    l.Pricing.Total,
		Currency: l.Pricing.Currency,

		CabinClass:    utils.CabinClassConverter(l.Pricing.FareType),
		AvailableSeat: l.SeatsLeft,

		Metadata: map[string]any{
			constants.METADATA_AIRCRAFT_MODEL:              l.PlaneType,
			constants.METADATA_AMENITIES:                   amenities,
			constants.METADATA_BAGGAGE_CARRY_ON:            l.Services.Baggage.Cabin,
			constants.METADATA_BAGGAGE_CHECKED:             l.Services.Baggage.Hold,
			constants.METADATA_ORIGINAL_DEPARTURE_TIMEZONE: l.Schedule.DepartureTimezone,
			constants.METADATA_ORIGINAL_ARRIVAL_TIMEZONE:   l.Schedule.ArrivalTimezone,
		},
	}

	// Segments
	if l.IsDirect || len(l.Layovers) == 0 {
		flight.Segments = []types.Segment{
			{
				From:              l.Route.From.Code,
				To:                l.Route.To.Code,
				Departure:         dep,
				Arrival:           arr,
				FlightCode:        l.ID,
				WaitTimeInMinutes: l.FlightTime,
			},
		}
		return flight, nil
	}

	// With layovers
	prevFrom := l.Route.From.Code
	prevDep := dep

	for _, layover := range l.Layovers {
		flight.Segments = append(flight.Segments, types.Segment{
			From:              prevFrom,
			To:                layover.Airport,
			Departure:         prevDep,
			Arrival:           prevDep,
			FlightCode:        l.ID,
			WaitTimeInMinutes: layover.DurationMinutes,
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

package airasia

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/fajryhamzah/ota-sim/constants"
	"github.com/fajryhamzah/ota-sim/types"
	"github.com/fajryhamzah/ota-sim/utils"
	"golang.org/x/time/rate"
)

type AirasiaRepo struct {
	limiter *rate.Limiter
}

var (
	airasiaClient *AirasiaRepo
	once          sync.Once
)

func GetAirAsiaRepo() types.FlightRepositoryInterface {
	once.Do(func() {
		airasiaClient = &AirasiaRepo{
			limiter: rate.NewLimiter(rate.Every(constants.DEFAULT_RPS), constants.DEFAULT_BURST),
		}
	})

	return airasiaClient
}

func (r *AirasiaRepo) FetchFlight(ctx context.Context, request types.FlightSearchRequest) ([]*types.Flight, error) {
	if err := r.limiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("Rate limit exceed: %w", err)
	}
	// Hit endpoint
	resp, err := utils.LoadJSONSampleResponse[types.AirAsiaResponse](ctx, constants.AIRASIA_AIRLINE)

	if err != nil {
		return nil, fmt.Errorf("Failed to get response from AirAsia API: %w", err)
	}

	if resp.Status != "ok" {
		return nil, fmt.Errorf("Failed to get response from AirAsia API: Invalid response code")
	}

	flights := make([]*types.Flight, 0)

	for _, airFlight := range resp.Flights {
		flight, err := r.mapResponseToFlight(airFlight)

		if err != nil {
			return nil, fmt.Errorf("Failed to parse response from AirAsia API: %w", err)
		}

		flights = append(flights, flight)
	}

	return flights, nil
}

func (r *AirasiaRepo) mapResponseToFlight(a types.AirAsiaFlight) (*types.Flight, error) {
	layout := time.RFC3339
	dep, err := utils.ParseToJakartaTime(a.DepartTime, layout)
	if err != nil {
		return nil, err
	}

	arr, err := utils.ParseToJakartaTime(a.ArriveTime, layout)
	if err != nil {
		return nil, err
	}

	parsedBaggage := parseBaggage(a.BaggageNote)

	flight := &types.Flight{
		ID:                  a.FlightCode,
		AirlineCode:         "QZ",
		AirlineName:         a.Airline,
		AirlineInternalCode: constants.AIRASIA_AIRLINE,
		Origin:              a.FromAirport,
		Destination:         a.ToAirport,

		Departure:   dep,
		Arrival:     arr,
		DurationMin: int(a.DurationHour * 60),
		Stops:       len(a.Stops),

		Price:    a.PriceIDR,
		Currency: constants.DEFAULT_CURRENCY,

		CabinClass:    utils.CabinClassConverter(a.CabinClass),
		AvailableSeat: a.Seats,

		Metadata: map[string]any{
			constants.METADATA_DIRECT_FLIGHT:               a.Direct,
			constants.METADATA_BAGGAGE_CARRY_ON:            parsedBaggage.CarryOn,
			constants.METADATA_BAGGAGE_CHECKED:             parsedBaggage.Checked,
			constants.METADATA_ORIGINAL_ARRIVAL_TIMEZONE:   constants.DEFAULT_TIMEZONE,
			constants.METADATA_ORIGINAL_DEPARTURE_TIMEZONE: constants.DEFAULT_TIMEZONE,
		},
	}

	// Segments
	if a.Direct || len(a.Stops) == 0 {
		flight.Segments = []types.Segment{
			{
				From:       a.FromAirport,
				To:         a.ToAirport,
				Departure:  dep,
				Arrival:    arr,
				FlightCode: a.FlightCode,
			},
		}
		return flight, nil
	}

	prevFrom := a.FromAirport
	prevDep := dep

	for _, stop := range a.Stops {
		flight.Segments = append(flight.Segments, types.Segment{
			From:              prevFrom,
			To:                stop.Airport,
			Departure:         prevDep,
			Arrival:           prevDep,
			FlightCode:        a.FlightCode,
			WaitTimeInMinutes: stop.WaitTimeMinute,
		})
		prevFrom = stop.Airport
	}

	flight.Segments = append(flight.Segments, types.Segment{
		From:       prevFrom,
		To:         a.ToAirport,
		Departure:  prevDep,
		Arrival:    arr,
		FlightCode: a.FlightCode,
	})

	return flight, nil
}

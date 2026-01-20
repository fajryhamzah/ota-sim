package batik

import (
	"context"
	"fmt"
	"sync"

	"github.com/fajryhamzah/ota-sim/constants"
	"github.com/fajryhamzah/ota-sim/types"
	"github.com/fajryhamzah/ota-sim/utils"
	"golang.org/x/time/rate"
)

type BatikRepo struct {
	limiter *rate.Limiter
}

var (
	batikClient *BatikRepo
	once        sync.Once
)

func GetBatikRepo() types.FlightRepositoryInterface {
	once.Do(func() {
		batikClient = &BatikRepo{
			limiter: rate.NewLimiter(rate.Every(constants.DEFAULT_RPS), constants.DEFAULT_BURST),
		}
	})

	return batikClient
}

func (r *BatikRepo) FetchFlight(ctx context.Context, request types.FlightSearchRequest) ([]*types.Flight, error) {
	if err := r.limiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("Rate limit exceed: %w", err)
	}

	// Hit endpoint
	resp, err := utils.LoadJSONSampleResponse[types.BatikResponse](ctx, constants.BATIK_AIRLINE)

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
	const layout = "2006-01-02T15:04:05-0700"

	dep, err := utils.ParseToJakartaTime(b.DepartureDateTime, layout)
	if err != nil {
		return nil, err
	}

	arr, err := utils.ParseToJakartaTime(b.ArrivalDateTime, layout)
	if err != nil {
		return nil, err
	}

	duration := parseDurationToMinutes(b.TravelTime)
	parsedBaggage := parseBaggage(b.BaggageInfo)

	flight := &types.Flight{
		ID:                  b.FlightNumber,
		AirlineCode:         b.AirlineIATA,
		AirlineName:         b.AirlineName,
		AirlineInternalCode: constants.BATIK_AIRLINE,
		Origin:              b.Origin,
		Destination:         b.Destination,

		Departure:   dep,
		Arrival:     arr,
		DurationMin: duration,
		Stops:       b.NumberOfStops,

		Price:    b.Fare.TotalPrice,
		Currency: b.Fare.Currency,

		CabinClass:    utils.CabinClassConverter(b.Fare.Class),
		AvailableSeat: b.SeatsAvailable,

		Metadata: map[string]any{
			constants.METADATA_AIRCRAFT_MODEL:              b.AircraftModel,
			constants.METADATA_BAGGAGE_CARRY_ON:            parsedBaggage.CarryOn,
			constants.METADATA_BAGGAGE_CHECKED:             parsedBaggage.Checked,
			constants.METADATA_AMENITIES:                   b.OnboardServices,
			constants.METADATA_ORIGINAL_ARRIVAL_TIMEZONE:   constants.DEFAULT_TIMEZONE,
			constants.METADATA_ORIGINAL_DEPARTURE_TIMEZONE: constants.DEFAULT_TIMEZONE,
		},
	}

	// Segments
	if len(b.Connections) == 0 {
		flight.Segments = []types.Segment{
			{
				From:              b.Origin,
				To:                b.Destination,
				Departure:         dep,
				Arrival:           arr,
				FlightCode:        b.FlightNumber,
				WaitTimeInMinutes: duration,
			},
		}
	} else {
		prevFrom := b.Origin
		prevDep := dep

		for _, c := range b.Connections {
			flight.Segments = append(flight.Segments, types.Segment{
				From:              prevFrom,
				To:                c.StopAirport,
				Departure:         prevDep,
				Arrival:           prevDep,
				FlightCode:        b.FlightNumber,
				WaitTimeInMinutes: parseDurationToMinutes(c.StopDuration),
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

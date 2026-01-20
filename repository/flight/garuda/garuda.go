package garuda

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

type GarudaRepo struct {
	limiter *rate.Limiter
}

var (
	garudaClient *GarudaRepo
	once         sync.Once
)

func GetGarudaRepo() types.FlightRepositoryInterface {
	once.Do(func() {
		garudaClient = &GarudaRepo{
			limiter: rate.NewLimiter(rate.Every(constants.DEFAULT_RPS), constants.DEFAULT_BURST),
		}
	})

	return garudaClient
}

func (r *GarudaRepo) FetchFlight(ctx context.Context, request types.FlightSearchRequest) ([]*types.Flight, error) {
	if err := r.limiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("Rate limit exceed: %w", err)
	}

	// Hit endpoint
	resp, err := utils.LoadJSONSampleResponse[types.GarudaResponse](ctx, constants.GARUDA_AIRLINE)

	if err != nil {
		return nil, fmt.Errorf("Failed to get response from Garuda API: %w", err)
	}

	if resp.Status != "success" {
		return nil, fmt.Errorf("Failed to get response from Garuda API: Invalid response code")
	}

	flights := make([]*types.Flight, 0)

	for _, airFlight := range resp.Flights {
		flight, err := r.mapResponseToFlight(airFlight)

		if err != nil {
			return nil, fmt.Errorf("Failed to parse response from Garuda API: %w", err)
		}

		flights = append(flights, flight)
	}

	return flights, nil
}

func (r *GarudaRepo) mapResponseToFlight(g types.GarudaFlight) (*types.Flight, error) {
	layout := time.RFC3339
	dep, err := utils.ParseToJakartaTime(g.Departure.Time, layout)
	if err != nil {
		return nil, err
	}

	arr, err := utils.ParseToJakartaTime(g.Arrival.Time, layout)
	if err != nil {
		return nil, err
	}

	stopsCount := 0

	if len(g.Segments) > 0 {
		stopsCount = len(g.Segments) - 1
	}

	flight := &types.Flight{
		ID:                  g.FlightID,
		AirlineCode:         g.AirlineCode,
		AirlineName:         g.Airline,
		AirlineInternalCode: constants.GARUDA_AIRLINE,
		Origin:              g.Departure.Airport,
		Destination:         g.Arrival.Airport,

		Departure:   dep,
		Arrival:     arr,
		DurationMin: g.DurationMin,
		Stops:       stopsCount,

		Price:    g.Price.Amount,
		Currency: g.Price.Currency,

		CabinClass:    utils.CabinClassConverter(g.FareClass),
		AvailableSeat: g.AvailableSeats,

		Metadata: map[string]any{
			constants.METADATA_AIRCRAFT_MODEL:              g.Aircraft,
			constants.METADATA_AMENITIES:                   g.Amenities,
			constants.METADATA_TERMINAL_DEPARTURE:          g.Departure.Terminal,
			constants.METADATA_TERMINAL_ARRIVAL:            g.Arrival.Terminal,
			constants.METADATA_BAGGAGE_CARRY_ON:            g.Baggage.CarryOn,
			constants.METADATA_BAGGAGE_CHECKED:             g.Baggage.Checked,
			constants.METADATA_ORIGINAL_ARRIVAL_TIMEZONE:   constants.DEFAULT_TIMEZONE,
			constants.METADATA_ORIGINAL_DEPARTURE_TIMEZONE: constants.DEFAULT_TIMEZONE,
		},
	}

	// Segments
	if len(g.Segments) == 0 {
		flight.Segments = []types.Segment{
			{
				From:              g.Departure.Airport,
				To:                g.Arrival.Airport,
				Departure:         dep,
				Arrival:           arr,
				FlightCode:        g.FlightID,
				WaitTimeInMinutes: g.DurationMin,
			},
		}
		return flight, nil
	}

	for _, s := range g.Segments {
		sDep, err := time.Parse(time.RFC3339, s.Departure.Time)
		if err != nil {
			return nil, err
		}
		sArr, err := time.Parse(time.RFC3339, s.Arrival.Time)
		if err != nil {
			return nil, err
		}

		flight.Segments = append(flight.Segments, types.Segment{
			From:              s.Departure.Airport,
			To:                s.Arrival.Airport,
			Departure:         sDep,
			Arrival:           sArr,
			FlightCode:        s.FlightNumber,
			WaitTimeInMinutes: s.DurationMin,
		})
	}

	return flight, nil
}

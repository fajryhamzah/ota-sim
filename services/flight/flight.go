package flight

import (
	"context"
	"fmt"
	"regexp"
	"strconv"

	"github.com/fajryhamzah/ota-sim/constants"
	"github.com/fajryhamzah/ota-sim/repository/flight"
	"github.com/fajryhamzah/ota-sim/types"
	"github.com/fajryhamzah/ota-sim/utils"
)

func (f *FlightService) Search(ctx context.Context, request *types.FlightSearchRequest) (*types.FlightSearchResponse, error) {
	repoRegistry := make([]types.FlightRepositoryInterface, 0)

	for _, airlineCode := range constants.DEFAULT_AVAILABLE_AIRLINES {
		airlineRepo, err := flight.GetRepoByAirline(airlineCode)

		if err != nil {
			// put to log for tracing
			continue
		}

		repoRegistry = append(repoRegistry, airlineRepo)
	}

	resultFlightCh := make(chan FlightSearchFetchResult, len(repoRegistry))

	for _, repo := range repoRegistry {
		go f.fetchFromRepo(ctx, repo, request, resultFlightCh)
	}

	var (
		flightData []*types.Flight
	)

	for i := 0; i < len(repoRegistry); i++ {
		res := <-resultFlightCh

		if res.err != nil {
			// put to log for tracing
			continue
		}

		flightData = append(flightData, res.flights...)
	}

	flightData = f.filter(flightData, request)
	// apply sort + rank

	return f.buildResponse(ctx, flightData, request), nil
}

func (f *FlightService) fetchFromRepo(
	ctx context.Context,
	repo types.FlightRepositoryInterface,
	request *types.FlightSearchRequest,
	ch chan<- FlightSearchFetchResult,
) {
	flightData, err := repo.FetchFlight(ctx, *request)

	ch <- FlightSearchFetchResult{
		flights: flightData,
		err:     err,
	}
}

func (f *FlightService) buildResponse(
	ctx context.Context,
	flights []*types.Flight,
	request *types.FlightSearchRequest,
) *types.FlightSearchResponse {
	passenger, err := strconv.Atoi(request.Passengers)

	if err != nil {
		passenger = 0
	}

	searchCriteria := types.SearchCriteria{
		Origin:        request.Origin,
		Destination:   request.Destination,
		DepartureDate: request.DepartureDate,
		Passengers:    passenger,
		CabinClass:    request.CabinClass,
	}

	flightResponse := make([]types.FlightResponse, 0)
	removeSpace := regexp.MustCompile(`\s+`)

	var (
		aircraftModel    *string
		amenities        []string
		baggage_carry_on string
		baggage_checked  string
	)

	for _, flight := range flights {
		amenities = []string{}
		aircraftModel = nil
		airlineName := removeSpace.ReplaceAllString(flight.AirlineName, "")

		if model, ok := flight.Metadata[constants.METADATA_AIRCRAFT_MODEL].(string); ok {
			aircraftModel = &model
		}

		if a, ok := flight.Metadata[constants.METADATA_AMENITIES].([]string); ok {
			amenities = a
		}

		if a, ok := flight.Metadata[constants.METADATA_BAGGAGE_CARRY_ON].(string); ok {
			baggage_carry_on = a
		}

		if a, ok := flight.Metadata[constants.METADATA_BAGGAGE_CHECKED].(string); ok {
			baggage_checked = a
		}

		flightResponse = append(flightResponse, types.FlightResponse{
			ID:       fmt.Sprintf("%s_%s", flight.ID, airlineName),
			Provider: flight.AirlineName,
			Airline: types.Airline{
				Name: flight.AirlineName,
				Code: flight.AirlineCode,
			},
			FlightNumber: flight.ID,
			Departure: types.FlightPoint{
				Airport:   flight.Destination,
				City:      utils.AirportToCityConvert(flight.Destination),
				Datetime:  flight.Departure.String(),
				Timestamp: flight.Departure.Unix(),
			},
			Arrival: types.FlightPoint{
				Airport:   flight.Origin,
				City:      utils.AirportToCityConvert(flight.Origin),
				Datetime:  flight.Arrival.String(),
				Timestamp: flight.Arrival.Unix(),
			},
			Duration: types.Duration{
				TotalMinutes: flight.DurationMin,
				Formatted:    utils.FormatTimeDuration(flight.DurationMin),
			},
			Stops: flight.Stops,
			Price: types.Price{
				Amount:   flight.Price,
				Currency: flight.Currency,
			},
			AvailableSeats: flight.AvailableSeat,
			CabinClass:     flight.CabinClass,
			Aircraft:       aircraftModel,
			Amenities:      amenities,
			Baggage: types.Baggage{
				CarryOn: baggage_carry_on,
				Checked: baggage_checked,
			},
		})
	}

	return &types.FlightSearchResponse{
		SearchCriteria: searchCriteria,
		Flights:        flightResponse,
	}
}

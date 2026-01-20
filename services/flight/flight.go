package flight

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/fajryhamzah/ota-sim/constants"
	"github.com/fajryhamzah/ota-sim/middlewares"
	"github.com/fajryhamzah/ota-sim/repository/flight"
	"github.com/fajryhamzah/ota-sim/services/flight/filters"
	"github.com/fajryhamzah/ota-sim/services/flight/sorter"
	"github.com/fajryhamzah/ota-sim/types"
	"github.com/fajryhamzah/ota-sim/utils"
	"github.com/fajryhamzah/ota-sim/utils/logger"
)

func (f *FlightService) Search(ctx context.Context, request *types.FlightSearchRequest) (*types.FlightSearchResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, constants.DEFAULT_SEARCH_REQUEST_TIMEOUT)
	defer cancel()

	flightData, metadata, err := f.fetchFlightData(ctx, request)

	if err != nil {
		return nil, err
	}

	return f.buildResponse(ctx, flightData, request, metadata), nil
}

func (f *FlightService) fetchFlightData(ctx context.Context, request *types.FlightSearchRequest) ([]*types.Flight, *types.Metadata, error) {
	cacheKey := fmt.Sprintf(
		"SEARCH_%s_%s_%s",
		utils.NormalizeText(request.Origin),
		utils.NormalizeText(request.Destination),
		request.Date.DepartureDate,
	)

	cacheData, isFound := f.cache.Get(cacheKey)

	if isFound {
		res := cacheData.(*FlightSearchCacheResult)
		flights := append([]*types.Flight(nil), res.Flights...)
		metadata := *res.Metadata
		metadata.CacheHit = true

		return flights, &metadata, nil
	}

	metadata := &types.Metadata{}
	repoRegistry := make([]types.FlightRepositoryInterface, 0)

	for _, airlineCode := range request.Airlines {
		airlineRepo, err := flight.GetRepoByAirline(airlineCode)

		if err != nil {
			logger.Log(ctx, err, request)
			continue
		}

		repoRegistry = append(repoRegistry, airlineRepo)
	}

	providersCount := len(repoRegistry)
	resultFlightCh := make(chan FlightSearchFetchResult, providersCount)
	metadata.ProvidersQueried = providersCount

	for _, repo := range repoRegistry {
		go f.fetchFromRepo(ctx, repo, request, resultFlightCh)
	}

	var (
		flightData []*types.Flight
	)

	for i := 0; i < providersCount; i++ {
		res := <-resultFlightCh

		if res.err != nil {
			logger.Log(ctx, res.err, request)
			metadata.ProvidersFailed += 1
			continue
		}

		metadata.ProvidersSucceeded += 1
		flightData = append(flightData, res.flights...)
	}

	cacheResult := &FlightSearchCacheResult{
		Flights:  flightData,
		Metadata: metadata,
	}

	f.cache.Set(cacheKey, cacheResult, constants.DEFAULT_CACHE_DURATION)

	flightData = filters.Filter(flightData, request)
	sorter.Sort(request, flightData)

	return flightData, metadata, nil
}

func (f *FlightService) fetchFromRepo(
	ctx context.Context,
	repo types.FlightRepositoryInterface,
	request *types.FlightSearchRequest,
	ch chan<- FlightSearchFetchResult,
) {
	var flightData []*types.Flight

	err := utils.RetryWithBackoff(
		ctx,
		constants.DEFAULT_MAX_RETRY_ATTEMPT,
		constants.DEFAULT_DELAY_BACKOFF_PER_RETRY,
		func() error {
			var err error
			flightData, err = repo.FetchFlight(ctx, *request)
			return err
		},
	)

	ch <- FlightSearchFetchResult{
		flights: flightData,
		err:     err,
	}
}

func (f *FlightService) buildResponse(
	ctx context.Context,
	flights []*types.Flight,
	request *types.FlightSearchRequest,
	metadata *types.Metadata,
) *types.FlightSearchResponse {
	searchCriteria := *request
	metadata.TotalResults = len(flights)
	requestStartTime, ok := middlewares.GetRequestTime(ctx)

	if ok {
		metadata.SearchTimeMs = int(time.Since(requestStartTime).Milliseconds())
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
				Amount:    flight.Price,
				Formatted: utils.FormatToIDR(flight.Price),
				Currency:  flight.Currency,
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
		Metadata:       *metadata,
		Flights:        flightResponse,
	}
}

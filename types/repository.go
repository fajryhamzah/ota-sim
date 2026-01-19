package types

import (
	"context"
)

type FlightRepositoryInterface interface {
	FetchFlight(context.Context, FlightSearchRequest) ([]*Flight, error)
}

package flight

import (
	"context"

	"github.com/fajryhamzah/ota-sim/types"
)

type FlightInterface interface {
	FetchFlight(context.Context, types.FlightSearchRequest) ([]*types.Flight, error)
}

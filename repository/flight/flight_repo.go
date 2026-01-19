package flight

import (
	"errors"

	"github.com/fajryhamzah/ota-sim/constants"
	"github.com/fajryhamzah/ota-sim/repository/flight/airasia"
	"github.com/fajryhamzah/ota-sim/repository/flight/batik"
	"github.com/fajryhamzah/ota-sim/repository/flight/garuda"
	"github.com/fajryhamzah/ota-sim/repository/flight/lion"
	"github.com/fajryhamzah/ota-sim/types"
)

func GetRepoByAirline(airlineCode string) (types.FlightRepositoryInterface, error) {
	switch airlineCode {
	case constants.BATIK_AIRLINE:
		return batik.GetBatikRepo(), nil
	case constants.LION_AIRLINE:
		return lion.GetLionRepo(), nil
	case constants.AIRASIA_AIRLINE:
		return airasia.GetAirAsiaRepo(), nil
	case constants.GARUDA_AIRLINE:
		return garuda.GetGarudaRepo(), nil
	default:
		return nil, errors.New("GetRepo: Invalid airline code")
	}
}

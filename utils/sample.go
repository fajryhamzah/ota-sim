package utils

import (
	"errors"

	"github.com/fajryhamzah/ota-sim/types"
)

func LoadJSONSampleResponse[T types.AirlineResponse](airlineCode string) (*T, error) {
	switch airlineCode {
	default:
		return nil, errors.New("Invalid airline code")
	}

}

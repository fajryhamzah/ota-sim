package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/fajryhamzah/ota-sim/constants"
	"github.com/fajryhamzah/ota-sim/types"
)

func LoadJSONSampleResponse[T types.AirlineResponse](airlineCode string) (*T, error) {
	path := "samples/%s_search_response.json"
	switch airlineCode {
	case constants.BATIK_AIRLINE:
		path = fmt.Sprintf(path, "batik_air")
	case constants.LION_AIRLINE:
		path = fmt.Sprintf(path, "lion_air")
	case constants.AIRASIA_AIRLINE:
		path = fmt.Sprintf(path, "airasia")
	case constants.GARUDA_AIRLINE:
		path = fmt.Sprintf(path, "garuda_indonesia")
	default:
		return nil, errors.New("Invalid airline code")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var result T
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

package utils

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"time"

	"github.com/fajryhamzah/ota-sim/constants"
	"github.com/fajryhamzah/ota-sim/types"
)

func LoadJSONSampleResponse[T types.AirlineResponse](ctx context.Context, airlineCode string) (*T, error) {
	path := "samples/%s_search_response.json"
	minDelayMs := 0
	maxDelayMs := 0
	successRate := 1.0
	switch airlineCode {
	case constants.BATIK_AIRLINE:
		path = fmt.Sprintf(path, "batik_air")
		minDelayMs = 200
		maxDelayMs = 400
	case constants.LION_AIRLINE:
		path = fmt.Sprintf(path, "lion_air")
		minDelayMs = 100
		maxDelayMs = 200
	case constants.AIRASIA_AIRLINE:
		path = fmt.Sprintf(path, "airasia")
		minDelayMs = 50
		maxDelayMs = 150
		successRate = 0.9
	case constants.GARUDA_AIRLINE:
		path = fmt.Sprintf(path, "garuda_indonesia")
		minDelayMs = 50
		maxDelayMs = 100
	default:
		return nil, errors.New("Invalid airline code")
	}

	randomDelay := time.Duration(rand.IntN(maxDelayMs-minDelayMs)+minDelayMs) * time.Millisecond

	select {
	case <-time.After(randomDelay):
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	if rand.Float64() > successRate {
		return nil, fmt.Errorf("API %s failed", airlineCode)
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

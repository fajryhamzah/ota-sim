package utils

import (
	"time"

	"github.com/fajryhamzah/ota-sim/constants"
)

func toJakartaTime(t time.Time) time.Time {
	locJakarta, err := time.LoadLocation(constants.DEFAULT_TIMEZONE)
	if err != nil {
		// fallback to UTC if Jakarta timezone cannot be loaded
		return t.UTC()
	}
	return t.In(locJakarta)
}

func ParseToJakartaTime(datetime, layout string) (time.Time, error) {
	t, err := time.Parse(layout, datetime)
	if err != nil {
		return time.Time{}, err
	}

	return toJakartaTime(t), nil
}

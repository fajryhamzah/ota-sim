package utils

import (
	"fmt"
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

func FormatTimeDuration(minutes int) string {
	h := minutes / 60
	m := minutes % 60

	if h > 0 && m > 0 {
		return fmt.Sprintf("%dh %dm", h, m)
	} else if h > 0 {
		return fmt.Sprintf("%dh", h)
	} else {
		return fmt.Sprintf("%dm", m)
	}
}

func IsSameDate(t1, t2 time.Time) bool {
	return t1.Year() == t2.Year() &&
		t1.Month() == t2.Month() &&
		t1.Day() == t2.Day()
}

package utils

import "time"

func toJakartaTime(t time.Time) time.Time {
	locJakarta, err := time.LoadLocation("Asia/Jakarta")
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

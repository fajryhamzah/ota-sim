package utils

import (
	"strings"

	"github.com/fajryhamzah/ota-sim/constants"
)

func NormalizeText(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func CabinClassConverter(cabinClass string) string {
	class, ok := constants.CabinClassMapper[NormalizeText(cabinClass)]

	if !ok {
		return constants.UNDEFINED
	}

	return class
}

func AirportToCityConvert(airportCode string) string {
	city, ok := constants.AIRPORT_TO_CITY_MAP[NormalizeText(airportCode)]

	if !ok {
		return ""
	}

	return city
}

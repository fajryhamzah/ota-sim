package utils

import (
	"fmt"
	"strings"

	"github.com/dustin/go-humanize"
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

func FormatToIDR(amount int) string {
	return fmt.Sprintf("Rp%s", humanize.Comma(int64(amount)))
}

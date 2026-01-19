package batik

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/fajryhamzah/ota-sim/types"
	"github.com/fajryhamzah/ota-sim/utils"
)

func parseDurationToMinutes(s string) int {
	var (
		hourRegex = regexp.MustCompile(`(\d+)\s*h`)
		minRegex  = regexp.MustCompile(`(\d+)\s*m`)
	)
	s = strings.ToLower(strings.TrimSpace(s))

	minutes := 0

	if h := hourRegex.FindStringSubmatch(s); len(h) == 2 {
		hours, _ := strconv.Atoi(h[1])
		minutes += hours * 60
	}

	if m := minRegex.FindStringSubmatch(s); len(m) == 2 {
		mins, _ := strconv.Atoi(m[1])
		minutes += mins
	}

	return minutes
}

func parseBaggage(note string) types.Baggage {
	var kgRegex = regexp.MustCompile(`(\d+)\s*kg`)

	n := utils.NormalizeText(note)
	baggageInfo := types.Baggage{}

	matches := kgRegex.FindAllStringSubmatch(n, -1)

	if len(matches) >= 1 {
		if len(matches) >= 1 {
			baggageInfo.CarryOn = matches[0][1] + "kg"
		}

		if len(matches) >= 2 {
			baggageInfo.Checked = matches[1][1] + "kg"
		}
	}

	return baggageInfo
}

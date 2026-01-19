package airasia

import (
	"strings"

	"github.com/fajryhamzah/ota-sim/types"
	"github.com/fajryhamzah/ota-sim/utils"
)

func parseBaggage(note string) types.Baggage {
	n := utils.NormalizeText(note)
	baggageInfo := types.Baggage{}

	if strings.Contains(n, "cabin baggage only") {
		baggageInfo.CarryOn = "Cabin baggage only"
	}

	if strings.Contains(n, "checked bags additional fee") {
		baggageInfo.Checked = "Additional fee"
	}

	return baggageInfo
}

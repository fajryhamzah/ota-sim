package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/fajryhamzah/ota-sim/constants"
	"github.com/fajryhamzah/ota-sim/services/flight"
	"github.com/fajryhamzah/ota-sim/types"
)

type FlightSearchHandler struct {
	searchService flight.FlightServiceInterface
}

func NewFlightSearchHandler(searchService flight.FlightServiceInterface) *FlightSearchHandler {
	return &FlightSearchHandler{
		searchService: searchService,
	}
}

func (h *FlightSearchHandler) SearchHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Unsupported method", http.StatusBadRequest)
		return
	}

	var (
		req *types.FlightSearchRequest
	)

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = validateAndPopulateInput(req)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	resp, err := h.searchService.Search(r.Context(), req)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	jsonData, err := json.Marshal(resp)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}

func validateAndPopulateInput(req *types.FlightSearchRequest) error {
	if req.Origin == "" || req.Destination == "" || (req.Date.DepartureDate == "" && req.Date.ArrivalDate == "") {
		return errors.New("Origin, Destination and Departure/Arrival date are required.")
	}

	if len(req.Airlines) <= 0 {
		req.Airlines = constants.DEFAULT_AVAILABLE_AIRLINES
	}

	req.AirlineMap = make(map[string]bool)

	for _, airline := range req.Airlines {
		req.AirlineMap[airline] = true
	}

	return nil
}

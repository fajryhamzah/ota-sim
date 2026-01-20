package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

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
		req types.FlightSearchRequest
	)

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	fmt.Printf("%+v", req)

	resp, err := h.searchService.Search(r.Context(), &req)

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

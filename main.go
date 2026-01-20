package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/fajryhamzah/ota-sim/constants"
	"github.com/fajryhamzah/ota-sim/handlers"
	"github.com/fajryhamzah/ota-sim/middlewares"
	"github.com/fajryhamzah/ota-sim/services/flight"
	"github.com/patrickmn/go-cache"
)

func main() {
	c := cache.New(constants.DEFAULT_CACHE_DURATION, constants.DEFAULT_CACHE_PURGE_DURATION)
	srv := flight.NewFlightService(c)
	handler := handlers.NewFlightSearchHandler(srv)

	http.Handle(
		"/search",
		middlewares.Chain(
			http.HandlerFunc(handler.SearchHandler),
			middlewares.TracerMiddleware,
			middlewares.RequestTimeMiddleware,
		),
	)

	// Start the HTTP server on port 8080
	fmt.Println("Server starting on port 8080...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("HTTP server failed: %v", err)
	}

}

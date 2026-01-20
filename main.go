package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/fajryhamzah/ota-sim/handlers"
	"github.com/fajryhamzah/ota-sim/middlewares"
	"github.com/fajryhamzah/ota-sim/services/flight"
)

func main() {
	srv := flight.NewFlightService()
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

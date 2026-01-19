package types

import "time"

type Flight struct {
	ID          string
	AirlineCode string
	AirlineName string
	Origin      string
	Destination string

	Departure   time.Time
	Arrival     time.Time
	DurationMin int
	Stops       int

	Price    int
	Currency string

	Segments []Segment

	Metadata map[string]any
}

type Segment struct {
	From       string
	To         string
	Departure  time.Time
	Arrival    time.Time
	FlightCode string
}

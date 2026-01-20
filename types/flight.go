package types

import "time"

type Flight struct {
	ID                  string
	AirlineCode         string
	AirlineName         string
	AirlineInternalCode string
	Origin              string
	Destination         string

	Departure   time.Time
	Arrival     time.Time
	DurationMin int
	Stops       int

	Price    int
	Currency string

	CabinClass    string
	AvailableSeat int

	Segments []Segment

	Metadata map[string]any
}

type Segment struct {
	From              string
	To                string
	Departure         time.Time
	Arrival           time.Time
	WaitTimeInMinutes int
	FlightCode        string
}

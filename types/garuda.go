package types

type GarudaResponse struct {
	Status  string         `json:"status"`
	Flights []GarudaFlight `json:"flights"`
}

type GarudaFlight struct {
	FlightID    string `json:"flight_id"`
	Airline     string `json:"airline"`
	AirlineCode string `json:"airline_code"`

	Departure struct {
		Airport  string `json:"airport"`
		City     string `json:"city"`
		Time     string `json:"time"`
		Terminal string `json:"terminal"`
	} `json:"departure"`

	Arrival struct {
		Airport  string `json:"airport"`
		City     string `json:"city"`
		Time     string `json:"time"`
		Terminal string `json:"terminal"`
	} `json:"arrival"`

	DurationMin int `json:"duration_minutes"`
	Stops       int `json:"stops"`

	Aircraft string `json:"aircraft"`

	Price struct {
		Amount   int    `json:"amount"`
		Currency string `json:"currency"`
	} `json:"price"`

	AvailableSeats int      `json:"available_seats"`
	FareClass      string   `json:"fare_class"`
	Amenities      []string `json:"amenities,omitempty"`

	Baggage struct {
		CarryOn int `json:"carry_on"`
		Checked int `json:"checked"`
	} `json:"baggage"`

	Segments []struct {
		FlightNumber string `json:"flight_number"`
		Departure    struct {
			Airport string `json:"airport"`
			Time    string `json:"time"`
		} `json:"departure"`
		Arrival struct {
			Airport string `json:"airport"`
			Time    string `json:"time"`
		} `json:"arrival"`
		DurationMin int `json:"duration_minutes"`
		LayoverMin  int `json:"layover_minutes,omitempty"`
	} `json:"segments,omitempty"`
}

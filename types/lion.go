package types

type LionResponse struct {
	Success bool `json:"success"`
	Data    struct {
		AvailableFlights []LionFlight `json:"available_flights"`
	} `json:"data"`
}

type LionFlight struct {
	ID string `json:"id"`

	Carrier struct {
		Name string `json:"name"`
		IATA string `json:"iata"`
	} `json:"carrier"`

	Route struct {
		From Airport `json:"from"`
		To   Airport `json:"to"`
	} `json:"route"`

	Schedule struct {
		Departure         string `json:"departure"`
		DepartureTimezone string `json:"departure_timezone"`
		Arrival           string `json:"arrival"`
		ArrivalTimezone   string `json:"arrival_timezone"`
	} `json:"schedule"`

	FlightTime int  `json:"flight_time"`
	IsDirect   bool `json:"is_direct"`
	StopCount  int  `json:"stop_count,omitempty"`

	Layovers []struct {
		Airport         string `json:"airport"`
		DurationMinutes int    `json:"duration_minutes"`
	} `json:"layovers,omitempty"`

	Pricing struct {
		Total    int    `json:"total"`
		Currency string `json:"currency"`
		FareType string `json:"fare_type"`
	} `json:"pricing"`

	SeatsLeft int    `json:"seats_left"`
	PlaneType string `json:"plane_type"`

	Services struct {
		WifiAvailable bool `json:"wifi_available"`
		MealsIncluded bool `json:"meals_included"`
		Baggage       struct {
			Cabin string `json:"cabin"`
			Hold  string `json:"hold"`
		} `json:"baggage_allowance"`
	} `json:"services"`
}

type Airport struct {
	Code string `json:"code"`
	Name string `json:"name"`
	City string `json:"city"`
}

package types

type FlightSearchRequest struct {
	Origin      string                       `json:"origin"`
	Destination string                       `json:"destination"`
	Date        FlighSearchDateRequest       `json:"date"`
	PriceRange  FlighSearchPriceRangeRequest `json:"price_range"`
	Airlines    []string                     `json:"airline_codes"`
	Duration    *int                         `json:"max_duration"`
	Passengers  string                       `json:"passengers"`
	CabinClass  string                       `json:"cabin_class"`
	MaxStop     *int                         `json:"max_stop"`
	SortBy      string                       `json:"sort"`

	// for validation
	AirlineMap map[string]bool `json:"-"`
}

type FlighSearchDateRequest struct {
	DepartureDate string `json:"departure_date"`
	ArrivalDate   string `json:"arrival_date"`
}

type FlighSearchPriceRangeRequest struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

type FlightSearchResponse struct {
	SearchCriteria FlightSearchRequest `json:"search_criteria"`
	Metadata       Metadata            `json:"metadata"`
	Flights        []FlightResponse    `json:"flights"`
}

type Metadata struct {
	TotalResults       int  `json:"total_results"`
	ProvidersQueried   int  `json:"providers_queried"`
	ProvidersSucceeded int  `json:"providers_succeeded"`
	ProvidersFailed    int  `json:"providers_failed"`
	SearchTimeMs       int  `json:"search_time_ms"`
	CacheHit           bool `json:"cache_hit"`
}

type FlightResponse struct {
	ID             string      `json:"id"`
	Provider       string      `json:"provider"`
	Airline        Airline     `json:"airline"`
	FlightNumber   string      `json:"flight_number"`
	Departure      FlightPoint `json:"departure"`
	Arrival        FlightPoint `json:"arrival"`
	Duration       Duration    `json:"duration"`
	Stops          int         `json:"stops"`
	Price          Price       `json:"price"`
	AvailableSeats int         `json:"available_seats"`
	CabinClass     string      `json:"cabin_class"`
	Aircraft       *string     `json:"aircraft"`
	Amenities      []string    `json:"amenities"`
	Baggage        Baggage     `json:"baggage"`
}

type Airline struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type FlightPoint struct {
	Airport   string `json:"airport"`
	City      string `json:"city"`
	Datetime  string `json:"datetime"`
	Timestamp int64  `json:"timestamp"`
}

type Duration struct {
	TotalMinutes int    `json:"total_minutes"`
	Formatted    string `json:"formatted"`
}

type Price struct {
	Amount    int    `json:"amount"`
	Formatted string `json:"formatted"`
	Currency  string `json:"currency"`
}

type Baggage struct {
	CarryOn string `json:"carry_on"`
	Checked string `json:"checked"`
}

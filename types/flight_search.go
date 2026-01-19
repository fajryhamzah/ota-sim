package types

type FlightSearchRequest struct {
	Origin        string `json:'origin'`
	Destination   string `json:'destination'`
	DepartureDate string `json:'departureDate'`
	ReturnDate    string `json:'returnDate'`
	Passengers    string `json:'passengers'`
	CabinClass    string `json:'cabinClass'`
}

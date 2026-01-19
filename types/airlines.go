package types

type AirlineResponse interface {
	BatikResponse |
		LionResponse |
		AirAsiaResponse |
		GarudaResponse
}

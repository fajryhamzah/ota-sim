package constants

const (
	ECONOMY   = "economy"
	BUSINESS  = "business"
	EXECUTIVE = "executive"
	UNDEFINED = "undefined"
)

var CabinClassMapper = map[string]string{
	"economy":   ECONOMY,
	"business":  BUSINESS,
	"executive": EXECUTIVE,
	"y":         ECONOMY,
}

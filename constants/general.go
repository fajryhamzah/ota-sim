package constants

import "time"

const (
	DEFAULT_CURRENCY = "IDR"
	DEFAULT_TIMEZONE = "Asia/Jakarta"
	// timeout
	DEFAULT_SEARCH_REQUEST_TIMEOUT = 2 * time.Second

	DEFAULT_CACHE_DURATION       = 2 * time.Second
	DEFAULT_CACHE_PURGE_DURATION = 1 * time.Minute
)

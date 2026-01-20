package constants

import "time"

const (
	DEFAULT_CURRENCY = "IDR"
	DEFAULT_TIMEZONE = "Asia/Jakarta"
	// timeout
	DEFAULT_SEARCH_REQUEST_TIMEOUT = 2 * time.Second

	DEFAULT_CACHE_DURATION       = 2 * time.Second
	DEFAULT_CACHE_PURGE_DURATION = 1 * time.Minute

	DEFAULT_MAX_RETRY_ATTEMPT       = 3
	DEFAULT_DELAY_BACKOFF_PER_RETRY = 50 * time.Millisecond

	DEFAULT_RPS   = 100 * time.Millisecond // 1000ms/100ms = 10 rps
	DEFAULT_BURST = 5
)

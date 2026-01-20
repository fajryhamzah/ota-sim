package utils

import (
	"context"
	"fmt"
	"time"
)

func RetryWithBackoff(
	ctx context.Context,
	maxAttempts int,
	baseDelay time.Duration,
	fn func() error,
) error {
	delay := baseDelay

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		err := fn()
		if err == nil {
			return nil
		}

		if attempt == maxAttempts {
			return fmt.Errorf("Failed after max retry: %w", err)
		}

		select {
		case <-time.After(delay):
			delay *= 2
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	return nil
}

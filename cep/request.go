package cep

import (
	"context"
	"net/http"
	"time"
)

const requestRetries = 2

// retryDelay is multiplied by the number of the attempt. It is a variable so
// tests can override it.
var retryDelay = 250 * time.Millisecond

// getWithRetry performs a GET request. A network failure is retried, an HTTP
// error status is not.
func getWithRetry(ctx context.Context, url string) (*http.Response, error) {
	for attempt := 1; ; attempt++ {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}
		response, err := http.DefaultClient.Do(request)
		if err == nil || attempt > requestRetries || ctx.Err() != nil {
			return response, err
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(retryDelay * time.Duration(attempt)):
		}
	}
}

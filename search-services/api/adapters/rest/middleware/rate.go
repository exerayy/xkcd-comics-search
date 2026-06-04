package middleware

import (
	"context"
	"errors"
	"net/http"

	"golang.org/x/time/rate"
)

const (
	burstRatio = 10
)

// Rate
// rps должен быть больше 0
func Rate(next http.HandlerFunc, rps int) http.HandlerFunc {
	burst := rps / burstRatio
	if burst < 1 {
		burst = 1
	}
	limiter := rate.NewLimiter(rate.Limit(rps), burst)

	return func(w http.ResponseWriter, r *http.Request) {
		err := limiter.Wait(r.Context())
		if err != nil {
			switch {
			case errors.Is(err, context.Canceled):
				http.Error(w, "Client closed request", http.StatusServiceUnavailable)
			case errors.Is(err, context.DeadlineExceeded):
				http.Error(w, "Rate limit wait timeout exceeded", http.StatusGatewayTimeout)
			default:
				http.Error(w, "Rate limit exceeded", http.StatusServiceUnavailable)
			}
			return
		}
		next(w, r)
	}
}

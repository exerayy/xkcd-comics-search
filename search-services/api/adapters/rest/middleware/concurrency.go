package middleware

import (
	"net/http"
)

// Concurrency
// limit должен быть больше 0
func Concurrency(next http.HandlerFunc, limit int) http.HandlerFunc {
	sem := make(chan struct{}, limit)

	return func(w http.ResponseWriter, r *http.Request) {
		select {
		case sem <- struct{}{}:
			defer func() { <-sem }()
			next(w, r)
		default:
			http.Error(w, "Service temporarily unavailable: concurrency limit reached", http.StatusServiceUnavailable)
		}
	}
}

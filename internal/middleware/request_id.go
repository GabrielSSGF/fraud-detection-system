package middleware

import "net/http"

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		// TODO:
		// generate request id
		// inject into context

		next.ServeHTTP(w, r)
	})
}

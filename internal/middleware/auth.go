package middleware

import "net/http"

func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		// TODO:
		// parse bearer token
		// validate jwt
		// inject user into context

		next.ServeHTTP(w, r)
	})
}

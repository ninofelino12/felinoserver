package main

import (
	"crypto/subtle"
	"net/http"
)

func authMiddleware(cfg Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, ok := r.BasicAuth()
		if !ok || subtle.ConstantTimeCompare([]byte(u), []byte(cfg.AuthUser)) != 1 || subtle.ConstantTimeCompare([]byte(p), []byte(cfg.AuthPass)) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="chromebook-portal"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

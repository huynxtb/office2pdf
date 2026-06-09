package server

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
)

// requireAPIKey wraps a handler: it passes through only when the X-API-KEY
// header matches the config. The comparison is constant-time to avoid timing
// attacks.
func (a *App) requireAPIKey(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("X-API-KEY")
		if subtle.ConstantTimeCompare([]byte(key), []byte(a.cfg.APIKey)) != 1 {
			jsonError(w, http.StatusUnauthorized, "invalid or missing X-API-KEY")
			return
		}
		next(w, r)
	}
}

// jsonError returns an error as {"error": "..."} with the given HTTP status code.
func jsonError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

package middleware

import (
	"net/http"
	"time"
	"wallet-api/storage"
)

func ExtractIdempotencyKey(cache storage.CacheStorage) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			idKKey := r.Header.Get("X-Idempotency-key")
			if idKKey == "" {
				writeJSONError(w, http.StatusBadRequest, "invalid idempotency key")
				return
			}

			// Create idempotency key
			idemptKey := "idempotency_key:" + idKKey
			acquired, err := cache.SetNX(r.Context(), idemptKey, "lock", 24*time.Hour)
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, err.Error())
				return
			}
			if !acquired {
				writeJSONError(w, http.StatusConflict, "Too many request")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

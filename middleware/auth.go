package middleware

import (
	"context"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"net/http"
	"strings"
	"wallet-api/storage"
)

/*
Task 2: Create middleware/auth.go (JWT Auth + Redis Logout Blacklist!)
Context Keys & Helpers:
Define type contextKey string and 3 constants:
UserIDKey contextKey = "user_id"
TokenJTIKey contextKey = "token_jti"
TokenExpKey contextKey = "token_exp"
Add helper func GetUserIDFromContext(ctx context.Context) (string, bool) that extracts ctx.Value(UserIDKey).(string).
Middleware func RequireAuth(jwtSecret string, cache storage.CacheStorage) func(http.Handler) http.Handler:
Step A: Read authHeader := r.Header.Get("Authorization"). Check strings.HasPrefix(authHeader, "Bearer "). If not, return 401 Unauthorized JSON ({"error": "missing or invalid authorization header"}).
Step B: Extract tokenStr := strings.TrimPrefix(authHeader, "Bearer ").
Step C: Parse & verify the JWT using jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) { ... }):
Verify if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok (return an error if someone tries a fake signing algorithm!).
Return []byte(jwtSecret), nil.
If err != nil || !token.Valid, return 401 Unauthorized JSON.
Step D: Extract claims, ok := token.Claims.(jwt.MapClaims):
userID, _ := claims["sub"].(string)
jti, _ := claims["jti"].(string) (unique token ID we will generate at login/register!)
expFloat, _ := claims["exp"].(float64)
Step E (Redis Logout Blacklist!):
Call _, err := cache.Get(r.Context(), "blacklist:jwt:"+jti).
If err == nil (meaning the key was found in Redis because the user logged out!)
→
→ return 401 Unauthorized JSON ({"error": "session expired or logged out"})!
Step F: Attach userID, jti, and int64(expFloat) to ctx using context.WithValue(...), and call next.ServeHTTP(w, r.WithContext(ctx)).
(Bonus check: Also fix that 1-line 30*ttl bug in
storage/redis.go
 — change 30*ttl to just ttl!)

*/

type contextKey string

const (
	UserIDKey   contextKey = "user_id"
	TokenJTIKey contextKey = "token_jti"
	TokenExpKey contextKey = "token_exp"
)

func GetUserIDFromContext(ctx context.Context) (string, bool) {
	userId, exist := ctx.Value(UserIDKey).(string)
	if !exist {
		return "", false
	}
	return userId, true
}

func GetTokenJTIFromContext(ctx context.Context) (string, bool) {
	jtiToken, exist := ctx.Value(TokenJTIKey).(string)
	if !exist {
		return "", false
	}
	return jtiToken, true
}

func GetTokenExpFromContext(ctx context.Context) (int64, bool) {
	tokenExp, exist := ctx.Value(TokenExpKey).(int64)
	if !exist {
		return 0, false
	}
	return tokenExp, true
}
func RequireAuth(jwtSecret string, cache storage.CacheStorage) func(http.Handler) http.Handler {
	return func(handler http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var authHeader = r.Header.Get("Authorization")
			if !strings.HasPrefix(authHeader, "Bearer ") {
				writeJSONError(w, http.StatusUnauthorized, "Unauthorized request")
				return
			}
			tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
			tkn, err := jwt.Parse(tokenStr, func(token *jwt.Token) (any, error) {
				/*
					Verify if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok (return an error if someone tries a fake signing algorithm!).
					Return []byte(jwtSecret), nil.
				*/
				if err, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method %v", err)
				}
				return []byte(jwtSecret), nil
			})
			if err != nil || !tkn.Valid {
				writeJSONError(w, http.StatusUnauthorized, "Unauthorized request")
				return
			}

			/*
				Step D: Extract claims, ok := token.Claims.(jwt.MapClaims):
				userID, _ := claims["sub"].(string)
				jti, _ := claims["jti"].(string) (unique token ID we will generate at login/register!)
				expFloat, _ := claims["exp"].(float64)
			*/
			claims, ok := tkn.Claims.(jwt.MapClaims)
			userID, _ := claims["sub"].(string)
			if !ok || userID == "" {
				writeJSONError(w, http.StatusUnauthorized, "Unauthorized request")
				return
			}
			jti, _ := claims["jti"].(string)
			expFloat, _ := claims["exp"].(float64)

			/*
				Step E (Redis Logout Blacklist!):
				Call _, err := cache.Get(r.Context(), "blacklist:jwt:"+jti).
				If err == nil (meaning the key was found in Redis because the user logged out!)
				→
				→ return 401 Unauthorized JSON ({"error": "session expired or logged out"})!
			*/
			_, err = cache.Get(r.Context(), "blacklist:jwt:"+jti)
			if err == nil {
				writeJSONError(w, http.StatusUnauthorized, "Unauthorized request")
				return
			}

			/*
				Step F: Attach userID, jti, and int64(expFloat) to ctx using context.WithValue(...),
				and call next.ServeHTTP(w, r.WithContext(ctx)).
			*/
			ctx := context.WithValue(r.Context(), UserIDKey, userID)
			ctx = context.WithValue(ctx, TokenJTIKey, jti)
			ctx = context.WithValue(ctx, TokenExpKey, int64(expFloat))
			handler.ServeHTTP(w, r.WithContext(ctx))
		})

	}
}

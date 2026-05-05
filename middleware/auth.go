package middleware

import (
	"context"
	"database/sql"
	"net/http"
	"strings"

	"github.com/poouo/nodepulse/database"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const (
	UserKey   contextKey = "user"
	ServerKey contextKey = "server"
)

type UserClaims struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func RequireJWT(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")
			if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
				http.Error(w, `{"error":"missing authorization header"}`, http.StatusUnauthorized)
				return
			}
			tokenStr := strings.TrimPrefix(auth, "Bearer ")
			claims := &UserClaims{}
			token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
				return []byte(secret), nil
			})
			if err != nil || !token.Valid {
				http.Error(w, `{"error":"invalid token"}`, http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), UserKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserFromContext(ctx context.Context) *UserClaims {
	if claims, ok := ctx.Value(UserKey).(*UserClaims); ok {
		return claims
	}
	return nil
}

type ServerInfo struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Hostname string `json:"hostname"`
	Platform string `json:"platform"`
	ApiKey   string `json:"api_key"`
	Status   string `json:"status"`
}

func RequireAPIKey(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("X-API-Key")
		if apiKey == "" {
			http.Error(w, `{"error":"missing api key"}`, http.StatusUnauthorized)
			return
		}
		db := database.Get()
		var s ServerInfo
		err := db.QueryRow(
			"SELECT id, name, hostname, platform, api_key, status FROM servers WHERE api_key = ?",
			apiKey,
		).Scan(&s.ID, &s.Name, &s.Hostname, &s.Platform, &s.ApiKey, &s.Status)
		if err == sql.ErrNoRows {
			http.Error(w, `{"error":"invalid api key"}`, http.StatusForbidden)
			return
		}
		if err != nil {
			http.Error(w, `{"error":"server error"}`, http.StatusInternalServerError)
			return
		}
		ctx := context.WithValue(r.Context(), ServerKey, &s)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func ServerFromContext(ctx context.Context) *ServerInfo {
	if s, ok := ctx.Value(ServerKey).(*ServerInfo); ok {
		return s
	}
	return nil
}

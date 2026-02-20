package auth

import (
	"context"
	"net/http"
	"strings"
)

type ctxKey string

const (
	keyRole ctxKey = "role"
	keyName ctxKey = "name"
)

func RoleFrom(ctx context.Context) string {
	v, _ := ctx.Value(keyRole).(string)
	return v
}
func NameFrom(ctx context.Context) string {
	v, _ := ctx.Value(keyName).(string)
	return v
}

func Middleware(secret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if h == "" || !strings.HasPrefix(h, "Bearer ") {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			tok := strings.TrimPrefix(h, "Bearer ")
			claims, err := Parse(secret, tok)
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), keyRole, claims.Role)
			ctx = context.WithValue(ctx, keyName, claims.Name)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

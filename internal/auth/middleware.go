package auth

import (
	"context"
	"net/http"

	"github.com/nukkua/checkco/internal/httpx"
)

type contextKey string

const userContextKey contextKey = "auth_user"

func Middleware(service *Service, cookieName string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(cookieName)
			if err != nil || cookie.Value == "" {
				httpx.Error(w, http.StatusUnauthorized, "unauthorized", "Missing session")
				return
			}
			u, err := service.UserBySession(r.Context(), cookie.Value)
			if err != nil {
				httpx.Error(w, http.StatusUnauthorized, "unauthorized", "Invalid session")
				return
			}
			ctx := context.WithValue(r.Context(), userContextKey, u)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserFromContext(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(userContextKey).(User)
	return u, ok
}

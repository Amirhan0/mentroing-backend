package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/jwt"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/render"
)

type ctxKeyUserID struct{}
type ctxKeyUserRole struct{}

type TokenParser interface {
	ParseAccessToken(tokenString string) (*jwt.Claims, error)
}

func AuthMiddleware(tokens TokenParser) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				render.Error(w, nil, http.StatusUnauthorized, "authorization header is required")
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				render.Error(w, nil, http.StatusUnauthorized, "invalid authorization header format")
				return
			}

			tokenString := parts[1]
			claims, err := tokens.ParseAccessToken(tokenString)
			if err != nil {
				render.Error(w, err, http.StatusUnauthorized, "invalid or expired token")
				return
			}

			ctx := context.WithValue(r.Context(), ctxKeyUserID{}, claims.UserID)
			ctx = context.WithValue(ctx, ctxKeyUserRole{}, claims.Role)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireRole(allowedRoles ...string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role, ok := RoleFromContext(r.Context())
			if !ok {
				render.Error(w, nil, http.StatusUnauthorized, "unauthorized")
				return
			}

			for _, allowed := range allowedRoles {
				if role == allowed {
					next.ServeHTTP(w, r)
					return
				}
			}

			render.Error(w, nil, http.StatusForbidden, "forbidden: insufficient permissions")
		})
	}
}


func UserIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(ctxKeyUserID{}).(string)
	return id, ok
}

func RoleFromContext(ctx context.Context) (string, bool) {
	role, ok := ctx.Value(ctxKeyUserRole{}).(string)
	return role, ok
}

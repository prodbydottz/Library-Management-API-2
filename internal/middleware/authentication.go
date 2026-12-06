package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/dottzotb/library-management-api/internal/response"
)

type contextKey string

const userKey contextKey = "user"

type Identity struct {
	UserID int64
	Role   string
}

type TokenParser interface {
	ParseToken(token string) (int64, string, error)
}

func IdentityFromContext(ctx context.Context) (Identity, bool) {
	identity, ok := ctx.Value(userKey).(Identity)
	return identity, ok
}

func Authenticate(parser TokenParser) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, "Bearer ") {
				response.Error(w, response.Unauthorized("missing or invalid Authorization header"))
				return
			}

			userID, role, err := parser.ParseToken(strings.TrimPrefix(header, "Bearer "))
			if err != nil {
				response.Error(w, err)
				return
			}

			ctx := context.WithValue(r.Context(), userKey, Identity{UserID: userID, Role: role})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

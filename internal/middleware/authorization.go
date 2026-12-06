package middleware

import (
	"net/http"

	"github.com/dottzotb/library-management-api/internal/response"
)

func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			identity, ok := IdentityFromContext(r.Context())
			if !ok {
				response.Error(w, response.Unauthorized("authentication required"))
				return
			}

			for _, role := range roles {
				if identity.Role == role {
					next.ServeHTTP(w, r)
					return
				}
			}

			response.Error(w, response.Forbidden("insufficient permissions"))
		})
	}
}

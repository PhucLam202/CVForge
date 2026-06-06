package middleware

import (
	"net/http"
	"strings"

	"github.com/cps/cvforge/internal/response"
	appjwt "github.com/cps/cvforge/pkg/jwt"
)

// Auth protects private routes. It expects an access JWT in the Authorization
// header and stores the user ID in context for downstream handlers.
func Auth(accessSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Expected format: Authorization: Bearer <access_token>
			header := strings.TrimSpace(r.Header.Get("Authorization"))
			if header == "" || !strings.HasPrefix(header, "Bearer ") {
				response.Error(w, http.StatusUnauthorized, response.CodeUnauthorized, "Authentication required", nil)
				return
			}

			token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
			// Only access tokens are accepted here. Refresh tokens belong in the
			// refresh endpoint, not in protected route middleware.
			claims, err := appjwt.Parse(token, accessSecret, appjwt.AccessToken)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, response.CodeUnauthorized, "Invalid or expired token", nil)
				return
			}

			next.ServeHTTP(w, r.WithContext(WithUserID(r.Context(), claims.UserID)))
		})
	}
}

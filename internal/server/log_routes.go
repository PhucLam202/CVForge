package server

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

// LogRegisteredRoutes walks the router and logs every registered route. This
// makes it obvious at startup which paths the API actually serves, so a 404
// from curl can be diagnosed without reading the source.
func LogRegisteredRoutes(logger *slog.Logger, router chi.Router) {
	_ = chi.Walk(router, func(method string, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if route == "" {
			return nil
		}
		if strings.Contains(route, "*") {
			return nil
		}
		logger.Info("route registered", "method", method, "path", route)
		return nil
	})
}

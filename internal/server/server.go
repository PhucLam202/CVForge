package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/cps/cvforge/internal/audit"
	"github.com/cps/cvforge/internal/config"
	appmw "github.com/cps/cvforge/internal/middleware"
	"github.com/cps/cvforge/internal/response"
)

type Server struct {
	httpServer *http.Server
}

// Dependencies groups the objects needed to build the HTTP server. This keeps
// server construction explicit and avoids package-level globals.
type Dependencies struct {
	Config config.Config
	Logger *slog.Logger
	Router chi.Router
}

// New wraps the router in a configured net/http server with sensible timeouts.
func New(deps Dependencies) *Server {
	return &Server{
		httpServer: &http.Server{
			Addr:         ":" + deps.Config.App.Port,
			Handler:      deps.Router,
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 30 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
	}
}

// NewRouter registers global middleware and base routes. Feature modules should
// attach their own route groups to this router as the project grows.
func NewRouter(cfg config.Config, auditWriter audit.Writer, logger *slog.Logger) chi.Router {
	r := chi.NewRouter()
	r.Use(appmw.Audit(auditWriter, logger))
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)
	r.Use(securityHeaders)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORS.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Replace chi's plain text 404 with a JSON envelope so unrecognised routes
	// return the same error shape as the rest of the API.
	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		response.Error(w, http.StatusNotFound, response.CodeNotFound, "Route not found: "+req.Method+" "+req.URL.Path, nil)
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, req *http.Request) {
		response.Error(w, http.StatusMethodNotAllowed, response.CodeValidationError, "Method not allowed for "+req.URL.Path, nil)
	})

	// Health check is intentionally simple. It is used by humans, Docker, and
	// future deployment platforms to verify the API process is alive.
	r.Get("/api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		response.OK(w, "OK", map[string]string{
			"service": "cvforge-api",
			"version": cfg.App.Version,
		})
	})

	return r
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

// Start begins listening for HTTP requests.
func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully stops the HTTP server.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

package auth

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/cps/cvforge/internal/domain/apperr"
	appmw "github.com/cps/cvforge/internal/middleware"
	"github.com/cps/cvforge/internal/platform/httpx"
	"github.com/cps/cvforge/internal/response"
	"github.com/cps/cvforge/internal/validation"
)

type Handler struct {
	service   Service
	validator *validation.Validator
}

func NewHandler(service Service, validator *validation.Validator) Handler {
	return Handler{service: service, validator: validator}
}

func (h Handler) Routes(accessSecret string) chi.Router {
	r := chi.NewRouter()
	loginLimiter := appmw.NewRateLimiter(5, time.Minute)
	r.Post("/register", h.register)
	r.With(loginLimiter.Middleware).Post("/login", h.login)
	r.Post("/refresh", h.refresh)
	r.With(appmw.Auth(accessSecret)).Get("/me", h.me)
	return r
}

func (h Handler) register(w http.ResponseWriter, r *http.Request) {
	var input RegisterRequest
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	out, err := h.service.Register(r.Context(), input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.Created(w, "Registered successfully", out)
}

func (h Handler) login(w http.ResponseWriter, r *http.Request) {
	var input LoginRequest
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	out, err := h.service.Login(r.Context(), input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "Logged in successfully", out)
}

func (h Handler) refresh(w http.ResponseWriter, r *http.Request) {
	var input RefreshRequest
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	out, err := h.service.Refresh(r.Context(), input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "Token refreshed successfully", out)
}

func (h Handler) me(w http.ResponseWriter, r *http.Request) {
	userID, ok := appmw.UserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, response.CodeUnauthorized, "Authentication required", nil)
		return
	}
	out, err := h.service.Me(r.Context(), userID)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "", out)
}

func (h Handler) decodeAndValidate(w http.ResponseWriter, r *http.Request, dst interface{}) bool {
	if err := httpx.DecodeJSON(r, dst); err != nil {
		response.Error(w, http.StatusBadRequest, response.CodeValidationError, "Invalid request body", nil)
		return false
	}
	if errs := h.validator.Validate(dst); errs != nil {
		response.Error(w, http.StatusBadRequest, response.CodeValidationError, "Validation failed", errs)
		return false
	}
	return true
}

func (h Handler) writeError(w http.ResponseWriter, err error) {
	status, code, message := apperr.ToHTTP(err)
	response.Error(w, status, code, message, nil)
}

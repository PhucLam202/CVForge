package aireview

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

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
	r.Use(appmw.Auth(accessSecret))
	r.Post("/cvs/{id}/ai-review", h.create)
	r.Get("/cvs/{id}/ai-reviews", h.listForCV)
	r.Get("/ai-reviews/{reviewID}", h.get)
	return r
}

func (h Handler) RegisterRoutes(r chi.Router, accessSecret string) {
	r.With(appmw.Auth(accessSecret)).Post("/api/v1/cvs/{id}/ai-review", h.create)
	r.With(appmw.Auth(accessSecret)).Get("/api/v1/cvs/{id}/ai-reviews", h.listForCV)
	r.With(appmw.Auth(accessSecret)).Get("/api/v1/ai-reviews/{reviewID}", h.get)
}

func (h Handler) create(w http.ResponseWriter, r *http.Request) {
	userID, cvID, ok := h.userAndCV(w, r)
	if !ok {
		return
	}
	var input CreateRequest
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	out, err := h.service.Create(r.Context(), userID, cvID, input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "AI review completed", out)
}

func (h Handler) listForCV(w http.ResponseWriter, r *http.Request) {
	userID, cvID, ok := h.userAndCV(w, r)
	if !ok {
		return
	}
	page, limit := httpx.Pagination(r)
	items, err := h.service.ListForCV(r.Context(), userID, cvID, page, limit)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "", items)
}

func (h Handler) get(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	reviewID, err := httpx.UUIDParam(r, "reviewID")
	if err != nil {
		response.Error(w, http.StatusBadRequest, response.CodeValidationError, "Invalid review id", nil)
		return
	}
	out, err := h.service.Get(r.Context(), userID, reviewID)
	if err != nil {
		h.writeError(w, err)
		return
	}
	response.OK(w, "", out)
}

func (h Handler) userID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	userID, ok := appmw.UserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, response.CodeUnauthorized, "Authentication required", nil)
		return uuid.Nil, false
	}
	return userID, true
}

func (h Handler) userAndCV(w http.ResponseWriter, r *http.Request) (uuid.UUID, uuid.UUID, bool) {
	userID, ok := h.userID(w, r)
	if !ok {
		return uuid.Nil, uuid.Nil, false
	}
	cvID, err := httpx.UUIDParam(r, "id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, response.CodeValidationError, "Invalid CV id", nil)
		return uuid.Nil, uuid.Nil, false
	}
	return userID, cvID, true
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

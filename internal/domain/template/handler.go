package template

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/cps/cvforge/internal/domain/apperr"
	"github.com/cps/cvforge/internal/response"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) Handler {
	return Handler{service: service}
}

func (h Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.list)
	return r
}

func (h Handler) list(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.List(r.Context())
	if err != nil {
		status, code, message := apperr.ToHTTP(err)
		response.Error(w, status, code, message, nil)
		return
	}
	response.OK(w, "", items)
}

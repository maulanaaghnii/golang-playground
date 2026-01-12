package http

import (
	"inventory-api/internal/delivery/http/handler"

	"github.com/go-chi/chi/v5"
)

func NewRouter(h *handler.InventoryHandler) *chi.Mux {
	r := chi.NewRouter()

	r.Route("/api/v1/inventory", func(r chi.Router) {
		r.Get("/", h.GetAll)
		r.Get("/{id}", h.GetByID)
		r.Post("/", h.Create)
	})

	return r
}

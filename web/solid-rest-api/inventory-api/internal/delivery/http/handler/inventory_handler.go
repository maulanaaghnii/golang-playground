package handler

import (
	"encoding/json"
	"inventory-api/internal/domain"
	"inventory-api/internal/service"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type InventoryHandler struct {
	service service.InventoryService
}

func NewInventoryHandler(s service.InventoryService) *InventoryHandler {
	return &InventoryHandler{service: s}
}

func (h *InventoryHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	data, err := h.service.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(data)
}

func (h *InventoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	var inv domain.Inventory
	if err := json.NewDecoder(r.Body).Decode(&inv); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	h.service.Create(&inv)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(inv)
}

func (h *InventoryHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	// ambil param ID dari URL
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		http.Error(w, "invalid inventory id", http.StatusBadRequest)
		return
	}

	// panggil service
	inv, err := h.service.GetByID(id)
	if err != nil {
		http.Error(w, "inventory not found", http.StatusNotFound)
		return
	}

	// response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(inv)
}

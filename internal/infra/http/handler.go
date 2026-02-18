package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/limon4ik-black/device-registry-service/internal/domain"
)

type Handler struct {
	deviceRepo domain.DeviceRepository
}

func NewHandler(deviceRepo domain.DeviceRepository) *Handler {
	return &Handler{deviceRepo: deviceRepo}
}

func (h *Handler) GetMessagesByUnitGUID(w http.ResponseWriter, r *http.Request) {
	unitGUID := r.URL.Query().Get("unit_guid")
	if unitGUID == "" {
		http.Error(w, "unit_guid parameter is required", http.StatusBadRequest)
		return
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	messages, total, err := h.deviceRepo.FindByUnitGUID(r.Context(), unitGUID, limit, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"data": messages,
		"pagination": map[string]interface{}{"page": page, "limit": limit, "total": total},
	})
}

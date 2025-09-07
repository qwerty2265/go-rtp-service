package main

import (
	"encoding/json"
	"net/http"
)

type Handler struct {
	service *MultiplierService
}

func NewHandler(service *MultiplierService) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) GetMultiplier(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	multiplier := h.service.GenerateMultiplier()

	response := Response{
		Result: multiplier,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) RegisterRoutes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/get", h.GetMultiplier)
	return mux
}

package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/hoep/privycs/cmd/real-api-gateway/types"
)

type Handler struct {
	Gateway *types.APIGateway
}

func NewHandler(gateway *types.APIGateway) *Handler {
	return &Handler{
		Gateway: gateway,
	}
}

func (h *Handler) HealthHandler(w http.ResponseWriter, r *http.Request) {
	response := map[string]string{
		"status":  "healthy",
		"service": "real-api-gateway",
		"time":    time.Now().Format(time.RFC3339),
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

package handler

import (
	"encoding/json"
	"net/http"

	"orchestrator/internal/domain"
)

type HTTPHandler struct {
	service domain.OrchestratorService
}

func NewHTTPHandler(s domain.OrchestratorService) *HTTPHandler {
	return &HTTPHandler{service: s}
}

func (h *HTTPHandler) HandleIngest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	var payload domain.DatasetPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	err := h.service.ProcessNewDataset(ctx, payload)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"processamento_iniciado"}`))
}

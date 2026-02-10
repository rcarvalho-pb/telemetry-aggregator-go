package ingestion

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/rcarvalho-pb/telemetry-aggregator-go/internal/buffer"
)

type Handler struct {
	bufferMgr *buffer.Manager
}

func NewHandler(mgr *buffer.Manager) *Handler {
	return &Handler{mgr}
}

func (h *Handler) Ingest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Value     float64 `json:"value"`
		Timestamp int64   `json:"timestamp"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("failed to decode ingestion request", "error", err)
		http.Error(w, "Invalid payload", http.StatusBadRequest)
		return
	}

	event := buffer.MetricEvent{
		Value:     req.Value,
		Timestamp: req.Timestamp,
	}

	h.bufferMgr.Add(event)

	w.WriteHeader(http.StatusAccepted)
}

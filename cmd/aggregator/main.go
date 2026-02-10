package main

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rcarvalho-pb/telemetry-aggregator-go/internal/buffer"
	"github.com/rcarvalho-pb/telemetry-aggregator-go/internal/ingestion"
	"github.com/rcarvalho-pb/telemetry-aggregator-go/internal/storage"
)

func main() {
	repo, err := storage.NewFileStorage("./teste.csv")
	if err != nil {
		slog.Info("error opening storage csv file", "error", err)
		return
	}

	mgr := buffer.NewManager(1000, 2*time.Second, repo)
	mgr.Start()

	h := ingestion.NewHandler(mgr)

	mux := http.NewServeMux()
	mux.HandleFunc("/ingest", h.Ingest)
	mux.Handle("/metrics", promhttp.Handler())

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	slog.Info("🚀 Telemetry Aggregator is live on :8080")
	if err := server.ListenAndServe(); err != nil {
		slog.Error("server failed", "error", err)
	}
}

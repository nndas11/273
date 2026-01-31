package server

import (
	"net/http"
	"serviceB/client"
	"serviceB/internal/config"
	"serviceB/internal/handler"
	"serviceB/internal/logging"
	"time"
)

func New(cfg config.Config) *http.Server {
	mux := http.NewServeMux()

	upstream := client.New(cfg.ServiceABaseURL)

	mux.HandleFunc("/api/v1/greeting", handler.Greeting(upstream))
	mux.HandleFunc("/health", handler.Health)

	var h http.Handler = mux
	h = logging.WithRequestID(h)
	h = logging.AccessLog("service-b", h)

	return &http.Server{
		Addr:              cfg.Addr(),
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

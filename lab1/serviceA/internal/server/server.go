package httpserver

import (
	"net/http"
	"serviceA/internal/config"
	"serviceA/internal/handler"
	"serviceA/internal/logging"
	"time"
)

func New(cfg config.Config) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/greeting", handler.Greeting)
	mux.HandleFunc("/health", handler.Health)

	var h http.Handler = mux
	h = logging.WithRequestID(h)
	h = logging.AccessLog("service-a", h)

	return &http.Server{
		Addr:              cfg.Addr(),
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"serviceB/internal/config"
	httpserver "serviceB/internal/server"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load()
	srv := httpserver.New(cfg)

	go func() {
		log.Printf("service-b listening on %s (depends on %s)", cfg.BaseURL(), cfg.ServiceABaseURL)
		if err := srv.ListenAndServe(); err != nil && err.Error() != "http: Server closed" {
			log.Fatalf("service-b failed: %v", err)
		}
	}()

	waitForShutdown(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
		log.Printf("service-b shutdown complete")
	})
}

func waitForShutdown(onShutdown func()) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch
	onShutdown()
}

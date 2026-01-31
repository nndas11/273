package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"serviceA/internal/config"
	httpserver "serviceA/internal/server"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load()
	srv := httpserver.New(cfg)

	// Start server
	go func() {
		log.Printf("service-a listening on %s", cfg.BaseURL())
		if err := srv.ListenAndServe(); err != nil && err.Error() != "http: Server closed" {
			log.Fatalf("service-a failed: %v", err)
		}
	}()

	// Graceful shutdown
	waitForShutdown(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
		log.Printf("service-a shutdown complete")
	})
}

func waitForShutdown(onShutdown func()) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch
	onShutdown()
}

package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"com.bhukkad/gateway/internal/config"
	"com.bhukkad/gateway/internal/router"
)

func main() {
	cfg, err := config.Load(os.Getenv("GATEWAY_CONFIG_FILE"))
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	r := router.NewRouter(cfg)
	app := r.App()

	// Start server
	port := cfg.Port
	go func() {
		log.Printf("Gateway service starting on port %s", port)
		if err := app.Listen(":" + port); err != nil {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down gateway service...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Fatalf("server shutdown failed: %v", err)
	}
	log.Println("Gateway service stopped")
}

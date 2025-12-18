package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/tbk-ekaitz/tbk-llm-gw/internal/api"
	"github.com/tbk-ekaitz/tbk-llm-gw/internal/config"
	"github.com/tbk-ekaitz/tbk-llm-gw/internal/gateway"
	"github.com/tbk-ekaitz/tbk-llm-gw/internal/storage"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Validate required config
	if cfg.OpenRouterAPIKey == "" {
		log.Println("WARNING: OPENROUTER_API_KEY not set. LLM requests will fail.")
	}

	// Initialize storage
	store, err := storage.New(cfg.DataDir)
	if err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}

	// Initialize OpenRouter client
	openRouter := gateway.NewOpenRouterClient(cfg)

	// Setup router
	router := api.SetupRouter(cfg, store, openRouter)

	// Handle graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		fmt.Println("\nShutting down server...")
		os.Exit(0)
	}()

	// Start server
	addr := ":" + cfg.Port
	log.Printf("Starting TBK LLM Gateway on %s", addr)
	log.Printf("Allowed network: %s", cfg.AllowedNetwork)
	log.Printf("Data directory: %s", cfg.DataDir)

	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

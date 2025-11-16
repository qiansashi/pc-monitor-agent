package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"pc-monitor-agent/internal/api"
	"pc-monitor-agent/internal/collector"
	"pc-monitor-agent/internal/config"
	"pc-monitor-agent/internal/logger"
)

var (
	configFile = flag.String("config", "config.yaml", "Configuration file path")
	version    = flag.Bool("version", false, "Show version information")
)

const Version = "1.0.0"

func main() {
	flag.Parse()

	if *version {
		fmt.Printf("PC Monitor Agent v%s\n", Version)
		os.Exit(0)
	}

	// Initialize logger
	log := logger.New()
	log.Info("Starting PC Monitor Agent", "version", Version)

	// Load configuration
	cfg, err := config.Load(*configFile)
	if err != nil {
		log.Error("Failed to load configuration", "error", err)
		os.Exit(1)
	}

	// Initialize hardware collector
	collectorManager := collector.NewManager(cfg, log)
	if err := collectorManager.Start(); err != nil {
		log.Error("Failed to start collector", "error", err)
		os.Exit(1)
	}

	// Initialize API server
	server := api.NewServer(cfg, collectorManager, log)

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Start API server in background
	go func() {
		if err := server.Start(); err != nil {
			log.Error("Server error", "error", err)
			cancel()
		}
	}()

	log.Info("PC Monitor Agent started successfully")

	// Wait for shutdown signal
	select {
	case <-sigChan:
		log.Info("Received shutdown signal")
	case <-ctx.Done():
		log.Info("Context cancelled")
	}

	// Graceful shutdown
	log.Info("Shutting down...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("Server shutdown error", "error", err)
	}

	if err := collectorManager.Stop(); err != nil {
		log.Error("Collector shutdown error", "error", err)
	}

	log.Info("PC Monitor Agent stopped")
}
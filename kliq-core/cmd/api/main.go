package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kliqfi/kliq-core/internal/config"
	"github.com/kliqfi/kliq-core/internal/httpserver"
	"github.com/kliqfi/kliq-core/internal/log"
)

func main() {
	// Load configuration (env, files, etc.)
	cfg := config.Load()

	// Initialize global structured logger
	logger := log.NewLogger(cfg.Env)

	// Initialize all services (each service manages its own DB connection)
	services, err := httpserver.InitializeServices(logger)
	if err != nil {
		logger.WithError(err).Fatal("failed to initialize services")
	}
	defer services.Close() // Ensure DB connections are closed on exit

	// Create Gin engine with shared middleware
	engine := gin.New()
	httpserver.RegisterMiddlewares(engine, logger, cfg.HTTP)

	// Register all HTTP routes for services
	httpserver.RegisterRoutes(engine, services)

	srv := &http.Server{
		Addr:         cfg.HTTP.Address,
		Handler:      engine,
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
		IdleTimeout:  cfg.HTTP.IdleTimeout,
	}

	// Graceful shutdown
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.WithError(err).Fatal("http server failed")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.WithError(err).Error("server forced to shutdown")
	}

	// Close all service DB connections
	services.Close()

	logger.Info("server exited")
}



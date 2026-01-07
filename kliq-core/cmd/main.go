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
	"github.com/sirupsen/logrus"
)

func main() {
	// Load configuration (env, files, etc.)
	cfg := config.Load()

	// Initialize global structured logger
	log.InitializeLogger()

	// Initialize all services (each service manages its own DB connection)
	services, err := httpserver.InitializeServices(logrus.New())
	if err != nil {
		logrus.WithError(err).Fatal("failed to initialize services")
	}
	defer services.Close() // Ensure DB connections are closed on exit

	// Create Gin engine with shared middleware
	ginHandler := gin.New()
	httpserver.RegisterMiddlewares(ginHandler, logrus.New(), cfg.HTTP)

	// Register all HTTP routes for services
	httpserver.RegisterRoutes(ginHandler, services)

	srv := &http.Server{
		Addr:         cfg.HTTP.Address,
		Handler:      ginHandler,
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
		IdleTimeout:  cfg.HTTP.IdleTimeout,
	}

	// Graceful shutdown
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.WithError(err).Fatal("http server failed")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logrus.WithError(err).Error("server forced to shutdown")
	}

	// Close all service DB connections
	services.Close()

	logrus.Info("server exited")
}



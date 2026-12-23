package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/example/weatherdash/internal/config"
	"github.com/example/weatherdash/internal/handler"
	"github.com/example/weatherdash/internal/logger"
	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

func main() {
	// Initialize logger
	logger.Init()
	log := logger.Get()

	// Load configuration (env + yaml)
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	// Build dependencies
	weatherClient := handler.NewWeatherClient(cfg)
	weatherSvc := handler.NewWeatherService(weatherClient, cfg)
	h := handler.NewHandler(weatherSvc)

	// Router setup
	r := mux.NewRouter()
	r.HandleFunc("/health", healthHandler).Methods(http.MethodGet)
	r.HandleFunc("/weather", h.GetWeather).Methods(http.MethodGet)

	srv := &http.Server{
		Handler:      r,
		Addr:         ":" + cfg.Server.Port,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		log.Infof("starting server on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen error: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	log.Info("shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}
	log.Info("server exiting")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}
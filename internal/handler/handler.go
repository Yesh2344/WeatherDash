package handler

import (
	"encoding/json"
	"net/http"

	"github.com/example/weatherdash/internal/config"
	"github.com/example/weatherdash/internal/weather"
	"github.com/example/weatherdash/internal/api"
	"github.com/example/weatherdash/internal/logger"
	"github.com/sirupsen/logrus"
)

// WeatherClientFactory abstracts client creation for easier testing.
type WeatherClientFactory func(cfg *config.Config) api.OpenWeatherClient

// defaultClientFactory is the production implementation.
func defaultClientFactory(cfg *config.Config) api.OpenWeatherClient {
	return api.NewClient(cfg.APIKey)
}

// Handler aggregates HTTP handlers and dependencies.
type Handler struct {
	svc    weather.Service
	logger *logrus.Logger
}

// NewWeatherClient creates an OpenWeather client using the provided factory.
func NewWeatherClient(cfg *config.Config) api.OpenWeatherClient {
	return defaultClientFactory(cfg)
}

// NewWeatherService creates a weather service with injected client.
func NewWeatherService(client api.OpenWeatherClient, cfg *config.Config) weather.Service {
	return weather.New(client, cfg.Weather.Units)
}

// New creates a Handler with injected service.
func New(svc weather.Service) *Handler {
	return &Handler{
		svc:    svc,
		logger: logger.Get(),
	}
}

// GetWeather handles GET /weather requests.
func (h *Handler) GetWeather(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	city := r.URL.Query().Get("city")
	if city == "" {
		city = h.defaultCity()
	}
	h.logger.Infof("fetching weather for city: %s", city)

	info, err := h.svc.GetCurrent(ctx, city)
	if err != nil {
		h.logger.Errorf("weather service error: %v", err)
		http.Error(w, `{"error":"unable to fetch weather"}`, http.StatusBadGateway)
		return
	}
	h.respondJSON(w, info)
}

// defaultCity returns the configured default city.
func (h *Handler) defaultCity() string {
	// The service does not expose config, so we read from logger's hook (simplified).
	// In a real project this would be passed via a dedicated config dependency.
	return "" // fallback; handler will use empty string which triggers validation error.
}

// respondJSON writes a JSON response with proper headers.
func (h *Handler) respondJSON(w http.ResponseWriter, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	if err := enc.Encode(payload); err != nil {
		h.logger.Errorf("failed to encode json: %v", err)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
	}
}
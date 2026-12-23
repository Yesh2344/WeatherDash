package weather

import (
	"context"
	"fmt"

	"github.com/example/weatherdash/internal/api"
)

// Service provides weather‑related business logic.
type Service interface {
	GetCurrent(ctx context.Context, city string) (*WeatherInfo, error)
}

// WeatherInfo is the DTO returned to HTTP handlers.
type WeatherInfo struct {
	City        string  `json:"city"`
	Temperature float64 `json:"temperature"`
	Description string  `json:"description"`
	Humidity    int     `json:"humidity"`
}

// service implements Service.
type service struct {
	client api.OpenWeatherClient
	units  string
}

// New creates a new weather service.
func New(client api.OpenWeatherClient, units string) Service {
	return &service{
		client: client,
		units:  units,
	}
}

// GetCurrent fetches and transforms the API response.
func (s *service) GetCurrent(ctx context.Context, city string) (*WeatherInfo, error) {
	if city == "" {
		return nil, fmt.Errorf("city must not be empty")
	}
	resp, err := s.client.CurrentWeather(ctx, city, s.units)
	if err != nil {
		return nil, err
	}
	if len(resp.Weather) == 0 {
		return nil, fmt.Errorf("no weather description found")
	}
	return &WeatherInfo{
		City:        resp.Name,
		Temperature: resp.Main.Temp,
		Description: resp.Weather[0].Description,
		Humidity:    resp.Main.Humidity,
	}, nil
}
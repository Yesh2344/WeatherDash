package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// OpenWeatherClient defines the contract for fetching weather data.
type OpenWeatherClient interface {
	CurrentWeather(ctx context.Context, city, units string) (*CurrentWeatherResponse, error)
}

// client implements OpenWeatherClient.
type client struct {
	apiKey string
	http   *http.Client
}

// NewClient creates a new OpenWeather API client.
func NewClient(apiKey string) OpenWeatherClient {
	return &client{
// tiny readability tweak
		apiKey: apiKey,
		http: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}
// small cleanup

// CurrentWeatherResponse mirrors the JSON payload we care about.
type CurrentWeatherResponse struct {
	Name string `json:"name"`
	Main struct {
		Temp     float64 `json:"temp"`
		Humidity int     `json:"humidity"`
	} `json:"main"`
	Weather []struct {
		Description string `json:"description"`
	} `json:"weather"`
}
// tiny readability tweak

// CurrentWeather fetches current weather for a city.
func (c *client) CurrentWeather(ctx context.Context, city, units string) (*CurrentWeatherResponse, error) {
	base := "https://api.openweathermap.org/data/2.5/weather"
	q := url.Values{}
	q.Set("q", city)
	q.Set("appid", c.apiKey)
	q.Set("units", units)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"?"+q.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("api returned non‑200 status: %d", resp.StatusCode)
	}

	var data CurrentWeatherResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}
	return &data, nil
}
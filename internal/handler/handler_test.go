package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/example/weatherdash/internal/weather"
	"github.com/stretchr/testify/assert"
)

// mockService implements weather.Service for testing.
type mockService struct {
	resp *weather.WeatherInfo
	err  error
}

func (m *mockService) GetCurrent(_ context.Context, _ string) (*weather.WeatherInfo, error) {
	return m.resp, m.err
}

func TestGetWeather_Success(t *testing.T) {
	mock := &mockService{
		resp: &weather.WeatherInfo{
			City:        "TestCity",
			Temperature: 20.5,
			Description: "clear sky",
			Humidity:    40,
		},
	}
	h := New(mock)

	req := httptest.NewRequest(http.MethodGet, "/weather?city=TestCity", nil)
	rr := httptest.NewRecorder()

	h.GetWeather(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Contains(t, rr.Body.String(), `"city":"TestCity"`)
	assert.Contains(t, rr.Body.String(), `"temperature":20.5`)
}

func TestGetWeather_ServiceError(t *testing.T) {
	mock := &mockService{
		err: fmt.Errorf("service failure"),
	}
	h := New(mock)

	req := httptest.NewRequest(http.MethodGet, "/weather?city=Nowhere", nil)
	rr := httptest.NewRecorder()

	h.GetWeather(rr, req)

	assert.Equal(t, http.StatusBadGateway, rr.Code)
	assert.True(t, strings.Contains(rr.Body.String(), `"error"`))
}
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const weatherURL = "https://api.open-meteo.com/v1/forecast"

type WeatherResponse struct {
	Latitude  float64        `json:"latitude"`
	Longitude float64        `json:"longitude"`
	Timezone  string         `json:"timezone"`
	Current   CurrentWeather `json:"current"`
}

type CurrentWeather struct {
	Time             string  `json:"time"`
	Temperature      float64 `json:"temperature_2m"`
	RelativeHumidity int     `json:"relative_humidity_2m"`
	WindSpeed        float64 `json:"wind_speed_10m"`
}

type WeatherClient struct {
	httpClient *http.Client
}

func NewWeatherClient() *WeatherClient {
	return &WeatherClient{
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func (c *WeatherClient) GetCurrentWeather(
	ctx context.Context,
	latitude float64,
	longitude float64,
) (*WeatherResponse, error) {

	// Build query parameters
	query := url.Values{}
	query.Set("latitude", strconv.FormatFloat(latitude, 'f', -1, 64))
	query.Set("longitude", strconv.FormatFloat(longitude, 'f', -1, 64))
	query.Set("current", "temperature_2m,relative_humidity_2m,wind_speed_10m")
	query.Set("timezone", "auto")

	if latitude < -90 || latitude > 90 {
		return nil, fmt.Errorf("invalid latitude: must be between -90 and 90")
	}

	if longitude < -180 || longitude > 180 {
		return nil, fmt.Errorf("invalid longitude: must be between -180 and 180")
	}

	// Build API URL
	apiURL := weatherURL + "?" + query.Encode()

	// Create HTTP request
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		apiURL,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create weather request: %w", err)
	}

	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send weather request: %w", err)
	}
	defer resp.Body.Close()

	// Check HTTP status
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf(
			"weather API returned status %d: %s",
			resp.StatusCode,
			resp.Status,
		)
	}
	// Decode JSON response
	var weather WeatherResponse

	if err := json.NewDecoder(resp.Body).Decode(&weather); err != nil {
		return nil, fmt.Errorf("decode weather response: %w", err)
	}

	return &weather, nil
}

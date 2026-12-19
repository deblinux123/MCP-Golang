package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const weatherURL = "https://api.open-meteo.com/v1/forecast?latitude=35.6892&longitude=51.3890&current=temperature_2m,relative_humidity_2m,wind_speed_10m&timezone=Asia%2FTehran"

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

func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)

	defer cancel()

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		weatherURL,
		nil,
	)

	if err != nil {
		fmt.Println("Request creation error:", err)
		return
	}

	client := &http.Client{
		Timeout: 15 * time.Second,
	}

	resp, err := client.Do(req)

	if err != nil {
		fmt.Println("HTTP request error:", err)
		return
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Api returned status: %s", resp.Status)
		return
	}

	var weather WeatherResponse

	if err := json.NewDecoder(resp.Body).Decode(&weather); err != nil {
		fmt.Println("JSON decoding error:", err)
		return
	}

	fmt.Println("Weather Information")
	fmt.Println("=======================")

	fmt.Println("Location:", weather.Timezone)
	fmt.Println("Time:", weather.Current.Time)
	fmt.Printf("Temperature: %.1f°C\n", weather.Current.Temperature)
	fmt.Printf("Humidity: %d%%\n", weather.Current.RelativeHumidity)
	fmt.Printf("Wind Speed: %.1f km/h\n", weather.Current.WindSpeed)
}

package main

import (
	"context"
	"fmt"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type GetWeatherInput struct {
	Latitude  float64 `json:"latitude" jsonschema:"Latitude of the location, between -90 and 90"`
	Longitude float64 `json:"longitude" jsonschema:"Longitude of the location, between -180 and 180"`
}

func getCurrentWeather(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input GetWeatherInput,
) (*mcp.CallToolResult, any, error) {
	client := NewWeatherClient()

	weather, err := client.GetCurrentWeather(ctx, input.Latitude, input.Longitude)

	if err != nil {
		return nil, nil, fmt.Errorf("get current weather: %w", err)
	}

	result := fmt.Sprintf(
		"Weather in %s\nTime: %s\nTemperature: %.1f°C\nHumidity: %d%%\nWind Speed: %.1f km/h",
		weather.Timezone,
		weather.Current.Time,
		weather.Current.Temperature,
		weather.Current.RelativeHumidity,
		weather.Current.WindSpeed,
	)

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: result,
			},
		},
	}, nil, nil
}

func main() {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "weather-mcp",
		Version: "1.0.0",
	}, nil)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "get_current_weather",
			Description: "Get current weather for a location using latitude and longitude.",
		}, getCurrentWeather,
	)

	log.Println("Weather MCP Server started.")

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Println("MCP Server Error:", err)
	}
}

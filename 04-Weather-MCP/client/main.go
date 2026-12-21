package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)

	defer cancel()

	client := mcp.NewClient(&mcp.Implementation{
		Name:    "Weather-MCP-Client",
		Version: "1.0.0",
	}, nil)

	cmd := exec.Command("go", "run", "../server")

	cmd.Env = os.Environ()

	transport := &mcp.CommandTransport{
		Command: cmd,
	}

	session, err := client.Connect(ctx, transport, nil)

	if err != nil {
		log.Fatal("MCP connection error: ", err)
	}

	defer session.Close()

	fmt.Println("Connected to Weather MCP Server...")

	tools, err := session.ListTools(ctx, nil)

	if err != nil {
		log.Fatal("List Tools error:", err)
	}

	fmt.Println("\nAvailable MCP Tools:")

	for _, tool := range tools.Tools {
		fmt.Println("-", tool.Name)
	}

	fmt.Println("\nCalling get_current_weather:")
	time.Sleep(2 * time.Second)

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "get_current_weather",
		Arguments: map[string]any{
			"latitude":  35.6892,
			"longitude": 51.3890,
		},
	})

	if err != nil {
		log.Fatal("Tool Call error:", err)
	}

	if result.IsError {
		log.Fatal("Weather tool returned an error")
	}

	for _, content := range result.Content {
		if textContent, ok := content.(*mcp.TextContent); ok {
			fmt.Println(textContent.Text)
		}
	}
}

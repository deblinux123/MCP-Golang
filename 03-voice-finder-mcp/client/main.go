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
		60*time.Second,
	)

	defer cancel()

	client := mcp.NewClient(&mcp.Implementation{
		Name:    "Voicefinder-Client",
		Version: "1.0.0",
	}, nil)

	cmd := exec.Command(
		"go",
		"run",
		"../server/main.go",
	)

	cmd.Env = os.Environ()

	transport := &mcp.CommandTransport{
		Command: cmd,
	}

	session, err := client.Connect(ctx, transport, nil)

	if err != nil {
		log.Fatal(err)
	}

	defer session.Close()

	fmt.Println("Connected to Voicefinder MCP Server!")

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "list_voices",
		Arguments: map[string]any{
			"language": "fa",
			"gender":   "",
			"limit":    10,
		},
	})

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nVoicefinder results:")

	fmt.Println("IsError: ", result.IsError)

	for _, content := range result.Content {
		fmt.Printf("%+v\n", content)
	}

	fmt.Printf("StructuredContent: %+v\n", result.StructuredContent)

	voiceResult, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "get_voice",
		Arguments: map[string]any{
			"voice_id": "7c29c11d-c07e-445f-97c1-05e133c11379",
		},
	})

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nVoicefinder results voiceID:")
	for _, content := range voiceResult.Content {
		if textResult, ok := content.(*mcp.TextContent); ok {
			fmt.Println(textResult.Text)
		}
	}
}

package main

import (
	"context"
	"fmt"
	"log"
	"os/exec"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	ctx := context.Background()

	client := mcp.NewClient(&mcp.Implementation{
		Name:    "system-info-test-client",
		Version: "1.0.0",
	}, nil)

	cmd := exec.Command(
		"go",
		"run",
		"./01-system-info/cmd/server",
	)

	transport := &mcp.CommandTransport{
		Command: cmd,
	}

	session, err := client.Connect(ctx, transport, nil)

	if err != nil {
		log.Fatalf("connection failed: %v", err)
	}

	defer session.Close()

	fmt.Println("Connected to MCP Server.")

	result, err := session.ListTools(ctx, nil)

	if err != nil {
		log.Fatalf("ListTools failed: %v", err)
	}

	fmt.Println("\nAvailable tools:")
	for _, tool := range result.Tools {
		fmt.Printf("- %s: %s\n", tool.Name, tool.Description)
	}

	callResult, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "get_system_info",
		Arguments: map[string]any{},
	})

	if err != nil {
		log.Fatalf("CallTool failed: %v", err)
	}

	timeZone, err := session.CallTool(
		ctx,
		&mcp.CallToolParams{
			Name:      "get_current_time",
			Arguments: map[string]any{},
		})

	if err != nil {
		log.Fatalf("get_current time failed: %v", err)
	}

	fmt.Println("\nTool result:")

	for _, content := range callResult.Content {
		if textContent, ok := content.(*mcp.TextContent); ok {
			fmt.Println(textContent.Text)
		}
	}

	fmt.Println("\nCurrent time:")
	for _, content := range timeZone.Content {
		if textContent, ok := content.(*mcp.TextContent); ok {
			fmt.Println(textContent.Text)
		}

	}

	if timeZone.StructuredContent != nil {
		fmt.Printf("Structured result: %+v\n", timeZone.StructuredContent)
	}
}

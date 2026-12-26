package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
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
		Name:    "Openalex-MCP-Client",
		Version: "1.0.0",
	}, nil)

	cmd := exec.Command(
		"go",
		"run",
		"./06-OpenAlex-MCP/cmd/server",
	)

	transport := &mcp.CommandTransport{
		Command: cmd,
	}
	session, err := client.Connect(ctx, transport, nil)

	if err != nil {
		log.Fatalf("MCP connection failed: %v", err)
	}

	defer session.Close()

	fmt.Println("Connected to OpenAlex MCP Server")

	tools, err := session.ListTools(ctx, nil)

	if err != nil {
		log.Fatalf("ListTools failed: %v", err)
	}

	fmt.Println("\nAvailable MCP Tools:")

	for _, tool := range tools.Tools {
		log.Printf("- %s: %s\n", tool.Name, tool.Description)
	}

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "search_works",
		Arguments: map[string]any{
			"query":    "artificial intelligence in education",
			"per_page": 3,
		},
	})

	if err != nil {
		log.Fatalf("Tool call failed: %v", err)
	}

	if result.IsError {
		log.Fatal("OpenAlex search tool returned an error")
	}

	output, err := json.MarshalIndent(result, "", " ")

	if err != nil {
		log.Fatalf("JSON encoding failed: %v", err)
	}

	fmt.Println("\nSearch Results:")
	fmt.Println(string(output))

	fmt.Println("=============================================")
	fmt.Println("\nGetting paper details...")
	fmt.Println("=============================================")

	workResult, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "get_work",
		Arguments: map[string]any{
			"work_id": "W4327518725",
		},
	})

	if err != nil {
		log.Fatalf("Get work failed: %v", err)
	}

	if workResult.IsError {
		log.Fatal("Get work tool returned an error")
	}

	workOutput, err := json.MarshalIndent(workResult, "", " ")

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(workOutput))

	fmt.Println("\n=============================================")
	fmt.Println("Getting citing works...")
	fmt.Println("=============================================")

	citingResult, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "get_citing_works",
		Arguments: map[string]any{
			"work_id":  "W4327518725",
			"per_page": 3,
		},
	})

	if err != nil {
		log.Fatalf("Get citing works failed: %v", err)
	}

	if citingResult.IsError {
		log.Fatal("Get citing works tool returned an error")
	}

	citingOutput, err := json.MarshalIndent(citingResult, "", "  ")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(citingOutput))
}

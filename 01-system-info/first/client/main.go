package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	ctx := context.Background()

	// Locate the MCP server executable.
	serverPath, err := filepath.Abs("../server/system-info-server")
	if err != nil {
		log.Fatal(err)
	}

	if _, err := os.Stat(serverPath); err != nil {
		log.Fatalf("MCP server executable not found: %v", err)
	}

	// Create MCP Client.
	client := mcp.NewClient(
		&mcp.Implementation{
			Name:    "system-info-client",
			Version: "1.0.0",
		},
		nil,
	)

	// Start the MCP Server as a subprocess.
	cmd := exec.Command(serverPath)

	transport := &mcp.CommandTransport{
		Command: cmd,
	}

	// Connect to the MCP Server.
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		log.Fatalf("Connection failed: %v", err)
	}
	defer session.Close()

	fmt.Println("Connected to MCP Server!")
	fmt.Println()

	// Discover available tools.
	for tool, err := range session.Tools(ctx, nil) {
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("Name: %s\n", tool.Name)
		fmt.Printf("Description: %s\n", tool.Description)
		fmt.Println()
	}
}

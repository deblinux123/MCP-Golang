package main

import (
	"context"
	"log"

	"github.com/deblinux123/MCP-Golang/06-OpenAlex-MCP/internal/mcp"
)

func main() {
	server := mcp.NewServer()

	log.Println("Starting OpenAlex MCP Server...")
	ctx := context.Background()

	if err := server.Run(ctx); err != nil {
		log.Fatalf("MCP Server error: %v", err)
	}
}

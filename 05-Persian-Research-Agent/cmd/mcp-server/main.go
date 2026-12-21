package main

import (
	"log"

	"github.com/deblinux123/MCP-Golang/05-Persian-Research-Agent/internal/mcp"
)

func main() {
	server := mcp.NewServer()

	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}

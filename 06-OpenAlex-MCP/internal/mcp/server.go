package mcp

import (
	"context"

	"github.com/deblinux123/MCP-Golang/06-OpenAlex-MCP/internal/openalex"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Server struct {
	server *mcp.Server
	client *openalex.Client
}

func NewServer() *Server {
	client := openalex.NewClient()

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "OpenAlex-MCP",
		Version: "1.0.0",
	}, nil)

	s := &Server{
		server: server,
		client: client,
	}

	s.RegisterTools()

	return s
}

func (s *Server) Run(ctx context.Context) error {
	return s.server.Run(ctx, &mcp.StdioTransport{})
}

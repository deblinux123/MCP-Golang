package mcp

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Server struct {
	server *mcp.Server
}

func NewServer() *Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "persian-research-agent",
		Version: "1.0.0",
	}, nil)

	s := &Server{
		server: server,
	}

	s.RegisterTools()
	s.RegisterListDocumentsTool()
	return s
}

func (s *Server) Run() error {
	if err := s.server.Run(
		context.Background(),
		&mcp.StdioTransport{},
	); err != nil {
		return fmt.Errorf("Run MCP Server: %w", err)
	}

	return nil
}

package mcp

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Client struct {
	client  *mcp.Client
	session *mcp.ClientSession
}

func NewClient(
	ctx context.Context,
) (*Client, error) {
	client := mcp.NewClient(
		&mcp.Implementation{
			Name:    "persian-research-agent-client",
			Version: "1.0.0",
		}, nil,
	)

	cmd := exec.Command(
		"go",
		"run",
		"./05-Persian-Research-Agent/cmd/mcp-server",
	)
	cmd.Dir = "/home/toor/Desktop/all/Mcp-Golang"

	transport := &mcp.CommandTransport{
		Command: cmd,
	}

	session, err := client.Connect(ctx, transport, nil)

	if err != nil {
		return nil, fmt.Errorf("connect to MCP Server: %w", err)
	}

	return &Client{
		client:  client,
		session: session,
	}, nil
}

func (c *Client) ListTools(
	ctx context.Context,
) ([]*mcp.Tool, error) {
	result, err := c.session.ListTools(ctx, &mcp.ListToolsParams{})

	if err != nil {
		return nil, fmt.Errorf("List MCP tools: %w", err)
	}

	return result.Tools, nil
}

func (c *Client) SaveMarkdown(
	ctx context.Context,
	filename string,
	content string,
) error {
	result, err := c.session.CallTool(
		ctx,
		&mcp.CallToolParams{
			Name: "save_markdown",
			Arguments: map[string]any{
				"filename": filename,
				"content":  content,
			},
		},
	)

	if err != nil {
		return fmt.Errorf("call save_markdown tool: %w", err)
	}

	if result.IsError {
		return fmt.Errorf("save_markdown tool returned an error")
	}

	return nil
}

func (c *Client) Close() error {
	if c.session == nil {
		return nil
	}

	return c.session.Close()
}

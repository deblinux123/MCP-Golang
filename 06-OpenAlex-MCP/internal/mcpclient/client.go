package mcpclient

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

func NewClient() *Client {
	client := mcp.NewClient(
		&mcp.Implementation{
			Name:    "OpenAlex-MCP-Client",
			Version: "1.0.0",
		},
		nil)
	return &Client{
		client: client,
	}
}

func (c *Client) Connect(ctx context.Context) error {
	cmd := exec.Command(
		"go",
		"run",
		"./06-OpenAlex-MCP/cmd/server",
	)

	transport := &mcp.CommandTransport{
		Command: cmd,
	}

	session, err := c.client.Connect(ctx, transport, nil)

	if err != nil {
		return fmt.Errorf("connect to OpenAlex MCP server: %w", err)
	}

	c.session = session

	return nil
}

func (c *Client) ListTools(
	ctx context.Context,
) ([]*mcp.Tool, error) {
	if c.session == nil {
		return nil, fmt.Errorf("MCP client is not connected")
	}

	result, err := c.session.ListTools(ctx, nil)

	if err != nil {
		return nil, fmt.Errorf("list MCP tools: %w", err)
	}

	return result.Tools, nil
}

func (c *Client) CallTool(
	ctx context.Context,
	name string,
	arguments map[string]any,
) (*mcp.CallToolResult, error) {
	if c.session == nil {
		return nil, fmt.Errorf("MCP client is not connected")
	}

	result, err := c.session.CallTool(
		ctx,
		&mcp.CallToolParams{
			Name:      name,
			Arguments: arguments,
		},
	)

	if err != nil {
		return nil, fmt.Errorf("call MCP tool %s: %w", name, err)
	}

	return result, nil
}

func (c *Client) Close() error {
	if c.session == nil {
		return nil
	}

	err := c.session.Close()
	c.session = nil

	return err
}

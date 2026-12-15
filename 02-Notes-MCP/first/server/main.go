package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type CreateNoteInput struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

func createNote(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input CreateNoteInput,
) (*mcp.CallToolResult, map[string]string, error) {
	if input.Title == "" {
		return nil, nil, fmt.Errorf("title cannot be empty")
	}

	if input.Content == "" {
		return nil, nil, fmt.Errorf("content cannot be empty")
	}

	content := fmt.Sprintf("# %s\n\n%s\n", input.Title, input.Content)

	filename := "notes/" + input.Title + ".md"

	if err := os.WriteFile(filename, []byte(content), 0644); err != nil {
		return nil, nil, fmt.Errorf("failed to create note: %w", err)
	}

	return nil, map[string]string{
		"status":   "success",
		"filename": filename,
		"message":  "Note created successfully.",
	}, nil
}

func main() {
	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "Note-MCP",
			Version: "1.0.0",
		}, nil,
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "create_note",
			Description: "Create a new Markdown note.",
		}, createNote,
	)

	transport := &mcp.StdioTransport{}

	if err := server.Run(context.Background(), transport); err != nil {
		log.Fatal(err)
	}
}

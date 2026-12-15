package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type CreateNoteInput struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

type ListNote struct {
	Notes []string `json:"notes"`
	Count int      `json:"count"`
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

func listNotes(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input struct{},
) (*mcp.CallToolResult, ListNote, error) {
	entries, err := os.ReadDir("notes")

	if err != nil {
		return nil, ListNote{}, fmt.Errorf("failed to read notes directory: %w")
	}

	var notes []string

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		if filepath.Ext(entry.Name()) != ".md" {
			continue
		}

		notes = append(notes, entry.Name())
	}

	output := ListNote{
		Notes: notes,
		Count: len(notes),
	}

	return nil, output, nil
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

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "list_notes",
			Description: "List all Markdon notes.",
		}, listNotes,
	)

	transport := &mcp.StdioTransport{}

	if err := server.Run(context.Background(), transport); err != nil {
		log.Fatal(err)
	}
}

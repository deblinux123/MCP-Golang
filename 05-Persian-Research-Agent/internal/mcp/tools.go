package mcp

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type SaveMarkdownInput struct {
	Filename string `json:"filename" jsonschema:"Markdown filename"`
	Content  string `json:"content" jsonschema:"Markdown document content"`
}

type SaveMarkdonwOutput struct {
	Filename string `json:"filename"`
	Path     string `json:"path"`
	Size     int    `json:"size"`
}

type ListDocumentsOutput struct {
	Documents []string `json:"documents"`
	Count     int      `json:"count"`
}

func (s *Server) RegisterListDocumentsTool() {
	mcp.AddTool(
		s.server,
		&mcp.Tool{
			Name:        "list_documents",
			Description: "List all Markdown research papers saved in the documents directory.",
		},
		func(
			ctx context.Context,
			req *mcp.CallToolRequest,
			input struct{},
		) (*mcp.CallToolResult, ListDocumentsOutput, error) {
			documentsDir := filepath.Join(
				"05-Persian-Research-Agent",
				"documents",
			)

			entries, err := os.ReadDir(documentsDir)
			if err != nil && !os.IsNotExist(err) {
				return nil, ListDocumentsOutput{}, fmt.Errorf(
					"read documents directory: %w",
					err,
				)
			}

			documents := make([]string, 0)

			for _, entry := range entries {
				if entry.IsDir() {
					continue
				}

				if strings.HasSuffix(
					strings.ToLower(entry.Name()),
					".md",
				) {
					documents = append(documents, entry.Name())
				}
			}

			output := ListDocumentsOutput{
				Documents: documents,
				Count:     len(documents),
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{
						Text: fmt.Sprintf(
							"Found %d Markdown documents.",
							output.Count,
						),
					},
				},
			}, output, nil
		},
	)
}

func (s *Server) RegisterTools() {
	mcp.AddTool(
		s.server,
		&mcp.Tool{
			Name:        "save_markdown",
			Description: "Save a Persian research paper as a Markdown file in the documents directory.",
		},
		func(
			ctx context.Context,
			req *mcp.CallToolRequest,
			input SaveMarkdownInput,
		) (*mcp.CallToolResult, SaveMarkdonwOutput, error) {
			filename := filepath.Base(strings.TrimSpace(input.Filename))

			if filename == "" || filename == "." {
				return nil, SaveMarkdonwOutput{}, fmt.Errorf("filename cannot be empty")
			}

			if !strings.HasSuffix(strings.ToLower(filename), ".md") {
				filename += ".md"
			}

			if strings.TrimSpace(input.Content) == "" {
				return nil, SaveMarkdonwOutput{}, fmt.Errorf("content cannot be empty")
			}

			documentsDir := filepath.Join("05-Persian-Research-Agent", "documents")

			if err := os.MkdirAll(documentsDir, 0755); err != nil {
				return nil, SaveMarkdonwOutput{}, fmt.Errorf("create documents directory: %w", err)
			}

			path := filepath.Join(documentsDir, filename)

			content := []byte(input.Content)

			if err := os.WriteFile(path, content, 0644); err != nil {
				return nil, SaveMarkdonwOutput{}, fmt.Errorf("Save markdown: %w", err)
			}

			output := SaveMarkdonwOutput{
				Filename: filename,
				Path:     path,
				Size:     len(content),
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{
						Text: fmt.Sprintf("Document saved: %s", path),
					},
				},
			}, output, nil
		},
	)
}

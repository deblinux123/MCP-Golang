package mcp

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMCPClientConnection(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Minute,
	)
	defer cancel()

	client, err := NewClient(ctx)
	if err != nil {
		t.Fatalf("connect to MCP server: %v", err)
	}
	defer client.Close()

	tools, err := client.ListTools(ctx)
	if err != nil {
		t.Fatalf("list MCP tools: %v", err)
	}

	for _, tool := range tools {
		t.Logf("Discovered tool: %s", tool.Name)
	}

	if len(tools) != 2 {
		t.Fatalf(
			"expected 2 tools, got %d",
			len(tools),
		)
	}
}

func TestSaveMarkdownTool(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Minute,
	)
	defer cancel()

	client, err := NewClient(ctx)
	if err != nil {
		t.Fatalf("connect to MCP server: %v", err)
	}
	defer client.Close()

	filename := fmt.Sprintf(
		"mcp-test-%d.md",
		time.Now().UnixNano(),
	)

	content := `# تست ذخیره مقاله

این فایل از طریق MCP Client و ابزار save_markdown ایجاد شده است.

موضوع: هوش مصنوعی در آموزش عالی
`

	if err := client.SaveMarkdown(
		ctx,
		filename,
		content,
	); err != nil {
		t.Fatalf("save markdown: %v", err)
	}

	path := filepath.Join(
		"..",
		"..",
		"documents",
		filename,
	)

	savedContent, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read saved file: %v", err)
	}

	if string(savedContent) != content {
		t.Fatal("saved content does not match original content")
	}

	t.Logf("Markdown successfully saved: %s", path)

	if err := os.Remove(path); err != nil {
		t.Logf("cleanup warning: %v", err)
	}
}

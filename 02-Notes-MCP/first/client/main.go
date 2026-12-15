package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	ctx := context.Background()

	serverPath, err := filepath.Abs("../server/note-mcp")

	if err != nil {
		log.Fatal(err)
	}

	if _, err := os.Stat(serverPath); err != nil {
		log.Fatalf("MCP server executable not found: %v", err)
	}

	client := mcp.NewClient(&mcp.Implementation{
		Name:    "Note-MCP-Client",
		Version: "1.0.0",
	}, nil)

	cmd := exec.Command(serverPath)

	cmd.Dir = filepath.Dir(filepath.Dir(serverPath))

	transport := &mcp.CommandTransport{
		Command: cmd,
	}

	session, err := client.Connect(ctx, transport, nil)

	if err != nil {
		log.Fatal(err)
	}

	defer session.Close()

	fmt.Println("Connected to Note MCP Server.")

	for tool, err := range session.Tools(ctx, nil) {
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("Tool: %s\n", tool.Name)
		fmt.Printf("Description: %s\n", tool.Description)
	}

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "create_note",
		Arguments: map[string]string{
			"title":   "learning rust",
			"content": "i want to learn also becasue its so fast language and so helpfull.",
		},
	})

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nTool Execution Result:")

	for _, content := range result.Content {
		if textContent, ok := content.(*mcp.TextContent); ok {
			fmt.Println(textContent.Text)
		}
	}

	listResult, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "list_notes",
		Arguments: map[string]any{},
	})

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nList Notes Reslts:")

	for _, content := range listResult.Content {
		if textContent, ok := content.(*mcp.TextContent); ok {
			fmt.Println(textContent.Text)
		}
	}

	readNoteResult, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "read_note",
		Arguments: map[string]any{
			"filename": "../../etc/passwd",
		},
	})

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nRead Note Result:")

	for _, content := range readNoteResult.Content {
		if textContent, ok := content.(*mcp.TextContent); ok {
			fmt.Println(textContent.Text)
		}
	}
}

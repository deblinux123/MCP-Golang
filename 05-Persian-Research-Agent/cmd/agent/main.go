package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/deblinux123/MCP-Golang/05-Persian-Research-Agent/internal/agent"
	"github.com/deblinux123/MCP-Golang/05-Persian-Research-Agent/internal/llm"
	"github.com/deblinux123/MCP-Golang/05-Persian-Research-Agent/internal/mcp"
)

func main() {
	ctx := context.Background()

	fmt.Println("Persian Research Agent")
	fmt.Println("======================")

	fmt.Print("موضوع مقاله را وارد کن: ")

	reader := bufio.NewReader(os.Stdin)

	topic, err := reader.ReadString('\n')
	if err != nil && len(topic) == 0 {
		log.Fatal("read topic: ", err)
	}

	topic = strings.TrimSpace(topic)

	if topic == "" {
		log.Fatal("topic cannot be empty")
	}

	model, err := llm.NewOllamaClient()

	if err != nil {
		log.Fatal(err)
	}

	mcpClient, err := mcp.NewClient(ctx)

	if err != nil {
		log.Fatal("connect to MCP Server: %w", err)
	}

	defer func() {
		if err := mcpClient.Close(); err != nil {
			log.Printf("Close MCP client: %v", err)
		}
	}()

	nodes := agent.NewNode(model)
	nodes.SetDocumentSaver(mcpClient)

	researchGraph, err := agent.NewResearchGraph(nodes)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nدر حال اجرای Agent...")

	result, err := researchGraph.Run(ctx, topic)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nعنوان مقاله:")
	fmt.Println(result.Title)

	fmt.Println("\nساختار مقاله:")

	for _, section := range result.Outline {
		fmt.Println(section)
	}

	fmt.Println("\nبررسی مقاله:")
	fmt.Println(result.Review)

	fmt.Println("\nتولید مقاله با موفقیت انجام شد.")
	fmt.Println("\nمسیر فایل مقاله:")
	fmt.Println(result.OuputPath)

}

package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/deblinux123/MCP-Golang/06-OpenAlex-MCP/internal/agent"
	"github.com/deblinux123/MCP-Golang/06-OpenAlex-MCP/internal/mcpclient"
	"github.com/deblinux123/MCP-Golang/06-OpenAlex-MCP/internal/ollama"
)

func main() {
	ctx := context.Background()

	// 1. Initialize MCP client
	mcpClient := mcpclient.NewClient()

	fmt.Println("Connecting to OpenAlex MCP Server...")

	if err := mcpClient.Connect(ctx); err != nil {
		log.Fatalf("MCP connection failed: %v", err)
	}

	defer mcpClient.Close()

	fmt.Println("Connected successfully!")

	// 2. Discover available MCP tools
	mcpTools, err := mcpClient.ListTools(ctx)
	if err != nil {
		log.Fatalf("Failed to list MCP tools: %v", err)
	}

	fmt.Printf("Discovered %d MCP tools\n", len(mcpTools))

	// 3. Convert MCP tools to Ollama tools
	ollamaTools, err := ollama.ConvertMCPTools(mcpTools)
	if err != nil {
		log.Fatalf("Tool conversion failed: %v", err)
	}

	// 4. Initialize Ollama
	llm := ollama.NewClient("qwen3.5:4b")

	// 5. Initialize Agent
	researchAgent := agent.New(
		llm,
		mcpClient,
		ollamaTools,
	)

	fmt.Println("\n======================================")
	fmt.Println(" Persian Academic Research Agent")
	fmt.Println(" Powered by Qwen + OpenAlex + MCP")
	fmt.Println("======================================")
	fmt.Println("Type 'exit' to quit.\n")

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("\nYou: ")

		if !scanner.Scan() {
			break
		}

		userMessage := strings.TrimSpace(scanner.Text())

		if userMessage == "" {
			continue
		}

		if strings.EqualFold(userMessage, "exit") ||
			strings.EqualFold(userMessage, "quit") {
			fmt.Println("Goodbye!")
			break
		}

		chatCtx, cancel := context.WithTimeout(
			ctx,
			3*time.Minute,
		)

		fmt.Println("\nResearch Agent is thinking...")

		answer, err := researchAgent.Chat(
			chatCtx,
			userMessage,
		)

		cancel()

		if err != nil {
			fmt.Printf("\nAgent error: %v\n", err)
			continue
		}

		fmt.Printf("\nAssistant:\n%s\n", answer)
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Input error: %v", err)
	}
}

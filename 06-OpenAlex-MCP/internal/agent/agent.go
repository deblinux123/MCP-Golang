package agent

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/deblinux123/MCP-Golang/06-OpenAlex-MCP/internal/mcpclient"
	"github.com/deblinux123/MCP-Golang/06-OpenAlex-MCP/internal/ollama"
)

type Agent struct {
	llm      *ollama.Client
	mcp      *mcpclient.Client
	tools    []ollama.Tools
	messages []ollama.ChatMessage
}

func New(
	llm *ollama.Client,
	mcp *mcpclient.Client,
	tools []ollama.Tools,
) *Agent {
	return &Agent{
		llm:   llm,
		mcp:   mcp,
		tools: tools,
	}
}

func (a *Agent) Chat(
	ctx context.Context,
	userMessage string,
) (string, error) {
	a.messages = append(a.messages, ollama.ChatMessage{
		Role:    "user",
		Content: userMessage,
	})

	const maxIterations = 5
	for i := 0; i < maxIterations; i++ {

		response, err := a.llm.Chat(
			ctx,
			a.messages,
			a.tools,
		)
		if err != nil {
			return "", fmt.Errorf("LLM chat: %w", err)
		}

		assistantMessage := response.Message

		a.messages = append(
			a.messages,
			assistantMessage,
		)

		if len(assistantMessage.ToolCalls) == 0 {
			return assistantMessage.Content, nil
		}

		for _, toolCall := range assistantMessage.ToolCalls {

			toolName := toolCall.Function.Name

			var arguments map[string]any

			if err := json.Unmarshal(
				toolCall.Function.Arguments,
				&arguments,
			); err != nil {
				return "", fmt.Errorf(
					"decode arguments for %s: %w",
					toolName,
					err,
				)
			}

			fmt.Printf("\n[Agent] Calling tool: %s\n", toolName)

			result, err := a.mcp.CallTool(
				ctx,
				toolName,
				arguments,
			)

			var toolOutput string

			if err != nil {
				toolOutput = fmt.Sprintf(
					"Tool execution failed: %v",
					err,
				)
			} else if result.IsError {
				toolOutput = "Tool returned an error."
			} else {
				output, marshalErr := json.Marshal(result)
				if marshalErr != nil {
					return "", fmt.Errorf(
						"encode tool result: %w",
						marshalErr,
					)
				}

				toolOutput = string(output)
			}

			a.messages = append(
				a.messages,
				ollama.ChatMessage{
					Role:     "tool",
					ToolName: toolName,
					Content:  toolOutput,
				},
			)
		}
	}

	return "", fmt.Errorf(
		"agent reached maximum tool iterations (%d)",
		maxIterations,
	)
}

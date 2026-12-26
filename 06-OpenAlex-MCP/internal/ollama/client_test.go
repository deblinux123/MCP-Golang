package ollama

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestChatWithToolCalling(t *testing.T) {
	client := NewClient("qwen3.5:4b")

	parameters, err := json.Marshal(map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"query": map[string]interface{}{
				"type":        "string",
				"description": "Academic search query",
			},
			"per_page": map[string]interface{}{
				"type": "integer",
			},
		},
		"required": []string{"query"},
	})
	if err != nil {
		t.Fatal(err)
	}

	tools := []Tools{
		{
			Type: "function",
			Function: ToolFunction{
				Name:        "search_works",
				Description: "Search academic papers using OpenAlex",
				Parameters:  parameters,
			},
		},
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		120*time.Second,
	)
	defer cancel()

	messages := []ChatMessage{
		{
			Role:    "user",
			Content: "Search OpenAlex for papers about artificial intelligence in education. Use the search_works tool.",
		},
	}

	response, err := client.Chat(ctx, messages, tools)
	if err != nil {
		t.Fatalf("Ollama chat failed: %v", err)
	}

	t.Logf("Model: %s", response.Model)
	t.Logf("Assistant content: %s", response.Message.Content)
	t.Logf("Thinking: %s", response.Message.Thinking)

	if len(response.Message.ToolCalls) == 0 {
		t.Fatal("Expected Ollama to return a tool call, but got none")
	}

	for _, call := range response.Message.ToolCalls {
		t.Logf("Tool name: %s", call.Function.Name)
		t.Logf("Tool arguments: %s", string(call.Function.Arguments))

		if call.Function.Name != "search_works" {
			t.Errorf("Unexpected tool: %s", call.Function.Name)
		}
	}
}

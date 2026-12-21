// package llm

// import (
// 	"context"
// 	"fmt"
// 	"strings"
// 	"time"

// 	"github.com/tmc/langchaingo/llms"
// 	"github.com/tmc/langchaingo/llms/ollama"
// )

// type OllamaClinet struct {
// 	model llms.Model
// }

// func NewOllamaClient() (*OllamaClinet, error) {
// 	model, err := ollama.New(
// 		ollama.WithModel("qwen3.5:4b"),
// 		ollama.WithThink(true),
// 	)

// 	if err != nil {
// 		return nil, fmt.Errorf("create ollama client: %w", err)
// 	}

// 	return &OllamaClinet{
// 		model: model,
// 	}, nil
// }

// func (c *OllamaClinet) Generate(
// 	ctx context.Context,
// 	prompt string,
// ) (string, error) {
// 	if prompt == "" {
// 		return "", fmt.Errorf("prompt cannot be empty")
// 	}

// 	messages := []llms.MessageContent{
// 		llms.TextParts(
// 			llms.ChatMessageTypeHuman,
// 			prompt,
// 		),
// 	}

// 	ctx, cancel := context.WithTimeout(
// 		context.Background(),
// 		2*time.Minute,
// 	)

// 	defer cancel()

// 	response, err := c.model.GenerateContent(
// 		ctx,
// 		messages,
// 	)

// 	if err != nil {
// 		return "", fmt.Errorf("generate content: %w", err)
// 	}

// 	if response == nil || len(response.Choices) == 0 {
// 		return "", fmt.Errorf("ollama returned an empty response")
// 	}

// 	choice := response.Choices[0]

// 	fmt.Printf("\n--- LLM DEBUG ---\n")
// 	fmt.Printf("Content length: %d\n", len(choice.Content))
// 	fmt.Printf("Reasoning length: %d\n", len(choice.ReasoningContent))
// 	fmt.Printf("Stop reason: %s\n", choice.StopReason)
// 	fmt.Printf("Parts count: %d\n", len(choice.Parts))

// 	for i, part := range choice.Parts {
// 		fmt.Printf("Part %d type: %T\n", i, part)

// 		if textPart, ok := part.(llms.TextContent); ok {
// 			fmt.Printf("Part %d text length: %d\n", i, len(textPart.Text))
// 		}
// 	}

// 	fmt.Println("--- END DEBUG ---")

// 	return strings.TrimSpace(choice.Content), nil

// }

package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	ollamaURL      = "http://127.0.0.1:11434/api/chat"
	modelName      = "qwen3.5:4b"
	requestTimeout = 10 * time.Minute
)

type OllamaClient struct {
	client *http.Client
}

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
	Stream   bool          `json:"stream"`
	Think    bool          `json:"think"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Message chatMessage `json:"message"`
	Done    bool        `json:"done"`
}

func NewOllamaClient() (*OllamaClient, error) {
	return &OllamaClient{
		client: &http.Client{
			Timeout: requestTimeout,
		},
	}, nil
}

func (c *OllamaClient) Generate(
	ctx context.Context,
	prompt string,
) (string, error) {
	prompt = strings.TrimSpace(prompt)

	if prompt == "" {
		return "", fmt.Errorf("prompt cannot be empty")
	}

	requestBody := chatRequest{
		Model: modelName,
		Messages: []chatMessage{
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Stream: false,
		Think:  false,
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		ollamaURL,
		bytes.NewReader(jsonBody),
	)
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("send request to ollama: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", fmt.Errorf(
			"ollama returned status %d: %s",
			resp.StatusCode,
			string(body),
		)
	}

	var result chatResponse

	if err := json.NewDecoder(
		io.LimitReader(resp.Body, 16<<20),
	).Decode(&result); err != nil {
		return "", fmt.Errorf("decode ollama response: %w", err)
	}

	content := strings.TrimSpace(result.Message.Content)

	if content == "" {
		return "", fmt.Errorf("ollama returned empty content")
	}

	return content, nil
}

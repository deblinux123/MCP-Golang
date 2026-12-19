package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		60*time.Second,
	)

	defer cancel()

	client := mcp.NewClient(&mcp.Implementation{
		Name:    "Voicefinder-Client",
		Version: "1.0.0",
	}, nil)

	cmd := exec.Command(
		"go",
		"run",
		"../server/main.go",
	)

	cmd.Env = os.Environ()

	transport := &mcp.CommandTransport{
		Command: cmd,
	}

	session, err := client.Connect(ctx, transport, nil)

	if err != nil {
		log.Fatal(err)
	}

	defer session.Close()

	fmt.Println("Connected to Voicefinder MCP Server!")

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "list_voices",
		Arguments: map[string]any{
			"language": "en",
			"gender":   "",
			"limit":    10,
		},
	})

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nVoicefinder results:")

	fmt.Println("IsError: ", result.IsError)

	for _, content := range result.Content {
		fmt.Printf("%+v\n", content)
	}

	fmt.Printf("StructuredContent: %+v\n", result.StructuredContent)

	voiceResult, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "get_voice",
		Arguments: map[string]any{
			"voice_id": "7c29c11d-c07e-445f-97c1-05e133c11379",
		},
	})

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nVoicefinder results voiceID:")
	for _, content := range voiceResult.Content {
		if textResult, ok := content.(*mcp.TextContent); ok {
			fmt.Println(textResult.Text)
		}
	}

	generateResult, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "generate_voice",
		Arguments: map[string]any{
			"voice_id": "7c29c11d-c07e-445f-97c1-05e133c11379",
			"text": `[warm] [gentle] Hey there! Take a deep breath, relax your shoulders, and give yourself a moment to slow down.

[softly] You don't have to rush through life. There's no need to have everything figured out today. Sometimes, the most beautiful moments happen when we simply stop, take a breath, and appreciate where we are.

[calm] Imagine sitting beside a window on a peaceful afternoon. The sunlight gently fills the room, your favorite music is playing in the background, and for a little while, there's absolutely nothing you need to worry about.

[reassuring] Remember, everything doesn't have to be perfect. It's okay to make mistakes. It's okay to take a break. And it's perfectly fine to move at your own pace. Every small step you take is still progress.

[encouraging] Be kind to yourself. Celebrate the little victories, trust your journey, and don't compare your chapter one to someone else's chapter twenty.

[gentle] So take another deep breath. Let go of the things you cannot control, focus on what truly matters, and give yourself permission to enjoy this moment.

[confident] You've got this. One step at a time, one day at a time. And remember, you deserve a little peace, happiness, and kindness every single day.`,
			"language":      "en",
			"output_format": "mp3_44100_128",
		},
	})

	if err != nil {
		log.Fatal("Generate voice failed:", err)
	}

	fmt.Println("\nGenerated Voice: ")
	fmt.Println("IsError:", generateResult.IsError)

	for _, content := range generateResult.Content {
		fmt.Printf("%+v\n", content)
	}

	fmt.Printf("StructuredContent: %+v\n", generateResult.StructuredContent)
}

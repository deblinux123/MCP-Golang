package ollama

import (
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func ConvertMCPTools(mcpTools []*mcp.Tool) ([]Tools, error) {
	tools := make([]Tools, 0, len(mcpTools))

	for _, mcpTool := range mcpTools {
		if mcpTool == nil {
			continue
		}

		parameters, err := json.Marshal(mcpTool.InputSchema)

		if err != nil {
			return nil, fmt.Errorf(
				"marshal schema for tool %s: %w",
				mcpTool.Name,
				err,
			)
		}

		tools = append(tools, Tools{
			Type: "function",
			Function: ToolFunction{
				Name:        mcpTool.Name,
				Description: mcpTool.Description,
				Parameters:  parameters,
			},
		})
	}

	return tools, nil
}

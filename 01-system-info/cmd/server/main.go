package main

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type SystemInfo struct {
	OS           string `json:"os"`
	Architecture string `json:"architecture"`
	GoVersion    string `json:"go_version"`
}

func getSystemInfo() SystemInfo {
	return SystemInfo{
		OS:           runtime.GOOS,
		Architecture: runtime.GOARCH,
		GoVersion:    runtime.Version(),
	}
}

func getCurrenctTime() map[string]string {
	now := time.Now()

	return map[string]string{
		"time":     now.Format(time.RFC3339),
		"timezone": now.Local().String(),
	}
}

func main() {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "system-info-mcp",
		Version: "1.0.0",
	}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_system_info",
		Description: "Get basic information about the operating system and Go runtime.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (*mcp.CallToolResult, SystemInfo, error) {
		info := getSystemInfo()
		return nil, info, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_current_time",
		Description: "Get the current local time and timezone",
	}, func(ctx context.Context, req *mcp.CallToolRequest, input struct{}) (*mcp.CallToolResult, map[string]string, error) {
		return nil, getCurrenctTime(), nil
	})
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		fmt.Printf("MCP server error: %v\n", err)
	}

}

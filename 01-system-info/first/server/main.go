package main

import (
	"context"
	"log"
	"os"
	"runtime"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type SystemInfo struct {
	OS        string `json:"os"`
	Arch      string `json:""architecture`
	Hostname  string `json:"hostname"`
	NumCPU    int    `json:"cpu_core"`
	GoVersion string `json:"go_version"`
}

func getSystemInfo(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input struct{},
) (*mcp.CallToolResult, SystemInfo, error) {

	hostname, err := os.Hostname()
	if err != nil {
		return nil, SystemInfo{}, err
	}

	info := SystemInfo{
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
		Hostname:  hostname,
		NumCPU:    runtime.NumCPU(),
		GoVersion: runtime.Version(),
	}

	return nil, info, nil
}

func main() {
	// create server
	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "system-info-server",
			Version: "1.0.0",
		}, nil,
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "go_system_info",
			Description: "Get basic information about the current system.",
		}, getSystemInfo,
	)

	log.Println("System Info MCP Server started")

	if err := server.Run(
		context.Background(),
		&mcp.StdioTransport{},
	); err != nil {
		log.Fatal(err)
	}
}

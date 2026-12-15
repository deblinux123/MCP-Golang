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
	Arch      string `json:"architecture"`
	Hostname  string `json:"hostname"`
	NumCPU    int    `json:"cpu_core"`
	GoVersion string `json:"go_version"`
}

type CpuInfo struct {
	NumCPU   int `json:"cpu_cores"`
	MaxProcs int `json:"max_procs"`
}

type RunTimeInfo struct {
	GoVersion  string `json:"go_version"`
	Goroutines int    `json:"goroutines"`
	OS         string `json:"os"`
	Arch       string `json:"architecture"`
}

func getRuntimeInfo(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input struct{},
) (*mcp.CallToolResult, RunTimeInfo, error) {
	info := RunTimeInfo{
		GoVersion:  runtime.Version(),
		Goroutines: runtime.NumGoroutine(),
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
	}

	return nil, info, nil
}

func getCPUInfo(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input struct{},
) (*mcp.CallToolResult, CpuInfo, error) {
	info := CpuInfo{
		NumCPU:   runtime.NumCPU(),
		MaxProcs: runtime.GOMAXPROCS(0),
	}

	return nil, info, nil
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

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "get_cpu_info",
			Description: "Get CPU core and Go processor information.",
		}, getCPUInfo,
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "get_runtime_info",
			Description: "Get Go runtime information including version and goroutines.",
		}, getRuntimeInfo,
	)

	log.Println("System Info MCP Server started")

	if err := server.Run(
		context.Background(),
		&mcp.StdioTransport{},
	); err != nil {
		log.Fatal(err)
	}
}

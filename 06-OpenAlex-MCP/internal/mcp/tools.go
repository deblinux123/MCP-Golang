package mcp

import (
	"context"
	"fmt"

	"github.com/deblinux123/MCP-Golang/06-OpenAlex-MCP/internal/openalex"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type SearchWorksInput struct {
	Query   string `json:"query" jsonschema:"Search query for academic works"`
	PerPage int    `json:"per_page,omitempty" jsonschema:"Number of results (1-100)"`
}

type GetWorkInput struct {
	WorkID string `json:"work_id" jsonschema:"OpenAlex work ID"`
}

type GetCitingWorksInput struct {
	WorkID  string `json:"work_id" jsonschema:"OpenAlex work ID"`
	PerPage int    `json:"per_page,omitempty" jsonschema:"Number of citing works (1-100)"`
}

func (s *Server) RegisterTools() {
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "search_works",
		Description: "Search academic papers, books, and other scholarly works using OpenAlex.",
	}, func(
		ctx context.Context,
		req *mcp.CallToolRequest,
		input SearchWorksInput,
	) (*mcp.CallToolResult, any, error) {
		results, err := s.client.SearchWorks(
			ctx,
			input.Query,
			input.PerPage,
		)

		if err != nil {
			return nil, nil, fmt.Errorf("search works: %w", err)
		}

		return nil, map[string]any{
			"count":   results.Meta.Count,
			"results": results.Results,
		}, nil
	})

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "get_work",
		Description: "Get detailed metadata about an academic work using its OpenAlex ID.",
	}, func(
		ctx context.Context,
		req *mcp.CallToolRequest,
		input GetWorkInput,
	) (*mcp.CallToolResult, any, error) {
		work, err := s.client.GetWork(ctx, input.WorkID)

		if err != nil {
			return nil, nil, fmt.Errorf("get work: %w", err)
		}

		return nil, work, nil
	})

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "get_citing_works",
		Description: "Find academic works that cite a given OpenAlex work.",
	}, func(
		ctx context.Context,
		req *mcp.CallToolRequest,
		input GetCitingWorksInput,
	) (*mcp.CallToolResult, any, error) {
		citing, err := s.client.GetCitingWorks(
			ctx,
			input.WorkID,
			input.PerPage,
		)

		if err != nil {
			return nil, nil, fmt.Errorf("get citing works: %w", err)
		}

		return nil, map[string]any{
			"count":  citing.Meta.Count,
			"result": citing.Results,
		}, nil
	})
}

var _ = (*openalex.Client)(nil)

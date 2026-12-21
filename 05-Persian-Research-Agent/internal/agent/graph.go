package agent

import (
	"context"
	"fmt"

	"github.com/smallnest/langgraphgo/graph"
)

type ResearchGraph struct {
	runnable *graph.StateRunnable[ResearchState]
}

func NewResearchGraph(nodes *Nodes) (*ResearchGraph, error) {
	g := graph.NewStateGraph[ResearchState]()

	g.AddNode(
		"generate_title",
		"Generate academic paper title",

		func(ctx context.Context, state ResearchState) (ResearchState, error) {
			err := nodes.GenerateTitle(ctx, &state)

			return state, err
		},
	)

	g.AddNode(
		"generate_outline",
		"Generate academic paper outline",
		func(ctx context.Context, state ResearchState) (ResearchState, error) {
			err := nodes.GenerateOutline(ctx, &state)

			return state, err
		},
	)

	g.AddNode(
		"generate_paper",
		"Generate Persian academic paper",
		func(ctx context.Context, state ResearchState) (ResearchState, error) {
			err := nodes.GeneratePaper(ctx, &state)

			return state, err
		},
	)

	g.AddNode(
		"review_paper",
		"Review academic paper",
		func(ctx context.Context, state ResearchState) (ResearchState, error) {
			err := nodes.ReviewPaper(ctx, &state)

			return state, err
		},
	)

	g.AddNode(
		"save_paper",
		"Save Persian research paper through MCP",
		func(ctx context.Context, state ResearchState) (ResearchState, error) {
			err := nodes.SavePaper(ctx, &state)
			return state, err
		},
	)

	g.SetEntryPoint("generate_title")

	g.AddEdge("generate_title", "generate_outline")
	g.AddEdge("generate_outline", "generate_paper")
	g.AddEdge("generate_paper", "review_paper")
	g.AddEdge("review_paper", "save_paper")
	g.AddEdge("save_paper", graph.END)

	runnable, err := g.Compile()

	if err != nil {
		return nil, fmt.Errorf("compile research graph: %w", err)
	}

	return &ResearchGraph{
		runnable: runnable,
	}, nil
}

func (rg *ResearchGraph) Run(
	ctx context.Context,
	topic string,
) (*ResearchState, error) {
	initialState := ResearchState{
		Topic: topic,
	}

	result, err := rg.runnable.Invoke(ctx, initialState)

	if err != nil {
		return nil, fmt.Errorf("run research graph: %w", err)
	}

	return &result, nil
}
